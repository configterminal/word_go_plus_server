package services

import (
	"fmt"
	"log"
	"time"

	"word_go_plus_server/internal/llm"
	"word_go_plus_server/internal/models"
)

// LLMService 大模型服务
type LLMService struct {
	factory *llm.LLMFactory
}

// NewLLMService 创建新的大模型服务
func NewLLMService() *LLMService {
	factory := llm.NewLLMFactory()

	// 初始化默认配置
	service := &LLMService{
		factory: factory,
	}

	// 注册默认的大模型管理器
	service.initializeDefaultManagers()

	return service
}

// initializeDefaultManagers 初始化默认的大模型管理器
func (s *LLMService) initializeDefaultManagers() {
	// 这里可以从配置文件或环境变量中读取配置
	// 暂时使用示例配置

	// 混元大模型配置
	hunyuanConfig := &llm.LLMConfig{
		Provider:    llm.ProviderHunyuan,
		APIKey:      "", // 需要从配置文件读取
		APIEndpoint: "https://api.hunyuan.tencent.com/v1/chat/completions",
		ModelName:   "hunyuan-pro",
		MaxTokens:   4000,
		Temperature: 0.7,
		Timeout:     60 * time.Second,
	}

	// Azure OpenAI配置
	azureConfig := &llm.LLMConfig{
		Provider:    llm.ProviderAzure,
		APIKey:      "", // 需要从配置文件读取
		APIEndpoint: "https://your-resource.openai.azure.com/openai/deployments/your-deployment/chat/completions?api-version=2024-02-15-preview",
		ModelName:   "gpt-4",
		MaxTokens:   4000,
		Temperature: 0.7,
		Timeout:     60 * time.Second,
	}

	// 注册管理器
	if err := s.factory.RegisterManagerWithConfig(hunyuanConfig); err != nil {
		log.Printf("注册混元大模型管理器失败: %v", err)
	}

	if err := s.factory.RegisterManagerWithConfig(azureConfig); err != nil {
		log.Printf("注册Azure OpenAI管理器失败: %v", err)
	}
}

// TextToModel 文字转模型
func (s *LLMService) TextToModel(provider llm.LLMProvider, req *llm.TextToModelRequest) (*llm.ModelGenerationResponse, error) {
	log.Printf("🔵 [LLM] 开始文字转模型，提供商: %s", provider)
	log.Printf("📝 [LLM] 请求参数: %+v", req)

	manager, err := s.factory.GetManager(provider)
	if err != nil {
		log.Printf("❌ [LLM] 获取大模型管理器失败: %v", err)
		return nil, fmt.Errorf("获取大模型管理器失败: %v", err)
	}

	log.Printf("✅ [LLM] 成功获取管理器: %T", manager)

	// 检查管理器健康状态
	log.Printf("🏥 [LLM] 检查管理器健康状态...")
	if err := manager.CheckHealth(); err != nil {
		log.Printf("❌ [LLM] 大模型服务不可用: %v", err)
		return nil, fmt.Errorf("大模型服务不可用: %v", err)
	}

	log.Printf("✅ [LLM] 管理器健康状态正常")

	// 调用大模型生成3D模型
	log.Printf("🚀 [LLM] 调用大模型生成3D模型...")
	response, err := manager.TextToModel(req)
	if err != nil {
		log.Printf("❌ [LLM] 文字转模型失败: %v", err)
		return nil, fmt.Errorf("文字转模型失败: %v", err)
	}

	log.Printf("✅ [LLM] 文字转模型成功，响应: %+v", response)
	return response, nil
}

