package router

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"word_go_plus_server/internal/ai3d"
	"word_go_plus_server/internal/auth"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/websocket"

	"math/rand"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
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

	// 模型文件服务
	r.GET("/model/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		// 设置正确的Content-Type
		if strings.HasSuffix(filename, ".glb") {
			c.Header("Content-Type", "model/gltf-binary")
		} else if strings.HasSuffix(filename, ".gltf") {
			c.Header("Content-Type", "model/gltf+json")
		} else if strings.HasSuffix(filename, ".obj") {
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
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})

	r.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", nil)
	})

	r.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", nil)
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

	r.GET("/admin-database", func(c *gin.Context) {
		// 检查管理员权限
		userID := c.Query("user_id") // 从查询参数获取用户ID
		if userID == "" {
			// 如果没有用户ID，重定向到登录页面
			c.Redirect(http.StatusFound, "/login")
			return
		}

		var user models.User
		if err := db.DB.First(&user, userID).Error; err != nil {
			// 用户不存在，重定向到登录页面
			c.Redirect(http.StatusFound, "/login")
			return
		}

		if user.Role != "admin" {
			// 不是管理员，重定向到首页
			c.Redirect(http.StatusFound, "/")
			return
		}

		c.HTML(http.StatusOK, "admin-database.html", nil)
	})

	r.GET("/profile", func(c *gin.Context) {
		c.HTML(http.StatusOK, "profile.html", nil)
	})

	r.GET("/tasks", func(c *gin.Context) {
		c.HTML(http.StatusOK, "tasks.html", nil)
	})

	r.GET("/viewer", func(c *gin.Context) {
		c.HTML(http.StatusOK, "viewer.html", nil)
	})

	// API路由
	api := r.Group("/api")
	{
		// 认证相关API
		api.POST("/auth/register", auth.Register)
		api.POST("/auth/login", auth.Login)
		api.GET("/auth/me", auth.GetCurrentUser)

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
		// 获取用户生成次数信息
		api.GET("/ai3d/generation-count/:user_id", func(c *gin.Context) {
			userID := c.Param("user_id")
			var user models.User
			if err := db.DB.First(&user, userID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
				return
			}

			// 检查是否需要重置每日次数
			now := time.Now()
			today := now.Truncate(24 * time.Hour)

			if user.LastResetDate == nil || user.LastResetDate.Before(today) {
				// 需要重置次数
				config := models.RoleConfig[user.Role]
				if config.DailyLimit > 0 {
					user.DailyGenerationCount = config.DailyLimit
				}
				user.LastResetDate = &today
				db.DB.Save(&user)
			}

			// 返回生成次数信息
			config := models.RoleConfig[user.Role]
			response := gin.H{
				"role":       user.Role,
				"role_name":  config.Name,
				"show_count": config.ShowCount,
				"unlimited":  config.DailyLimit == -1,
			}

			if config.ShowCount {
				response["daily_count"] = user.DailyGenerationCount
				response["daily_limit"] = config.DailyLimit
			}

			c.JSON(http.StatusOK, response)
		})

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

			// 检查用户生成次数
			var user models.User
			if err := db.DB.First(&user, req.UserID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
				return
			}

			// 检查是否需要重置每日次数
			now := time.Now()
			today := now.Truncate(24 * time.Hour)

			if user.LastResetDate == nil || user.LastResetDate.Before(today) {
				// 需要重置次数
				config := models.RoleConfig[user.Role]
				if config.DailyLimit > 0 {
					user.DailyGenerationCount = config.DailyLimit
				}
				user.LastResetDate = &today
				db.DB.Save(&user)
			}

			// 检查生成次数限制
			config := models.RoleConfig[user.Role]
			if config.DailyLimit > 0 && user.DailyGenerationCount <= 0 {
				c.JSON(http.StatusForbidden, gin.H{"error": "今日生成次数已用完，请明天再试"})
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

			// 减少生成次数（如果不是无限制）
			if config.DailyLimit > 0 {
				user.DailyGenerationCount--
				db.DB.Save(&user)
			}

			// 启动建模处理（使用队列）
			err := ai3dProcessor.ProcessModel(model.ID, req.UserID, req.InputType, req.InputContent, req.ModelVersion, req.PolygonCount)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败: " + err.Error()})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"message":  "生成任务已创建并添加到队列",
				"model_id": model.ID,
			})
		})

		// 获取3D模型列表
		api.GET("/ai3d/models", func(c *gin.Context) {
			var ai3dModels []models.AI3DModel
			query := db.DB.Order("created_at desc")

			// 按分类筛选
			if category := c.Query("category"); category != "" {
				fmt.Printf("筛选分类: %s\n", category) // 调试日志
				query = query.Where("category = ?", category)
			}

			result := query.Find(&ai3dModels)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}

			fmt.Printf("查询到 %d 个模型\n", len(ai3dModels)) // 调试日志

			// 为每个模型添加用户信息
			var modelsWithUser []gin.H
			for _, model := range ai3dModels {
				var user models.User
				author := gin.H{
					"ID":       model.UserID,
					"Username": "未知用户",
					"Nickname": "未知用户",
					"Avatar":   "",
				}

				if err := db.DB.First(&user, model.UserID).Error; err == nil {
					author["ID"] = user.ID
					author["Username"] = user.Username
					author["Nickname"] = user.Nickname
					author["Avatar"] = user.Avatar
				}

				modelData := gin.H{
					"ID":             model.ID,
					"UserID":         model.UserID,
					"Title":          model.Title,
					"Description":    model.Description,
					"InputType":      model.InputType,
					"InputContent":   model.InputContent,
					"ModelVersion":   model.ModelVersion,
					"PolygonCount":   model.PolygonCount,
					"GenerationType": model.GenerationType,
					"OutputURL":      model.OutputURL,
					"ThumbnailURL":   model.ThumbnailURL,
					"Category":       model.Category,
					"Status":         model.Status,
					"GenerationTime": model.GenerationTime,
					"ViewCount":      model.ViewCount,
					"DownloadCount":  model.DownloadCount,
					"LikeCount":      model.LikeCount,
					"CollectCount":   model.CollectCount,
					"Tags":           model.Tags,
					"IsPublic":       model.IsPublic,
					"CreatedAt":      model.CreatedAt,
					"UpdatedAt":      model.UpdatedAt,
					"Author":         author,
				}

				modelsWithUser = append(modelsWithUser, modelData)
			}

			c.JSON(http.StatusOK, modelsWithUser)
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

		// 用户相关API
		// 获取用户信息
		api.GET("/users/:id", func(c *gin.Context) {
			id := c.Param("id")
			var user models.User
			if err := db.DB.First(&user, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"code":    1,
					"message": "用户不存在",
				})
				return
			}
			// 不返回密码字段
			user.Password = ""
			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"user": user,
			})
		})

		// 更新用户信息
		api.PUT("/users/:id", func(c *gin.Context) {
			id := c.Param("id")
			var user models.User
			if err := db.DB.First(&user, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"code":    1,
					"message": "用户不存在",
				})
				return
			}

			var updateData struct {
				Nickname string `json:"nickname"`
				Bio      string `json:"bio"`
				Gender   string `json:"gender"`
				Birthday string `json:"birthday"` // 改为字符串，前端发送ISO格式日期字符串
				Location string `json:"location"`
				Website  string `json:"website"`
			}

			if err := c.ShouldBindJSON(&updateData); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    1,
					"message": "请求参数错误: " + err.Error(),
				})
				return
			}

			// 更新用户信息
			if updateData.Nickname != "" {
				user.Nickname = updateData.Nickname
			}
			if updateData.Bio != "" {
				user.Bio = updateData.Bio
			}
			if updateData.Gender != "" {
				user.Gender = updateData.Gender
			}
			if updateData.Birthday != "" {
				// 解析生日日期字符串
				birthday, err := time.Parse(time.RFC3339, updateData.Birthday)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{
						"code":    1,
						"message": "生日日期格式错误",
					})
					return
				}
				user.Birthday = &birthday
			}
			if updateData.Location != "" {
				user.Location = updateData.Location
			}
			if updateData.Website != "" {
				user.Website = updateData.Website
			}

			result := db.DB.Save(&user)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    1,
					"message": "保存失败: " + result.Error.Error(),
				})
				return
			}

			user.Password = ""
			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"user": user,
			})
		})

		// 更新用户头像
		api.PUT("/users/:id/avatar", func(c *gin.Context) {
			id := c.Param("id")
			var user models.User
			if err := db.DB.First(&user, id).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"code":    1,
					"message": "用户不存在",
				})
				return
			}

			var updateData struct {
				Avatar string `json:"avatar"`
			}

			if err := c.ShouldBindJSON(&updateData); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    1,
					"message": "请求参数错误: " + err.Error(),
				})
				return
			}

			// 更新头像
			if updateData.Avatar != "" {
				user.Avatar = updateData.Avatar
			}

			result := db.DB.Save(&user)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    1,
					"message": "保存头像失败: " + result.Error.Error(),
				})
				return
			}

			user.Password = ""
			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"user": user,
			})
		})

		// 获取用户作品
		api.GET("/users/:id/works", func(c *gin.Context) {
			userID := c.Param("id")
			var videos []models.Video
			result := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&videos)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    1,
					"message": "获取作品失败: " + result.Error.Error(),
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"code":  0,
				"works": videos,
			})
		})

		// 获取用户AI 3D作品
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

		// 获取用户收藏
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

		// 添加收藏
		api.POST("/collections", func(c *gin.Context) {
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

		// 取消收藏
		api.DELETE("/collections/:id", func(c *gin.Context) {
			id := c.Param("id")
			result := db.DB.Delete(&models.Collection{}, id)
			if result.Error != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "收藏已取消"})
		})
	}

	// 管理员数据库管理API
	admin := r.Group("/api/admin")
	admin.Use(func(c *gin.Context) {
		// 检查管理员权限
		userID := c.GetHeader("User-ID")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		var user models.User
		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			c.Abort()
			return
		}

		if user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "权限不足"})
			c.Abort()
			return
		}

		c.Set("admin_user", user)
		c.Next()
	})

	// 获取用户列表
	admin.GET("/users", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		role := c.Query("role")
		status := c.Query("status")
		dateFilter := c.Query("date_filter")

		offset := (page - 1) * pageSize
		var users []models.User
		var total int64

		query := db.DB.Model(&models.User{})

		// 搜索条件
		if search != "" {
			query = query.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?",
				"%"+search+"%", "%"+search+"%", "%"+search+"%")
		}

		// 角色筛选
		if role != "" {
			query = query.Where("role = ?", role)
		}

		// 状态筛选
		if status != "" {
			query = query.Where("status = ?", status)
		}

		// 时间筛选
		if dateFilter != "" {
			now := time.Now()
			switch dateFilter {
			case "today":
				startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
				query = query.Where("created_at >= ?", startOfDay)
			case "week":
				startOfWeek := now.AddDate(0, 0, -int(now.Weekday()))
				startOfWeek = time.Date(startOfWeek.Year(), startOfWeek.Month(), startOfWeek.Day(), 0, 0, 0, 0, startOfWeek.Location())
				query = query.Where("created_at >= ?", startOfWeek)
			case "month":
				startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
				query = query.Where("created_at >= ?", startOfMonth)
			case "year":
				startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
				query = query.Where("created_at >= ?", startOfYear)
			}
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		// 隐藏密码字段
		for i := range users {
			users[i].Password = ""
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      users,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取用户详情
	admin.GET("/users/:id", func(c *gin.Context) {
		userID := c.Param("id")
		var user models.User

		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}

		// 隐藏密码字段
		user.Password = ""

		c.JSON(http.StatusOK, user)
	})

	// 获取用户统计数据
	admin.GET("/users/stats", func(c *gin.Context) {
		var totalUsers, activeUsers, newUsers, vipUsers int64

		// 总用户数
		db.DB.Model(&models.User{}).Count(&totalUsers)

		// 活跃用户数（状态为active）
		db.DB.Model(&models.User{}).Where("status = ?", "active").Count(&activeUsers)

		// 新增用户数（今天注册的）
		startOfDay := time.Now().AddDate(0, 0, 0)
		startOfDay = time.Date(startOfDay.Year(), startOfDay.Month(), startOfDay.Day(), 0, 0, 0, 0, startOfDay.Location())
		db.DB.Model(&models.User{}).Where("created_at >= ?", startOfDay).Count(&newUsers)

		// VIP用户数
		db.DB.Model(&models.User{}).Where("role = ?", "vip").Count(&vipUsers)

		c.JSON(http.StatusOK, gin.H{
			"total_users":  totalUsers,
			"active_users": activeUsers,
			"new_users":    newUsers,
			"vip_users":    vipUsers,
		})
	})

	// 批量更新用户状态
	admin.POST("/users/batch-update-status", func(c *gin.Context) {
		var req struct {
			UserIDs []uint `json:"user_ids"`
			Status  string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
			return
		}

		if len(req.UserIDs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要操作的用户"})
			return
		}

		result := db.DB.Model(&models.User{}).Where("id IN ?", req.UserIDs).Update("status", req.Status)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "批量更新成功", "affected_rows": result.RowsAffected})
	})

	// 批量删除用户
	admin.POST("/users/batch-delete", func(c *gin.Context) {
		var req struct {
			UserIDs []uint `json:"user_ids"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
			return
		}

		if len(req.UserIDs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要删除的用户"})
			return
		}

		result := db.DB.Delete(&models.User{}, req.UserIDs)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "批量删除成功", "affected_rows": result.RowsAffected})
	})

	// 重置用户密码
	admin.POST("/users/:id/reset-password", func(c *gin.Context) {
		userID := c.Param("id")
		var user models.User

		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}

		// 生成新密码
		newPassword := generateRandomPassword()
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
			return
		}

		// 更新密码
		if err := db.DB.Model(&user).Update("password", string(hashedPassword)).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "密码更新失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "密码重置成功", "new_password": newPassword})
	})

	// 导出用户数据
	admin.GET("/users/export", func(c *gin.Context) {
		userIDs := c.Query("user_ids")

		var users []models.User
		query := db.DB.Model(&models.User{})

		if userIDs != "" {
			// 解析用户ID列表
			idStrs := strings.Split(userIDs, ",")
			var ids []uint
			for _, idStr := range idStrs {
				if id, err := strconv.ParseUint(idStr, 10, 32); err == nil {
					ids = append(ids, uint(id))
				}
			}
			if len(ids) > 0 {
				query = query.Where("id IN ?", ids)
			}
		}

		if err := query.Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "导出失败"})
			return
		}

		// 生成CSV数据
		csvData := "ID,用户名,昵称,邮箱,角色,状态,注册时间,最后登录\n"
		for _, user := range users {
			csvData += fmt.Sprintf("%d,%s,%s,%s,%s,%s,%s,%s\n",
				user.ID,
				user.Username,
				user.Nickname,
				user.Email,
				user.Role,
				user.Status,
				user.CreatedAt.Format("2006-01-02 15:04:05"),
				user.LastLoginAt.Format("2006-01-02 15:04:05"),
			)
		}

		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=users_export.csv")
		c.Data(http.StatusOK, "text/csv", []byte(csvData))
	})

	// ==================== 用户管理CRUD接口 ====================

	// 创建用户
	admin.POST("/users", func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
			Email    string `json:"email" binding:"required,email"`
			Nickname string `json:"nickname"`
			Role     string `json:"role"`
			Status   string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户名是否已存在
		var existingUser models.User
		if err := db.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在"})
			return
		}

		// 检查邮箱是否已存在
		if err := db.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱已存在"})
			return
		}

		// 加密密码
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
			return
		}

		// 设置默认值
		if req.Role == "" {
			req.Role = "user"
		}
		if req.Status == "" {
			req.Status = "active"
		}

		user := models.User{
			Username: req.Username,
			Password: string(hashedPassword),
			Email:    req.Email,
			Nickname: req.Nickname,
			Role:     req.Role,
			Status:   req.Status,
		}

		if err := db.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败: " + err.Error()})
			return
		}

		// 隐藏密码字段
		user.Password = ""

		c.JSON(http.StatusOK, gin.H{"message": "用户创建成功", "user": user})
	})

	// 更新用户
	admin.PUT("/users/:id", func(c *gin.Context) {
		userID := c.Param("id")
		var user models.User

		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}

		var req struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Nickname string `json:"nickname"`
			Role     string `json:"role"`
			Status   string `json:"status"`
			Bio      string `json:"bio"`
			Gender   string `json:"gender"`
			Location string `json:"location"`
			Website  string `json:"website"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户名是否已被其他用户使用
		if req.Username != "" && req.Username != user.Username {
			var existingUser models.User
			if err := db.DB.Where("username = ? AND id != ?", req.Username, userID).First(&existingUser).Error; err == nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在"})
				return
			}
			user.Username = req.Username
		}

		// 检查邮箱是否已被其他用户使用
		if req.Email != "" && req.Email != user.Email {
			var existingUser models.User
			if err := db.DB.Where("email = ? AND id != ?", req.Email, userID).First(&existingUser).Error; err == nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱已存在"})
				return
			}
			user.Email = req.Email
		}

		// 更新其他字段
		if req.Nickname != "" {
			user.Nickname = req.Nickname
		}
		if req.Role != "" {
			user.Role = req.Role
		}
		if req.Status != "" {
			user.Status = req.Status
		}
		if req.Bio != "" {
			user.Bio = req.Bio
		}
		if req.Gender != "" {
			user.Gender = req.Gender
		}
		if req.Location != "" {
			user.Location = req.Location
		}
		if req.Website != "" {
			user.Website = req.Website
		}

		if err := db.DB.Save(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户失败: " + err.Error()})
			return
		}

		// 隐藏密码字段
		user.Password = ""

		c.JSON(http.StatusOK, gin.H{"message": "用户更新成功", "user": user})
	})

	// 删除用户
	admin.DELETE("/users/:id", func(c *gin.Context) {
		userID := c.Param("id")
		var user models.User

		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}

		// 检查是否为管理员
		if user.Role == "admin" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不能删除管理员用户"})
			return
		}

		if err := db.DB.Delete(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "用户删除成功"})
	})

	// ==================== AI3D模型管理CRUD接口 ====================

	// 获取AI3D模型列表
	admin.GET("/ai3d_models", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		category := c.Query("category")
		status := c.Query("status")

		offset := (page - 1) * pageSize
		var ai3dModels []models.AI3DModel
		var total int64

		query := db.DB.Model(&models.AI3DModel{})
		if search != "" {
			query = query.Where("title LIKE ? OR description LIKE ?",
				"%"+search+"%", "%"+search+"%")
		}
		if category != "" {
			query = query.Where("category = ?", category)
		}
		if status != "" {
			query = query.Where("status = ?", status)
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&ai3dModels)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      ai3dModels,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取AI3D模型详情
	admin.GET("/ai3d_models/:id", func(c *gin.Context) {
		modelID := c.Param("id")
		var model models.AI3DModel

		if err := db.DB.First(&model, modelID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "模型不存在"})
			return
		}

		c.JSON(http.StatusOK, model)
	})

	// 创建AI3D模型
	admin.POST("/ai3d_models", func(c *gin.Context) {
		var req struct {
			UserID         uint   `json:"user_id" binding:"required"`
			Title          string `json:"title" binding:"required"`
			Description    string `json:"description"`
			InputType      string `json:"input_type"`
			InputContent   string `json:"input_content"`
			ModelVersion   string `json:"model_version"`
			PolygonCount   string `json:"polygon_count"`
			GenerationType string `json:"generation_type"`
			Category       string `json:"category"`
			Status         string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := db.DB.First(&user, req.UserID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}

		// 设置默认值
		if req.Status == "" {
			req.Status = "processing"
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
			Status:         req.Status,
		}

		if err := db.DB.Create(&model).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建模型失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "模型创建成功", "model": model})
	})

	// 更新AI3D模型
	admin.PUT("/ai3d_models/:id", func(c *gin.Context) {
		modelID := c.Param("id")
		var model models.AI3DModel

		if err := db.DB.First(&model, modelID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "模型不存在"})
			return
		}

		var req struct {
			Title        string `json:"title"`
			Description  string `json:"description"`
			Category     string `json:"category"`
			Status       string `json:"status"`
			OutputURL    string `json:"output_url"`
			ThumbnailURL string `json:"thumbnail_url"`
			Tags         string `json:"tags"`
			IsPublic     *bool  `json:"is_public"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 更新字段
		if req.Title != "" {
			model.Title = req.Title
		}
		if req.Description != "" {
			model.Description = req.Description
		}
		if req.Category != "" {
			model.Category = req.Category
		}
		if req.Status != "" {
			model.Status = req.Status
		}
		if req.OutputURL != "" {
			model.OutputURL = req.OutputURL
		}
		if req.ThumbnailURL != "" {
			model.ThumbnailURL = req.ThumbnailURL
		}
		if req.Tags != "" {
			model.Tags = req.Tags
		}
		if req.IsPublic != nil {
			model.IsPublic = *req.IsPublic
		}

		if err := db.DB.Save(&model).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新模型失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "模型更新成功", "model": model})
	})

	// 删除AI3D模型
	admin.DELETE("/ai3d_models/:id", func(c *gin.Context) {
		modelID := c.Param("id")
		var model models.AI3DModel

		if err := db.DB.First(&model, modelID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "模型不存在"})
			return
		}

		if err := db.DB.Delete(&model).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除模型失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "模型删除成功"})
	})

	// ==================== 视频管理CRUD接口 ====================

	// 获取视频列表
	admin.GET("/videos", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		category := c.Query("category")
		status := c.Query("status")

		offset := (page - 1) * pageSize
		var videos []models.Video
		var total int64

		query := db.DB.Model(&models.Video{})
		if search != "" {
			query = query.Where("title LIKE ? OR description LIKE ?",
				"%"+search+"%", "%"+search+"%")
		}
		if category != "" {
			query = query.Where("category = ?", category)
		}
		if status != "" {
			query = query.Where("status = ?", status)
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&videos)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      videos,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取视频详情
	admin.GET("/videos/:id", func(c *gin.Context) {
		videoID := c.Param("id")
		var video models.Video

		if err := db.DB.First(&video, videoID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "视频不存在"})
			return
		}

		c.JSON(http.StatusOK, video)
	})

	// 创建视频
	admin.POST("/videos", func(c *gin.Context) {
		var req struct {
			UserID       uint   `json:"user_id" binding:"required"`
			Title        string `json:"title" binding:"required"`
			Description  string `json:"description"`
			VideoURL     string `json:"video_url"`
			ThumbnailURL string `json:"thumbnail_url"`
			Duration     int    `json:"duration"`
			Category     string `json:"category"`
			Tags         string `json:"tags"`
			Status       string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := db.DB.First(&user, req.UserID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}

		// 设置默认值
		if req.Status == "" {
			req.Status = "active"
		}

		video := models.Video{
			UserID:       req.UserID,
			Title:        req.Title,
			Description:  req.Description,
			VideoURL:     req.VideoURL,
			ThumbnailURL: req.ThumbnailURL,
			Duration:     req.Duration,
			Category:     req.Category,
			Tags:         req.Tags,
			Status:       req.Status,
		}

		if err := db.DB.Create(&video).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建视频失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "视频创建成功", "video": video})
	})

	// 更新视频
	admin.PUT("/videos/:id", func(c *gin.Context) {
		videoID := c.Param("id")
		var video models.Video

		if err := db.DB.First(&video, videoID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "视频不存在"})
			return
		}

		var req struct {
			Title        string `json:"title"`
			Description  string `json:"description"`
			VideoURL     string `json:"video_url"`
			ThumbnailURL string `json:"thumbnail_url"`
			Category     string `json:"category"`
			Tags         string `json:"tags"`
			Status       string `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 更新字段
		if req.Title != "" {
			video.Title = req.Title
		}
		if req.Description != "" {
			video.Description = req.Description
		}
		if req.VideoURL != "" {
			video.VideoURL = req.VideoURL
		}
		if req.ThumbnailURL != "" {
			video.ThumbnailURL = req.ThumbnailURL
		}
		if req.Category != "" {
			video.Category = req.Category
		}
		if req.Tags != "" {
			video.Tags = req.Tags
		}
		if req.Status != "" {
			video.Status = req.Status
		}

		if err := db.DB.Save(&video).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新视频失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "视频更新成功", "video": video})
	})

	// 删除视频
	admin.DELETE("/videos/:id", func(c *gin.Context) {
		videoID := c.Param("id")
		var video models.Video

		if err := db.DB.First(&video, videoID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "视频不存在"})
			return
		}

		if err := db.DB.Delete(&video).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除视频失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "视频删除成功"})
	})

	// ==================== 课程管理CRUD接口 ====================

	// 获取课程列表
	admin.GET("/courses", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		category := c.Query("category")
		status := c.Query("status")

		offset := (page - 1) * pageSize
		var courses []models.Course
		var total int64

		query := db.DB.Model(&models.Course{})
		if search != "" {
			query = query.Where("title LIKE ? OR description LIKE ?",
				"%"+search+"%", "%"+search+"%")
		}
		if category != "" {
			query = query.Where("category = ?", category)
		}
		if status != "" {
			query = query.Where("status = ?", status)
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&courses)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      courses,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取课程详情
	admin.GET("/courses/:id", func(c *gin.Context) {
		courseID := c.Param("id")
		var course models.Course

		if err := db.DB.First(&course, courseID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
			return
		}

		c.JSON(http.StatusOK, course)
	})

	// 创建课程
	admin.POST("/courses", func(c *gin.Context) {
		var req struct {
			Title        string  `json:"title" binding:"required"`
			Description  string  `json:"description"`
			Category     string  `json:"category"`
			Instructor   string  `json:"instructor"`
			ThumbnailURL string  `json:"thumbnail_url"`
			VideoURL     string  `json:"video_url"`
			Duration     int     `json:"duration"`
			Price        float64 `json:"price"`
			Status       string  `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 设置默认值
		if req.Status == "" {
			req.Status = "active"
		}

		course := models.Course{
			Title:        req.Title,
			Description:  req.Description,
			Category:     req.Category,
			Instructor:   req.Instructor,
			ThumbnailURL: req.ThumbnailURL,
			VideoURL:     req.VideoURL,
			Duration:     req.Duration,
			Price:        req.Price,
			Status:       req.Status,
		}

		if err := db.DB.Create(&course).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建课程失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "课程创建成功", "course": course})
	})

	// 更新课程
	admin.PUT("/courses/:id", func(c *gin.Context) {
		courseID := c.Param("id")
		var course models.Course

		if err := db.DB.First(&course, courseID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
			return
		}

		var req struct {
			Title        string  `json:"title"`
			Description  string  `json:"description"`
			Category     string  `json:"category"`
			Instructor   string  `json:"instructor"`
			ThumbnailURL string  `json:"thumbnail_url"`
			VideoURL     string  `json:"video_url"`
			Duration     int     `json:"duration"`
			Price        float64 `json:"price"`
			Status       string  `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 更新字段
		if req.Title != "" {
			course.Title = req.Title
		}
		if req.Description != "" {
			course.Description = req.Description
		}
		if req.Category != "" {
			course.Category = req.Category
		}
		if req.Instructor != "" {
			course.Instructor = req.Instructor
		}
		if req.ThumbnailURL != "" {
			course.ThumbnailURL = req.ThumbnailURL
		}
		if req.VideoURL != "" {
			course.VideoURL = req.VideoURL
		}
		if req.Duration > 0 {
			course.Duration = req.Duration
		}
		if req.Price >= 0 {
			course.Price = req.Price
		}
		if req.Status != "" {
			course.Status = req.Status
		}

		if err := db.DB.Save(&course).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新课程失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "课程更新成功", "course": course})
	})

	// 删除课程
	admin.DELETE("/courses/:id", func(c *gin.Context) {
		courseID := c.Param("id")
		var course models.Course

		if err := db.DB.First(&course, courseID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
			return
		}

		if err := db.DB.Delete(&course).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除课程失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "课程删除成功"})
	})

	// ==================== 项目管理CRUD接口 ====================

	// 获取项目列表
	admin.GET("/projects", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")

		offset := (page - 1) * pageSize
		var projects []models.Project
		var total int64

		query := db.DB.Model(&models.Project{})
		if search != "" {
			query = query.Where("name LIKE ? OR description LIKE ?",
				"%"+search+"%", "%"+search+"%")
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&projects)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      projects,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取项目详情
	admin.GET("/projects/:id", func(c *gin.Context) {
		projectID := c.Param("id")
		var project models.Project

		if err := db.DB.First(&project, projectID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "项目不存在"})
			return
		}

		c.JSON(http.StatusOK, project)
	})

	// 创建项目
	admin.POST("/projects", func(c *gin.Context) {
		var req struct {
			UserID      uint   `json:"user_id" binding:"required"`
			Name        string `json:"name" binding:"required"`
			Description string `json:"description"`
			CoverImage  string `json:"cover_image"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := db.DB.First(&user, req.UserID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}

		project := models.Project{
			UserID:      req.UserID,
			Name:        req.Name,
			Description: req.Description,
			CoverImage:  req.CoverImage,
		}

		if err := db.DB.Create(&project).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建项目失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "项目创建成功", "project": project})
	})

	// 更新项目
	admin.PUT("/projects/:id", func(c *gin.Context) {
		projectID := c.Param("id")
		var project models.Project

		if err := db.DB.First(&project, projectID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "项目不存在"})
			return
		}

		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			CoverImage  string `json:"cover_image"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 更新字段
		if req.Name != "" {
			project.Name = req.Name
		}
		if req.Description != "" {
			project.Description = req.Description
		}
		if req.CoverImage != "" {
			project.CoverImage = req.CoverImage
		}

		if err := db.DB.Save(&project).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新项目失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "项目更新成功", "project": project})
	})

	// 删除项目
	admin.DELETE("/projects/:id", func(c *gin.Context) {
		projectID := c.Param("id")
		var project models.Project

		if err := db.DB.First(&project, projectID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "项目不存在"})
			return
		}

		if err := db.DB.Delete(&project).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除项目失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "项目删除成功"})
	})

	// ==================== 订单管理CRUD接口 ====================

	// 获取订单列表
	admin.GET("/orders", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		status := c.Query("status")

		offset := (page - 1) * pageSize
		var orders []models.Order
		var total int64

		query := db.DB.Model(&models.Order{})
		if search != "" {
			query = query.Where("order_type LIKE ?", "%"+search+"%")
		}
		if status != "" {
			query = query.Where("status = ?", status)
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&orders)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      orders,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取订单详情
	admin.GET("/orders/:id", func(c *gin.Context) {
		orderID := c.Param("id")
		var order models.Order

		if err := db.DB.First(&order, orderID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
			return
		}

		c.JSON(http.StatusOK, order)
	})

	// 创建订单
	admin.POST("/orders", func(c *gin.Context) {
		var req struct {
			UserID    uint    `json:"user_id" binding:"required"`
			ModelID   uint    `json:"model_id"`
			OrderType string  `json:"order_type" binding:"required"`
			Amount    float64 `json:"amount"`
			Status    string  `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := db.DB.First(&user, req.UserID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}

		// 设置默认值
		if req.Status == "" {
			req.Status = "pending"
		}

		order := models.Order{
			UserID:    req.UserID,
			ModelID:   req.ModelID,
			OrderType: req.OrderType,
			Amount:    req.Amount,
			Status:    req.Status,
		}

		if err := db.DB.Create(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建订单失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "订单创建成功", "order": order})
	})

	// 更新订单
	admin.PUT("/orders/:id", func(c *gin.Context) {
		orderID := c.Param("id")
		var order models.Order

		if err := db.DB.First(&order, orderID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
			return
		}

		var req struct {
			OrderType string  `json:"order_type"`
			Amount    float64 `json:"amount"`
			Status    string  `json:"status"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 更新字段
		if req.OrderType != "" {
			order.OrderType = req.OrderType
		}
		if req.Amount >= 0 {
			order.Amount = req.Amount
		}
		if req.Status != "" {
			order.Status = req.Status
		}

		if err := db.DB.Save(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新订单失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "订单更新成功", "order": order})
	})

	// 删除订单
	admin.DELETE("/orders/:id", func(c *gin.Context) {
		orderID := c.Param("id")
		var order models.Order

		if err := db.DB.First(&order, orderID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "订单不存在"})
			return
		}

		if err := db.DB.Delete(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除订单失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "订单删除成功"})
	})

	// ==================== 日志管理接口 ====================

	// 获取日志列表
	admin.GET("/logs", func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		search := c.Query("search")
		action := c.Query("action")

		offset := (page - 1) * pageSize
		var logs []models.Log
		var total int64

		query := db.DB.Model(&models.Log{})
		if search != "" {
			query = query.Where("action LIKE ? OR detail LIKE ?",
				"%"+search+"%", "%"+search+"%")
		}
		if action != "" {
			query = query.Where("action = ?", action)
		}

		query.Count(&total)
		result := query.Offset(offset).Limit(pageSize).Order("created_at desc").Find(&logs)

		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data":      logs,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		})
	})

	// 获取日志详情
	admin.GET("/logs/:id", func(c *gin.Context) {
		logID := c.Param("id")
		var log models.Log

		if err := db.DB.First(&log, logID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "日志不存在"})
			return
		}

		c.JSON(http.StatusOK, log)
	})

	// 创建日志
	admin.POST("/logs", func(c *gin.Context) {
		var req struct {
			UserID uint   `json:"user_id" binding:"required"`
			Action string `json:"action" binding:"required"`
			Detail string `json:"detail"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := db.DB.First(&user, req.UserID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}

		log := models.Log{
			UserID: req.UserID,
			Action: req.Action,
			Detail: req.Detail,
		}

		if err := db.DB.Create(&log).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建日志失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "日志创建成功", "log": log})
	})

	// 删除日志
	admin.DELETE("/logs/:id", func(c *gin.Context) {
		logID := c.Param("id")
		var log models.Log

		if err := db.DB.First(&log, logID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "日志不存在"})
			return
		}

		if err := db.DB.Delete(&log).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除日志失败: " + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "日志删除成功"})
	})

	fmt.Println("路由器设置完成！")
	log.Println("路由器设置完成")
	fmt.Printf("已注册 %d 个路由组\n", len(r.Routes()))
	log.Printf("已注册 %d 个路由组", len(r.Routes()))

	return r
}

// 生成随机密码
func generateRandomPassword() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	password := make([]byte, 12)
	for i := range password {
		password[i] = charset[rand.Intn(len(charset))]
	}
	return string(password)
}
