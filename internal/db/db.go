package db

import (
	"log"
	"word_go_plus_server/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 初始化数据库（包含测试数据，仅用于开发环境）
func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	// 自动迁移表结构
	err = DB.AutoMigrate(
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

	log.Println("数据库初始化完成 - 表结构已迁移，无测试数据")
}

// InitDBProduction 生产环境数据库初始化（仅表结构迁移，无测试数据）
func InitDBProduction() {
	var err error
	DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	// 自动迁移表结构
	err = DB.AutoMigrate(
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

	log.Println("生产环境数据库初始化完成 - 仅表结构迁移")
}
