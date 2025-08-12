package db

import (
	"errors"
	"time"
	"word_go_plus_server/internal/models"

	"gorm.io/gorm"
)

// UserRepository 用户数据仓储接口
type UserRepository struct{}

// CreateUser 创建用户
func (r *UserRepository) CreateUser(user *models.User) error {
	return DB.Create(user).Error
}

// GetUserByID 根据ID获取用户
func (r *UserRepository) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (r *UserRepository) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := DB.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (r *UserRepository) UpdateUser(user *models.User) error {
	return DB.Save(user).Error
}

// UpdateUserGenerationCount 更新用户生成次数
func (r *UserRepository) UpdateUserGenerationCount(userID uint, count int) error {
	return DB.Model(&models.User{}).Where("id = ?", userID).Update("daily_generation_count", count).Error
}

// ResetUserDailyGenerationCount 重置用户每日生成次数
func (r *UserRepository) ResetUserDailyGenerationCount(userID uint, count int) error {
	now := time.Now()
	return DB.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"daily_generation_count": count,
		"last_reset_date":        now,
	}).Error
}

// GetAllUsers 获取所有用户
func (r *UserRepository) GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := DB.Find(&users).Error
	return users, err
}

// DeleteUser 删除用户
func (r *UserRepository) DeleteUser(id uint) error {
	return DB.Delete(&models.User{}, id).Error
}

// AI3DModelRepository AI3D模型数据仓储接口
type AI3DModelRepository struct{}

// CreateAI3DModel 创建AI3D模型
func (r *AI3DModelRepository) CreateAI3DModel(model *models.AI3DModel) error {
	return DB.Create(model).Error
}

// GetAI3DModelByID 根据ID获取AI3D模型
func (r *AI3DModelRepository) GetAI3DModelByID(id uint) (*models.AI3DModel, error) {
	var model models.AI3DModel
	err := DB.First(&model, id).Error
	if err != nil {
		return nil, err
	}
	return &model, nil
}

// GetAI3DModelsByUserID 根据用户ID获取AI3D模型列表
func (r *AI3DModelRepository) GetAI3DModelsByUserID(userID uint) ([]models.AI3DModel, error) {
	var models []models.AI3DModel
	err := DB.Where("user_id = ?", userID).Order("created_at desc").Find(&models).Error
	return models, err
}

// GetAI3DModelsByStatus 根据状态获取AI3D模型列表
func (r *AI3DModelRepository) GetAI3DModelsByStatus(status string) ([]models.AI3DModel, error) {
	var models []models.AI3DModel
	err := DB.Where("status = ?", status).Order("created_at desc").Find(&models).Error
	return models, err
}

// GetPublicAI3DModels 获取公开的AI3D模型列表
func (r *AI3DModelRepository) GetPublicAI3DModels(limit int) ([]models.AI3DModel, error) {
	var models []models.AI3DModel
	err := DB.Where("is_public = ? AND status = ?", true, "completed").
		Order("created_at desc").
		Limit(limit).
		Find(&models).Error
	return models, err
}

// SearchAI3DModels 搜索AI3D模型
func (r *AI3DModelRepository) SearchAI3DModels(query string, category string, limit int) ([]models.AI3DModel, error) {
	var models []models.AI3DModel
	db := DB.Where("is_public = ? AND status = ?", true, "completed")

	if query != "" {
		db = db.Where("title LIKE ? OR description LIKE ? OR tags LIKE ?",
			"%"+query+"%", "%"+query+"%", "%"+query+"%")
	}

	if category != "" {
		db = db.Where("category = ?", category)
	}

	err := db.Order("created_at desc").Limit(limit).Find(&models).Error
	return models, err
}

// UpdateAI3DModel 更新AI3D模型
func (r *AI3DModelRepository) UpdateAI3DModel(model *models.AI3DModel) error {
	return DB.Save(model).Error
}

