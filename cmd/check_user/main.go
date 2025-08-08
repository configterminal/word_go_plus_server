package main

import (
	"fmt"
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

func main() {
	log.Println("查看用户ID为3的信息...")
	
	// 初始化数据库
	db.InitDBProduction()
	
	// 查看所有用户
	var users []models.User
	db.DB.Find(&users)
	
	fmt.Printf("所有用户列表:\n")
	for _, user := range users {
		fmt.Printf("ID: %d, 用户名: %s, 昵称: %s\n", user.ID, user.Username, user.Nickname)
	}
	
	// 特别查看用户ID为3的用户
	var user3 models.User
	if err := db.DB.First(&user3, 3).Error; err != nil {
		log.Printf("用户ID为3的用户不存在: %v", err)
		return
	}
	
	fmt.Printf("\n用户ID为3的详细信息:\n")
	fmt.Printf("ID: %d\n", user3.ID)
	fmt.Printf("用户名: %s\n", user3.Username)
	fmt.Printf("昵称: %s\n", user3.Nickname)
	fmt.Printf("邮箱: %s\n", user3.Email)
	fmt.Printf("角色: %s\n", user3.Role)
	fmt.Printf("个人简介: %s\n", user3.Bio)
	fmt.Printf("作品数量: %d\n", user3.WorksCount)
	
	// 检查该用户的作品数量
	var ai3dCount int64
	db.DB.Model(&models.AI3DModel{}).Where("user_id = ?", user3.ID).Count(&ai3dCount)
	
	var videoCount int64
	db.DB.Model(&models.Video{}).Where("user_id = ?", user3.ID).Count(&videoCount)
	
	var modelCount int64
	db.DB.Model(&models.Model{}).Where("user_id = ?", user3.ID).Count(&modelCount)
	
	fmt.Printf("当前作品统计:\n")
	fmt.Printf("  AI3D模型: %d\n", ai3dCount)
	fmt.Printf("  视频: %d\n", videoCount)
	fmt.Printf("  普通模型: %d\n", modelCount)
	fmt.Printf("  总计: %d\n", ai3dCount+videoCount+modelCount)
}
