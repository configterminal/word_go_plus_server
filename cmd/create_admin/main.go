package main

import (
	"fmt"
	"log"
	"os"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/utils"
)

func main() {
	// 初始化数据库
	db.InitDBProduction()

	// 检查命令行参数
	if len(os.Args) < 4 {
		fmt.Println("用法: go run cmd/create_admin/main.go <username> <password> <email>")
		fmt.Println("示例: go run cmd/create_admin/main.go admin admin123 admin@example.com")
		os.Exit(1)
	}

	username := os.Args[1]
	password := os.Args[2]
	email := os.Args[3]

	// 检查用户名是否已存在
	var existingUser models.User
	if err := db.DB.Where("username = ?", username).First(&existingUser).Error; err == nil {
		fmt.Printf("错误: 用户名 '%s' 已存在\n", username)
		os.Exit(1)
	}

	// 检查邮箱是否已存在
	if err := db.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		fmt.Printf("错误: 邮箱 '%s' 已被注册\n", email)
		os.Exit(1)
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}

	// 创建管理员用户
	now := time.Now()
	admin := models.User{
		Username:             username,
		Password:             hashedPassword,
		Email:                email,
		Role:                 models.RoleAdmin,
		Nickname:             "系统管理员",
		Avatar:               "https://via.placeholder.com/80x80/FF6B6B/ffffff?text=Admin",
		Bio:                  "系统管理员，拥有所有权限",
		Gender:               "male",
		Location:             "系统",
		Website:              "",
		WorksCount:           0,
		FollowersCount:       0,
		FollowingCount:       0,
		LikesCount:           0,
		DailyGenerationCount: -1, // 管理员无限制
		LastResetDate:        &now,
		Status:               "active",
	}

	if err := db.DB.Create(&admin).Error; err != nil {
		log.Fatal("创建管理员失败:", err)
	}

	fmt.Printf("✅ 管理员账号创建成功！\n")
	fmt.Printf("用户名: %s\n", username)
	fmt.Printf("邮箱: %s\n", email)
	fmt.Printf("角色: %s\n", admin.Role)
	fmt.Printf("ID: %d\n", admin.ID)
	fmt.Printf("\n请妥善保管密码，建议首次登录后修改密码。\n")
} 