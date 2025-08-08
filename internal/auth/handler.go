package auth

import (
	"net/http"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/utils"

	"github.com/gin-gonic/gin"
)

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Nickname string `json:"nickname" binding:"required,min=2,max=20"`
	Avatar   string `json:"avatar"` // 头像字段，可选
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 用户注册
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 检查用户名是否已存在
	var existingUser models.User
	if err := db.DB.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "用户名已存在",
		})
		return
	}

	// 检查邮箱是否已存在
	if err := db.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "邮箱已被注册",
		})
		return
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "密码加密失败",
		})
		return
	}

	// 处理头像
	avatarURL := req.Avatar
	if avatarURL == "" {
		// 如果没有提供头像，随机选择一个默认头像
		defaultAvatars := []string{
			"/static/source/defalt_head_imag/defalt_1.webp",
			"/static/source/defalt_head_imag/defalt_2.webp",
			"/static/source/defalt_head_imag/defalt_3.webp",
		}
		randomIndex := time.Now().UnixNano() % int64(len(defaultAvatars))
		avatarURL = defaultAvatars[randomIndex]
	}

	// 创建用户
	now := time.Now()
	user := models.User{
		Username:             req.Username,
		Password:             hashedPassword,
		Email:                req.Email,
		Nickname:             req.Nickname,
		Role:                 models.RoleUser,
		Avatar:               avatarURL,
		Bio:                  "",
		Gender:               "",
		Location:             "",
		Website:              "",
		WorksCount:           0,
		FollowersCount:       0,
		FollowingCount:       0,
		LikesCount:           0,
		DailyGenerationCount: 20,
		LastResetDate:        &now,
		Status:               "active",
	}

	if err := db.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "创建用户失败",
		})
		return
	}

	// 返回用户信息（不包含密码）
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "注册成功",
		"user":    user,
	})
}

// Login 用户登录
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 查找用户
	var user models.User
	if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户名或密码错误",
		})
		return
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户名或密码错误",
		})
		return
	}

	// 检查用户状态
	if user.Status != "active" {
		c.JSON(http.StatusForbidden, gin.H{
			"code":    1,
			"message": "账户已被禁用",
		})
		return
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	db.DB.Save(&user)

	// 生成token（这里简化处理，实际项目中应该使用JWT）
	token, err := utils.GenerateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "生成token失败",
		})
		return
	}

	// 返回用户信息（不包含密码）
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登录成功",
		"user":    user,
		"token":   token,
	})
}

// GetCurrentUser 获取当前用户信息
func GetCurrentUser(c *gin.Context) {
	// 从请求头获取用户ID（简化处理，实际项目中应该从JWT token中解析）
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "未登录",
		})
		return
	}

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1,
			"message": "用户不存在",
		})
		return
	}

	// 返回用户信息（不包含密码）
	user.Password = ""
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"user": user,
	})
} 