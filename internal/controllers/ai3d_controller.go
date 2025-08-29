package controllers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"word_go_plus_server/internal/llm"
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
	log.Printf("🔵 [AI3D] 开始创建模型...")

	var req services.CreateModelRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ [AI3D] 请求参数绑定失败: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	log.Printf("📝 [AI3D] 请求参数: %+v", req)

	// 从上下文获取用户ID（假设通过中间件设置）
	userID, exists := ctx.Get("user_id")
	if !exists {
		log.Printf("❌ [AI3D] 用户未登录")
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	log.Printf("👤 [AI3D] 用户ID: %v", userID)

	// 通过Service层创建模型
	model, err := c.ai3dService.CreateModel(userID.(uint), &req)
	if err != nil {
		log.Printf("❌ [AI3D] 创建模型失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": err.Error(),
		})
		return
	}

	log.Printf("✅ [AI3D] 模型创建成功，ID: %d, 状态: %s", model.ID, model.Status)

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
	log.Printf("🖼️ [AI3D] 开始上传图片...")

	// 从上下文获取用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		log.Printf("❌ [AI3D] 图片上传失败：用户未登录")
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	log.Printf("👤 [AI3D] 图片上传用户ID: %v", userID)

	// 获取上传的文件
	file, err := ctx.FormFile("image")
	if err != nil {
		log.Printf("❌ [AI3D] 获取上传文件失败: %v", err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "获取上传文件失败: " + err.Error(),
		})
		return
	}

	log.Printf("📁 [AI3D] 上传文件信息: 文件名=%s, 大小=%d bytes, 类型=%s",
		file.Filename, file.Size, file.Header.Get("Content-Type"))

	// 检查文件类型
	if !strings.HasPrefix(file.Header.Get("Content-Type"), "image/") {
		log.Printf("❌ [AI3D] 文件类型不支持: %s", file.Header.Get("Content-Type"))
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "只支持图片文件",
		})
		return
	}

	// 检查文件大小 (10MB)
	if file.Size > 10*1024*1024 {
		log.Printf("❌ [AI3D] 文件大小超限: %d bytes", file.Size)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "文件大小不能超过10MB",
		})
		return
	}

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("ai3d_%d_%s%s", userID.(uint), time.Now().Format("20060102150405"), ext)
	log.Printf("🏷️ [AI3D] 生成文件名: %s", filename)

	// 确保上传目录存在
	uploadDir := "./static/uploads/images"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Printf("❌ [AI3D] 创建上传目录失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建上传目录失败",
		})
		return
	}

	// 保存文件
	filepath := filepath.Join(uploadDir, filename)
	if err := ctx.SaveUploadedFile(file, filepath); err != nil {
		log.Printf("❌ [AI3D] 保存文件失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "保存文件失败: " + err.Error(),
		})
		return
	}

	// 返回文件URL
	fileURL := fmt.Sprintf("/static/uploads/images/%s", filename)
	log.Printf("✅ [AI3D] 图片上传成功: %s", fileURL)

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "图片上传成功",
		"data": gin.H{
			"url":      fileURL,
			"filename": filename,
		},
	})
}

