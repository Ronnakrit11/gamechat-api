package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient() (*RedisClient, error) {
	// Use QUEUE_REDIS_URL for queue (Railway Redis), fallback to REDIS_URL
	redisURL := os.Getenv("QUEUE_REDIS_URL")
	if redisURL == "" {
		redisURL = os.Getenv("REDIS_URL")
	}
	if redisURL == "" {
		return nil, fmt.Errorf("QUEUE_REDIS_URL or REDIS_URL is not set")
	}

	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	client := redis.NewClient(opt)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisClient{client: client}, nil
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

// Push adds a message to the queue
func (r *RedisClient) Push(ctx context.Context, queueName string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	err = r.client.LPush(ctx, queueName, jsonData).Err()
	if err != nil {
		return err
	}
	
	// Log queue length after push
	length, _ := r.client.LLen(ctx, queueName).Result()
	fmt.Printf("[Queue] Pushed to %s, queue length: %d\n", queueName, length)
	return nil
}

// Pop removes and returns a message from the queue (blocking)
func (r *RedisClient) Pop(ctx context.Context, queueName string, timeout time.Duration) ([]byte, error) {
	result, err := r.client.BRPop(ctx, timeout, queueName).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // No message available
		}
		// Check if it's a context deadline exceeded (timeout)
		if ctx.Err() != nil {
			return nil, fmt.Errorf("timeout waiting for message")
		}
		return nil, err
	}

	if len(result) < 2 {
		return nil, nil
	}

	return []byte(result[1]), nil
}

// Len returns the length of the queue
func (r *RedisClient) Len(ctx context.Context, queueName string) (int64, error) {
	return r.client.LLen(ctx, queueName).Result()
}

// Set stores a value with expiration
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, jsonData, expiration).Err()
}

// Get retrieves a value
func (r *RedisClient) Get(ctx context.Context, key string) ([]byte, error) {
	result, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	return []byte(result), nil
}

// Incr increments a counter and returns the new value
func (r *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// Expire sets expiration on a key
func (r *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return r.client.Expire(ctx, key, expiration).Err()
}

// Delete removes a key
func (r *RedisClient) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}