// UpdateAI3DModelStatus 更新AI3D模型状态
func (r *AI3DModelRepository) UpdateAI3DModelStatus(id uint, status string) error {
	return DB.Model(&models.AI3DModel{}).Where("id = ?", id).Update("status", status).Error
}

// DeleteAI3DModel 删除AI3D模型
func (r *AI3DModelRepository) DeleteAI3DModel(id uint) error {
	return DB.Delete(&models.AI3DModel{}, id).Error
}

// AI3DGenerationLogRepository AI3D生成日志数据仓储接口
type AI3DGenerationLogRepository struct{}

// CreateAI3DGenerationLog 创建AI3D生成日志
func (r *AI3DGenerationLogRepository) CreateAI3DGenerationLog(log *models.AI3DGenerationLog) error {
	return DB.Create(log).Error
}

// GetAI3DGenerationLogsByModelID 根据模型ID获取生成日志
func (r *AI3DGenerationLogRepository) GetAI3DGenerationLogsByModelID(modelID uint) ([]models.AI3DGenerationLog, error) {
	var logs []models.AI3DGenerationLog
	err := DB.Where("model_id = ?", modelID).Order("created_at asc").Find(&logs).Error
	return logs, err
}

// UpdateAI3DGenerationLog 更新AI3D生成日志
func (r *AI3DGenerationLogRepository) UpdateAI3DGenerationLog(log *models.AI3DGenerationLog) error {
	return DB.Save(log).Error
}

// CollectionRepository 收藏数据仓储接口
type CollectionRepository struct{}

// CreateCollection 创建收藏
func (r *CollectionRepository) CreateCollection(collection *models.Collection) error {
	return DB.Create(collection).Error
}

// GetCollectionsByUserID 根据用户ID获取收藏列表
func (r *CollectionRepository) GetCollectionsByUserID(userID uint) ([]models.Collection, error) {
	var collections []models.Collection
	err := DB.Where("user_id = ?", userID).Order("created_at desc").Find(&collections).Error
	return collections, err
}

// CheckCollectionExists 检查收藏是否存在
func (r *CollectionRepository) CheckCollectionExists(userID uint, itemType string, itemID uint) (bool, error) {
	var count int64
	err := DB.Model(&models.Collection{}).
		Where("user_id = ? AND item_type = ? AND item_id = ?", userID, itemType, itemID).
		Count(&count).Error
	return count > 0, err
}

// DeleteCollection 删除收藏
func (r *CollectionRepository) DeleteCollection(userID uint, itemType string, itemID uint) error {
	return DB.Where("user_id = ? AND item_type = ? AND item_id = ?", userID, itemType, itemID).
		Delete(&models.Collection{}).Error
}

// UserFollowRepository 用户关注数据仓储接口
type UserFollowRepository struct{}

// CreateUserFollow 创建用户关注
func (r *UserFollowRepository) CreateUserFollow(follow *models.UserFollow) error {
	return DB.Create(follow).Error
}

// CheckFollowExists 检查关注关系是否存在
func (r *UserFollowRepository) CheckFollowExists(followerID, followingID uint) (bool, error) {
	var count int64
	err := DB.Model(&models.UserFollow{}).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Count(&count).Error
	return count > 0, err
}

// GetFollowers 获取用户的粉丝列表
func (r *UserFollowRepository) GetFollowers(userID uint) ([]models.User, error) {
	var users []models.User
	err := DB.Table("users").
		Joins("JOIN user_follows ON users.id = user_follows.follower_id").
		Where("user_follows.following_id = ?", userID).
		Find(&users).Error
	return users, err
}

// GetFollowing 获取用户关注的人列表
func (r *UserFollowRepository) GetFollowing(userID uint) ([]models.User, error) {
	var users []models.User
	err := DB.Table("users").
		Joins("JOIN user_follows ON users.id = user_follows.following_id").
		Where("user_follows.follower_id = ?", userID).
		Find(&users).Error
	return users, err
}

