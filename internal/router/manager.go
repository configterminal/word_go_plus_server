package router

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"word_go_plus_server/internal/ai3d"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/websocket"

	"github.com/gin-gonic/gin"
)

// RouterManager 路由管理器
type RouterManager struct {
	engine        *gin.Engine
	wsManager     *websocket.Manager
	queueManager  *queue.Manager
	ai3dProcessor *ai3d.Processor
}

// NewRouterManager 创建新的路由管理器
func NewRouterManager() *RouterManager {
	return &RouterManager{}
}

// Initialize 初始化路由管理器
func (rm *RouterManager) Initialize() error {
	fmt.Println("正在初始化路由管理器...")
	log.Println("正在初始化路由管理器...")

	// 创建Gin引擎
	rm.engine = gin.Default()

	// 设置静态文件服务
	if err := rm.setupStaticFiles(); err != nil {
		return fmt.Errorf("设置静态文件服务失败: %v", err)
	}

	// 初始化WebSocket管理器
	if err := rm.initializeWebSocket(); err != nil {
		return fmt.Errorf("初始化WebSocket管理器失败: %v", err)
	}

	// 初始化队列管理器
	if err := rm.initializeQueue(); err != nil {
		return fmt.Errorf("初始化队列管理器失败: %v", err)
	}

	// 初始化AI3D处理器
	if err := rm.initializeAI3D(); err != nil {
		return fmt.Errorf("初始化AI3D处理器失败: %v", err)
	}

	// 设置页面路由
	rm.setupPageRoutes()

	// 设置API路由
	rm.setupAPIRoutes()

	// 启动后台任务
	rm.startBackgroundTasks()

	fmt.Println("路由管理器初始化完成！")
	log.Println("路由管理器初始化完成")

	return nil
}

// setupStaticFiles 设置静态文件服务
func (rm *RouterManager) setupStaticFiles() error {
	fmt.Println("正在设置静态文件服务...")
	log.Println("正在设置静态文件服务...")

	// 静态文件服务
	rm.engine.Static("/static", "./static")
	rm.engine.LoadHTMLGlob("static/html/*")

	// 模型文件服务
	rm.engine.GET("/model/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		// 设置正确的Content-Type
		if len(filename) >= 4 && filename[len(filename)-4:] == ".glb" {
			c.Header("Content-Type", "model/gltf-binary")
		} else if len(filename) >= 5 && filename[len(filename)-5:] == ".gltf" {
			c.Header("Content-Type", "model/gltf+json")
		} else if len(filename) >= 4 && filename[len(filename)-4:] == ".obj" {
			c.Header("Content-Type", "text/plain")
		}
		c.File("./static/demo/" + filename)
	})

	return nil
}

// initializeWebSocket 初始化WebSocket管理器
func (rm *RouterManager) initializeWebSocket() error {
	fmt.Println("正在初始化 WebSocket 管理器...")
	log.Println("正在初始化 WebSocket 管理器...")

	rm.wsManager = websocket.NewManager()
	go rm.wsManager.Start()

	// WebSocket连接
	rm.engine.GET("/ws", func(c *gin.Context) {
		rm.wsManager.HandleWebSocket(c.Writer, c.Request)
	})

	return nil
}

// initializeQueue 初始化队列管理器
func (rm *RouterManager) initializeQueue() error {
	fmt.Println("正在初始化队列管理器...")
	log.Println("正在初始化队列管理器...")

	rm.queueManager = queue.NewManager(3) // 3个工作协程
	return nil
}

// initializeAI3D 初始化AI3D处理器
func (rm *RouterManager) initializeAI3D() error {
	fmt.Println("正在初始化 AI3D 处理器...")
	log.Println("正在初始化 AI3D 处理器...")

	rm.ai3dProcessor = ai3d.NewProcessor(rm.wsManager, rm.queueManager)
	return nil
}

// setupPageRoutes 设置页面路由
func (rm *RouterManager) setupPageRoutes() {
	// 页面路由
	rm.engine.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})

	rm.engine.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", nil)
	})

	rm.engine.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", nil)
	})

	rm.engine.GET("/ai3d", func(c *gin.Context) {
		c.HTML(http.StatusOK, "ai3d.html", nil)
	})
}

// setupAPIRoutes 设置API路由
func (rm *RouterManager) setupAPIRoutes() {
	// API路由组
	api := rm.engine.Group("/api")

	// 设置各个子路由器
	rm.setupAuthRoutes(api)
	rm.setupAI3DRoutes(api)
	rm.setupUserRoutes(api)
	rm.setupCollectionRoutes(api)
	rm.setupLLMRoutes(api)
	rm.setupExtensionRoutes(api)
}

// startBackgroundTasks 启动后台任务
func (rm *RouterManager) startBackgroundTasks() {
	// 启动队列清理任务
	go func() {
		ticker := time.NewTicker(24 * time.Hour) // 每24小时清理一次
		defer ticker.Stop()
		for range ticker.C {
			rm.queueManager.CleanupTasks()
		}
	}()
}

// GetEngine 获取Gin引擎
func (rm *RouterManager) GetEngine() *gin.Engine {
	return rm.engine
}

// GetWebSocketManager 获取WebSocket管理器
func (rm *RouterManager) GetWebSocketManager() *websocket.Manager {
	return rm.wsManager
}

// GetQueueManager 获取队列管理器
func (rm *RouterManager) GetQueueManager() *queue.Manager {
	return rm.queueManager
}

// GetAI3DProcessor 获取AI3D处理器
func (rm *RouterManager) GetAI3DProcessor() *ai3d.Processor {
	return rm.ai3dProcessor
}
