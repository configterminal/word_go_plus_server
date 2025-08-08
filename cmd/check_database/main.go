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
	// 直接连接数据库，不调用InitDB()避免插入测试数据
	var err error
	db.DB, err = gorm.Open(sqlite.Open("data.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}
	
	fmt.Println("=== 数据库状态检查 ===")
	
	// 检查各个表的记录数量
	tables := []struct {
		name  string
		model interface{}
	}{
		{"用户", &models.User{}},
		{"项目", &models.Project{}},
		{"模型", &models.Model{}},
		{"订单", &models.Order{}},
		{"日志", &models.Log{}},
		{"视频", &models.Video{}},
		{"评论", &models.Comment{}},
		{"视频点赞", &models.VideoLike{}},
		{"视频收藏", &models.VideoCollection{}},
		{"收藏", &models.Collection{}},
		{"用户关注", &models.UserFollow{}},
		{"课程", &models.Course{}},
		{"课程报名", &models.CourseEnrollment{}},
		{"课程评价", &models.CourseReview{}},
		{"AI3D模型", &models.AI3DModel{}},
		{"AI3D生成日志", &models.AI3DGenerationLog{}},
	}
	
	for _, table := range tables {
		var count int64
		if err := db.DB.Model(table.model).Count(&count).Error; err != nil {
			log.Printf("检查表 %s 失败: %v", table.name, err)
		} else {
			fmt.Printf("%s: %d 条记录\n", table.name, count)
		}
	}
	
	fmt.Println("=== 检查完成 ===")
}
