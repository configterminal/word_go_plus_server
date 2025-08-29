package router

import (
	"word_go_plus_server/internal/controllers"
	"word_go_plus_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// setupAI3DRoutes 设置AI3D相关路由
func (rm *RouterManager) setupAI3DRoutes(api *gin.RouterGroup) {
	ai3dController := controllers.NewAI3DController()

	// AI3D相关API - 核心功能
	// 需要认证的API
	api.POST("/ai3d/models", middleware.AuthMiddleware(), ai3dController.CreateModel)
	api.POST("/ai3d/models/:id/generate", middleware.AuthMiddleware(), ai3dController.GenerateModel) // 触发模型生成
	api.POST("/ai3d/upload", middleware.AuthMiddleware(), ai3dController.UploadImage) // 图片上传
	api.PUT("/ai3d/models/:id/status", middleware.AuthMiddleware(), ai3dController.UpdateModelStatus)
	api.DELETE("/ai3d/models/:id", middleware.AuthMiddleware(), ai3dController.DeleteModel)

	// 公开的API
	api.GET("/ai3d/models", ai3dController.GetAllModels) // 获取所有模型
	api.GET("/ai3d/models/:id", ai3dController.GetModel)
	api.GET("/ai3d/models/user/:user_id", ai3dController.GetUserModels)
	api.GET("/ai3d/models/search", ai3dController.SearchModels)
	api.GET("/ai3d/models/public", ai3dController.GetPublicModels)
	api.GET("/ai3d/models/:id/progress", ai3dController.GetModelProgress)
	api.GET("/ai3d/user/generation-count", middleware.AuthMiddleware(), ai3dController.GetUserGenerationCount)
}
