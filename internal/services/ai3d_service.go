package services

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

// AI3DService AI3D模型服务
type AI3DService struct{}

// NewAI3DService 创建新的AI3D服务
func NewAI3DService() *AI3DService {
	return &AI3DService{}
}

// CreateModel 创建AI3D模型
func (s *AI3DService) CreateModel(userID uint, req *CreateModelRequest) (*models.AI3DModel, error) {
	// 检查用户生成次数限制
	canGenerate, remainingCount, err := db.CheckUserGenerationLimit(userID)
	if err != nil {
		return nil, fmt.Errorf("检查生成次数失败: %v", err)
	}

	if !canGenerate {
		return nil, fmt.Errorf("生成次数不足，剩余次数: %d", remainingCount)
	}

	// 创建AI3D模型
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
		Status:         "pending",
		IsPublic:       req.IsPublic,
	}

	if err := db.AI3DModels.CreateAI3DModel(model); err != nil {
		return nil, fmt.Errorf("创建模型失败: %v", err)
	}

	// 减少用户生成次数
	if err := db.DecreaseUserGenerationCount(userID); err != nil {
		log.Printf("减少用户生成次数失败: %v", err)
	}

	// 创建生成日志
	generationLog := &models.AI3DGenerationLog{
		ModelID:  model.ID,
		UserID:   userID,
		Step:     "开始生成",
		Progress: 0,
		Message:  "模型生成已开始",
		Status:   "processing",
	}

	if err := db.AI3DGenerationLogs.CreateAI3DGenerationLog(generationLog); err != nil {
		log.Printf("创建生成日志失败: %v", err)
	}

	return model, nil
}

// GetModel 获取AI3D模型详情
func (s *AI3DService) GetModel(modelID uint) (*models.AI3DModel, error) {
	model, err := db.AI3DModels.GetAI3DModelByID(modelID)
	if err != nil {
		return nil, fmt.Errorf("模型不存在: %v", err)
	}

	// 增加查看次数
	model.ViewCount++
	if err := db.AI3DModels.UpdateAI3DModel(model); err != nil {
		log.Printf("更新模型查看次数失败: %v", err)
	}

	return model, nil
}

// GetUserModels 获取用户的AI3D模型列表
func (s *AI3DService) GetUserModels(userID uint) ([]models.AI3DModel, error) {
	models, err := db.AI3DModels.GetAI3DModelsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("获取模型列表失败: %v", err)
	}
	return models, nil
}

// ModelWithUser 包含用户信息的模型响应结构
type ModelWithUser struct {
	models.AI3DModel
	User *models.User `json:"User,omitempty"`
}

// SearchModels 搜索AI3D模型
func (s *AI3DService) SearchModels(query, category string, limit int) ([]models.AI3DModel, error) {
	models, err := db.AI3DModels.SearchAI3DModels(query, category, limit)
	if err != nil {
		return nil, fmt.Errorf("搜索失败: %v", err)
	}
	return models, nil
}

// SearchModelsAdvanced 高级搜索AI3D模型
func (s *AI3DService) SearchModelsAdvanced(searchParams map[string]string) ([]ModelWithUser, error) {
	var modelList []models.AI3DModel

	// 构建查询条件
	query := db.DB.Model(&models.AI3DModel{})

	// 根据主题搜索（在描述中搜索）
	if theme, exists := searchParams["theme"]; exists && theme != "" {
		query = query.Where("description LIKE ?", "%"+theme+"%")
	}

	// 根据用户ID搜索
	if userID, exists := searchParams["user_id"]; exists && userID != "" {
		if id, err := strconv.ParseUint(userID, 10, 32); err == nil {
			query = query.Where("user_id = ?", uint(id))
		}
	}

	// 根据日期搜索
	if date, exists := searchParams["date"]; exists && date != "" {
		query = query.Where("DATE(created_at) = ?", date)
	}

	// 执行查询
	if err := query.Find(&modelList).Error; err != nil {
		return nil, fmt.Errorf("高级搜索失败: %v", err)
	}

	// 转换为包含用户信息的响应结构
	var result []ModelWithUser
	for _, model := range modelList {
		user, err := db.Users.GetUserByID(model.UserID)
		if err != nil {
			log.Printf("查询用户 %d 失败: %v", model.UserID, err)
			// 即使查询用户失败，也返回模型信息
			result = append(result, ModelWithUser{
				AI3DModel: model,
				User:      nil,
			})
			continue
		}

		// 如果指定了用户名，检查是否匹配
		if username, exists := searchParams["username"]; exists && username != "" {
			if user.Username != username && user.Nickname != username {
				continue // 跳过不匹配的用户
			}
		}

		result = append(result, ModelWithUser{
			AI3DModel: model,
			User:      user,
		})
	}

	return result, nil
}

