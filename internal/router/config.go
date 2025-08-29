package router

import (
	"time"
)

// RouteConfig 路由配置
type RouteConfig struct {
	// 静态文件配置
	StaticFiles StaticFileConfig `json:"static_files"`
	
	// WebSocket配置
	WebSocket WebSocketConfig `json:"websocket"`
	
	// 队列配置
	Queue QueueConfig `json:"queue"`
	
	// 中间件配置
	Middleware MiddlewareConfig `json:"middleware"`
}

// StaticFileConfig 静态文件配置
type StaticFileConfig struct {
	StaticPath    string `json:"static_path"`    // 静态文件路径
	HTMLPath      string `json:"html_path"`      // HTML模板路径
	ModelPath     string `json:"model_path"`     // 模型文件路径
	UploadPath    string `json:"upload_path"`    // 上传文件路径
	MaxFileSize   int64  `json:"max_file_size"`  // 最大文件大小（字节）
	AllowedTypes  []string `json:"allowed_types"` // 允许的文件类型
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	ReadTimeout  time.Duration `json:"read_timeout"`  // 读取超时
	WriteTimeout time.Duration `json:"write_timeout"` // 写入超时
	PingInterval time.Duration `json:"ping_interval"` // Ping间隔
	MaxConnections int `json:"max_connections"`       // 最大连接数
}

// QueueConfig 队列配置
type QueueConfig struct {
	WorkerCount    int           `json:"worker_count"`    // 工作协程数量
	QueueSize      int           `json:"queue_size"`      // 队列大小
	CleanupInterval time.Duration `json:"cleanup_interval"` // 清理间隔
	TaskTimeout    time.Duration `json:"task_timeout"`    // 任务超时
}

// MiddlewareConfig 中间件配置
type MiddlewareConfig struct {
	EnableCORS     bool `json:"enable_cors"`     // 启用CORS
	EnableRateLimit bool `json:"enable_rate_limit"` // 启用速率限制
	EnableLogging  bool `json:"enable_logging"`  // 启用日志
	EnableMetrics  bool `json:"enable_metrics"`  // 启用指标
}

// DefaultRouteConfig 默认路由配置
func DefaultRouteConfig() *RouteConfig {
	return &RouteConfig{
		StaticFiles: StaticFileConfig{
			StaticPath:   "./static",
			HTMLPath:     "static/html/*",
			ModelPath:    "./static/demo",
			UploadPath:   "./static/uploads",
			MaxFileSize:  10 * 1024 * 1024, // 10MB
			AllowedTypes: []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".glb", ".gltf", ".obj"},
		},
		WebSocket: WebSocketConfig{
			ReadTimeout:    60 * time.Second,
			WriteTimeout:   60 * time.Second,
			PingInterval:   30 * time.Second,
			MaxConnections: 1000,
		},
		Queue: QueueConfig{
			WorkerCount:     3,
			QueueSize:       100,
			CleanupInterval: 24 * time.Hour,
			TaskTimeout:     300 * time.Second, // 5分钟
		},
		Middleware: MiddlewareConfig{
			EnableCORS:     true,
			EnableRateLimit: true,
			EnableLogging:  true,
			EnableMetrics:  false,
		},
	}
}

// ValidateConfig 验证配置
func (rc *RouteConfig) ValidateConfig() error {
	// 这里可以添加配置验证逻辑
	return nil
}
