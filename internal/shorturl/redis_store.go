package shorturl

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"log/slog"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	store   Store
	flusher ClickFlusher
	client  redis.UniversalClient
	ttl     time.Duration
}

func NewRedisStore(store Store, client redis.UniversalClient, ttl time.Duration) *RedisStore {
	if ttl <= 0 {
		ttl = 3 * time.Minute // 默认缓存 3 分钟
	}
	r := &RedisStore{
		store:  store,
		client: client,
		ttl:    ttl,
	}
	r.flusher, _ = store.(ClickFlusher)
	return r
}

const pendingClicksKey = "shortlink:clicks"

const claimPendingClicksScript = `
local amount = tonumber(redis.call("HGET", KEYS[1], ARGV[1]) or "0")
if amount <= 0 then
	return 0
end
redis.call("HDEL", KEYS[1], ARGV[1])
return amount
`

func (r *RedisStore) Get(code string) (*Link, error) {
	ctx := context.Background()
	// 获取从 Redis 中获取链接，不存在则从 MySQL 中获取，并写入缓存
	link, err := r.getBaseLink(ctx, code)
	if err != nil {
		return nil, err
	}
	pending, err := r.client.HGet(ctx, "shortlink:clicks", code).Int64()
	if err != nil && err != redis.Nil {
		slog.Error("failed to get pending clicks from Redis", "error", err)
		pending = 0
	}
	cp := *link
	cp.Clicks = link.Clicks + pending
	return &cp, nil
}

func (r *RedisStore) Save(link *Link) error {
	// 先保存到 MySQL
	return r.store.Save(link)
}

func (r *RedisStore) IncrementClicks(code string) (*Link, error) {
	ctx := context.Background()

	link, err := r.getBaseLink(ctx, code)
	if err != nil {
		return nil, err
	}
	if link.Expired(time.Now()) {
		return nil, ErrExpired
	}

	// Hash 中的值原子增加，不存在默认为0
	pending, err := r.client.HIncrBy(
		ctx,
		pendingClicksKey,
		code,
		1,
	).Result()
	if err != nil {
		// redis 不可用，回退到 MySQL
		slog.Error("failed to increment clicks in Redis", "error", err)
		link, err = r.store.IncrementClicks(code)
		if err != nil {
			return nil, err
		}
		r.setCache(link)
		return link, nil
	}

	cp := *link
	cp.Clicks = link.Clicks + pending

	// 更新缓存
	return &cp, nil
}

func (r *RedisStore) getBaseLink(ctx context.Context, code string) (*Link, error) {
	// 构建 Redis key
	key := "shortlink:" + code
	// 尝试从 Redis 获取缓存
	data, err := r.client.Get(ctx, key).Bytes()
	if err == nil {
		var link Link
		if json.Unmarshal(data, &link) == nil {
			return &link, nil
		}
		_ = r.client.Del(ctx, key)
	} else if err != redis.Nil {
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

func (r *RedisStore) FlushClicks(ctx context.Context) error {
	if r.flusher == nil {
		return errors.New("store does not support click flushing")
	}

	pendingClicks, err := r.client.HGetAll(ctx, pendingClicksKey).Result()
	if err != nil {
		return err
	}

	var flushErr error
	for code := range pendingClicks {
		amount, err := r.client.Eval(
			ctx,
			claimPendingClicksScript,
			[]string{pendingClicksKey},
			code,
		).Int64()
		if err != nil {
			slog.Error("failed to claim pending clicks", "code", code, "error", err)
			flushErr = err
			continue
		}
		if amount <= 0 {
			continue
		}

		if err := r.flusher.IncrementClicksBy(code, amount); err != nil {
			slog.Error("failed to flush clicks",
				"code", code,
				"amount", amount,
				"error", err)
			flushErr = err
			if restoreErr := r.restorePendingClicks(ctx, code, amount); restoreErr != nil {
				slog.Error("failed to restore pending clicks",
					"code", code,
					"amount", amount,
					"error", restoreErr)
			}
			continue
		}

		link, err := r.store.Get(code)
		if err == nil {
			r.setCache(link)
		}
	}
	return flushErr
}

func (r *RedisStore) restorePendingClicks(ctx context.Context, code string, amount int64) error {
	_, err := r.client.HIncrBy(ctx, pendingClicksKey, code, amount).Result()
	return err
}
