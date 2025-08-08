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

	// 获取所有用户
	var users []models.User
	if err := db.DB.Find(&users).Error; err != nil {
		log.Fatal("获取用户失败:", err)
	}

	fmt.Printf("数据库中共有 %d 个用户\n\n", len(users))

	fmt.Println("用户列表:")
	for _, user := range users {
		fmt.Printf("  ID: %d, 用户名: %s, 昵称: %s, 角色: %s, 邮箱: %s\n",
			user.ID, user.Username, user.Nickname, user.Role, user.Email)
	}
}
