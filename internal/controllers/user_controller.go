package controllers

import (
	"net/http"
	"strconv"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"

	"github.com/gin-gonic/gin"
)

// UserController 用户控制器
type UserController struct{}

// NewUserController 创建新的用户控制器
func NewUserController() *UserController {
	return &UserController{}
}

// GetUserProfile 获取用户资料
func (c *UserController) GetUserProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 使用新的数据库仓储接口获取用户统计信息
	user, err := db.GetUserWithStats(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取用户信息失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": user,
	})
}

// UpdateUserProfile 更新用户资料
func (c *UserController) UpdateUserProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	var req struct {
		Nickname string `json:"nickname"`
		Bio      string `json:"bio"`
		Gender   string `json:"gender"`
		Location string `json:"location"`
		Website  string `json:"website"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 获取用户信息
	user, err := db.Users.GetUserByID(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"code":    1,
			"message": "用户不存在",
		})
		return
	}

	// 更新用户信息
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}
	if req.Gender != "" {
		user.Gender = req.Gender
	}
	if req.Location != "" {
		user.Location = req.Location
	}
	if req.Website != "" {
		user.Website = req.Website
	}

	// 保存更新
	if err := db.Users.UpdateUser(user); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "更新用户信息失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "用户信息更新成功",
		"data":    user,
	})
}

// GetUserGenerationCount 获取用户生成次数
func (c *UserController) GetUserGenerationCount(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	canGenerate, remainingCount, err := db.CheckUserGenerationLimit(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取生成次数失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"can_generate":    canGenerate,
			"remaining_count": remainingCount,
		},
	})
}

// GetUserModels 获取用户的AI3D模型列表
func (c *UserController) GetUserModels(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	models, err := db.AI3DModels.GetAI3DModelsByUserID(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取模型列表失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": models,
	})
}

// GetUserCollections 获取用户的收藏列表
func (c *UserController) GetUserCollections(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	collections, err := db.Collections.GetCollectionsByUserID(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取收藏列表失败",
		})
		return
	}

	// 获取收藏的详细信息
	var result []gin.H
	for _, collection := range collections {
		if collection.ItemType == "ai3d_model" {
			model, err := db.AI3DModels.GetAI3DModelByID(collection.ItemID)
			if err == nil {
				result = append(result, gin.H{
					"collection_id": collection.ID,
					"item_type":     collection.ItemType,
					"created_at":    collection.CreatedAt,
					"model":         model,
				})
			}
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// GetUserFollowers 获取用户的粉丝列表
func (c *UserController) GetUserFollowers(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的用户ID",
		})
		return
	}

	followers, err := db.UserFollows.GetFollowers(uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取粉丝列表失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": followers,
	})
}

// GetUserFollowing 获取用户关注的人列表
func (c *UserController) GetUserFollowing(ctx *gin.Context) {
	userIDStr := ctx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "无效的用户ID",
		})
		return
	}

	following, err := db.UserFollows.GetFollowing(uint(userID))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取关注列表失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": following,
	})
}

// FollowUser 关注用户
func (c *UserController) FollowUser(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	var req struct {
		FollowingID uint `json:"following_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 不能关注自己
	if userID.(uint) == req.FollowingID {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "不能关注自己",
		})
		return
	}

	// 检查是否已经关注
	exists, err := db.UserFollows.CheckFollowExists(userID.(uint), req.FollowingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "检查关注状态失败",
		})
		return
	}

	if exists {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "已经关注过该用户",
		})
		return
	}

	// 创建关注关系
	follow := &models.UserFollow{
		FollowerID:  userID.(uint),
		FollowingID: req.FollowingID,
	}

	if err := db.UserFollows.CreateUserFollow(follow); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "关注失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "关注成功",
	})
}

// UnfollowUser 取消关注用户
func (c *UserController) UnfollowUser(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	var req struct {
		FollowingID uint `json:"following_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    1,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 删除关注关系
	err := db.UserFollows.DeleteUserFollow(userID.(uint), req.FollowingID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "取消关注失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "取消关注成功",
	})
}

// GetUserStats 获取用户统计信息
func (c *UserController) GetUserStats(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    1,
			"message": "用户未登录",
		})
		return
	}

	// 获取用户完整统计信息
	user, err := db.GetUserWithStats(userID.(uint))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取统计信息失败: " + err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"works_count":     user.WorksCount,
			"followers_count": user.FollowersCount,
			"following_count": user.FollowingCount,
			"likes_count":     user.LikesCount,
		},
	})
}
