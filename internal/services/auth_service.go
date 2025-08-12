package services

import (
	"fmt"
	"time"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// AuthService 认证服务
type AuthService struct{}

// NewAuthService 创建新的认证服务
func NewAuthService() *AuthService {
	return &AuthService{}
}

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Nickname string `json:"nickname"`
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册
func (s *AuthService) Register(req *RegisterRequest) (*models.User, error) {
	// 检查用户名是否已存在
	var existingUser models.User
	if err := db.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, fmt.Errorf("用户名已存在")
	}

	// 检查邮箱是否已存在
	if err := db.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		return nil, fmt.Errorf("邮箱已被注册")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %v", err)
	}

	// 创建用户
	user := &models.User{
		Username:         req.Username,
		Password:         string(hashedPassword),
		Email:            req.Email,
		Nickname:         req.Nickname,
		Role:             models.RoleUser, // 默认普通用户
		Status:           "active",
		DailyGenerationCount: 20, // 默认每日20次
		LastResetDate:    &time.Time{},
	}

	if err := db.DB.Create(user).Error; err != nil {
		return nil, fmt.Errorf("创建用户失败: %v", err)
	}

	// 清空密码字段
	user.Password = ""

	return user, nil
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest) (*models.User, error) {
	// 查找用户
	var user models.User
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("用户名或密码错误")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, fmt.Errorf("账户已被禁用")
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	if err := db.DB.Save(&user).Error; err != nil {
		// 登录失败不影响主要流程，只记录日志
		fmt.Printf("更新最后登录时间失败: %v\n", err)
	}

	// 清空密码字段
	user.Password = ""

	return &user, nil
}

// GetCurrentUser 获取当前用户信息
func (s *AuthService) GetCurrentUser(userID uint) (*models.User, error) {
	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("用户不存在: %v", err)
	}

	// 清空密码字段
	user.Password = ""

	return &user, nil
}

// UpdateUserProfile 更新用户资料
func (s *AuthService) UpdateUserProfile(userID uint, req *UpdateProfileRequest) (*models.User, error) {
	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return nil, fmt.Errorf("用户不存在: %v", err)
	}

	// 更新允许的字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}
	if req.Gender != "" {
		user.Gender = req.Gender
	}
	if req.Birthday != nil {
		user.Birthday = req.Birthday
	}
	if req.Location != "" {
		user.Location = req.Location
	}
	if req.Website != "" {
		user.Website = req.Website
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := db.DB.Save(&user).Error; err != nil {
		return nil, fmt.Errorf("更新用户资料失败: %v", err)
	}

	// 清空密码字段
	user.Password = ""

	return &user, nil
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(userID uint, req *ChangePasswordRequest) error {
	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return fmt.Errorf("用户不存在: %v", err)
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return fmt.Errorf("旧密码错误")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %v", err)
	}

	// 更新密码
	user.Password = string(hashedPassword)
	if err := db.DB.Save(&user).Error; err != nil {
		return fmt.Errorf("更新密码失败: %v", err)
	}

	return nil
}

// UpdateProfileRequest 更新资料请求结构
type UpdateProfileRequest struct {
	Nickname string     `json:"nickname"`
	Bio      string     `json:"bio"`
	Gender   string     `json:"gender"`
	Birthday *time.Time `json:"birthday"`
	Location string     `json:"location"`
	Website  string     `json:"website"`
	Avatar   string     `json:"avatar"`
}

// ChangePasswordRequest 修改密码请求结构
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
