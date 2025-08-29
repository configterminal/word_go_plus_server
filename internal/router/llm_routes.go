package router

import (
	"word_go_plus_server/internal/controllers"
	"word_go_plus_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// setupLLMRoutes 设置大模型相关路由
func (rm *RouterManager) setupLLMRoutes(api *gin.RouterGroup) {
	// 大模型控制器
	llmController := controllers.NewLLMController()

	// 大模型API路由组
	llmGroup := api.Group("/llm")
	llmGroup.Use(middleware.AuthMiddleware())
	{
		// 获取可用的提供商列表
		llmGroup.GET("/providers", llmController.GetProviders)

		// 获取所有提供商的健康状态
		llmGroup.GET("/health", llmController.GetAllProvidersHealth)

		// 获取指定提供商的健康状态
		llmGroup.GET("/health/:provider", llmController.GetProviderHealth)

		// 获取指定提供商的配置信息
		llmGroup.GET("/config/:provider", llmController.GetProviderConfig)

		// 更新指定提供商的配置
		llmGroup.PUT("/config/:provider", llmController.UpdateProviderConfig)

		// 获取指定提供商支持的模型列表
		llmGroup.GET("/models/:provider", llmController.GetSupportedModels)
	}

	// 大模型生成路由组
	generationGroup := api.Group("/llm/generation")
	generationGroup.Use(middleware.AuthMiddleware())
	{
		// 文字转模型
		generationGroup.POST("/text/:provider", llmController.TextToModel)

		// 图片转模型
		generationGroup.POST("/image/:provider", llmController.ImageToModel)
	}
}
