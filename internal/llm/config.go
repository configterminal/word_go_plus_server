package llm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LLMConfigManager 大模型配置管理器
type LLMConfigManager struct {
	configPath string
	configs    map[LLMProvider]*LLMConfig
	mu         sync.RWMutex
}

// NewLLMConfigManager 创建新的大模型配置管理器
func NewLLMConfigManager(configPath string) *LLMConfigManager {
	if configPath == "" {
		configPath = "configs/llm_config.json"
	}

	cm := &LLMConfigManager{
		configPath: configPath,
		configs:    make(map[LLMProvider]*LLMConfig),
	}

	// 加载配置文件
	cm.LoadConfig()

	return cm
}

// LoadConfig 加载配置文件
func (cm *LLMConfigManager) LoadConfig() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// 确保配置目录存在
	configDir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 检查配置文件是否存在
	if _, err := os.Stat(cm.configPath); os.IsNotExist(err) {
		// 配置文件不存在，创建默认配置
		return cm.createDefaultConfig()
	}

	// 读取配置文件
	data, err := os.ReadFile(cm.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析配置文件
	var configs map[string]*LLMConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 转换为内部格式
	for providerStr, config := range configs {
		provider := LLMProvider(providerStr)
		cm.configs[provider] = config
	}

	return nil
}

// SaveConfig 保存配置文件
func (cm *LLMConfigManager) SaveConfig() error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// 确保配置目录存在
	configDir := filepath.Dir(cm.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 转换为字符串键的格式
	configs := make(map[string]*LLMConfig)
	for provider, config := range cm.configs {
		configs[string(provider)] = config
	}

	// 序列化配置
	data, err := json.MarshalIndent(configs, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(cm.configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// createDefaultConfig 创建默认配置文件
func (cm *LLMConfigManager) createDefaultConfig() error {
	// 创建默认配置
	defaultConfigs := map[LLMProvider]*LLMConfig{
		ProviderHunyuan: {
			Provider:    ProviderHunyuan,
			APIKey:      "",
			APIEndpoint: "https://api.hunyuan.tencent.com/v1/chat/completions",
			ModelName:   "hunyuan-pro",
			MaxTokens:   4000,
			Temperature: 0.7,
			Timeout:     60 * time.Second,
		},
		ProviderAzure: {
			Provider:    ProviderAzure,
			APIKey:      "",
			APIEndpoint: "https://your-resource.openai.azure.com/openai/deployments/your-deployment/chat/completions?api-version=2024-02-15-preview",
			ModelName:   "gpt-4",
			MaxTokens:   4000,
			Temperature: 0.7,
			Timeout:     60 * time.Second,
		},
	}

	// 保存到内存
	for provider, config := range defaultConfigs {
		cm.configs[provider] = config
	}

	// 保存到文件
	return cm.SaveConfig()
}

// GetConfig 获取指定提供商的配置
func (cm *LLMConfigManager) GetConfig(provider LLMProvider) (*LLMConfig, error) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	config, exists := cm.configs[provider]
	if !exists {
		return nil, fmt.Errorf("未找到提供商 %s 的配置", provider)
	}

	return config, nil
}

// SetConfig 设置指定提供商的配置
func (cm *LLMConfigManager) SetConfig(provider LLMProvider, config *LLMConfig) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	// 设置提供商类型
	config.Provider = provider

	// 保存到内存
	cm.configs[provider] = config

	// 保存到文件
	return cm.SaveConfig()
}

// GetAllConfigs 获取所有配置
func (cm *LLMConfigManager) GetAllConfigs() map[LLMProvider]*LLMConfig {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// 创建副本
	configs := make(map[LLMProvider]*LLMConfig)
	for provider, config := range cm.configs {
		configs[provider] = config
	}

	return configs
}

// RemoveConfig 移除指定提供商的配置
func (cm *LLMConfigManager) RemoveConfig(provider LLMProvider) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	delete(cm.configs, provider)

	return cm.SaveConfig()
}

// UpdateConfig 更新配置
func (cm *LLMConfigManager) UpdateConfig(provider LLMProvider, updates map[string]interface{}) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	config, exists := cm.configs[provider]
	if !exists {
		return fmt.Errorf("未找到提供商 %s 的配置", provider)
	}

	// 应用更新
	if apiKey, ok := updates["api_key"].(string); ok {
		config.APIKey = apiKey
	}
	if endpoint, ok := updates["api_endpoint"].(string); ok {
		config.APIEndpoint = endpoint
	}
	if modelName, ok := updates["model_name"].(string); ok {
		config.ModelName = modelName
	}
	if maxTokens, ok := updates["max_tokens"].(int); ok {
		config.MaxTokens = maxTokens
	}
	if temperature, ok := updates["temperature"].(float64); ok {
		config.Temperature = temperature
	}
	if timeout, ok := updates["timeout"].(int64); ok {
		config.Timeout = time.Duration(timeout) * time.Second
	}

	// 保存到文件
	return cm.SaveConfig()
}

// ValidateConfig 验证配置
func (cm *LLMConfigManager) ValidateConfig(config *LLMConfig) error {
	if config.Provider == "" {
		return fmt.Errorf("提供商不能为空")
	}

	if config.APIKey == "" {
		return fmt.Errorf("API密钥不能为空")
	}

	if config.APIEndpoint == "" {
		return fmt.Errorf("API端点不能为空")
	}

	if config.ModelName == "" {
		return fmt.Errorf("模型名称不能为空")
	}

	if config.MaxTokens <= 0 {
		return fmt.Errorf("最大令牌数必须大于0")
	}

	if config.Temperature < 0 || config.Temperature > 2 {
		return fmt.Errorf("温度值必须在0-2之间")
	}

	if config.Timeout <= 0 {
		return fmt.Errorf("超时时间必须大于0")
	}

	return nil
}
