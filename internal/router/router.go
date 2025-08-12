package router

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"word_go_plus_server/internal/ai3d"
	"word_go_plus_server/internal/auth"
	"word_go_plus_server/internal/controllers"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/middleware"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/websocket"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由器，专注于AI3D功能
func SetupRouter() *gin.Engine {
	fmt.Println("正在创建 Gin 路由器...")
	log.Println("正在创建 Gin 路由器...")

	r := gin.Default()

	fmt.Println("正在设置静态文件服务...")
	log.Println("正在设置静态文件服务...")
	// 静态文件服务
	r.Static("/static", "./static")
	r.LoadHTMLGlob("static/html/*")

	// 模型文件服务
	r.GET("/model/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		// 设置正确的Content-Type
		if filename[len(filename)-4:] == ".glb" {
			c.Header("Content-Type", "model/gltf-binary")
		} else if filename[len(filename)-5:] == ".gltf" {
			c.Header("Content-Type", "model/gltf+json")
		} else if filename[len(filename)-4:] == ".obj" {
			c.Header("Content-Type", "text/plain")
		}
		c.File("./static/demo/" + filename)
	})

	fmt.Println("正在初始化 WebSocket 管理器...")
	log.Println("正在初始化 WebSocket 管理器...")
	// 初始化WebSocket管理器
	wsManager := websocket.NewManager()
	go wsManager.Start()

	fmt.Println("正在初始化队列管理器...")
	log.Println("正在初始化队列管理器...")
	// 初始化队列管理器
	queueManager := queue.NewManager(3) // 3个工作协程

	fmt.Println("正在初始化 AI3D 处理器...")
	log.Println("正在初始化 AI3D 处理器...")
	// 初始化AI3D处理器（暂时不使用，但保留初始化）
	_ = ai3d.NewProcessor(wsManager, queueManager)

	// 启动队列清理任务
	go func() {
		ticker := time.NewTicker(24 * time.Hour) // 每24小时清理一次
		defer ticker.Stop()
		for range ticker.C {
			queueManager.CleanupTasks()
		}
	}()

	// WebSocket连接
	r.GET("/ws", func(c *gin.Context) {
		wsManager.HandleWebSocket(c.Writer, c.Request)
	})

	// 页面路由
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})

	r.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", nil)
	})

	r.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", nil)
	})

	r.GET("/ai3d", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})

	// API路由
	api := r.Group("/api")
	{
		// 初始化控制器
		ai3dController := controllers.NewAI3DController()
		authHandler := auth.NewAuthHandler()

		// 认证相关API
		api.POST("/auth/register", authHandler.Register)
		api.POST("/auth/login", authHandler.Login)
		api.GET("/auth/me", middleware.AuthMiddleware(), authHandler.GetCurrentUser)
		api.PUT("/auth/profile", middleware.AuthMiddleware(), authHandler.UpdateProfile)
		api.PUT("/auth/password", middleware.AuthMiddleware(), authHandler.ChangePassword)
		api.GET("/auth/users/:id", authHandler.GetUserByID)

		// AI3D相关API - 核心功能
		// 需要认证的API
		api.POST("/ai3d/models", middleware.AuthMiddleware(), ai3dController.CreateModel)
		api.POST("/ai3d/upload", middleware.AuthMiddleware(), ai3dController.UploadImage) // 图片上传
		api.PUT("/ai3d/models/:id/status", middleware.AuthMiddleware(), ai3dController.UpdateModelStatus)
		api.DELETE("/ai3d/models/:id", middleware.AuthMiddleware(), ai3dController.DeleteModel)

		// 公开的API
		api.GET("/ai3d/models", ai3dController.GetAllModels) // 获取所有模型
		api.GET("/ai3d/models/:id", ai3dController.GetModel)
		api.GET("/ai3d/models/user/:user_id", ai3dController.GetUserModels)
		api.GET("/ai3d/models/search", ai3dController.SearchModels)
		api.GET("/ai3d/models/public", ai3dController.GetPublicModels)
		api.GET("/ai3d/models/:id/progress", ai3dController.GetModelProgress)
		api.GET("/ai3d/user/generation-count", middleware.AuthMiddleware(), ai3dController.GetUserGenerationCount)

		// 用户相关API - 基础功能
		api.GET("/users/:id", func(c *gin.Context) {
			userID := c.Param("id")
			var user models.User
			if err := db.DB.First(&user, userID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
				return
			}
			user.Password = ""
			c.JSON(http.StatusOK, user)
		})

		// 获取用户AI3D作品
		api.GET("/users/:id/ai3d-works", func(c *gin.Context) {
			userID := c.Param("id")
			var ai3dModels []models.AI3DModel
			result := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&ai3dModels)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    1,
					"message": "获取AI 3D作品失败: " + result.Error.Error(),
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"code":  0,
				"works": ai3dModels,
			})
		})

		// 收藏相关API - 基础功能
		api.GET("/users/:id/collections", func(c *gin.Context) {
			userID := c.Param("id")
			var collections []models.Collection
			result := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&collections)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, collections)
		})

		api.POST("/collections", middleware.AuthMiddleware(), func(c *gin.Context) {
			var collection models.Collection
			if err := c.ShouldBindJSON(&collection); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			result := db.DB.Create(&collection)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			c.JSON(http.StatusOK, collection)
		})

		api.DELETE("/collections/:id", middleware.AuthMiddleware(), func(c *gin.Context) {
			id := c.Param("id")
			result := db.DB.Delete(&models.Collection{}, id)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "收藏已取消"})
		})

		// 以下功能暂时注释，后续再完善
		/*
			// 视频相关API - 暂时注释，等待模型定义完善
			api.GET("/videos", func(c *gin.Context) {
				// 视频列表功能
			})

			api.GET("/videos/:id", func(c *gin.Context) {
				// 视频详情功能
			})

			// 课程相关API - 暂时注释，等待模型定义完善
			api.GET("/courses", func(c *gin.Context) {
				// 课程列表功能
			})

			api.GET("/courses/:id", func(c *gin.Context) {
				// 课程详情功能
			})

			// 其他功能模块 - 暂时注释
		*/
	}

	fmt.Println("路由器设置完成！")
	log.Println("路由器设置完成")

	return r
}
