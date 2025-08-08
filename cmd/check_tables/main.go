package main

import (
	"fmt"
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 直接连接数据库
	var err error
	db.DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	fmt.Println("=== 数据库表结构检查 ===")

	// 检查各个表是否存在
	tables := []struct {
		name  string
		model interface{}
	}{
		{"users", &models.User{}},
		{"projects", &models.Project{}},
		{"models", &models.Model{}},
		{"orders", &models.Order{}},
		{"logs", &models.Log{}},
		{"videos", &models.Video{}},
		{"comments", &models.Comment{}},
		{"video_likes", &models.VideoLike{}},
		{"video_collections", &models.VideoCollection{}},
		{"collections", &models.Collection{}},
		{"user_follows", &models.UserFollow{}},
		{"courses", &models.Course{}},
		{"course_enrollments", &models.CourseEnrollment{}},
		{"course_reviews", &models.CourseReview{}},
		{"ai3d_models", &models.AI3DModel{}},
		{"ai3d_generation_logs", &models.AI3DGenerationLog{}},
	}

	allTablesExist := true

	for _, table := range tables {
		// 检查表是否存在
		if db.DB.Migrator().HasTable(table.model) {
			fmt.Printf("✅ %s 表存在\n", table.name)

			// 获取表的列信息
			columns, err := db.DB.Migrator().ColumnTypes(table.model)
			if err != nil {
				fmt.Printf("   ❌ 获取列信息失败: %v\n", err)
			} else {
				fmt.Printf("   列数: %d\n", len(columns))
				for _, col := range columns {
					fmt.Printf("   - %s (%s)\n", col.Name(), col.DatabaseTypeName())
				}
			}
		} else {
			fmt.Printf("❌ %s 表不存在\n", table.name)
			allTablesExist = false
		}
		fmt.Println()
	}

	if allTablesExist {
		fmt.Println("🎉 所有表结构都已正确建立！")
	} else {
		fmt.Println("⚠️  部分表结构缺失，需要重新创建。")
	}

	// 检查数据库文件大小
	var fileSize int64
	if err := db.DB.Raw("SELECT page_count * page_size as size FROM pragma_page_count(), pragma_page_size()").Scan(&fileSize).Error; err != nil {
		fmt.Printf("无法获取数据库文件大小: %v\n", err)
	} else {
		fmt.Printf("数据库文件大小: %d bytes\n", fileSize)
	}
}