// ImageToModel 图片转模型
func (s *LLMService) ImageToModel(provider llm.LLMProvider, req *llm.ImageToModelRequest) (*llm.ModelGenerationResponse, error) {
	log.Printf("🖼️ [LLM] 开始图片转模型，提供商: %s", provider)
	log.Printf("📝 [LLM] 请求参数: %+v", req)

	manager, err := s.factory.GetManager(provider)
	if err != nil {
		log.Printf("❌ [LLM] 获取大模型管理器失败: %v", err)
		return nil, fmt.Errorf("获取大模型管理器失败: %v", err)
	}

	log.Printf("✅ [LLM] 成功获取管理器: %T", manager)

	// 检查管理器健康状态
	log.Printf("🏥 [LLM] 检查管理器健康状态...")
	if err := manager.CheckHealth(); err != nil {
		log.Printf("❌ [LLM] 大模型服务不可用: %v", err)
		return nil, fmt.Errorf("大模型服务不可用: %v", err)
	}

	log.Printf("✅ [LLM] 管理器健康状态正常")

	// 调用大模型生成3D模型
	log.Printf("🚀 [LLM] 调用大模型生成3D模型...")
	response, err := manager.ImageToModel(req)
	if err != nil {
		log.Printf("❌ [LLM] 图片转模型失败: %v", err)
		return nil, fmt.Errorf("图片转模型失败: %v", err)
	}

	log.Printf("✅ [LLM] 图片转模型成功，响应: %+v", response)
	return response, nil
}

// GetAvailableProviders 获取可用的提供商列表
func (s *LLMService) GetAvailableProviders() []llm.LLMProvider {
	return s.factory.GetAvailableProviders()
}

// CheckProviderHealth 检查指定提供商的健康状态
func (s *LLMService) CheckProviderHealth(provider llm.LLMProvider) error {
	manager, err := s.factory.GetManager(provider)
	if err != nil {
		return err
	}

	return manager.CheckHealth()
}

// CheckAllProvidersHealth 检查所有提供商的健康状态
func (s *LLMService) CheckAllProvidersHealth() map[llm.LLMProvider]error {
	return s.factory.CheckAllManagersHealth()
}

// GetProviderConfig 获取指定提供商的配置信息
func (s *LLMService) GetProviderConfig(provider llm.LLMProvider) (*llm.LLMConfig, error) {
	return s.factory.GetManagerConfig(provider)
}

// UpdateProviderConfig 更新指定提供商的配置
func (s *LLMService) UpdateProviderConfig(provider llm.LLMProvider, config *llm.LLMConfig) error {
	// 移除旧的管理器
	s.factory.RemoveManager(provider)

	// 使用新配置创建并注册管理器
	return s.factory.RegisterManagerWithConfig(config)
}

// GetSupportedModels 获取指定提供商支持的模型列表
func (s *LLMService) GetSupportedModels(provider llm.LLMProvider) ([]string, error) {
	manager, err := s.factory.GetManager(provider)
	if err != nil {
		return nil, err
	}

	return manager.GetSupportedModels(), nil
}

// CreateModelWithLLM 使用大模型创建3D模型
func (s *LLMService) CreateModelWithLLM(provider llm.LLMProvider, userID uint, req *CreateModelRequest) (*models.AI3DModel, error) {
	// 构建大模型请求
	llmReq := &llm.TextToModelRequest{
		Prompt:       req.InputContent,
		ModelVersion: req.ModelVersion,
		PolygonCount: req.PolygonCount,
		Category:     req.Category,
		Style:        req.GenerationType,
		AdditionalParams: map[string]interface{}{
			"user_id": userID,
			"title":   req.Title,
			"tags":    req.Tags,
		},
	}

	// 调用大模型生成3D模型
	llmResponse, err := s.TextToModel(provider, llmReq)
	if err != nil {
		return nil, fmt.Errorf("大模型生成失败: %v", err)
	}

	if !llmResponse.Success {
		return nil, fmt.Errorf("大模型生成失败: %s", llmResponse.Error)
	}

	// 创建AI3D模型记录
	model := &models.AI3DModel{
		UserID:         userID,
		Title:          req.Title,
		Description:    req.Description,
		InputType:      req.InputType,
		InputContent:   req.InputContent,
		ModelVersion:   req.ModelVersion,
		PolygonCount:   req.PolygonCount,
		Category:       req.Category,
		GenerationType: req.GenerationType,
		Tags:           req.Tags,
		Status:         "completed",
		IsPublic:       req.IsPublic,
		// 这里可以添加从大模型响应中提取的模型文件路径等信息
	}

	// 保存模型到数据库
	// 注意：这里需要根据实际的数据库操作来实现
	// if err := db.AI3DModels.CreateAI3DModel(model); err != nil {
	//     return nil, fmt.Errorf("保存模型失败: %v", err)
	// }

	return model, nil
}
