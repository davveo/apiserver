package lock

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"go.etcd.io/etcd/clientv3"
)

// ExampleRedisLock 演示Redis分布式锁的使用
func ExampleRedisLock() {
	// 创建Redis客户端
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	// 创建分布式锁实例
	lock := NewRedisLock(client, "myapp:")

	ctx := context.Background()
	key := "resource-1"
	value := "process-123"
	ttl := 30 * time.Second

	// 尝试获取锁
	success, err := lock.Lock(ctx, key, value, ttl)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock, another process is using the resource")
		return
	}

	// 确保在函数结束时释放锁
	defer func() {
		success, err := lock.Unlock(ctx, key, value)
		if err != nil {
			log.Printf("Failed to release lock: %v", err)
		} else if success {
			log.Println("Lock released successfully")
		}
	}()

	// 执行业务逻辑
	log.Println("Acquired lock, processing resource...")
	time.Sleep(2 * time.Second)
	log.Println("Resource processing completed")
}

// ExampleRedisLockWithRetry 演示带重试的Redis分布式锁
func ExampleRedisLockWithRetry() {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	lock := NewRedisLock(client, "myapp:")

	ctx := context.Background()
	key := "resource-2"
	value := "process-456"
	ttl := 30 * time.Second

	// 使用重试机制获取锁
	success, err := lock.LockWithRetry(ctx, key, value, ttl, 5, 500*time.Millisecond)
	if err != nil {
		log.Fatalf("Failed to acquire lock after retries: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock after all retries")
		return
	}

	defer func() {
		lock.Unlock(ctx, key, value)
	}()

	log.Println("Acquired lock with retry, processing resource...")
	time.Sleep(2 * time.Second)
}

// ExampleRedisLockWithBlocking 演示阻塞式Redis分布式锁
func ExampleRedisLockWithBlocking() {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	lock := NewRedisLock(client, "myapp:")

	ctx := context.Background()
	key := "resource-3"
	value := "process-789"
	ttl := 30 * time.Second
	timeout := 10 * time.Second

	// 使用阻塞方式获取锁
	success, err := lock.LockWithBlocking(ctx, key, value, ttl, timeout)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock within timeout")
		return
	}

	defer func() {
		lock.Unlock(ctx, key, value)
	}()

	log.Println("Acquired lock with blocking, processing resource...")
	time.Sleep(2 * time.Second)
}

// ExampleEtcdLock 演示etcd分布式锁的使用
func ExampleEtcdLock() {
	// 创建etcd客户端
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Failed to create etcd client: %v", err)
	}
	defer client.Close()

	// 创建分布式锁实例
	lock := NewEtcdLock(client, "/myapp/locks/")

	ctx := context.Background()
	key := "resource-1"
	value := "process-123"
	ttl := 30 * time.Second

	// 尝试获取锁
	success, err := lock.Lock(ctx, key, value, ttl)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock, another process is using the resource")
		return
	}

	// 确保在函数结束时释放锁
	defer func() {
		success, err := lock.Unlock(ctx, key, value)
		if err != nil {
			log.Printf("Failed to release lock: %v", err)
		} else if success {
			log.Println("Lock released successfully")
		}
	}()

	// 执行业务逻辑
	log.Println("Acquired etcd lock, processing resource...")
	time.Sleep(2 * time.Second)
	log.Println("Resource processing completed")
}

// ExampleEtcdLockWithSession 演示使用session的etcd分布式锁
func ExampleEtcdLockWithSession() {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("Failed to create etcd client: %v", err)
	}
	defer client.Close()

	// 创建session
	session, err := concurrency.NewSession(client, concurrency.WithTTL(30))
	if err != nil {
		log.Fatalf("Failed to create session: %v", err)
	}
	defer session.Close()

	// 创建分布式锁实例
	lock := NewEtcdLockWithSession(session, "/myapp/locks/")

	ctx := context.Background()
	key := "resource-2"
	value := "process-456"
	ttl := 30 * time.Second

	// 尝试获取锁
	success, err := lock.Lock(ctx, key, value, ttl)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock, another process is using the resource")
		return
	}

	defer func() {
		lock.Unlock(ctx, key, value)
	}()

	log.Println("Acquired etcd lock with session, processing resource...")
	time.Sleep(2 * time.Second)
}

// ExampleLockWithOptions 演示使用配置选项的分布式锁
func ExampleLockWithOptions() {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	lock := NewRedisLock(client, "myapp:")

	ctx := context.Background()
	key := "resource-4"
	value := "process-999"
	ttl := 30 * time.Second

	// 自定义锁选项
	opts := &LockOptions{
		RetryCount:       5,
		RetryInterval:    200 * time.Millisecond,
		Blocking:         true,
		BlockingTimeout:  5 * time.Second,
	}

	// 使用配置选项获取锁
	success, err := LockWithOptions(ctx, lock, key, value, ttl, opts)
	if err != nil {
		log.Fatalf("Failed to acquire lock: %v", err)
	}

	if !success {
		log.Println("Failed to acquire lock within timeout")
		return
	}

	defer func() {
		lock.Unlock(ctx, key, value)
	}()

	log.Println("Acquired lock with custom options, processing resource...")
	time.Sleep(2 * time.Second)
}

// ExampleConcurrentAccess 演示并发访问控制
func ExampleConcurrentAccess() {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer client.Close()

	lock := NewRedisLock(client, "myapp:")

	// 模拟多个goroutine同时访问共享资源
	for i := 0; i < 5; i++ {
		go func(id int) {
			ctx := context.Background()
			key := "shared-resource"
			value := fmt.Sprintf("process-%d", id)
			ttl := 10 * time.Second

			// 尝试获取锁
			success, err := lock.Lock(ctx, key, value, ttl)
			if err != nil {
				log.Printf("Process %d: Failed to acquire lock: %v", id, err)
				return
			}

			if !success {
				log.Printf("Process %d: Failed to acquire lock, resource busy", id)
				return
			}

			// 确保释放锁
			defer func() {
				lock.Unlock(ctx, key, value)
				log.Printf("Process %d: Released lock", id)
			}()

			log.Printf("Process %d: Acquired lock, processing...", id)
			time.Sleep(1 * time.Second)
			log.Printf("Process %d: Processing completed", id)
		}(i)
	}

	// 等待所有goroutine完成
	time.Sleep(10 * time.Second)
}