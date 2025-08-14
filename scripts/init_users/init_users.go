package main

import (
	"log"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	log.Println("开始初始化用户数据...")

	// 初始化数据库连接
	db.InitDB()

	// 生成加密密码
	password := "123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("密码加密失败:", err)
	}

	// 创建用户数据
	users := []models.User{
		{
			Username:             "user001",
			Password:             string(hashedPassword),
			Email:                "user001@example.com",
			Role:                 models.RoleUser,
			Nickname:             "普通用户001",
			Avatar:               "/static/source/defalt_head_imag/defalt_1.webp",
			Bio:                  "这是一个普通用户账户",
			Gender:               "other",
			Location:             "中国",
			Website:              "",
			WorksCount:           0,
			FollowersCount:       0,
			FollowingCount:       0,
			LikesCount:           0,
			DailyGenerationCount: 20,
			Status:               "active",
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		},
		{
			Username:             "vip001",
			Password:             string(hashedPassword),
			Email:                "vip001@example.com",
			Role:                 models.RoleVIP,
			Nickname:             "VIP用户001",
			Avatar:               "/static/source/defalt_head_imag/defalt_2.webp",
			Bio:                  "这是一个VIP用户账户",
			Gender:               "other",
			Location:             "中国",
			Website:              "",
			WorksCount:           0,
			FollowersCount:       0,
			FollowingCount:       0,
			LikesCount:           0,
			DailyGenerationCount: 500,
			Status:               "active",
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		},
		{
			Username:             "admin001",
			Password:             string(hashedPassword),
			Email:                "admin001@example.com",
			Role:                 models.RoleAdmin,
			Nickname:             "管理员001",
			Avatar:               "/static/source/defalt_head_imag/defalt_3.webp",
			Bio:                  "这是一个管理员账户",
			Gender:               "other",
			Location:             "中国",
			Website:              "",
			WorksCount:           0,
			FollowersCount:       0,
			FollowingCount:       0,
			LikesCount:           0,
			DailyGenerationCount: -1, // -1表示无限制
			Status:               "active",
			CreatedAt:            time.Now(),
			UpdatedAt:            time.Now(),
		},
	}

	// 插入用户数据
	for _, user := range users {
		result := db.DB.Create(&user)
		if result.Error != nil {
			log.Printf("创建用户 %s 失败: %v", user.Username, result.Error)
		} else {
			log.Printf("成功创建用户: %s (ID: %d)", user.Username, user.ID)
		}
	}

	log.Println("用户数据初始化完成！")
	log.Println("所有用户密码都是: 123456")
	log.Println("用户列表:")
	log.Println("1. 普通用户001 (user001) - 每日20次")
	log.Println("2. VIP用户001 (vip001) - 每日500次")
	log.Println("3. 管理员001 (admin001) - 无限制")
}
