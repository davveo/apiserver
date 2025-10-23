# 分布式锁 (Distributed Lock)

这是一个用Go实现的分布式锁库，支持基于Redis和etcd的分布式锁实现。

## 特性

- 🚀 **高性能**: 基于Redis和etcd的高性能实现
- 🔒 **原子性**: 使用Lua脚本和etcd的原子操作确保锁的原子性
- ⏰ **自动过期**: 支持锁的自动过期，防止死锁
- 🔄 **重试机制**: 内置重试和阻塞等待机制
- 🛡️ **安全释放**: 只有锁的持有者才能释放锁
- 🧪 **完整测试**: 包含完整的单元测试和并发测试
- 📚 **详细文档**: 提供详细的使用示例和API文档

## 安装

```bash
go get github.com/your-org/apiserver/pkg/lock
```

## 依赖

### Redis实现
```bash
go get github.com/go-redis/redis/v8
```

### etcd实现
```bash
go get go.etcd.io/etcd/clientv3
```

## 快速开始

### Redis分布式锁

```go
package main

import (
    "context"
    "log"
    "time"
    
    "github.com/go-redis/redis/v8"
    "apiserver/pkg/lock"
)

func main() {
    // 创建Redis客户端
    client := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    defer client.Close()

    // 创建分布式锁实例
    lock := lock.NewRedisLock(client, "myapp:")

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
```

### etcd分布式锁

```go
package main

import (
    "context"
    "log"
    "time"
    
    "go.etcd.io/etcd/clientv3"
    "apiserver/pkg/lock"
)

func main() {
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
    lock := lock.NewEtcdLock(client, "/myapp/locks/")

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
```

## API文档

### Lock接口

```go
type Lock interface {
    // Lock 尝试获取锁
    Lock(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
    
    // Unlock 释放锁
    Unlock(ctx context.Context, key, value string) (bool, error)
    
    // TryLock 尝试获取锁，如果锁已被占用则立即返回false
    TryLock(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
    
    // Renew 续期锁
    Renew(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
    
    // IsLocked 检查锁是否被持有
    IsLocked(ctx context.Context, key string) (bool, string, error)
}
```

### 配置选项

```go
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
```

## 高级用法

### 带重试的锁获取

```go
// 使用重试机制获取锁
success, err := lock.LockWithRetry(ctx, key, value, ttl, 5, 500*time.Millisecond)
if err != nil {
    log.Fatalf("Failed to acquire lock after retries: %v", err)
}
```

### 阻塞式锁获取

```go
// 使用阻塞方式获取锁
success, err := lock.LockWithBlocking(ctx, key, value, ttl, 10*time.Second)
if err != nil {
    log.Fatalf("Failed to acquire lock: %v", err)
}
```

### 使用配置选项

```go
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
```

### 锁续期

```go
// 续期锁
success, err := lock.Renew(ctx, key, value, 60*time.Second)
if err != nil {
    log.Printf("Failed to renew lock: %v", err)
}
```

### 检查锁状态

```go
// 检查锁是否被持有
isLocked, holder, err := lock.IsLocked(ctx, key)
if err != nil {
    log.Printf("Failed to check lock status: %v", err)
} else if isLocked {
    log.Printf("Lock is held by: %s", holder)
} else {
    log.Println("Lock is not held")
}
```

## 并发安全

所有锁实现都是并发安全的，可以在多个goroutine中安全使用。

## 错误处理

库定义了以下错误类型：

- `ErrLockTimeout`: 锁获取超时
- `ErrLockNotHeld`: 锁未被持有
- `ErrLockAlreadyHeld`: 锁已被其他进程持有
- `ErrInvalidValue`: 锁的值无效
- `ErrLockExpired`: 锁已过期

## 测试

运行测试：

```bash
# 运行所有测试
go test ./pkg/lock/...

# 运行Redis测试（需要Redis服务）
go test ./pkg/lock/ -run TestRedis

# 运行etcd测试（需要etcd服务）
go test ./pkg/lock/ -run TestEtcd
```

## 性能考虑

### Redis实现
- 使用Lua脚本确保原子性
- 支持高并发访问
- 内存占用低

### etcd实现
- 基于etcd的强一致性
- 支持自动续期
- 适合对一致性要求高的场景

## 最佳实践

1. **总是检查返回值**: 确保锁获取成功后再执行业务逻辑
2. **及时释放锁**: 使用defer确保锁被释放
3. **设置合理的TTL**: 避免锁过期时间过短或过长
4. **处理网络异常**: 在分布式环境中，网络异常是常见的
5. **使用唯一的value**: 确保每个进程使用唯一的锁值

## 许可证

MIT License