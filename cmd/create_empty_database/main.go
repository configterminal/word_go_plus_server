package main

import (
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 直接连接数据库，创建表结构但不插入测试数据
	var err error
	db.DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	// 自动迁移表结构（不插入数据）
	err = db.DB.AutoMigrate(
		&models.User{},
		&models.Project{},
		&models.Model{},
		&models.Order{},
		&models.Log{},
		&models.Video{},
		&models.Comment{},
		&models.VideoLike{},
		&models.VideoCollection{},
		&models.Collection{},
		&models.UserFollow{},
		&models.Course{},
		&models.CourseEnrollment{},
		&models.CourseReview{},
		&models.AI3DModel{},
		&models.AI3DGenerationLog{},
	)
	if err != nil {
		log.Fatal("failed to migrate database: ", err)
	}
	
	log.Println("空数据库创建完成！")
	log.Println("所有表结构已创建，但没有任何测试数据。")
	log.Println("现在可以开始使用真实数据了。")
}
