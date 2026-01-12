package main

import (
	"fmt"
	"gin-mall/config"
	"gin-mall/database"
	"gin-mall/router"
	"log"
)

// @title           Gin Mall API
// @version         1.0
// @description     A simple e-commerce API using Gin and Gorm.
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.url     http://www.swagger.io/support
// @contact.email   support@swagger.io

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host            localhost:8080
// @BasePath        /api

func main() {
	// 加载配置
	cfg := config.GetConfig()

	// 初始化数据库
	database.InitDB()
	database.SeedDB()

	// 初始化路由
	r := router.InitRouter()

	// 启动服务器
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
