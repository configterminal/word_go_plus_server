package router

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"word_go_plus_server/internal/ai3d"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/websocket"
)

func SetupRouter() *gin.Engine {
	fmt.Println("正在创建 Gin 路由器...")
	log.Println("正在创建 Gin 路由器...")
	
	r := gin.Default()

	fmt.Println("正在设置静态文件服务...")
	log.Println("正在设置静态文件服务...")
	// 静态文件服务
	r.Static("/static", "./static")
	r.LoadHTMLGlob("static/html/*")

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
	// 初始化AI3D处理器
	ai3dProcessor := ai3d.NewProcessor(wsManager, queueManager)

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
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.GET("/video", func(c *gin.Context) {
		c.HTML(http.StatusOK, "video.html", nil)
	})

	r.GET("/study", func(c *gin.Context) {
		c.HTML(http.StatusOK, "study.html", nil)
	})

	r.GET("/ai3d", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})

	r.GET("/profile", func(c *gin.Context) {
		c.HTML(http.StatusOK, "profile.html", nil)
	})

	r.GET("/tasks", func(c *gin.Context) {
		c.HTML(http.StatusOK, "tasks.html", nil)
	})

	// API路由
	api := r.Group("/api")
	{
		// 视频相关API
		api.GET("/videos", func(c *gin.Context) {
			var videos []models.Video
			result := db.DB.Find(&videos)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, videos)
		})

		api.GET("/videos/:id", func(c *gin.Context) {
			id := c.Param("id")
			var video models.Video
			if err := db.DB.First(&video, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "视频不存在"})
				return
			}
			c.JSON(http.StatusOK, video)
		})

		api.POST("/videos/:id/like", func(c *gin.Context) {
			videoID := c.Param("id")
			var like models.VideoLike
			if err := c.ShouldBindJSON(&like); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			videoIDUint, _ := strconv.ParseUint(videoID, 10, 32)
			like.VideoID = uint(videoIDUint)

			result := db.DB.Create(&like)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			c.JSON(http.StatusOK, like)
		})

		api.POST("/videos/:id/comment", func(c *gin.Context) {
			videoID := c.Param("id")
			var comment models.Comment
			if err := c.ShouldBindJSON(&comment); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			videoIDUint, _ := strconv.ParseUint(videoID, 10, 32)
			comment.VideoID = uint(videoIDUint)

			result := db.DB.Create(&comment)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			c.JSON(http.StatusOK, comment)
		})

		// 课程相关API
		api.GET("/courses", func(c *gin.Context) {
			var courses []models.Course
			result := db.DB.Find(&courses)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, courses)
		})

		api.GET("/courses/:id", func(c *gin.Context) {
			id := c.Param("id")
			var course models.Course
			if err := db.DB.First(&course, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
				return
			}
			c.JSON(http.StatusOK, course)
		})

		api.POST("/courses/:id/enroll", func(c *gin.Context) {
			courseID := c.Param("id")
			var enrollment models.CourseEnrollment
			if err := c.ShouldBindJSON(&enrollment); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			courseIDUint, _ := strconv.ParseUint(courseID, 10, 32)
			enrollment.CourseID = uint(courseIDUint)

			result := db.DB.Create(&enrollment)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			c.JSON(http.StatusOK, enrollment)
		})

		api.POST("/courses/:id/review", func(c *gin.Context) {
			courseID := c.Param("id")
			var review models.CourseReview
			if err := c.ShouldBindJSON(&review); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			courseIDUint, _ := strconv.ParseUint(courseID, 10, 32)
			review.CourseID = uint(courseIDUint)

			result := db.DB.Create(&review)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			c.JSON(http.StatusOK, review)
		})

		// AI 3D相关API
		// 创建3D模型生成任务
		api.POST("/ai3d/generate", func(c *gin.Context) {
			var req struct {
				UserID         uint   `json:"user_id"`
				Title          string `json:"title"`
				Description    string `json:"description"`
				InputType      string `json:"input_type"`
				InputContent   string `json:"input_content"`
				ModelVersion   string `json:"model_version"`
				PolygonCount   string `json:"polygon_count"`
				GenerationType string `json:"generation_type"`
				Category       string `json:"category"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			model := models.AI3DModel{
				UserID:         req.UserID,
				Title:          req.Title,
				Description:    req.Description,
				InputType:      req.InputType,
				InputContent:   req.InputContent,
				ModelVersion:   req.ModelVersion,
				PolygonCount:   req.PolygonCount,
				GenerationType: req.GenerationType,
				Category:       req.Category,
				Status:         "pending",
			}

			result := db.DB.Create(&model)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			// 启动建模处理（使用队列）
			err := ai3dProcessor.ProcessModel(model.ID, req.UserID, req.InputType, req.InputContent, req.ModelVersion, req.PolygonCount)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败: " + err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "生成任务已创建并添加到队列",
				"model_id": model.ID,
			})
		})

		// 获取3D模型列表
		api.GET("/ai3d/models", func(c *gin.Context) {
			var models []models.AI3DModel
			result := db.DB.Order("created_at desc").Find(&models)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, models)
		})

		// 获取单个3D模型详情
		api.GET("/ai3d/models/:id", func(c *gin.Context) {
			id := c.Param("id")
			var model models.AI3DModel
			if err := db.DB.First(&model, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "模型不存在"})
				return
			}
			c.JSON(http.StatusOK, model)
		})

		// 获取生成进度
		api.GET("/ai3d/models/:id/progress", func(c *gin.Context) {
			modelID := c.Param("id")
			var logs []models.AI3DGenerationLog
			result := db.DB.Where("model_id = ?", modelID).Order("created_at desc").Find(&logs)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, logs)
		})

		// 取消3D模型生成任务
		api.POST("/ai3d/models/:id/cancel", func(c *gin.Context) {
			modelID := c.Param("id")
			var req struct {
				UserID uint `json:"user_id"`
			}
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			modelIDUint, _ := strconv.ParseUint(modelID, 10, 32)
			err := ai3dProcessor.CancelModel(uint(modelIDUint), req.UserID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{"message": "任务已取消"})
		})

		// 队列任务相关API
		// 获取用户的任务列表
		api.GET("/tasks", func(c *gin.Context) {
			userIDStr := c.Query("user_id")
			if userIDStr == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "缺少user_id参数"})
				return
			}

			userID, err := strconv.ParseUint(userIDStr, 10, 32)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "无效的user_id"})
				return
			}

			tasks := queueManager.GetUserTasks(uint(userID))
			c.JSON(http.StatusOK, tasks)
		})

		// 获取单个任务详情
		api.GET("/tasks/:id", func(c *gin.Context) {
			taskID := c.Param("id")
			task, exists := queueManager.GetTask(taskID)
			if !exists {
				c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
				return
			}
			c.JSON(http.StatusOK, task)
		})

		// 取消任务
		api.POST("/tasks/:id/cancel", func(c *gin.Context) {
			taskID := c.Param("id")
			err := queueManager.CancelTask(taskID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "任务已取消"})
		})

		// 获取队列状态
		api.GET("/queue/status", func(c *gin.Context) {
			// 这里可以添加队列状态统计信息
			c.JSON(http.StatusOK, gin.H{
				"workers": 3,
				"status":  "running",
			})
		})
	}

	fmt.Println("路由器设置完成！")
	log.Println("路由器设置完成")
	fmt.Printf("已注册 %d 个路由组\n", len(r.Routes()))
	log.Printf("已注册 %d 个路由组", len(r.Routes()))

	return r
} 