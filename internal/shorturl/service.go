package shorturl

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// 自定义短码只允许字母、数字、-、_，3~32 位。
// 限制字符集是为了避免和路由冲突，也防止有人用特殊字符搞事。
var codeRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// CreateInput 是创建短链的输入，HTTP 层把它从 JSON 转过来。
type CreateInput struct {
	URL       string
	Code      string // 可选，自定义短码；为空则随机生成
	ExpiresIn *int64 // 可选，单位秒；为空表示永不过期
}

type Service struct {
	store      Store
	codeLength int
}

func NewService(store Store, codeLength int) *Service {
	if codeLength <= 0 {
		codeLength = 6
	}
	return &Service{store: store, codeLength: codeLength}
}

// Create 是核心业务逻辑：校验 -> 生成码 -> 入库。
// 注意它完全不知道 HTTP，方便写单元测试，也方便以后被 CLI / gRPC 复用。
func (s *Service) Create(in CreateInput) (*Link, error) {
	u := strings.TrimSpace(in.URL)
	if u == "" {
		return nil, errors.New("url is required")
	}
	parsed, err := url.ParseRequestURI(u)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("url must be a valid http(s) url")
	}

	code := strings.TrimSpace(in.Code)
	if code != "" {
		if !codeRe.MatchString(code) {
			return nil, errors.New("code must be 3-32 chars of [a-zA-Z0-9_-]")
		}
	} else {
		// 随机码可能撞库，重试 5 次。62^6 有 568 亿种组合，
		// 小项目里撞 5 次都失败基本不可能，失败就直接报错。
		for i := 0; i < 5; i++ {
			c, err := RandomCode(s.codeLength)
			if err != nil {
				return nil, err
			}
			if _, err := s.store.Get(c); errors.Is(err, ErrNotFound) {
				code = c
				break
			}
		}
		if code == "" {
			return nil, fmt.Errorf("failed to generate a unique code")
		}
	}

	var expiresAt *time.Time
	if in.ExpiresIn != nil {
		if *in.ExpiresIn <= 0 {
			return nil, errors.New("expires_in must be > 0")
		}
		t := time.Now().Add(time.Duration(*in.ExpiresIn) * time.Second)
		expiresAt = &t
	}

	link := &Link{
		Code:      code,
		URL:       u,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}
	if err := s.store.Save(link); err != nil {
		return nil, err
	}
	return link, nil
}

// Resolve 是跳转逻辑：查到 -> 判过期 -> 点击 +1。
func (s *Service) Resolve(code string) (*Link, error) {
	// 先查到，再判过期，最后点击 +1。
	if _, err := s.getActiveLink(code); err != nil {
		return nil, err
	}
	// 点击 +1 可能失败，但不影响跳转，所以不返回错误。
	return s.store.IncrementClicks(code)
}

// Stats 只读，不计点击。
func (s *Service) Stats(code string) (*Link, error) {
	return s.getActiveLink(code)
}

func (s *Service) getActiveLink(code string) (*Link, error) {
	link, err := s.store.Get(code)
	if err != nil {
		return nil, err
	}
	if link.Expired(time.Now()) {
		return nil, ErrExpired
	}
	return link, nil
}