// GenerateModel 触发模型生成
func (c *AI3DController) GenerateModel(ctx *gin.Context) {
	log.Printf("🚀 [AI3D] 开始触发模型生成...")

	modelIDStr := ctx.Param("id")
	modelID, err := strconv.ParseUint(modelIDStr, 10, 32)
	if err != nil {
		log.Printf("❌ [AI3D] 无效的模型ID: %s, 错误: %v", modelIDStr, err)
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的模型ID",
		})
		return
	}

	log.Printf("🆔 [AI3D] 模型ID: %d", modelID)

	// 获取模型信息
	model, err := c.ai3dService.GetModel(uint(modelID))
	if err != nil {
		log.Printf("❌ [AI3D] 获取模型失败: %v", err)
		ctx.JSON(http.StatusNotFound, gin.H{"error": "模型不存在"})
		return
	}

	log.Printf("📋 [AI3D] 模型信息: ID=%d, 标题=%s, 输入类型=%s, 状态=%s",
		model.ID, model.Title, model.InputType, model.Status)

	// 检查模型状态
	if model.Status != "pending" && model.Status != "failed" {
		log.Printf("❌ [AI3D] 模型状态不允许重新生成: %s", model.Status)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "模型状态不允许重新生成"})
		return
	}

	// 更新状态为生成中
	log.Printf("🔄 [AI3D] 更新模型状态为 generating...")
	model.Status = "generating"
	model.UpdatedAt = time.Now()
	c.ai3dService.UpdateModelStatus(uint(modelID), model.Status)

	// 创建LLM服务实例
	log.Printf("🔧 [AI3D] 创建LLM服务实例...")
	llmService := services.NewLLMService()

	// 根据输入类型调用相应的LLM接口
	var llmResponse *llm.ModelGenerationResponse
	var errLLM error

	if model.InputType == "text" {
		log.Printf("📝 [AI3D] 调用文本转模型，提示词: %s", model.InputContent)
		// 调用文本转模型
		llmResponse, errLLM = llmService.TextToModel(llm.ProviderHunyuan, &llm.TextToModelRequest{
			Prompt: model.InputContent,
			AdditionalParams: map[string]interface{}{
				"model_version": model.ModelVersion,
				"polygon_count": model.PolygonCount,
				"style":         model.Category, // 使用category作为style
				"category":      model.Category,
			},
		})
	} else if model.InputType == "image" {
		log.Printf("🖼️ [AI3D] 调用图片转模型，图片URL: %s", model.InputContent)
		log.Printf("📋 [AI3D] 图片描述: %s", model.Description)
		log.Printf("⚙️ [AI3D] 模型参数: 版本=%s, 面数=%s, 分类=%s",
			model.ModelVersion, model.PolygonCount, model.Category)

		// 调用图片转模型
		llmResponse, errLLM = llmService.ImageToModel(llm.ProviderHunyuan, &llm.ImageToModelRequest{
			ImageURL:    model.InputContent, // 使用ImageURL字段，存储的是图片路径
			Description: model.Description,
			AdditionalParams: map[string]interface{}{
				"model_version": model.ModelVersion,
				"polygon_count": model.PolygonCount,
				"style":         model.Category, // 使用category作为style
				"category":      model.Category,
			},
		})
	} else {
		log.Printf("❌ [AI3D] 不支持的输入类型: %s", model.InputType)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "不支持的输入类型"})
		return
	}

	if errLLM != nil {
		log.Printf("❌ [AI3D] LLM调用失败: %v", errLLM)
		// 更新状态为失败
		model.Status = "failed"
		// 注意：AI3DModel结构中没有ErrorMessage字段，我们需要添加一个临时字段或者使用其他方式
		// 这里暂时跳过错误消息的保存
		model.UpdatedAt = time.Now()
		c.ai3dService.UpdateModelStatus(uint(modelID), model.Status)

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "模型生成失败: " + errLLM.Error()})
		return
	}

	log.Printf("✅ [AI3D] LLM调用成功，响应: %+v", llmResponse)

	// 更新模型状态和结果
	log.Printf("💾 [AI3D] 更新模型状态和结果...")
	model.Status = "completed"
	model.OutputURL = llmResponse.ModelData // 使用ModelData字段
	// 注意：AI3DModel结构中没有这些字段，我们需要根据实际结构进行调整
	// model.OutputFormat = llmResponse.ModelFormat
	// model.OutputSize = llmResponse.FileSize
	model.GenerationTime = int(time.Since(model.CreatedAt).Seconds()) // 转换为int类型
	model.UpdatedAt = time.Now()

	log.Printf("📊 [AI3D] 模型结果: 状态=%s, 输出URL=%s, 生成时间=%d秒",
		model.Status, model.OutputURL, model.GenerationTime)

	// 保存到数据库
	log.Printf("💾 [AI3D] 保存模型到数据库...")
	c.ai3dService.UpdateModel(uint(modelID), *model)

	log.Printf("🎉 [AI3D] 模型生成完成！")

	// 返回成功结果
	ctx.JSON(http.StatusOK, gin.H{
		"message": "模型生成成功",
		"model": gin.H{
			"id":              model.ID,
			"status":          model.Status,
			"output_url":      model.OutputURL,
			"generation_time": model.GenerationTime,
		},
	})
}
