package main

import (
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
	
	log.Println("开始清空数据库...")
	
	// 按照依赖关系顺序删除数据（先删除依赖表，再删除主表）
	
	// 1. 删除AI3D生成日志
	log.Println("删除AI3D生成日志...")
	if err := db.DB.Where("1 = 1").Delete(&models.AI3DGenerationLog{}).Error; err != nil {
		log.Printf("删除AI3D生成日志失败: %v", err)
	} else {
		log.Println("AI3D生成日志删除完成")
	}
	
	// 2. 删除AI3D模型
	log.Println("删除AI3D模型...")
	if err := db.DB.Where("1 = 1").Delete(&models.AI3DModel{}).Error; err != nil {
		log.Printf("删除AI3D模型失败: %v", err)
	} else {
		log.Println("AI3D模型删除完成")
	}
	
	// 3. 删除课程评价
	log.Println("删除课程评价...")
	if err := db.DB.Where("1 = 1").Delete(&models.CourseReview{}).Error; err != nil {
		log.Printf("删除课程评价失败: %v", err)
	} else {
		log.Println("课程评价删除完成")
	}
	
	// 4. 删除课程报名
	log.Println("删除课程报名...")
	if err := db.DB.Where("1 = 1").Delete(&models.CourseEnrollment{}).Error; err != nil {
		log.Printf("删除课程报名失败: %v", err)
	} else {
		log.Println("课程报名删除完成")
	}
	
	// 5. 删除课程
	log.Println("删除课程...")
	if err := db.DB.Where("1 = 1").Delete(&models.Course{}).Error; err != nil {
		log.Printf("删除课程失败: %v", err)
	} else {
		log.Println("课程删除完成")
	}
	
	// 6. 删除用户关注关系
	log.Println("删除用户关注关系...")
	if err := db.DB.Where("1 = 1").Delete(&models.UserFollow{}).Error; err != nil {
		log.Printf("删除用户关注关系失败: %v", err)
	} else {
		log.Println("用户关注关系删除完成")
	}
	
	// 7. 删除收藏
	log.Println("删除收藏...")
	if err := db.DB.Where("1 = 1").Delete(&models.Collection{}).Error; err != nil {
		log.Printf("删除收藏失败: %v", err)
	} else {
		log.Println("收藏删除完成")
	}
	
	// 8. 删除视频收藏
	log.Println("删除视频收藏...")
	if err := db.DB.Where("1 = 1").Delete(&models.VideoCollection{}).Error; err != nil {
		log.Printf("删除视频收藏失败: %v", err)
	} else {
		log.Println("视频收藏删除完成")
	}
	
	// 9. 删除视频点赞
	log.Println("删除视频点赞...")
	if err := db.DB.Where("1 = 1").Delete(&models.VideoLike{}).Error; err != nil {
		log.Printf("删除视频点赞失败: %v", err)
	} else {
		log.Println("视频点赞删除完成")
	}
	
	// 10. 删除评论
	log.Println("删除评论...")
	if err := db.DB.Where("1 = 1").Delete(&models.Comment{}).Error; err != nil {
		log.Printf("删除评论失败: %v", err)
	} else {
		log.Println("评论删除完成")
	}
	
	// 11. 删除视频
	log.Println("删除视频...")
	if err := db.DB.Where("1 = 1").Delete(&models.Video{}).Error; err != nil {
		log.Printf("删除视频失败: %v", err)
	} else {
		log.Println("视频删除完成")
	}
	
	// 12. 删除日志
	log.Println("删除日志...")
	if err := db.DB.Where("1 = 1").Delete(&models.Log{}).Error; err != nil {
		log.Printf("删除日志失败: %v", err)
	} else {
		log.Println("日志删除完成")
	}
	
	// 13. 删除订单
	log.Println("删除订单...")
	if err := db.DB.Where("1 = 1").Delete(&models.Order{}).Error; err != nil {
		log.Printf("删除订单失败: %v", err)
	} else {
		log.Println("订单删除完成")
	}
	
	// 14. 删除模型
	log.Println("删除模型...")
	if err := db.DB.Where("1 = 1").Delete(&models.Model{}).Error; err != nil {
		log.Printf("删除模型失败: %v", err)
	} else {
		log.Println("模型删除完成")
	}
	
	// 15. 删除项目
	log.Println("删除项目...")
	if err := db.DB.Where("1 = 1").Delete(&models.Project{}).Error; err != nil {
		log.Printf("删除项目失败: %v", err)
	} else {
		log.Println("项目删除完成")
	}
	
	// 16. 最后删除用户
	log.Println("删除用户...")
	if err := db.DB.Where("1 = 1").Delete(&models.User{}).Error; err != nil {
		log.Printf("删除用户失败: %v", err)
	} else {
		log.Println("用户删除完成")
	}
	
	log.Println("数据库清空完成！")
	
	// 重置自增ID
	log.Println("重置自增ID...")
	tables := []string{
		"users", "projects", "models", "orders", "logs", 
		"videos", "comments", "video_likes", "video_collections", 
		"collections", "user_follows", "courses", "course_enrollments", 
		"course_reviews", "ai3d_models", "ai3d_generation_logs",
	}
	
	for _, table := range tables {
		if err := db.DB.Exec("DELETE FROM sqlite_sequence WHERE name = ?", table).Error; err != nil {
			log.Printf("重置表 %s 的自增ID失败: %v", table, err)
		} else {
			log.Printf("表 %s 的自增ID已重置", table)
		}
	}
	
	log.Println("数据库清空和重置完成！")
}
