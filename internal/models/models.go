package models

import (
    "time"
)

// 用户角色常量
const (
    RoleAdmin = "admin"  // 管理员
    RoleVIP   = "vip"    // VIP用户
    RoleUser  = "user"   // 普通用户
)

// 用户角色配置
var RoleConfig = map[string]struct {
    Name           string
    DailyLimit     int  // 每日生成次数限制，-1表示无限制
    ShowCount      bool // 是否显示次数
}{
    RoleAdmin: {
        Name:       "管理员",
        DailyLimit: -1,  // 无限制
        ShowCount:  false,
    },
    RoleVIP: {
        Name:       "VIP用户",
        DailyLimit: -1,  // 无限制
        ShowCount:  false,
    },
    RoleUser: {
        Name:       "普通用户",
        DailyLimit: 20,  // 每日20次
        ShowCount:  true,
    },
}

type User struct {
    ID        uint      `gorm:"primaryKey"`
    Username  string    `gorm:"size:64;uniqueIndex"`
    Password  string    `gorm:"size:128"`
    Email     string    `gorm:"size:128"`
    Role      string    `gorm:"size:32;default:'user'"`
    
    // 个人资料扩展字段
    Nickname  string    `gorm:"size:64"`                    // 昵称
    Avatar    string    `gorm:"size:512"`                   // 头像URL
    Bio       string    `gorm:"size:500"`                   // 个人简介
    Gender    string    `gorm:"size:16"`                    // 性别: male, female, other
    Birthday  *time.Time                                     // 生日
    Location  string    `gorm:"size:128"`                   // 所在地
    Website   string    `gorm:"size:256"`                   // 个人网站
    
    // 统计信息
    WorksCount    int `gorm:"default:0"`                    // 作品数量
    FollowersCount int `gorm:"default:0"`                   // 粉丝数量
    FollowingCount int `gorm:"default:0"`                   // 关注数量
    LikesCount     int `gorm:"default:0"`                   // 获赞数量
    
    // 生成次数相关字段
    DailyGenerationCount int       `gorm:"default:20"`      // 每日剩余生成次数
    LastResetDate       *time.Time                          // 最后重置日期
    
    // 状态信息
    Status    string    `gorm:"size:16;default:'active'"`   // 状态: active, inactive, banned
    LastLoginAt *time.Time                                   // 最后登录时间
    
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

// 通用收藏模型，支持收藏不同类型的作品
type Collection struct {
    ID        uint      `gorm:"primaryKey"`
    UserID    uint      // 收藏者ID
    ItemType  string    `gorm:"size:32"` // 收藏类型: video, ai3d_model, course
    ItemID    uint      // 收藏项目ID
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
	
	// 新增字段
	ViewCount    int       `gorm:"default:0"`    // 查看次数
	DownloadCount int      `gorm:"default:0"`    // 下载次数
	LikeCount    int       `gorm:"default:0"`    // 点赞次数
	CollectCount int       `gorm:"default:0"`    // 收藏次数
	Tags         string    `gorm:"size:512"`     // 标签，逗号分隔
	IsPublic     bool      `gorm:"default:true"` // 是否公开
	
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