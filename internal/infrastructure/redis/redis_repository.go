package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"purchase-order-management-api/internal/core/application/ports"
	"time"

	"github.com/redis/go-redis/v9"
)

const summaryCacheKey = "orders:dashboard:summary"

type OrderCache struct {
	client *redis.Client
}

func NewRedisClient(ctx context.Context, addr, password string) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("unable to ping redis: %w", err)
	}
	return rdb, nil
}

func NewOrderCache(client *redis.Client) *OrderCache {
	return &OrderCache{client: client}
}

// CheckAndLockIdempotency usa SETNX atómico: devuelve true si la clave ya existía
func (c *OrderCache) CheckAndLockIdempotency(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	redisKey := fmt.Sprintf("idempotency:order:%s", key)
	acquired, err := c.client.SetNX(ctx, redisKey, "locked", ttl).Result()
	if err != nil {
		return false, err
	}
	// Si acquired es false, significa que la clave ya estaba en Redis (duplicado)
	return !acquired, nil
}

func (c *OrderCache) GetSummary(ctx context.Context) (*ports.OrderSummary, error) {
	val, err := c.client.Get(ctx, summaryCacheKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil // Cache miss
		}
		return nil, err
	}
	var summary ports.OrderSummary
	if err := json.Unmarshal([]byte(val), &summary); err != nil {
		return nil, err
	}
	return &summary, nil
}

func (c *OrderCache) SetSummary(ctx context.Context, summary *ports.OrderSummary, ttl time.Duration) error {
	bytes, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, summaryCacheKey, bytes, ttl).Err()
}

func (c *OrderCache) InvalidateSummary(ctx context.Context) error {
	return c.client.Del(ctx, summaryCacheKey).Err()
}
