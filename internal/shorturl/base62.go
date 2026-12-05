package shorturl

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Base62 字符表：去掉容易混淆的字符后仍是 62 个，短链可读性更好。
// 这里用标准 0-9 a-z A-Z，简单、通用。
const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Encode 把数字转成 Base62 字符串。
// 用途：如果你以后用自增 ID 做短链，可以直接 Encode(id)，
// 保证唯一、不需要重试，比随机码更适合大规模场景。
func Encode(n uint64) string {
	if n == 0 {
		return string(alphabet[0])
	}
	var out []byte
	for n > 0 {
		out = append([]byte{alphabet[n%62]}, out...)
		n /= 62
	}
	return string(out)
}

// RandomCode 生成指定长度的随机短码。
// 用 crypto/rand 而不是 math/rand：前者是密码学安全的，
// 短码不可预测，别人猜不到未公开的链接。
func RandomCode(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("code length must be > 0")
	}
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(62))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}
