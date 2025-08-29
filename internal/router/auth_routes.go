package router

import (
	"word_go_plus_server/internal/auth"
	"word_go_plus_server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// setupAuthRoutes 设置认证相关路由
func (rm *RouterManager) setupAuthRoutes(api *gin.RouterGroup) {
	authHandler := auth.NewAuthHandler()

	// 认证相关API
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/auth/me", middleware.AuthMiddleware(), authHandler.GetCurrentUser)
	api.PUT("/auth/profile", middleware.AuthMiddleware(), authHandler.UpdateProfile)
	api.PUT("/auth/password", middleware.AuthMiddleware(), authHandler.ChangePassword)
	api.GET("/auth/users/:id", authHandler.GetUserByID)
}
