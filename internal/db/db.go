package db

import (
    "log"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "word_go_plus_server/internal/models"
    "time"
)

var DB *gorm.DB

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

    // 插入测试用户
    var count int64
    DB.Model(&models.User{}).Count(&count)
    if count == 0 {
        DB.Create(&models.User{Username: "alice", Password: "123456", Email: "alice@example.com", Role: "普通用户"})
        DB.Create(&models.User{Username: "bob", Password: "123456", Email: "bob@example.com", Role: "管理员"})
    }
    // 插入测试模型
    DB.Model(&models.Model{}).Count(&count)
    if count == 0 {
        themes := []string{"家具", "交通工具", "动物", "建筑", "电子产品", "植物", "人物", "饰品", "玩具", "工具"}
        descs := []string{"椅子", "跑车", "猫", "亭子", "办公桌", "小狗", "手机", "盆栽", "机器人", "项链", "飞机", "沙发", "电视", "树", "人偶", "手表", "自行车", "钢琴", "花瓶", "积木"}
        for i := 1; i <= 100; i++ {
            theme := themes[i%len(themes)]
            desc := descs[i%len(descs)]
            DB.Create(&models.Model{
                ProjectID: 1,
                UserID: uint((i%2)+1),
                Theme: theme,
                SourceType: "text",
                SourceContent: "虚拟描述 " + desc,
                ModelFormat: "glb",
                ModelURL: "/static/demo/model-" + desc + ".glb",
                Status: "已完成",
                CreatedAt: time.Now().Add(time.Duration(-i) * time.Hour),
            })
        }
    }
    
    // 插入测试视频数据
    DB.Model(&models.Video{}).Count(&count)
    if count == 0 {
        videos := []models.Video{
            {
                UserID: 1,
                Title: "【NaNa】超燃混剪：2024年度最佳动画片段合集",
                Description: "这是一个超燃的动画混剪视频，收录了2024年度最精彩的动画片段！\n包含作品：《进击的巨人》、《鬼灭之刃》、《咒术回战》等\n制作：NaNa动画工作室\nBGM：Various Artists",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                ThumbnailURL: "https://via.placeholder.com/1280x720",
                Duration: 180,
                Category: "动画",
                Tags: "动画,混剪,2024,精彩片段",
                ViewCount: 1234567,
                LikeCount: 123000,
                DislikeCount: 1200,
                CommentCount: 1234,
                Status: "active",
                CreatedAt: time.Now().Add(-24 * time.Hour),
            },
            {
                UserID: 1,
                Title: "【NaNa】2024年最值得期待的动画新番",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                ThumbnailURL: "https://via.placeholder.com/160x90",
                Duration: 754,
                Category: "动画",
                Tags: "动画,新番,2024,推荐",
                ViewCount: 456000,
                LikeCount: 45600,
                DislikeCount: 456,
                CommentCount: 567,
                Status: "active",
                CreatedAt: time.Now().Add(-48 * time.Hour),
            },
            {
                UserID: 1,
                Title: "【NaNa】经典动画OP合集",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                ThumbnailURL: "https://via.placeholder.com/160x90",
                Duration: 501,
                Category: "动画",
                Tags: "动画,OP,经典,音乐",
                ViewCount: 234000,
                LikeCount: 23400,
                DislikeCount: 234,
                CommentCount: 345,
                Status: "active",
                CreatedAt: time.Now().Add(-168 * time.Hour),
            },
            {
                UserID: 1,
                Title: "【NaNa】动画角色人气排行TOP10",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                ThumbnailURL: "https://via.placeholder.com/160x90",
                Duration: 942,
                Category: "动画",
                Tags: "动画,角色,排行,TOP10",
                ViewCount: 678000,
                LikeCount: 67800,
                DislikeCount: 678,
                CommentCount: 789,
                Status: "active",
                CreatedAt: time.Now().Add(-72 * time.Hour),
            },
            {
                UserID: 1,
                Title: "【NaNa】动画制作幕后花絮",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                ThumbnailURL: "https://via.placeholder.com/160x90",
                Duration: 375,
                Category: "动画",
                Tags: "动画,制作,幕后,花絮",
                ViewCount: 123000,
                LikeCount: 12300,
                DislikeCount: 123,
                CommentCount: 234,
                Status: "active",
                CreatedAt: time.Now().Add(-120 * time.Hour),
            },
        }
        
        for _, video := range videos {
            DB.Create(&video)
        }
    }
    
    // 插入测试课程数据
    DB.Model(&models.Course{}).Count(&count)
    if count == 0 {
        courses := []models.Course{
            {
                Title: "Python零基础入门到实战",
                Description: "从零开始学习Python编程，包含基础语法、面向对象、数据分析等实战项目",
                Category: "python",
                Instructor: "张老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 44400, // 12:20:00
                Price: 299.0,
                Students: 12345,
                Rating: 4.8,
                Status: "active",
                CreatedAt: time.Now().Add(-24 * time.Hour),
            },
            {
                Title: "Java企业级开发实战",
                Description: "深入学习Java企业级开发，包含Spring Boot、微服务架构等",
                Category: "java",
                Instructor: "李老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 55200, // 15:20:00
                Price: 399.0,
                Students: 9876,
                Rating: 4.9,
                Status: "active",
                CreatedAt: time.Now().Add(-48 * time.Hour),
            },
            {
                Title: "JavaScript高级编程",
                Description: "掌握JavaScript高级特性，包含ES6+、异步编程、框架开发等",
                Category: "javascript",
                Instructor: "王老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 31800, // 08:50:00
                Price: 199.0,
                Students: 15678,
                Rating: 4.7,
                Status: "active",
                CreatedAt: time.Now().Add(-72 * time.Hour),
            },
            {
                Title: "Docker容器化部署",
                Description: "学习Docker容器技术，掌握容器化部署和微服务架构",
                Category: "docker",
                Instructor: "陈老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 23400, // 06:30:00
                Price: 249.0,
                Students: 5432,
                Rating: 4.6,
                Status: "active",
                CreatedAt: time.Now().Add(-96 * time.Hour),
            },
            {
                Title: "机器学习算法实战",
                Description: "深入学习机器学习算法，包含监督学习、无监督学习等",
                Category: "ai",
                Instructor: "刘老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 72900, // 20:15:00
                Price: 499.0,
                Students: 8765,
                Rating: 4.9,
                Status: "active",
                CreatedAt: time.Now().Add(-120 * time.Hour),
            },
            {
                Title: "Android应用开发",
                Description: "从零开始学习Android应用开发，包含UI设计、数据存储等",
                Category: "android",
                Instructor: "赵老师",
                ThumbnailURL: "https://via.placeholder.com/300x180",
                VideoURL: "https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4",
                Duration: 65700, // 18:15:00
                Price: 349.0,
                Students: 6543,
                Rating: 4.5,
                Status: "active",
                CreatedAt: time.Now().Add(-144 * time.Hour),
            },
        }
        
        for _, course := range courses {
            DB.Create(&course)
        }
    }
} 