// DeleteUserFollow 删除用户关注
func (r *UserFollowRepository) DeleteUserFollow(followerID, followingID uint) error {
	return DB.Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&models.UserFollow{}).Error
}

// LogRepository 系统日志数据仓储接口
type LogRepository struct{}

// CreateLog 创建系统日志
func (r *LogRepository) CreateLog(log *models.Log) error {
	return DB.Create(log).Error
}

// GetLogsByUserID 根据用户ID获取日志列表
func (r *LogRepository) GetLogsByUserID(userID uint, limit int) ([]models.Log, error) {
	var logs []models.Log
	err := DB.Where("user_id = ?", userID).
		Order("created_at desc").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// GetLogsByAction 根据动作获取日志列表
func (r *LogRepository) GetLogsByAction(action string, limit int) ([]models.Log, error) {
	var logs []models.Log
	err := DB.Where("action = ?", action).
		Order("created_at desc").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

// 全局仓储实例
var (
	Users              = &UserRepository{}
	AI3DModels         = &AI3DModelRepository{}
	AI3DGenerationLogs = &AI3DGenerationLogRepository{}
	Collections        = &CollectionRepository{}
	UserFollows        = &UserFollowRepository{}
	Logs               = &LogRepository{}
)

// Transaction 事务执行函数
func Transaction(fn func(tx *gorm.DB) error) error {
	return DB.Transaction(fn)
}

// 业务逻辑方法

// GetUserWithStats 获取用户信息及其统计数据
func GetUserWithStats(userID uint) (*models.User, error) {
	var user models.User
	err := DB.First(&user, userID).Error
	if err != nil {
		return nil, err
	}

	// 统计AI3D模型数量
	var ai3dCount int64
	DB.Model(&models.AI3DModel{}).Where("user_id = ?", userID).Count(&ai3dCount)
	user.WorksCount = int(ai3dCount)

	// 统计粉丝数量
	var followersCount int64
	DB.Model(&models.UserFollow{}).Where("following_id = ?", userID).Count(&followersCount)
	user.FollowersCount = int(followersCount)

	// 统计关注数量
	var followingCount int64
	DB.Model(&models.UserFollow{}).Where("follower_id = ?", userID).Count(&followingCount)
	user.FollowingCount = int(followingCount)

	// 统计获赞数量
	var likesCount int64
	DB.Model(&models.AI3DModel{}).Where("user_id = ?", userID).Select("COALESCE(SUM(like_count), 0)").Scan(&likesCount)
	user.LikesCount = int(likesCount)

	// 保存更新后的统计数据
	DB.Save(&user)

	return &user, nil
}

// CheckUserGenerationLimit 检查用户生成次数限制
func CheckUserGenerationLimit(userID uint) (bool, int, error) {
	var user models.User
	err := DB.First(&user, userID).Error
	if err != nil {
		return false, 0, err
	}

	// 管理员和VIP用户无限制
	if user.Role == models.RoleAdmin || user.Role == models.RoleVIP {
		return true, -1, nil
	}

	// 检查是否需要重置每日次数
	now := time.Now()
	if user.LastResetDate == nil || !isSameDay(*user.LastResetDate, now) {
		// 重置每日次数
		user.DailyGenerationCount = 20
		user.LastResetDate = &now
		DB.Save(&user)
	}

	return user.DailyGenerationCount > 0, user.DailyGenerationCount, nil
}

// DecreaseUserGenerationCount 减少用户生成次数
func DecreaseUserGenerationCount(userID uint) error {
	var user models.User
	err := DB.First(&user, userID).Error
	if err != nil {
		return err
	}

	// 管理员和VIP用户不减少次数
	if user.Role == models.RoleAdmin || user.Role == models.RoleVIP {
		return nil
	}

	if user.DailyGenerationCount > 0 {
		user.DailyGenerationCount--
		return DB.Save(&user).Error
	}

	return errors.New("用户生成次数已用完")
}

// isSameDay 检查两个时间是否为同一天
func isSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.Date()
	y2, m2, d2 := t2.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
