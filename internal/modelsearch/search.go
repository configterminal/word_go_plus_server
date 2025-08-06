package modelsearch

import (
    "time"
    "gorm.io/gorm"
    "word_go_plus_server/internal/models"
)

type SearchParams struct {
    Theme     string    // 主题/描述
    Username  string    // 用户名
    UserID    uint      // 用户ID
    Date      string    // 日期字符串 yyyy-mm-dd
}

// SearchModels 根据条件搜索模型
func SearchModels(db *gorm.DB, params SearchParams) ([]models.Model, error) {
    var modelsList []models.Model
    query := db.Model(&models.Model{})

    if params.Theme != "" {
        query = query.Where("theme LIKE ?", "%"+params.Theme+"%")
    }
    if params.UserID != 0 {
        query = query.Where("user_id = ?", params.UserID)
    }
    if params.Username != "" {
        // 先查用户ID
        var user models.User
        if err := db.Where("username = ?", params.Username).First(&user).Error; err == nil {
            query = query.Where("user_id = ?", user.ID)
        } else {
            // 用户不存在，直接返回空
            return []models.Model{}, nil
        }
    }
    if params.Date != "" {
        t, err := time.Parse("2006-01-02", params.Date)
        if err == nil {
            start := t
            end := t.Add(24 * time.Hour)
            query = query.Where("created_at >= ? AND created_at < ?", start, end)
        }
    }
    err := query.Order("created_at desc").Find(&modelsList).Error
    return modelsList, err
} 