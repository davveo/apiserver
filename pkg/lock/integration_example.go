package lock

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.etcd.io/etcd/clientv3"
)

// LockManager 分布式锁管理器
type LockManager struct {
	redisLock *RedisLock
	etcdLock  *EtcdLock
}

// NewLockManager 创建锁管理器
func NewLockManager(redisClient *redis.Client, etcdClient *clientv3.Client) *LockManager {
	return &LockManager{
		redisLock: NewRedisLock(redisClient, "apiserver:"),
		etcdLock:  NewEtcdLock(etcdClient, "/apiserver/locks/"),
	}
}

// WithLock 使用分布式锁执行函数
func (lm *LockManager) WithLock(ctx context.Context, key, value string, ttl time.Duration, fn func() error) error {
	// 尝试获取锁
	success, err := lm.redisLock.Lock(ctx, key, value, ttl)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !success {
		return ErrLockAlreadyHeld
	}

	// 确保释放锁
	defer func() {
		lm.redisLock.Unlock(ctx, key, value)
	}()

	// 执行函数
	return fn()
}

// WithLockRetry 使用重试机制获取锁
func (lm *LockManager) WithLockRetry(ctx context.Context, key, value string, ttl time.Duration, retryCount int, retryInterval time.Duration, fn func() error) error {
	// 使用重试机制获取锁
	success, err := lm.redisLock.LockWithRetry(ctx, key, value, ttl, retryCount, retryInterval)
	if err != nil {
		return fmt.Errorf("failed to acquire lock after retries: %w", err)
	}
	if !success {
		return ErrLockAlreadyHeld
	}

	// 确保释放锁
	defer func() {
		lm.redisLock.Unlock(ctx, key, value)
	}()

	// 执行函数
	return fn()
}

// GinMiddleware 创建Gin中间件，用于在HTTP请求中使用分布式锁
func (lm *LockManager) GinMiddleware(lockKey string, ttl time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成唯一的锁值
		value := fmt.Sprintf("request-%s-%d", c.ClientIP(), time.Now().UnixNano())
		
		// 尝试获取锁
		success, err := lm.redisLock.Lock(c.Request.Context(), lockKey, value, ttl)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to acquire lock"})
			c.Abort()
			return
		}
		if !success {
			c.JSON(429, gin.H{"error": "Resource is busy, please try again later"})
			c.Abort()
			return
		}

		// 确保释放锁
		defer func() {
			lm.redisLock.Unlock(c.Request.Context(), lockKey, value)
		}()

		// 继续处理请求
		c.Next()
	}
}

// ResourceLock 资源锁，用于保护特定资源
type ResourceLock struct {
	manager *LockManager
	key     string
	value   string
	ttl     time.Duration
}

// NewResourceLock 创建资源锁
func (lm *LockManager) NewResourceLock(key, value string, ttl time.Duration) *ResourceLock {
	return &ResourceLock{
		manager: lm,
		key:     key,
		value:   value,
		ttl:     ttl,
	}
}

// Lock 获取锁
func (rl *ResourceLock) Lock(ctx context.Context) error {
	success, err := rl.manager.redisLock.Lock(ctx, rl.key, rl.value, rl.ttl)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !success {
		return ErrLockAlreadyHeld
	}
	return nil
}

// Unlock 释放锁
func (rl *ResourceLock) Unlock(ctx context.Context) error {
	success, err := rl.manager.redisLock.Unlock(ctx, rl.key, rl.value)
	if err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}
	if !success {
		return ErrLockNotHeld
	}
	return nil
}

// Renew 续期锁
func (rl *ResourceLock) Renew(ctx context.Context) error {
	success, err := rl.manager.redisLock.Renew(ctx, rl.key, rl.value, rl.ttl)
	if err != nil {
		return fmt.Errorf("failed to renew lock: %w", err)
	}
	if !success {
		return ErrLockNotHeld
	}
	return nil
}

// IsLocked 检查锁状态
func (rl *ResourceLock) IsLocked(ctx context.Context) (bool, string, error) {
	return rl.manager.redisLock.IsLocked(ctx, rl.key)
}

// ExampleUsage 使用示例
func ExampleUsage() {
	// 创建Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()

	// 创建etcd客户端
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		panic(err)
	}
	defer etcdClient.Close()

	// 创建锁管理器
	lockManager := NewLockManager(redisClient, etcdClient)

	// 示例1: 使用WithLock执行函数
	err = lockManager.WithLock(
		context.Background(),
		"user-update-123",
		"process-456",
		30*time.Second,
		func() error {
			// 执行需要加锁的业务逻辑
			fmt.Println("Updating user data...")
			time.Sleep(2 * time.Second)
			fmt.Println("User data updated successfully")
			return nil
		},
	)
	if err != nil {
		fmt.Printf("Failed to execute with lock: %v\n", err)
	}

	// 示例2: 使用资源锁
	resourceLock := lockManager.NewResourceLock("database-migration", "migration-789", 60*time.Second)
	
	// 获取锁
	err = resourceLock.Lock(context.Background())
	if err != nil {
		fmt.Printf("Failed to acquire resource lock: %v\n", err)
		return
	}
	
	// 确保释放锁
	defer func() {
		if err := resourceLock.Unlock(context.Background()); err != nil {
			fmt.Printf("Failed to release resource lock: %v\n", err)
		}
	}()

	// 执行需要加锁的操作
	fmt.Println("Performing database migration...")
	time.Sleep(5 * time.Second)
	fmt.Println("Database migration completed")

	// 示例3: 在Gin路由中使用
	// r := gin.Default()
	// r.Use(lockManager.GinMiddleware("api-rate-limit", 1*time.Second))
	// r.GET("/api/users", func(c *gin.Context) {
	//     c.JSON(200, gin.H{"message": "User data"})
	// })
}