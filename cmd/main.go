package main

import (
	"FengHuoLun/cmd/routes"
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/database"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	cfg, err := config.LoadConfig("internal/config/configs.yaml")
	if err != nil {
		log.Fatalf("无法加载配置文件: %v", err)
	}

	databaseConnection, err := database.InitiateDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	if databaseConnection != nil {
		fmt.Println("数据库连接成功")
	}

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	routes.RegisterZhuoTaoFanRoutes(router)
	routes.GetCompanyDetails(router)

	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.HTTPPort)); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}
