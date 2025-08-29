package main

import (
	"log"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

func main() {
	log.Println("开始初始化AI3D模型数据...")

	// 初始化数据库连接
	db.InitDB()
 
	// 首先获取管理员用户ID
	var adminUser models.User
	result := db.DB.Where("username = ?", "admin001").First(&adminUser)
	if result.Error != nil {
		log.Fatal("找不到管理员用户，请先运行 init_users.go 创建用户")
	}

	log.Printf("找到管理员用户: %s (ID: %d)", adminUser.Username, adminUser.ID)

	// 创建AI3D模型数据 - 只包含有对应图片的模型
	ai3dModels := []models.AI3DModel{
		{
			UserID:         adminUser.ID,
			Title:          "Primary Ion Drive",
			Description:    "一个高科技离子推进器模型，具有未来科技感的设计",
			InputType:      "text",
			InputContent:   "设计一个未来科技感的离子推进器",
			ModelVersion:   "v2.0",
			PolygonCount:   "150k",
			GenerationType: "combined",
			OutputURL:      "/static/models/PrimaryIonDrive.glb",
			ThumbnailURL:   "/static/models/models_image/PrimaryIonDrive.png",
			Category:       "科技",
			Status:         "completed",
			GenerationTime: 45,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "科技,推进器,未来,离子",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			UserID:         adminUser.ID,
			Title:          "Simple Skinning",
			Description:    "一个简单的蒙皮动画模型，展示基础的骨骼动画效果",
			InputType:      "text",
			InputContent:   "创建一个简单的蒙皮动画模型",
			ModelVersion:   "v1.5",
			PolygonCount:   "50k",
			GenerationType: "separate",
			OutputURL:      "/static/models/SimpleSkinning.gltf",
			ThumbnailURL:   "/static/models/models_image/SimpleSkinning.png",
			Category:       "动画",
			Status:         "completed",
			GenerationTime: 30,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "动画,蒙皮,骨骼,简单",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			UserID:         adminUser.ID,
			Title:          "Sitting Box",
			Description:    "一个坐着的盒子角色，具有可爱的卡通风格",
			InputType:      "text",
			InputContent:   "设计一个可爱的坐着盒子角色",
			ModelVersion:   "v2.0",
			PolygonCount:   "150k",
			GenerationType: "combined",
			OutputURL:      "/static/models/SittingBox.glb",
			ThumbnailURL:   "/static/models/models_image/SittingBox.png",
			Category:       "角色",
			Status:         "completed",
			GenerationTime: 60,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "角色,盒子,可爱,卡通",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			UserID:         adminUser.ID,
			Title:          "Soldier",
			Description:    "一个士兵角色模型，具有军事风格的设计",
			InputType:      "text",
			InputContent:   "创建一个军事风格的士兵角色",
			ModelVersion:   "v2.5",
			PolygonCount:   "300k",
			GenerationType: "combined",
			OutputURL:      "/static/models/Soldier.glb",
			ThumbnailURL:   "/static/models/models_image/Soldier.png",
			Category:       "角色",
			Status:         "completed",
			GenerationTime: 90,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "角色,士兵,军事,战斗",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			UserID:         adminUser.ID,
			Title:          "Stork",
			Description:    "一只鹳鸟模型，具有自然的鸟类特征",
			InputType:      "text",
			InputContent:   "设计一只自然的鹳鸟模型",
			ModelVersion:   "v1.5",
			PolygonCount:   "50k",
			GenerationType: "separate",
			OutputURL:      "/static/models/Stork.glb",
			ThumbnailURL:   "/static/models/models_image/Stork.png",
			Category:       "动物",
			Status:         "completed",
			GenerationTime: 40,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "动物,鸟类,鹳鸟,自然",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
		{
			UserID:         adminUser.ID,
			Title:          "SU7 小迷你",
			Description:    "小米SU7汽车模型，具有现代电动汽车的设计风格",
			InputType:      "text",
			InputContent:   "创建一个现代电动汽车模型",
			ModelVersion:   "v2.5",
			PolygonCount:   "300k",
			GenerationType: "combined",
			OutputURL:      "/static/models/su7-xiaomini.glb",
			ThumbnailURL:   "/static/models/models_image/su7-xiaomini.png",
			Category:       "交通工具",
			Status:         "completed",
			GenerationTime: 120,
			ViewCount:      0,
			DownloadCount:  0,
			LikeCount:      0,
			CollectCount:   0,
			Tags:           "汽车,电动车,现代,小米",
			IsPublic:       true,
			CreatedAt:      time.Now(),
			UpdatedAt:      time.Now(),
		},
	}

	// 插入AI3D模型数据
	for _, model := range ai3dModels {
		result := db.DB.Create(&model)
		if result.Error != nil {
			log.Printf("创建模型 %s 失败: %v", model.Title, result.Error)
		} else {
			log.Printf("成功创建模型: %s (ID: %d)", model.Title, model.ID)
		}
	}

	log.Println("AI3D模型数据初始化完成！")
	log.Printf("共创建了 %d 个模型，归属于管理员: %s", len(ai3dModels), adminUser.Username)
	log.Println("模型列表:")
	for i, model := range ai3dModels {
		log.Printf("%d. %s - %s", i+1, model.Title, model.Category)
	}
}
