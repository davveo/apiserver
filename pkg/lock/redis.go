package lock

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisLock 基于Redis的分布式锁实现
type RedisLock struct {
	client *redis.Client
	prefix string
}

// NewRedisLock 创建Redis分布式锁实例
func NewRedisLock(client *redis.Client, prefix string) *RedisLock {
	if prefix == "" {
		prefix = "lock:"
	}
	return &RedisLock{
		client: client,
		prefix: prefix,
	}
}

// Lock 尝试获取锁
func (r *RedisLock) Lock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := r.prefix + key
	
	// 使用SET命令的NX和EX选项实现原子性加锁
	result := r.client.SetNX(ctx, lockKey, value, ttl)
	if result.Err() != nil {
		return false, result.Err()
	}
	
	return result.Val(), nil
}

// Unlock 释放锁
func (r *RedisLock) Unlock(ctx context.Context, key, value string) (bool, error) {
	lockKey := r.prefix + key
	
	// 使用Lua脚本确保原子性释放锁
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`
	
	result := r.client.Eval(ctx, script, []string{lockKey}, value)
	if result.Err() != nil {
		return false, result.Err()
	}
	
	return result.Val().(int64) == 1, nil
}

// TryLock 尝试获取锁，如果锁已被占用则立即返回false
func (r *RedisLock) TryLock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	return r.Lock(ctx, key, value, ttl)
}

// Renew 续期锁
func (r *RedisLock) Renew(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := r.prefix + key
	
	// 使用Lua脚本确保原子性续期
	script := `
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("expire", KEYS[1], ARGV[2])
		else
			return 0
		end
	`
	
	result := r.client.Eval(ctx, script, []string{lockKey}, value, int(ttl.Seconds()))
	if result.Err() != nil {
		return false, result.Err()
	}
	
	return result.Val().(int64) == 1, nil
}

// IsLocked 检查锁是否被持有
func (r *RedisLock) IsLocked(ctx context.Context, key string) (bool, string, error) {
	lockKey := r.prefix + key
	
	result := r.client.Get(ctx, lockKey)
	if result.Err() != nil {
		if result.Err() == redis.Nil {
			return false, "", nil
		}
		return false, "", result.Err()
	}
	
	value := result.Val()
	return value != "", value, nil
}

// LockWithRetry 带重试的锁获取
func (r *RedisLock) LockWithRetry(ctx context.Context, key, value string, ttl time.Duration, retryCount int, retryInterval time.Duration) (bool, error) {
	for i := 0; i < retryCount; i++ {
		success, err := r.TryLock(ctx, key, value, ttl)
		if err != nil {
			return false, err
		}
		if success {
			return true, nil
		}
		
		if i < retryCount-1 {
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(retryInterval):
				continue
			}
		}
	}
	
	return false, ErrLockAlreadyHeld
}

// LockWithBlocking 阻塞式锁获取
func (r *RedisLock) LockWithBlocking(ctx context.Context, key, value string, ttl time.Duration, timeout time.Duration) (bool, error) {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return false, ErrLockTimeout
			}
			
			success, err := r.TryLock(ctx, key, value, ttl)
			if err != nil {
				return false, err
			}
			if success {
				return true, nil
			}
		}
	}
}