// GetAllModels 获取所有AI3D模型（包含用户信息）
func (s *AI3DService) GetAllModels() ([]ModelWithUser, error) {
	var modelList []models.AI3DModel
	if err := db.DB.Find(&modelList).Error; err != nil {
		return nil, fmt.Errorf("获取所有模型失败: %v", err)
	}

	// 转换为包含用户信息的响应结构
	var result []ModelWithUser
	for _, model := range modelList {
		user, err := db.Users.GetUserByID(model.UserID)
		if err != nil {
			log.Printf("查询用户 %d 失败: %v", model.UserID, err)
			// 即使查询用户失败，也返回模型信息
			result = append(result, ModelWithUser{
				AI3DModel: model,
				User:      nil,
			})
			continue
		}

		result = append(result, ModelWithUser{
			AI3DModel: model,
			User:      user,
		})
	}

	return result, nil
}

// GetPublicModels 获取公开的AI3D模型列表
func (s *AI3DService) GetPublicModels(limit int) ([]models.AI3DModel, error) {
	models, err := db.AI3DModels.GetPublicAI3DModels(limit)
	if err != nil {
		return nil, fmt.Errorf("获取公开模型失败: %v", err)
	}
	return models, nil
}

// UpdateModelStatus 更新模型状态
func (s *AI3DService) UpdateModelStatus(modelID uint, status string) error {
	err := db.AI3DModels.UpdateAI3DModelStatus(modelID, status)
	if err != nil {
		return fmt.Errorf("更新状态失败: %v", err)
	}
	return nil
}

// DeleteModel 删除AI3D模型
func (s *AI3DService) DeleteModel(modelID, userID uint) error {
	// 检查模型是否属于当前用户
	model, err := db.AI3DModels.GetAI3DModelByID(modelID)
	if err != nil {
		return fmt.Errorf("模型不存在: %v", err)
	}

	if model.UserID != userID {
		return fmt.Errorf("无权删除此模型")
	}

	err = db.AI3DModels.DeleteAI3DModel(modelID)
	if err != nil {
		return fmt.Errorf("删除模型失败: %v", err)
	}

	return nil
}

// GetModelProgress 获取模型生成进度
func (s *AI3DService) GetModelProgress(modelID uint) ([]models.AI3DGenerationLog, error) {
	logs, err := db.AI3DGenerationLogs.GetAI3DGenerationLogsByModelID(modelID)
	if err != nil {
		return nil, fmt.Errorf("获取进度失败: %v", err)
	}
	return logs, nil
}

// GetUserGenerationCount 获取用户生成次数
func (s *AI3DService) GetUserGenerationCount(userID uint) (bool, int, error) {
	canGenerate, remainingCount, err := db.CheckUserGenerationLimit(userID)
	if err != nil {
		return false, 0, fmt.Errorf("获取生成次数失败: %v", err)
	}
	return canGenerate, remainingCount, nil
}

// UpdateModel 更新模型信息
func (s *AI3DService) UpdateModel(modelID uint, model models.AI3DModel) error {
	if err := db.AI3DModels.UpdateAI3DModel(&model); err != nil {
		return fmt.Errorf("更新模型失败: %v", err)
	}
	return nil
}

// UpdateModelSuccess 更新模型成功状态
func (s *AI3DService) UpdateModelSuccess(modelID uint, outputURL, thumbnailURL string) error {
	model, err := db.AI3DModels.GetAI3DModelByID(modelID)
	if err != nil {
		return fmt.Errorf("查找模型失败: %v", err)
	}

	model.Status = "completed"
	model.OutputURL = outputURL
	model.ThumbnailURL = thumbnailURL
	model.GenerationTime = int(time.Now().Unix())

	if err := db.AI3DModels.UpdateAI3DModel(model); err != nil {
		return fmt.Errorf("更新模型状态失败: %v", err)
	}

	return nil
}

// CreateModelRequest 创建模型请求结构
type CreateModelRequest struct {
	Title          string `json:"title" binding:"required"`
	Description    string `json:"description"`
	InputType      string `json:"input_type" binding:"required"`
	InputContent   string `json:"input_content" binding:"required"`
	ModelVersion   string `json:"model_version"`
	PolygonCount   string `json:"polygon_count"`
	Category       string `json:"category"`
	GenerationType string `json:"generation_type"`
	Tags           string `json:"tags"`
	IsPublic       bool   `json:"is_public"`
}
