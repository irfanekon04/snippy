package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/redis/go-redis/v9"
)

type CachedPasteStore struct {
	store PasteStoreInterface
	rdb   *redis.Client
	ttl   time.Duration
}

func NewCachedPasteStore(store PasteStoreInterface, rdb *redis.Client, ttl time.Duration) *CachedPasteStore {
	return &CachedPasteStore{store: store, rdb: rdb, ttl: ttl}
}

func (s *CachedPasteStore) Create(ctx context.Context, paste *model.Paste) error {
	return s.store.Create(ctx, paste)
}

func (s *CachedPasteStore) Get(ctx context.Context, id string) (*model.Paste, error) {
	cacheKey := "paste:" + id

	cached, err := s.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		var paste model.Paste
		if json.Unmarshal(cached, &paste) == nil {
			return &paste, nil
		}
	}

	paste, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	data, _ := json.Marshal(paste)
	s.rdb.Set(ctx, cacheKey, data, s.ttl)

	return paste, nil
}

func (s *CachedPasteStore) IncrementViewCount(ctx context.Context, id string) error {
	s.rdb.Del(ctx, "paste:"+id)
	return s.store.IncrementViewCount(ctx, id)
}

func (s *CachedPasteStore) Delete(ctx context.Context, id string) error {
	s.rdb.Del(ctx, "paste:"+id)
	return s.store.Delete(ctx, id)
}

func (s *CachedPasteStore) CleanupExpired(ctx context.Context) (int64, error) {
	return s.store.CleanupExpired(ctx)
}

func NewRedisClient(addr, password string, db int) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return rdb, nil
}
