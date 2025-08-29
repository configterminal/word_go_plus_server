package controllers

import (
	"net/http"

	"word_go_plus_server/internal/llm"
	"word_go_plus_server/internal/services"

	"github.com/gin-gonic/gin"
)

// LLMController 大模型控制器
type LLMController struct {
	llmService *services.LLMService
}

// NewLLMController 创建新的大模型控制器
func NewLLMController() *LLMController {
	return &LLMController{
		llmService: services.NewLLMService(),
	}
}

// TextToModel 文字转模型
func (c *LLMController) TextToModel(ctx *gin.Context) {
	// 获取用户ID
	_, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 获取提供商参数
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	// 解析请求参数
	var req llm.TextToModelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证必填参数
	if req.Prompt == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "描述不能为空",
		})
		return
	}

	// 调用大模型服务
	response, err := c.llmService.TextToModel(provider, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "文字转模型失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// ImageToModel 图片转模型
func (c *LLMController) ImageToModel(ctx *gin.Context) {
	// 获取用户ID
	_, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 获取提供商参数
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	// 解析请求参数
	var req llm.ImageToModelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证必填参数
	if req.ImageURL == "" && req.ImageBase64 == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "图片URL或Base64数据不能为空",
		})
		return
	}

	// 调用大模型服务
	response, err := c.llmService.ImageToModel(provider, &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "图片转模型失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": response,
	})
}

// GetProviders 获取可用的提供商列表
func (c *LLMController) GetProviders(ctx *gin.Context) {
	providers := c.llmService.GetAvailableProviders()

	// 转换为字符串数组
	providerStrs := make([]string, len(providers))
	for i, provider := range providers {
		providerStrs[i] = string(provider)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"providers": providerStrs,
		},
	})
}

// GetProviderHealth 获取指定提供商的健康状态
func (c *LLMController) GetProviderHealth(ctx *gin.Context) {
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	err := c.llmService.CheckProviderHealth(provider)

	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"provider": string(provider),
				"healthy":  false,
				"error":    err.Error(),
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"provider": string(provider),
			"healthy":  true,
			"error":    "",
		},
	})
}

// GetAllProvidersHealth 获取所有提供商的健康状态
func (c *LLMController) GetAllProvidersHealth(ctx *gin.Context) {
	healthStatus := c.llmService.CheckAllProvidersHealth()

	// 转换为前端友好的格式
	healthData := make(map[string]gin.H)
	for provider, err := range healthStatus {
		providerStr := string(provider)
		if err != nil {
			healthData[providerStr] = gin.H{
				"healthy": false,
				"error":   err.Error(),
			}
		} else {
			healthData[providerStr] = gin.H{
				"healthy": true,
				"error":   "",
			}
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": healthData,
	})
}

// GetProviderConfig 获取指定提供商的配置信息
func (c *LLMController) GetProviderConfig(ctx *gin.Context) {
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	config, err := c.llmService.GetProviderConfig(provider)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取配置失败: " + err.Error(),
		})
		return
	}

	// 隐藏敏感信息
	safeConfig := gin.H{
		"provider":     config.Provider,
		"api_endpoint": config.APIEndpoint,
		"model_name":   config.ModelName,
		"max_tokens":   config.MaxTokens,
		"temperature":  config.Temperature,
		"timeout":      config.Timeout,
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": safeConfig,
	})
}

// UpdateProviderConfig 更新指定提供商的配置
func (c *LLMController) UpdateProviderConfig(ctx *gin.Context) {
	// 检查用户权限（这里可以添加管理员权限检查）
	_, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 获取提供商参数
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	// 解析请求参数
	var req llm.LLMConfig
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 验证必填参数
	if req.APIKey == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "API密钥不能为空",
		})
		return
	}

	if req.APIEndpoint == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "API端点不能为空",
		})
		return
	}

	// 设置提供商类型
	req.Provider = provider

	// 更新配置
	if err := c.llmService.UpdateProviderConfig(provider, &req); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "更新配置失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "配置更新成功",
	})
}

// GetSupportedModels 获取指定提供商支持的模型列表
func (c *LLMController) GetSupportedModels(ctx *gin.Context) {
	providerStr := ctx.Param("provider")
	provider := llm.LLMProvider(providerStr)

	// 验证提供商是否支持
	if provider != llm.ProviderHunyuan && provider != llm.ProviderAzure {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不支持的提供商",
		})
		return
	}

	models, err := c.llmService.GetSupportedModels(provider)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取模型列表失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"provider": string(provider),
			"models":   models,
		},
	})
}
