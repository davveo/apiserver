package lock

import (
	"context"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
)

func setupRedisTest() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   1, // 使用测试数据库
	})
	
	// 清空测试数据库
	client.FlushDB(context.Background())
	
	return client
}

func TestRedisLock_Lock(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 测试正常获取锁
	success, err := lock.Lock(ctx, "test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 测试重复获取锁失败
	success, err = lock.Lock(ctx, "test-key", "test-value2", 10*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if success {
		t.Fatal("Expected to fail acquiring lock")
	}
}

func TestRedisLock_Unlock(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 先获取锁
	success, err := lock.Lock(ctx, "test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 释放锁
	success, err = lock.Unlock(ctx, "test-key", "test-value")
	if err != nil {
		t.Fatalf("Unlock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to release lock")
	}
	
	// 再次获取锁应该成功
	success, err = lock.Lock(ctx, "test-key", "test-value2", 10*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock after unlock")
	}
}

func TestRedisLock_TryLock(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 第一次尝试获取锁应该成功
	success, err := lock.TryLock(ctx, "test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Fatalf("TryLock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 第二次尝试获取锁应该失败
	success, err = lock.TryLock(ctx, "test-key", "test-value2", 10*time.Second)
	if err != nil {
		t.Fatalf("TryLock failed: %v", err)
	}
	if success {
		t.Fatal("Expected to fail acquiring lock")
	}
}

func TestRedisLock_Renew(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 先获取锁
	success, err := lock.Lock(ctx, "test-key", "test-value", 1*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 续期锁
	success, err = lock.Renew(ctx, "test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Fatalf("Renew failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to renew lock")
	}
	
	// 等待1秒后锁应该仍然存在
	time.Sleep(2 * time.Second)
	
	isLocked, value, err := lock.IsLocked(ctx, "test-key")
	if err != nil {
		t.Fatalf("IsLocked failed: %v", err)
	}
	if !isLocked {
		t.Fatal("Expected lock to still exist after renew")
	}
	if value != "test-value" {
		t.Fatalf("Expected lock value to be 'test-value', got '%s'", value)
	}
}

func TestRedisLock_IsLocked(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 检查不存在的锁
	isLocked, value, err := lock.IsLocked(ctx, "test-key")
	if err != nil {
		t.Fatalf("IsLocked failed: %v", err)
	}
	if isLocked {
		t.Fatal("Expected lock to not exist")
	}
	if value != "" {
		t.Fatalf("Expected empty value, got '%s'", value)
	}
	
	// 获取锁
	success, err := lock.Lock(ctx, "test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 检查存在的锁
	isLocked, value, err = lock.IsLocked(ctx, "test-key")
	if err != nil {
		t.Fatalf("IsLocked failed: %v", err)
	}
	if !isLocked {
		t.Fatal("Expected lock to exist")
	}
	if value != "test-value" {
		t.Fatalf("Expected lock value to be 'test-value', got '%s'", value)
	}
}

func TestRedisLock_LockWithRetry(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 先获取锁
	success, err := lock.Lock(ctx, "test-key", "test-value", 1*time.Second)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock")
	}
	
	// 尝试重试获取锁
	success, err = lock.LockWithRetry(ctx, "test-key", "test-value2", 10*time.Second, 3, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("LockWithRetry failed: %v", err)
	}
	if success {
		t.Fatal("Expected to fail acquiring lock")
	}
	
	// 等待锁过期
	time.Sleep(2 * time.Second)
	
	// 再次尝试重试获取锁应该成功
	success, err = lock.LockWithRetry(ctx, "test-key", "test-value2", 10*time.Second, 3, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("LockWithRetry failed: %v", err)
	}
	if !success {
		t.Fatal("Expected to acquire lock after retry")
	}
}

func TestRedisLock_Concurrent(t *testing.T) {
	client := setupRedisTest()
	defer client.Close()
	
	lock := NewRedisLock(client, "test:")
	ctx := context.Background()
	
	// 并发测试
	ch := make(chan bool, 10)
	
	for i := 0; i < 10; i++ {
		go func(id int) {
			success, err := lock.Lock(ctx, "concurrent-key", "value-"+string(rune(id)), 10*time.Second)
			if err != nil {
				t.Errorf("Lock failed for goroutine %d: %v", id, err)
				ch <- false
				return
			}
			ch <- success
		}(i)
	}
	
	// 统计成功获取锁的数量
	successCount := 0
	for i := 0; i < 10; i++ {
		if <-ch {
			successCount++
		}
	}
	
	// 只有一个goroutine应该成功获取锁
	if successCount != 1 {
		t.Fatalf("Expected exactly 1 successful lock acquisition, got %d", successCount)
	}
}