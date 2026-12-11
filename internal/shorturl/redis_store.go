package shorturl

import (
	"context"
	"encoding/json"
	"time"

	"log/slog"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	store  Store
	client redis.UniversalClient
	ttl    time.Duration
}

func NewRedisStore(store Store, client redis.UniversalClient, ttl time.Duration) *RedisStore {
	if ttl <= 0 {
		ttl = 3 * time.Minute // 默认缓存 3 分钟
	}
	return &RedisStore{
		store:  store,
		client: client,
		ttl:    ttl,
	}
}

// SetCache 将 Link 缓存到 Redis 中。
func (r *RedisStore) Get(code string) (*Link, error) {
	// 先尝试从 Redis 获取缓存
	ctx := context.Background()
	key := "shortlink:" + code
	data, err := r.client.Get(ctx, key).Bytes()

	if err == nil {
		var cached Link
		if err := json.Unmarshal(data, &cached); err == nil {
			return &cached, nil
		}
		// 缓存数据损坏：记录日志，删除后回源
		r.client.Del(ctx, key)
	} else if err != redis.Nil {
		// Redis 连接错误：记录日志，回源
		slog.Error("failed to get from Redis", "error", err)
	}

	// 如果缓存不存在或过期，则从 MySQL 获取，并写入缓存
	link, err := r.store.Get(code)
	if err != nil {
		return nil, err
	}
	// 调用 setCache(link) 填充缓存；缓存写失败记录日志，不要覆盖 MySQL 结果
	r.setCache(link)
	return link, nil
}

func (r *RedisStore) Save(link *Link) error {
	return r.store.Save(link)
}

func (r *RedisStore) IncrementClicks(code string) (*Link, error) {
	link, err := r.store.IncrementClicks(code)
	if err != nil {
		return nil, err
	}
	// 更新缓存
	r.setCache(link)
	return link, nil
}

func (r *RedisStore) setCache(link *Link) {
	ctx := context.Background()
	key := "shortlink:" + link.Code
	data, err := json.Marshal(link)
	if err != nil {
		// 记录日志
		slog.Error("failed to marshal link for caching", "error", err)
		return
	}
	r.client.Set(ctx, key, data, r.ttl)
}
