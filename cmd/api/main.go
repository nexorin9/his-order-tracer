// Package main API server entry point for his-order-tracer
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"his-order-tracer/internal/api/handlers"
	"his-order-tracer/internal/api/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var (
	version = "0.1.0"
	port    = "8080"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// Recovery中间件
	r.Use(gin.Recovery())

	// 自定义日志中间件
	r.Use(middleware.LoggerMiddleware())

	// 请求ID追踪中间件
	r.Use(middleware.RequestIDMiddleware())

	// CORS配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"Content-Length", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 限流中间件 (100请求/分钟)
	r.Use(middleware.RateLimitMiddleware())

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// API信息
		v1.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"service": "his-order-tracer",
				"version": version,
			})
		})

		// 健康检查
		v1.GET("/health", handlers.HealthHandler)

		// 查询端点
		v1.GET("/query", handlers.QueryHandler)

		// 医嘱Diff端点
		v1.GET("/orders/:order_id/diff", handlers.OrderDiffHandler)

		// 导出端点
		v1.GET("/export", handlers.ExportHandler)
	}

	portEnv := os.Getenv("PORT")
	if portEnv != "" {
		port = portEnv
	}

	log.Printf("his-order-tracer API 服务启动，端口: %s\n", port)
	if err := r.Run(":" + port); err != nil {
		fmt.Fprintf(os.Stderr, "服务启动失败: %v\n", err)
		os.Exit(1)
	}
}
