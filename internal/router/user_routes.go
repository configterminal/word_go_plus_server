package router

import (
	"net/http"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"github.com/gin-gonic/gin"
)

// setupUserRoutes 设置用户相关路由
func (rm *RouterManager) setupUserRoutes(api *gin.RouterGroup) {
	// 用户相关API - 基础功能
	api.GET("/users/:id", func(c *gin.Context) {
		userID := c.Param("id")
		var user models.User
		if err := db.DB.First(&user, userID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
			return
		}
		user.Password = ""
		c.JSON(http.StatusOK, user)
	})

	// 获取用户AI3D作品
	api.GET("/users/:id/ai3d-works", func(c *gin.Context) {
		userID := c.Param("id")
		var ai3dModels []models.AI3DModel
		result := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&ai3dModels)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    1,
				"message": "获取AI 3D作品失败: " + result.Error.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code":  0,
			"works": ai3dModels,
		})
	})
}
