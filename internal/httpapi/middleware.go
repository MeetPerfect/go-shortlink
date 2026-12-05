package httpapi

import (
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Middleware 是标准写法：func(http.Handler) http.Handler。
// 链式调用时先写的先执行，注意顺序：Recovery 最外层，
// 这样内层 panic 也能被它接住。

// Recovery 兜底：任何 handler panic 都转成 500，不让整个进程挂掉。
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Logging 记录每个请求的方法、路径、状态码和耗时。
// 用 slog，Go 1.21+ 标准库自带，不用再引 logrus / zap。
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		slog.Info("request",
			"method", r.Method, "path", r.URL.Path,
			"status", rw.status, "duration", time.Since(start).String(),
			"ip", r.RemoteAddr)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// RateLimit 是最简单的固定窗口限流：每个 IP 每分钟最多 10 次写请求。
// 生产环境建议换成 Redis + 令牌桶，这里先让你理解限流的原理。
// 注意：只限 POST /api/v1/links，跳转接口不限，避免影响正常访问。
func RateLimit(next http.Handler) http.Handler {
	var mu sync.Mutex
	hits := make(map[string][]time.Time)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		ip := r.RemoteAddr
		now := time.Now()
		mu.Lock()
		defer mu.Unlock()
		window := hits[ip]
		// 只保留最近 1 分钟内的记录
		kept := window[:0]
		for _, t := range window {
			if now.Sub(t) < time.Minute {
				kept = append(kept, t)
			}
		}
		if len(kept) >= 10 {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many requests, try again later"})
			return
		}
		hits[ip] = append(kept, now)
		next.ServeHTTP(w, r)
	})
}
