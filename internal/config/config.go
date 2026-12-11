package config

import (
	"os"
	"strconv"
)

// Config 只从环境变量读配置，不读文件。
// 这样部署到 Docker / Cloudflare / 服务器上都不用改代码。
type Config struct {
	Port          string // 如 8080
	BaseURL       string // 对外短链前缀，如 http://localhost:8080
	CodeLength    int    // 随机短码长度，默认 6
	MySQLDSN      string // MySQL 数据库连接字符串
	RedisAddr     string // Redis 地址，如 localhost:6379
	RedisPassword string
}

func Load() Config {
	return Config{
		Port:          envOr("PORT", "8080"),
		BaseURL:       envOr("BASE_URL", "http://localhost:8080"),
		CodeLength:    envIntOr("CODE_LENGTH", 6),
		MySQLDSN:      envOr("MYSQL_DSN", "root:123456@tcp(localhost:3306)/shortlink?parseTime=true"),
		RedisAddr:     envOr("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envIntOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}
