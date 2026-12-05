package shorturl

import "time"

// Link 是核心领域模型，和数据库 / HTTP 都无关。
// 这样以后把内存存储换成 MySQL / Redis，模型不用改。
type Link struct {
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	Clicks    int64      `json:"clicks"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// Expired 判断是否过期。ExpiresAt 为 nil 表示永不过期。
func (l *Link) Expired(now time.Time) bool {
	return l.ExpiresAt != nil && now.After(*l.ExpiresAt)
}
