package lock

import (
	"context"
	"time"
)

// Lock 分布式锁接口
type Lock interface {
	// Lock 尝试获取锁
	// key: 锁的唯一标识
	// value: 锁的值，用于标识锁的持有者
	// ttl: 锁的过期时间
	// 返回: 是否成功获取锁, 错误信息
	Lock(ctx context.Context, key, value string, ttl time.Duration) (bool, error)

	// Unlock 释放锁
	// key: 锁的唯一标识
	// value: 锁的值，必须与获取锁时的值一致
	// 返回: 是否成功释放锁, 错误信息
	Unlock(ctx context.Context, key, value string) (bool, error)

	// TryLock 尝试获取锁，如果锁已被占用则立即返回false
	// key: 锁的唯一标识
	// value: 锁的值
	// ttl: 锁的过期时间
	// 返回: 是否成功获取锁, 错误信息
	TryLock(ctx context.Context, key, value string, ttl time.Duration) (bool, error)

	// Renew 续期锁
	// key: 锁的唯一标识
	// value: 锁的值
	// ttl: 新的过期时间
	// 返回: 是否成功续期, 错误信息
	Renew(ctx context.Context, key, value string, ttl time.Duration) (bool, error)

	// IsLocked 检查锁是否被持有
	// key: 锁的唯一标识
	// 返回: 是否被锁定, 锁的持有者, 错误信息
	IsLocked(ctx context.Context, key string) (bool, string, error)
}

// LockOptions 锁的配置选项
type LockOptions struct {
	// RetryCount 重试次数
	RetryCount int
	// RetryInterval 重试间隔
	RetryInterval time.Duration
	// Blocking 是否阻塞等待锁
	Blocking bool
	// BlockingTimeout 阻塞超时时间
	BlockingTimeout time.Duration
}

// DefaultLockOptions 默认锁配置
var DefaultLockOptions = &LockOptions{
	RetryCount:       3,
	RetryInterval:    100 * time.Millisecond,
	Blocking:         false,
	BlockingTimeout:  5 * time.Second,
}

// LockWithOptions 使用配置选项获取锁
func LockWithOptions(ctx context.Context, lock Lock, key, value string, ttl time.Duration, opts *LockOptions) (bool, error) {
	if opts == nil {
		opts = DefaultLockOptions
	}

	// 非阻塞模式
	if !opts.Blocking {
		return lock.TryLock(ctx, key, value, ttl)
	}

	// 阻塞模式
	timeout := time.NewTimer(opts.BlockingTimeout)
	defer timeout.Stop()

	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-timeout.C:
			return false, ErrLockTimeout
		default:
			success, err := lock.TryLock(ctx, key, value, ttl)
			if err != nil {
				return false, err
			}
			if success {
				return true, nil
			}

			// 等待重试间隔
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-timeout.C:
				return false, ErrLockTimeout
			case <-time.After(opts.RetryInterval):
				continue
			}
		}
	}
}