package models

import (
    "time"
)

type User struct {
    ID        uint      `gorm:"primaryKey"`
    Username  string    `gorm:"size:64;uniqueIndex"`
    Password  string    `gorm:"size:128"`
    Email     string    `gorm:"size:128"`
    Role      string    `gorm:"size:32"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Project struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      uint
    Name        string    `gorm:"size:128"`
    Description string
    CoverImage  string    `gorm:"size:256"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type Model struct {
    ID            uint      `gorm:"primaryKey"`
    ProjectID     uint
    UserID        uint
    Theme         string    `gorm:"size:64"` // 新增主题字段
    SourceType    string    `gorm:"size:16"`
    SourceContent string
    ModelFormat   string    `gorm:"size:16"`
    ModelURL      string    `gorm:"size:256"`
    PreviewURL    string    `gorm:"size:256"`
    Quality       string    `gorm:"size:16"`
    Status        string    `gorm:"size:16"`
    CreatedAt     time.Time
    UpdatedAt     time.Time
}

type Order struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint
    ModelID   uint
    OrderType string    `gorm:"size:16"`
    Amount    float64
    Status    string    `gorm:"size:16"`
    CreatedAt time.Time
}

type Log struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint
    Action    string    `gorm:"size:64"`
    Detail    string
    CreatedAt time.Time
}

// 视频相关模型
type Video struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      uint      // 上传者ID
    Title       string    `gorm:"size:256"`
    Description string
    VideoURL    string    `gorm:"size:512"`
    ThumbnailURL string   `gorm:"size:512"`
    Duration    int       // 视频时长（秒）
    Category    string    `gorm:"size:64"`
    Tags        string    `gorm:"size:512"`
    ViewCount   int       `gorm:"default:0"`
    LikeCount   int       `gorm:"default:0"`
    DislikeCount int      `gorm:"default:0"`
    CommentCount int      `gorm:"default:0"`
    Status      string    `gorm:"size:16;default:'active'"` // active, private, deleted
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type Comment struct {
    ID        uint      `gorm:"primaryKey"`
    VideoID   uint
    UserID    uint
    Content   string
    ParentID  *uint     // 父评论ID，用于回复功能
    LikeCount int       `gorm:"default:0"`
    Status    string    `gorm:"size:16;default:'active'"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

type VideoLike struct {
    ID        uint      `gorm:"primaryKey"`
    VideoID   uint
    UserID    uint
    Type      string    `gorm:"size:16"` // like, dislike
    CreatedAt time.Time
}

type VideoCollection struct {
    ID        uint      `gorm:"primaryKey"`
    VideoID   uint
    UserID    uint
    CreatedAt time.Time
}

type UserFollow struct {
    ID          uint      `gorm:"primaryKey"`
    FollowerID  uint      // 关注者ID
    FollowingID uint      // 被关注者ID
    CreatedAt   time.Time
}

// 学习相关模型
type Course struct {
    ID          uint      `gorm:"primaryKey"`
    Title       string    `gorm:"size:256"`
    Description string
    Category    string    `gorm:"size:64"`
    Instructor  string    `gorm:"size:128"`
    ThumbnailURL string   `gorm:"size:512"`
    VideoURL    string    `gorm:"size:512"`
    Duration    int       // 课程时长（秒）
    Price       float64   `gorm:"default:0"`
    Students    int       `gorm:"default:0"`
    Rating      float64   `gorm:"default:0"`
    Status      string    `gorm:"size:16;default:'active'"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type CourseEnrollment struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint
    CourseID  uint
    Progress  int       `gorm:"default:0"` // 学习进度（百分比）
    Status    string    `gorm:"size:16;default:'enrolled'"` // enrolled, completed, dropped
    CreatedAt time.Time
    UpdatedAt time.Time
}

type CourseReview struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint
    CourseID  uint
    Rating    int       // 评分 1-5
    Comment   string
    Status    string    `gorm:"size:16;default:'active'"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

// AI 3D相关模型
type AI3DModel struct {
    ID          uint      `gorm:"primaryKey"`
    UserID      uint
    Title       string    `gorm:"size:256"`
    Description string
    InputType   string    `gorm:"size:16"` // text, image
    InputContent string   // 文本描述或图片URL
    ModelVersion string   `gorm:"size:16"` // v1.5, v2.0, v2.5
    PolygonCount string   `gorm:"size:16"` // default, 50k, 150k, 300k
    GenerationType string `gorm:"size:16"` // combined, separate
    OutputURL   string    `gorm:"size:512"` // 生成的3D模型URL
    ThumbnailURL string   `gorm:"size:512"` // 缩略图URL
    Category    string    `gorm:"size:64"`
    Status      string    `gorm:"size:16;default:'processing'"` // processing, completed, failed
    GenerationTime int    // 生成耗时（秒）
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type AI3DGenerationLog struct {
    ID        uint      `gorm:"primaryKey"`
    ModelID   uint
    Step      string    `gorm:"size:64"` // 生成步骤
    Progress  int       // 进度百分比
    Message   string    // 步骤消息
    CreatedAt time.Time
} 