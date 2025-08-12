package db

import (
	"log"
	"word_go_plus_server/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 初始化数据库
func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	// 自动迁移表结构 - 只包含核心模型
	err = DB.AutoMigrate(
		&models.User{},
		&models.AI3DModel{},
		&models.AI3DGenerationLog{},
		&models.Collection{},
		&models.UserFollow{},
		&models.Log{},
	)
	if err != nil {
		log.Fatal("failed to migrate database: ", err)
	}

	log.Println("数据库初始化完成 - 核心表结构已迁移")
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	return DB
}
