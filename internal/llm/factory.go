package llm

import (
	"fmt"
	"sync"
)

// LLMFactory 大模型工厂管理器
type LLMFactory struct {
	managers map[LLMProvider]LLMManager
	mu       sync.RWMutex
}

// NewLLMFactory 创建新的大模型工厂管理器
func NewLLMFactory() *LLMFactory {
	return &LLMFactory{
		managers: make(map[LLMProvider]LLMManager),
	}
}

// RegisterManager 注册大模型管理器
func (f *LLMFactory) RegisterManager(provider LLMProvider, manager LLMManager) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if manager == nil {
		return fmt.Errorf("管理器不能为空")
	}

	f.managers[provider] = manager
	return nil
}

// GetManager 获取指定提供商的大模型管理器
func (f *LLMFactory) GetManager(provider LLMProvider) (LLMManager, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	manager, exists := f.managers[provider]
	if !exists {
		return nil, fmt.Errorf("未找到提供商 %s 的管理器", provider)
	}

	return manager, nil
}

// GetAvailableProviders 获取可用的提供商列表
func (f *LLMFactory) GetAvailableProviders() []LLMProvider {
	f.mu.RLock()
	defer f.mu.RUnlock()

	providers := make([]LLMProvider, 0, len(f.managers))
	for provider := range f.managers {
		providers = append(providers, provider)
	}

	return providers
}

// CreateManager 根据配置创建大模型管理器
func (f *LLMFactory) CreateManager(config *LLMConfig) (LLMManager, error) {
	switch config.Provider {
	case ProviderHunyuan:
		return NewHunyuanManager(config), nil
	case ProviderAzure:
		return NewAzureManager(config), nil
	default:
		return nil, fmt.Errorf("不支持的提供商: %s", config.Provider)
	}
}

// RegisterManagerWithConfig 使用配置注册大模型管理器
func (f *LLMFactory) RegisterManagerWithConfig(config *LLMConfig) error {
	manager, err := f.CreateManager(config)
	if err != nil {
		return err
	}

	return f.RegisterManager(config.Provider, manager)
}

// RemoveManager 移除指定提供商的大模型管理器
func (f *LLMFactory) RemoveManager(provider LLMProvider) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.managers, provider)
}

// CheckAllManagersHealth 检查所有管理器的健康状态
func (f *LLMFactory) CheckAllManagersHealth() map[LLMProvider]error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	healthStatus := make(map[LLMProvider]error)

	for provider, manager := range f.managers {
		healthStatus[provider] = manager.CheckHealth()
	}

	return healthStatus
}

// GetManagerConfig 获取指定提供商的配置信息
func (f *LLMFactory) GetManagerConfig(provider LLMProvider) (*LLMConfig, error) {
	manager, err := f.GetManager(provider)
	if err != nil {
		return nil, err
	}

	return manager.GetConfig(), nil
}

// GetAllManagerConfigs 获取所有管理器的配置信息
func (f *LLMFactory) GetAllManagerConfigs() map[LLMProvider]*LLMConfig {
	f.mu.RLock()
	defer f.mu.RUnlock()

	configs := make(map[LLMProvider]*LLMConfig)

	for provider, manager := range f.managers {
		configs[provider] = manager.GetConfig()
	}

	return configs
}
