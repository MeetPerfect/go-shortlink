package httpapi

import (
	"net/http"

	"github.com/MeetPerfect/go-shortlink/internal/shorturl"
)

// NewRouter 用 Go 1.22+ 标准库的 ServeMux，不引 Gin / Chi。
// 先用标准库写一遍，你才能真正理解路由、中间件是怎么回事；
// 以后换框架只是换写法，原理一样。
func NewRouter(svc *shorturl.Service, baseURL string) http.Handler {
	h := NewHandler(svc, baseURL)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.Health)
	mux.HandleFunc("POST /api/v1/links", h.Create)
	mux.HandleFunc("GET /api/v1/links/{code}", h.Stats)
	// 注意：这个兜底路由必须最后注册，/api/ 和 /healthz 会优先匹配。
	mux.HandleFunc("GET /{code}", h.Redirect)

	// 中间件顺序：Recovery(最外) -> Logging -> RateLimit -> mux
	return Recovery(Logging(RateLimit(mux)))
}
