package main

import (
	"log"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/utils"
)

func main() {
	// 初始化数据库连接
	db.InitDBProduction()
	
	log.Println("开始创建管理员用户...")
	
	// 检查是否已存在管理员用户
	var count int64
	db.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&count)
	if count > 0 {
		log.Println("管理员用户已存在，跳过创建")
		return
	}
	
	// 创建管理员用户
	adminUser := models.User{
		Username:             "admin",
		Password:             "admin123",
		Email:                "admin@example.com",
		Role:                 models.RoleAdmin,
		Nickname:             "系统管理员",
		Avatar:               "https://via.placeholder.com/80x80/DC3545/ffffff?text=Admin",
		Bio:                  "系统管理员，负责管理整个平台的数据和用户",
		Gender:               "male",
		Location:             "系统管理中心",
		Website:              "https://admin.example.com",
		WorksCount:           0,
		FollowersCount:       0,
		FollowingCount:       0,
		LikesCount:           0,
		Status:               "active",
		DailyGenerationCount: -1, // 无限制
	}
	
	// 设置生日
	adminUser.Birthday = &time.Time{}
	*adminUser.Birthday = time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	
	// 设置最后重置日期
	adminUser.LastResetDate = &time.Time{}
	*adminUser.LastResetDate = time.Now().Truncate(24 * time.Hour)
	
	// 加密密码
	hashedPassword, err := utils.HashPassword(adminUser.Password)
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}
	adminUser.Password = hashedPassword
	
	// 保存到数据库
	result := db.DB.Create(&adminUser)
	if result.Error != nil {
		log.Fatal("创建管理员用户失败:", result.Error)
	}
	
	log.Println("管理员用户创建成功！")
	log.Printf("用户名: %s", adminUser.Username)
	log.Printf("密码: %s", "admin123")
	log.Printf("邮箱: %s", adminUser.Email)
	log.Printf("角色: %s", adminUser.Role)
	log.Println("请使用以上信息登录系统")
}
