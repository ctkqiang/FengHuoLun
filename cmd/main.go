package main

import (
	"FengHuoLun/cmd/routes"
	_ "FengHuoLun/docs"
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/database"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title 风火轮 API 文档
// @version 1.0
// @description 风火轮项目的 API 接口文档，包含天眼查公司查询和逃犯查询等功能。
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
func main() {
	router := gin.Default()
	basePath := "."
	if _, err := os.Stat("templates"); os.IsNotExist(err) {
		if _, err := os.Stat("../templates"); err == nil {
			basePath = ".."
		}
	}

	router.LoadHTMLGlob(filepath.Join(basePath, "templates/*.html"))
	router.Static("/static", filepath.Join(basePath, "static"))

	cfgPath := filepath.Join(basePath, "internal/config/configs.yaml")
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		log.Fatalf("无法加载配置文件 (%s): %v", cfgPath, err)
	}

	databaseConnection, err := database.InitiateDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	if databaseConnection != nil {
		if err := database.AutoMigrateTables(databaseConnection); err != nil {
			log.Printf("自动迁移表结构失败: %v", err)
		}
	}

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": config.APP_NAME,
		})
	})

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/doc.json")))

	routes.RegisterZhuoTaoFanRoutes(router, databaseConnection)
	routes.GetCompanyDetails(router)
	routes.BankCardValidator(router)
	routes.GetChaHaoBa(router)
	routes.GetLaoLaiDetails(router)

	if err := router.Run(fmt.Sprintf(":%d", cfg.Server.HTTPPort)); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}
