package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"apiserver/pkg/lock"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.etcd.io/etcd/clientv3"
)

func main() {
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
		log.Printf("Warning: etcd not available: %v", err)
		etcdClient = nil
	}
	if etcdClient != nil {
		defer etcdClient.Close()
	}

	// 创建锁管理器
	lockManager := lock.NewLockManager(redisClient, etcdClient)

	// 创建Gin引擎
	r := gin.Default()

	// 添加健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 示例1: 使用分布式锁保护资源更新
	r.POST("/users/:id/update", func(c *gin.Context) {
		userID := c.Param("id")
		lockKey := fmt.Sprintf("user-update-%s", userID)
		lockValue := fmt.Sprintf("request-%s-%d", c.ClientIP(), time.Now().UnixNano())

		err := lockManager.WithLock(
			c.Request.Context(),
			lockKey,
			lockValue,
			30*time.Second,
			func() error {
				// 模拟用户数据更新
				log.Printf("Updating user %s data...", userID)
				time.Sleep(2 * time.Second)
				log.Printf("User %s data updated successfully", userID)
				return nil
			},
		)

		if err != nil {
			if err == lock.ErrLockAlreadyHeld {
				c.JSON(429, gin.H{"error": "User is being updated by another request"})
				return
			}
			c.JSON(500, gin.H{"error": "Internal server error"})
			return
		}

		c.JSON(200, gin.H{"message": "User updated successfully"})
	})

	// 示例2: 使用中间件保护API限流
	r.Use(lockManager.GinMiddleware("api-rate-limit", 1*time.Second))
	r.GET("/api/data", func(c *gin.Context) {
		c.JSON(200, gin.H{"data": "This is protected data"})
	})

	// 示例3: 数据库迁移保护
	r.POST("/admin/migrate", func(c *gin.Context) {
		// 创建资源锁
		resourceLock := lockManager.NewResourceLock("database-migration", "admin-migration", 60*time.Second)

		// 尝试获取锁
		err := resourceLock.Lock(c.Request.Context())
		if err != nil {
			if err == lock.ErrLockAlreadyHeld {
				c.JSON(429, gin.H{"error": "Database migration is already in progress"})
				return
			}
			c.JSON(500, gin.H{"error": "Failed to acquire migration lock"})
			return
		}

		// 确保释放锁
		defer func() {
			if err := resourceLock.Unlock(c.Request.Context()); err != nil {
				log.Printf("Failed to release migration lock: %v", err)
			}
		}()

		// 执行数据库迁移
		log.Println("Starting database migration...")
		time.Sleep(5 * time.Second)
		log.Println("Database migration completed")

		c.JSON(200, gin.H{"message": "Database migration completed successfully"})
	})

	// 示例4: 并发安全的计数器
	var counter int
	r.GET("/counter/increment", func(c *gin.Context) {
		lockKey := "counter-increment"
		lockValue := fmt.Sprintf("request-%s-%d", c.ClientIP(), time.Now().UnixNano())

		err := lockManager.WithLock(
			c.Request.Context(),
			lockKey,
			lockValue,
			10*time.Second,
			func() error {
				// 安全地增加计数器
				counter++
				log.Printf("Counter incremented to: %d", counter)
				return nil
			},
		)

		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to increment counter"})
			return
		}

		c.JSON(200, gin.H{"counter": counter})
	})

	// 示例5: 检查锁状态
	r.GET("/locks/:key/status", func(c *gin.Context) {
		key := c.Param("key")
		lockKey := fmt.Sprintf("status-check-%s", key)

		isLocked, holder, err := lockManager.redisLock.IsLocked(c.Request.Context(), lockKey)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to check lock status"})
			return
		}

		if isLocked {
			c.JSON(200, gin.H{
				"locked": true,
				"holder": holder,
			})
		} else {
			c.JSON(200, gin.H{
				"locked": false,
				"holder": "",
			})
		}
	})

	// 启动服务器
	log.Println("Starting server on :8080")
	log.Println("Available endpoints:")
	log.Println("  GET  /health - Health check")
	log.Println("  POST /users/:id/update - Update user (with lock)")
	log.Println("  GET  /api/data - Protected data (with rate limiting)")
	log.Println("  POST /admin/migrate - Database migration (with lock)")
	log.Println("  GET  /counter/increment - Increment counter (with lock)")
	log.Println("  GET  /locks/:key/status - Check lock status")

	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}