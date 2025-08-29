package ai3d

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AI3DConfig AI3D配置
type AI3DConfig struct {
	// LLM集成配置
	LLMIntegration LLMIntegrationConfig `json:"llm_integration"`

	// 模型生成配置
	ModelGeneration ModelGenerationConfig `json:"model_generation"`

	// 队列配置
	Queue QueueConfig `json:"queue"`

	// WebSocket配置
	WebSocket WebSocketConfig `json:"websocket"`
}

// LLMIntegrationConfig LLM集成配置
type LLMIntegrationConfig struct {
	Enabled           bool     `json:"enabled"`            // 是否启用LLM集成
	DefaultProvider   string   `json:"default_provider"`   // 默认LLM提供商
	FallbackProvider  string   `json:"fallback_provider"`  // 备用LLM提供商
	PriorityProviders []string `json:"priority_providers"` // 优先级提供商列表
	Timeout           int      `json:"timeout"`            // 超时时间（秒）
	RetryCount        int      `json:"retry_count"`        // 重试次数
}

// ModelGenerationConfig 模型生成配置
type ModelGenerationConfig struct {
	DefaultModelVersion string            `json:"default_model_version"` // 默认模型版本
	DefaultPolygonCount string            `json:"default_polygon_count"` // 默认多边形数量
	DefaultStyle        string            `json:"default_style"`         // 默认风格
	SupportedFormats    []string          `json:"supported_formats"`     // 支持的格式
	QualityPresets      map[string]string `json:"quality_presets"`       // 质量预设
	MaxGenerationTime   int               `json:"max_generation_time"`   // 最大生成时间（秒）
}

// QueueConfig 队列配置
type QueueConfig struct {
	WorkerCount     int         `json:"worker_count"`     // 工作协程数量
	MaxQueueSize    int         `json:"max_queue_size"`   // 最大队列大小
	TaskTimeout     int         `json:"task_timeout"`     // 任务超时时间（秒）
	CleanupInterval int         `json:"cleanup_interval"` // 清理间隔（小时）
	RetryPolicy     RetryPolicy `json:"retry_policy"`     // 重试策略
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	Enabled           bool `json:"enabled"`            // 是否启用WebSocket
	MaxConnections    int  `json:"max_connections"`    // 最大连接数
	HeartbeatInterval int  `json:"heartbeat_interval"` // 心跳间隔（秒）
}

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries    int           `json:"max_retries"`    // 最大重试次数
	InitialDelay  time.Duration `json:"initial_delay"`  // 初始延迟
	MaxDelay      time.Duration `json:"max_delay"`      // 最大延迟
	BackoffFactor float64       `json:"backoff_factor"` // 退避因子
}

// ConfigManager 配置管理器
type ConfigManager struct {
	configPath string
	config     *AI3DConfig
	mu         sync.RWMutex
}

// NewConfigManager 创建新的配置管理器
func NewConfigManager(configPath string) *ConfigManager {
	if configPath == "" {
		configPath = "configs/ai3d_config.json"
	}

	cm := &ConfigManager{
		configPath: configPath,
		config:     DefaultAI3DConfig(),
	}

	// 加载配置文件
	cm.LoadConfig()

	return cm
}

// DefaultAI3DConfig 默认AI3D配置
func DefaultAI3DConfig() *AI3DConfig {
	return &AI3DConfig{
		LLMIntegration: LLMIntegrationConfig{
			Enabled:           true,
			DefaultProvider:   "hunyuan",
			FallbackProvider:  "azure",
			PriorityProviders: []string{"hunyuan", "azure"},
			Timeout:           300, // 5分钟
			RetryCount:        3,
		},
		ModelGeneration: ModelGenerationConfig{
			DefaultModelVersion: "1.0",
			DefaultPolygonCount: "medium",
			DefaultStyle:        "realistic",
			SupportedFormats:    []string{"glb", "gltf", "obj"},
			QualityPresets: map[string]string{
				"low":    "low_poly",
				"medium": "medium_poly",
				"high":   "high_poly",
			},
			MaxGenerationTime: 600, // 10分钟
		},
		Queue: QueueConfig{
			WorkerCount:     3,
			MaxQueueSize:    100,
			TaskTimeout:     300, // 5分钟
			CleanupInterval: 24,  // 24小时
			RetryPolicy: RetryPolicy{
				MaxRetries:    3,
				InitialDelay:  time.Second,
				MaxDelay:      30 * time.Second,
				BackoffFactor: 2.0,
			},
		},
		WebSocket: WebSocketConfig{
			Enabled:           true,
			MaxConnections:    1000,
			HeartbeatInterval: 30,
		},
	}
}

// LoadConfig 加载配置文件
func (cm *ConfigManager) LoadConfig() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// 确保配置目录存在
	configDir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		// 配置文件不存在，保存默认配置
		return cm.SaveConfig()
	}

	// 读取配置文件
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析配置文件
	if err := json.Unmarshal(data, &cm.config); err != nil {
		return fmt.Errorf("解析配置文件失败: %v", err)
	}

	return nil
}

// SaveConfig 保存配置文件
func (cm *ConfigManager) SaveConfig() error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// 确保配置目录存在
	configDir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 序列化配置
	data, err := json.MarshalIndent(cm.config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(cm.configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// GetConfig 获取配置
func (cm *ConfigManager) GetConfig() *AI3DConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.config
}

// UpdateConfig 更新配置
func (cm *ConfigManager) UpdateConfig(updates map[string]interface{}) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// 应用更新
	if llmEnabled, ok := updates["llm_enabled"].(bool); ok {
		cm.config.LLMIntegration.Enabled = llmEnabled
	}
	if defaultProvider, ok := updates["default_provider"].(string); ok {
		cm.config.LLMIntegration.DefaultProvider = defaultProvider
	}
	if timeout, ok := updates["timeout"].(int); ok {
		cm.config.LLMIntegration.Timeout = timeout
	}

	// 保存到文件
	return cm.SaveConfig()
}
