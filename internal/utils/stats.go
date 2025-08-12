package utils

import (
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

// UpdateUserWorksCount 更新用户作品数量
func UpdateUserWorksCount(userID uint) error {
	var count int64
	
	// 统计AI3D模型数量
	var ai3dCount int64
	if err := db.DB.Model(&models.AI3DModel{}).Where("user_id = ?", userID).Count(&ai3dCount).Error; err != nil {
		return err
	}
	
	// 统计视频数量 - 暂时注释，等待模型定义完善
	/*
	var videoCount int64
	if err := db.DB.Model(&models.Video{}).Where("user_id = ?", userID).Count(&videoCount).Error; err != nil {
		return err
	}
	
	// 统计普通模型数量
	var modelCount int64
	if err := db.DB.Model(&models.Model{}).Where("user_id ?", userID).Count(&modelCount).Error; err != nil {
		return err
	}
	*/
	
	// 暂时只统计AI3D模型数量
	count = ai3dCount
	
	// 更新用户作品数量
	return db.DB.Model(&models.User{}).Where("id = ?", userID).Update("works_count", count).Error
}

// UpdateUserFollowersCount 更新用户粉丝数量
func UpdateUserFollowersCount(userID uint) error {
	var count int64
	if err := db.DB.Model(&models.UserFollow{}).Where("following_id = ?", userID).Count(&count).Error; err != nil {
		return err
	}
	
	return db.DB.Model(&models.User{}).Where("id = ?", userID).Update("followers_count", count).Error
}

// UpdateUserFollowingCount 更新用户关注数量
func UpdateUserFollowingCount(userID uint) error {
	var count int64
	if err := db.DB.Model(&models.UserFollow{}).Where("follower_id = ?", userID).Count(&count).Error; err != nil {
		return err
	}
	
	return db.DB.Model(&models.User{}).Where("id = ?", userID).Update("following_count", count).Error
}

// UpdateUserLikesCount 更新用户获赞数量
func UpdateUserLikesCount(userID uint) error {
	var totalLikes int64
	
	// 统计AI3D模型的点赞数
	var ai3dLikes int64
	if err := db.DB.Model(&models.AI3DModel{}).Where("user_id = ?", userID).Select("COALESCE(SUM(like_count), 0)").Scan(&ai3dLikes).Error; err != nil {
		return err
	}
	
	// 统计视频的点赞数 - 暂时注释，等待模型定义完善
	/*
	var videoLikes int64
	if err := db.DB.Model(&models.Video{}).Where("user_id = ?", userID).Select("COALESCE(SUM(like_count), 0)").Scan(&videoLikes).Error; err != nil {
		return err
	}
	*/
	
	// 暂时只统计AI3D模型的点赞数
	totalLikes = ai3dLikes
	
	return db.DB.Model(&models.User{}).Where("id = ?", userID).Update("likes_count", totalLikes).Error
}

// UpdateAllUserStats 更新用户所有统计数据
func UpdateAllUserStats(userID uint) error {
	if err := UpdateUserWorksCount(userID); err != nil {
		return err
	}
	if err := UpdateUserFollowersCount(userID); err != nil {
		return err
	}
	if err := UpdateUserFollowingCount(userID); err != nil {
		return err
	}
	if err := UpdateUserLikesCount(userID); err != nil {
		return err
	}
	return nil
}

// UpdateAllUsersStats 更新所有用户的统计数据
func UpdateAllUsersStats() error {
	var users []models.User
	if err := db.DB.Find(&users).Error; err != nil {
		return err
	}
	
	for _, user := range users {
		if err := UpdateAllUserStats(user.ID); err != nil {
			return err
		}
	}
	return nil
}
