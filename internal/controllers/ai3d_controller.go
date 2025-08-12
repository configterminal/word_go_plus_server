package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"word_go_plus_server/internal/services"

	"github.com/gin-gonic/gin"
)

// AI3DController AI3D模型控制器
type AI3DController struct {
	ai3dService *services.AI3DService
}

// NewAI3DController 创建新的AI3D控制器
func NewAI3DController() *AI3DController {
	return &AI3DController{
		ai3dService: services.NewAI3DService(),
	}
}

// CreateModel 创建AI3D模型
func (c *AI3DController) CreateModel(ctx *gin.Context) {
	var req services.CreateModelRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 从上下文获取用户ID（假设通过中间件设置）
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 通过Service层创建模型
	model, err := c.ai3dService.CreateModel(userID.(uint), &req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "模型创建成功",
		"data": gin.H{
			"model_id": model.ID,
			"status":   model.Status,
		},
	})
}

// GetModel 获取AI3D模型详情
func (c *AI3DController) GetModel(ctx *gin.Context) {
	modelIDStr := ctx.Param("id")
	modelID, err := strconv.ParseUint(modelIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的模型ID",
		})
		return
	}

	model, err := c.ai3dService.GetModel(uint(modelID))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": model,
	})
}

// GetUserModels 获取用户的AI3D模型列表
func (c *AI3DController) GetUserModels(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的用户ID",
		})
		return
	}

	models, err := c.ai3dService.GetUserModels(uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models,
	})
}

// SearchModels 搜索AI3D模型
func (c *AI3DController) SearchModels(ctx *gin.Context) {
	// 获取查询参数
	query := ctx.Query("q")
	category := ctx.Query("category")
	limitStr := ctx.DefaultQuery("limit", "20")
	theme := ctx.Query("theme")
	username := ctx.Query("username")
	userID := ctx.Query("user_id")
	date := ctx.Query("date")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	// 如果有新的搜索参数，使用高级搜索
	if theme != "" || username != "" || userID != "" || date != "" {
		searchParams := map[string]string{}
		if theme != "" {
			searchParams["theme"] = theme
		}
		if username != "" {
			searchParams["username"] = username
		}
		if userID != "" {
			searchParams["user_id"] = userID
		}
		if date != "" {
			searchParams["date"] = date
		}

		models, err := c.ai3dService.SearchModelsAdvanced(searchParams)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"code":    1,
				"message": err.Error(),
			})
			return
		}

		ctx.JSON(http.StatusOK, models)
		return
	}

	// 使用原有的搜索逻辑
	models, err := c.ai3dService.SearchModels(query, category, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models,
	})
}

// GetPublicModels 获取公开的AI3D模型列表
func (c *AI3DController) GetPublicModels(ctx *gin.Context) {
	limitStr := ctx.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	models, err := c.ai3dService.GetPublicModels(limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models,
	})
}

// UpdateModelStatus 更新模型状态
func (c *AI3DController) UpdateModelStatus(ctx *gin.Context) {
	modelIDStr := ctx.Param("id")
	modelID, err := strconv.ParseUint(modelIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的模型ID",
		})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	err = c.ai3dService.UpdateModelStatus(uint(modelID), req.Status)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "状态更新成功",
	})
}

// DeleteModel 删除AI3D模型
func (c *AI3DController) DeleteModel(ctx *gin.Context) {
	modelIDStr := ctx.Param("id")
	modelID, err := strconv.ParseUint(modelIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的模型ID",
		})
		return
	}

	// 从上下文获取用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	err = c.ai3dService.DeleteModel(uint(modelID), userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "模型删除成功",
	})
}

// GetModelProgress 获取模型生成进度
func (c *AI3DController) GetModelProgress(ctx *gin.Context) {
	modelIDStr := ctx.Param("id")
	modelID, err := strconv.ParseUint(modelIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的模型ID",
		})
		return
	}

	logs, err := c.ai3dService.GetModelProgress(uint(modelID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": logs,
	})
}

// GetAllModels 获取所有AI3D模型
func (c *AI3DController) GetAllModels(ctx *gin.Context) {
	models, err := c.ai3dService.GetAllModels()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, models)
}

// GetUserGenerationCount 获取用户生成次数
func (c *AI3DController) GetUserGenerationCount(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	canGenerate, remainingCount, err := c.ai3dService.GetUserGenerationCount(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"can_generate":    canGenerate,
			"remaining_count": remainingCount,
		},
	})
}

// UploadImage 上传图片
func (c *AI3DController) UploadImage(ctx *gin.Context) {
	// 从上下文获取用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 获取上传的文件
	file, err := ctx.FormFile("image")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "获取上传文件失败: " + err.Error(),
		})
		return
	}

	// 检查文件类型
	if !strings.HasPrefix(file.Header.Get("Content-Type"), "image/") {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "只支持图片文件",
		})
		return
	}

	// 检查文件大小 (10MB)
	if file.Size > 10*1024*1024 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "文件大小不能超过10MB",
		})
		return
	}

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("ai3d_%d_%s%s", userID.(uint), time.Now().Format("20060102150405"), ext)

	// 确保上传目录存在
	uploadDir := "./static/uploads/images"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建上传目录失败",
		})
		return
	}

	// 保存文件
	filepath := filepath.Join(uploadDir, filename)
	if err := ctx.SaveUploadedFile(file, filepath); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "保存文件失败: " + err.Error(),
		})
		return
	}

	// 返回文件URL
	fileURL := fmt.Sprintf("/static/uploads/images/%s", filename)
	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "图片上传成功",
		"data": gin.H{
			"url":      fileURL,
			"filename": filename,
		},
	})
}
