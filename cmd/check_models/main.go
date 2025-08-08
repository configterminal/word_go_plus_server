package main

import (
	"fmt"
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

func main() {
	// 初始化数据库
	db.InitDBProduction()
	
	// 统计模型总数
	var totalCount int64
	if err := db.DB.Model(&models.Model{}).Count(&totalCount).Error; err != nil {
		log.Fatal("统计模型失败:", err)
	}
	
	fmt.Printf("数据库中共有 %d 个模型\n\n", totalCount)
	
	// 按用户统计
	var userStats []struct {
		UserID   uint   `json:"user_id"`
		Username string `json:"username"`
		Count    int64  `json:"count"`
	}
	
	if err := db.DB.Table("models").
		Select("models.user_id, users.username, count(*) as count").
		Joins("left join users on models.user_id = users.id").
		Group("models.user_id, users.username").
		Scan(&userStats).Error; err != nil {
		log.Fatal("统计用户模型失败:", err)
	}
	
	fmt.Println("按用户统计:")
	for _, stat := range userStats {
		fmt.Printf("  用户 %s (ID: %d): %d 个模型\n", stat.Username, stat.UserID, stat.Count)
	}
	
	// 按主题统计
	var themeStats []struct {
		Theme string `json:"theme"`
		Count int64  `json:"count"`
	}
	
	if err := db.DB.Model(&models.Model{}).
		Select("theme, count(*) as count").
		Group("theme").
		Order("count desc").
		Scan(&themeStats).Error; err != nil {
		log.Fatal("统计主题失败:", err)
	}
	
	fmt.Println("\n按主题统计:")
	for _, stat := range themeStats {
		fmt.Printf("  %s: %d 个模型\n", stat.Theme, stat.Count)
	}
	
	// 按状态统计
	var statusStats []struct {
		Status string `json:"status"`
		Count  int64  `json:"count"`
	}
	
	if err := db.DB.Model(&models.Model{}).
		Select("status, count(*) as count").
		Group("status").
		Scan(&statusStats).Error; err != nil {
		log.Fatal("统计状态失败:", err)
	}
	
	fmt.Println("\n按状态统计:")
	for _, stat := range statusStats {
		fmt.Printf("  %s: %d 个模型\n", stat.Status, stat.Count)
	}
	
	// 显示最新的几个模型
	var recentModels []models.Model
	if err := db.DB.Order("created_at desc").Limit(5).Find(&recentModels).Error; err != nil {
		log.Fatal("获取最新模型失败:", err)
	}
	
	fmt.Println("\n最新导入的5个模型:")
	for _, model := range recentModels {
		fmt.Printf("  ID: %d, 主题: %s, 文件: %s, 创建时间: %s\n", 
			model.ID, model.Theme, model.ModelURL, model.CreatedAt.Format("2006-01-02 15:04:05"))
	}
} 