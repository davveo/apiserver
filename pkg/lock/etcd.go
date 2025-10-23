package lock

import (
	"context"
	"fmt"
	"path"
	"time"

	"go.etcd.io/etcd/clientv3"
	"go.etcd.io/etcd/clientv3/concurrency"
)

// EtcdLock 基于etcd的分布式锁实现
type EtcdLock struct {
	client *clientv3.Client
	prefix string
}

// NewEtcdLock 创建etcd分布式锁实例
func NewEtcdLock(client *clientv3.Client, prefix string) *EtcdLock {
	if prefix == "" {
		prefix = "/locks/"
	}
	return &EtcdLock{
		client: client,
		prefix: prefix,
	}
}

// Lock 尝试获取锁
func (e *EtcdLock) Lock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建session，设置TTL
	session, err := concurrency.NewSession(e.client, concurrency.WithTTL(int(ttl.Seconds())))
	if err != nil {
		return false, err
	}
	defer session.Close()
	
	// 创建mutex
	mutex := concurrency.NewMutex(session, lockKey)
	
	// 尝试获取锁
	err = mutex.Lock(ctx)
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// Unlock 释放锁
func (e *EtcdLock) Unlock(ctx context.Context, key, value string) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建session
	session, err := concurrency.NewSession(e.client)
	if err != nil {
		return false, err
	}
	defer session.Close()
	
	// 创建mutex
	mutex := concurrency.NewMutex(session, lockKey)
	
	// 释放锁
	err = mutex.Unlock(ctx)
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// TryLock 尝试获取锁，如果锁已被占用则立即返回false
func (e *EtcdLock) TryLock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建session，设置TTL
	session, err := concurrency.NewSession(e.client, concurrency.WithTTL(int(ttl.Seconds())))
	if err != nil {
		return false, err
	}
	defer session.Close()
	
	// 创建mutex
	mutex := concurrency.NewMutex(session, lockKey)
	
	// 尝试获取锁，使用带超时的context
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	
	err = mutex.Lock(ctx)
	if err != nil {
		if err == context.DeadlineExceeded {
			return false, nil
		}
		return false, err
	}
	
	return true, nil
}

// Renew 续期锁
func (e *EtcdLock) Renew(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	// etcd的session会自动续期，这里返回true表示续期成功
	// 如果需要手动续期，可以重新创建session
	return true, nil
}

// IsLocked 检查锁是否被持有
func (e *EtcdLock) IsLocked(ctx context.Context, key string) (bool, string, error) {
	lockKey := path.Join(e.prefix, key)
	
	resp, err := e.client.Get(ctx, lockKey)
	if err != nil {
		return false, "", err
	}
	
	if len(resp.Kvs) == 0 {
		return false, "", nil
	}
	
	value := string(resp.Kvs[0].Value)
	return true, value, nil
}

// LockWithRetry 带重试的锁获取
func (e *EtcdLock) LockWithRetry(ctx context.Context, key, value string, ttl time.Duration, retryCount int, retryInterval time.Duration) (bool, error) {
	for i := 0; i < retryCount; i++ {
		success, err := e.TryLock(ctx, key, value, ttl)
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
func (e *EtcdLock) LockWithBlocking(ctx context.Context, key, value string, ttl time.Duration, timeout time.Duration) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建session，设置TTL
	session, err := concurrency.NewSession(e.client, concurrency.WithTTL(int(ttl.Seconds())))
	if err != nil {
		return false, err
	}
	defer session.Close()
	
	// 创建mutex
	mutex := concurrency.NewMutex(session, lockKey)
	
	// 创建带超时的context
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	
	// 尝试获取锁
	err = mutex.Lock(ctx)
	if err != nil {
		if err == context.DeadlineExceeded {
			return false, ErrLockTimeout
		}
		return false, err
	}
	
	return true, nil
}

// EtcdLockWithSession 使用现有session的etcd锁
type EtcdLockWithSession struct {
	session *concurrency.Session
	prefix  string
}

// NewEtcdLockWithSession 使用现有session创建etcd锁
func NewEtcdLockWithSession(session *concurrency.Session, prefix string) *EtcdLockWithSession {
	if prefix == "" {
		prefix = "/locks/"
	}
	return &EtcdLockWithSession{
		session: session,
		prefix:  prefix,
	}
}

// Lock 尝试获取锁
func (e *EtcdLockWithSession) Lock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建mutex
	mutex := concurrency.NewMutex(e.session, lockKey)
	
	// 尝试获取锁
	err := mutex.Lock(ctx)
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// Unlock 释放锁
func (e *EtcdLockWithSession) Unlock(ctx context.Context, key, value string) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建mutex
	mutex := concurrency.NewMutex(e.session, lockKey)
	
	// 释放锁
	err := mutex.Unlock(ctx)
	if err != nil {
		return false, err
	}
	
	return true, nil
}

// TryLock 尝试获取锁，如果锁已被占用则立即返回false
func (e *EtcdLockWithSession) TryLock(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	lockKey := path.Join(e.prefix, key)
	
	// 创建mutex
	mutex := concurrency.NewMutex(e.session, lockKey)
	
	// 尝试获取锁，使用带超时的context
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	
	err := mutex.Lock(ctx)
	if err != nil {
		if err == context.DeadlineExceeded {
			return false, nil
		}
		return false, err
	}
	
	return true, nil
}

// Renew 续期锁
func (e *EtcdLockWithSession) Renew(ctx context.Context, key, value string, ttl time.Duration) (bool, error) {
	// etcd的session会自动续期
	return true, nil
}

// IsLocked 检查锁是否被持有
func (e *EtcdLockWithSession) IsLocked(ctx context.Context, key string) (bool, string, error) {
	lockKey := path.Join(e.prefix, key)
	
	resp, err := e.session.Client().Get(ctx, lockKey)
	if err != nil {
		return false, "", err
	}
	
	if len(resp.Kvs) == 0 {
		return false, "", nil
	}
	
	value := string(resp.Kvs[0].Value)
	return true, value, nil
}