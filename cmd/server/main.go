// Command server 是短链服务的入口。
// 只做三件事：读配置 -> 组装依赖 -> 启动并优雅退出。
// 业务逻辑全部在 internal 里，main 越薄越好。
package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MeetPerfect/go-shortlink/internal/config"
	"github.com/MeetPerfect/go-shortlink/internal/httpapi"
	"github.com/MeetPerfect/go-shortlink/internal/shorturl"
)

func main() {
	cfg := config.Load()
	slog.Info("starting go-shortlink", "port", cfg.Port, "base_url", cfg.BaseURL)
	// 连接 MySQL 数据库，ping 一下确保能连上。
	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		slog.Error("failed to open MySQL database", "error", err)
		os.Exit(1)
	}
	// PingContext 里加个超时，避免数据库连不上时卡死。
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		cancelPing()
		_ = db.Close()
		slog.Error("failed to connect to MySQL", "error", err)
		os.Exit(1)
	}
	cancelPing()
	defer db.Close()

	// 依赖组装：先 Store，再 Service，再 Router。
	store := shorturl.NewMySQLStore(db)
	svc := shorturl.NewService(store, cfg.CodeLength)
	handler := httpapi.NewRouter(svc, cfg.BaseURL)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 优雅退出：收到 Ctrl+C / SIGTERM 后，先停止接新请求，
	// 再给正在处理的请求 5 秒收尾，最后才退出进程。
	// 不做这一步，部署重启时正在跳转的请求会直接断掉。
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
}
