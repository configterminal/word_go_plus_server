package models

import (
	"time"
)

// 用户角色常量
const (
	RoleAdmin = "admin" // 管理员
	RoleVIP   = "vip"   // VIP用户
	RoleUser  = "user"  // 普通用户
)

// 用户角色配置
var RoleConfig = map[string]struct {
	Name       string
	DailyLimit int  // 每日生成次数限制，-1表示无限制
	ShowCount  bool // 是否显示次数
}{
	RoleAdmin: {
		Name:       "管理员",
		DailyLimit: -1, // 无限制
		ShowCount:  false,
	},
	RoleVIP: {
		Name:       "VIP用户",
		DailyLimit: -1, // 无限制
		ShowCount:  false,
	},
	RoleUser: {
		Name:       "普通用户",
		DailyLimit: 20, // 每日20次
		ShowCount:  true,
	},
}

// User 用户模型
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"size:64;uniqueIndex;not null"`
	Password string `gorm:"size:128;not null"`
	Email    string `gorm:"size:128;not null"`
	Role     string `gorm:"size:32;default:'user'"`

	// 个人资料
	Nickname string `gorm:"size:64"`
	Avatar   string `gorm:"size:512"`
	Bio      string `gorm:"size:500"`
	Gender   string `gorm:"size:16"` // male, female, other
	Birthday *time.Time
	Location string `gorm:"size:128"`
	Website  string `gorm:"size:256"`

	// 统计信息
	WorksCount     int `gorm:"default:0"`
	FollowersCount int `gorm:"default:0"`
	FollowingCount int `gorm:"default:0"`
	LikesCount     int `gorm:"default:0"`

	// AI3D生成次数
	DailyGenerationCount int `gorm:"default:20"`
	LastResetDate        *time.Time

	// 状态信息
	Status      string `gorm:"size:16;default:'active'"`
	LastLoginAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

// AI3DModel AI3D模型
type AI3DModel struct {
	ID          uint   `gorm:"primaryKey"`
	UserID      uint   `gorm:"not null"`
	Title       string `gorm:"size:256;not null"`
	Description string

	// 输入参数
	InputType      string `gorm:"size:16;not null"` // text, image
	InputContent   string `gorm:"not null"`         // 文本描述或图片URL
	ModelVersion   string `gorm:"size:16"`          // v1.5, v2.0, v2.5
	PolygonCount   string `gorm:"size:16"`          // default, 50k, 150k, 300k
	GenerationType string `gorm:"size:16"`          // combined, separate

	// 输出结果
	OutputURL    string `gorm:"size:512"`
	ThumbnailURL string `gorm:"size:512"`

	// 分类和状态
	Category string `gorm:"size:64"`
	Status   string `gorm:"size:16;default:'processing'"` // processing, completed, failed

	// 统计信息
	GenerationTime int `gorm:"default:0"` // 生成耗时（秒）
	ViewCount      int `gorm:"default:0"`
	DownloadCount  int `gorm:"default:0"`
	LikeCount      int `gorm:"default:0"`
	CollectCount   int `gorm:"default:0"`

	// 其他
	Tags     string `gorm:"size:512"`
	IsPublic bool   `gorm:"default:true"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

// AI3DGenerationLog AI3D生成日志
type AI3DGenerationLog struct {
	ID        uint   `gorm:"primaryKey"`
	ModelID   uint   `gorm:"not null"`
	UserID    uint   `gorm:"not null"`
	Step      string `gorm:"size:64;not null"`             // 生成步骤
	Progress  int    `gorm:"default:0"`                    // 进度百分比
	Message   string `gorm:"not null"`                     // 步骤消息
	Status    string `gorm:"size:16;default:'processing'"` // processing, completed, failed
	CreatedAt time.Time
}

// Collection 收藏模型
type Collection struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    uint   `gorm:"not null"`         // 收藏者ID
	ItemType  string `gorm:"size:32;not null"` // 收藏类型: ai3d_model
	ItemID    uint   `gorm:"not null"`         // 收藏项目ID
	CreatedAt time.Time
}

// UserFollow 用户关注
type UserFollow struct {
	ID          uint `gorm:"primaryKey"`
	FollowerID  uint `gorm:"not null"` // 关注者ID
	FollowingID uint `gorm:"not null"` // 被关注者ID
	CreatedAt   time.Time
}

// Log 系统日志
type Log struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	Action    string `gorm:"size:64;not null"`
	Detail    string
	IP        string `gorm:"size:45"`  // IP地址
	UserAgent string `gorm:"size:512"` // 用户代理
	CreatedAt time.Time
}
