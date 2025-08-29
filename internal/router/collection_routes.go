package router

import (
	"net/http"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/middleware"
	"word_go_plus_server/internal/models"

	"github.com/gin-gonic/gin"
)

// setupCollectionRoutes 设置收藏相关路由
func (rm *RouterManager) setupCollectionRoutes(api *gin.RouterGroup) {
	// 收藏相关API - 基础功能
	api.GET("/users/:id/collections", func(c *gin.Context) {
		userID := c.Param("id")
		var collections []models.Collection
		result := db.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&collections)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}
		c.JSON(http.StatusOK, collections)
	})

	api.POST("/collections", middleware.AuthMiddleware(), func(c *gin.Context) {
		var collection models.Collection
		if err := c.ShouldBindJSON(&collection); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result := db.DB.Create(&collection)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}

		c.JSON(http.StatusOK, collection)
	})

	api.DELETE("/collections/:id", middleware.AuthMiddleware(), func(c *gin.Context) {
		id := c.Param("id")
		result := db.DB.Delete(&models.Collection{}, id)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "收藏已取消"})
	})
}
