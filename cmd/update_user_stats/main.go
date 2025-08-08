package main

import (
	"fmt"
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/utils"
)

func main() {
	log.Println("开始更新用户统计数据...")
	
	// 初始化数据库
	db.InitDBProduction()
	
	// 获取所有用户
	var users []models.User
	if err := db.DB.Find(&users).Error; err != nil {
		log.Fatal("获取用户列表失败:", err)
	}
	
	fmt.Printf("找到 %d 个用户，开始更新统计数据...\n", len(users))
	
	// 更新每个用户的统计数据
	for i, user := range users {
		fmt.Printf("正在更新用户 %d/%d: %s (ID: %d)\n", i+1, len(users), user.Username, user.ID)
		
		// 更新作品数量
		if err := utils.UpdateUserWorksCount(user.ID); err != nil {
			log.Printf("更新用户 %s 作品数量失败: %v", user.Username, err)
			continue
		}
		
		// 更新粉丝数量
		if err := utils.UpdateUserFollowersCount(user.ID); err != nil {
			log.Printf("更新用户 %s 粉丝数量失败: %v", user.Username, err)
			continue
		}
		
		// 更新关注数量
		if err := utils.UpdateUserFollowingCount(user.ID); err != nil {
			log.Printf("更新用户 %s 关注数量失败: %v", user.Username, err)
			continue
		}
		
		// 更新获赞数量
		if err := utils.UpdateUserLikesCount(user.ID); err != nil {
			log.Printf("更新用户 %s 获赞数量失败: %v", user.Username, err)
			continue
		}
		
		// 重新获取用户信息以显示更新后的数据
		var updatedUser models.User
		if err := db.DB.First(&updatedUser, user.ID).Error; err != nil {
			log.Printf("获取用户 %s 更新后信息失败: %v", user.Username, err)
			continue
		}
		
		fmt.Printf("  用户 %s 统计数据已更新:\n", user.Username)
		fmt.Printf("    作品数量: %d\n", updatedUser.WorksCount)
		fmt.Printf("    粉丝数量: %d\n", updatedUser.FollowersCount)
		fmt.Printf("    关注数量: %d\n", updatedUser.FollowingCount)
		fmt.Printf("    获赞数量: %d\n", updatedUser.LikesCount)
	}
	
	fmt.Println("\n所有用户统计数据更新完成！")
	
	// 显示统计摘要
	var totalWorks, totalFollowers, totalFollowing, totalLikes int64
	
	db.DB.Model(&models.User{}).Select("COALESCE(SUM(works_count), 0)").Scan(&totalWorks)
	db.DB.Model(&models.User{}).Select("COALESCE(SUM(followers_count), 0)").Scan(&totalFollowers)
	db.DB.Model(&models.User{}).Select("COALESCE(SUM(following_count), 0)").Scan(&totalFollowing)
	db.DB.Model(&models.User{}).Select("COALESCE(SUM(likes_count), 0)").Scan(&totalLikes)
	
	fmt.Println("\n=== 统计摘要 ===")
	fmt.Printf("总作品数量: %d\n", totalWorks)
	fmt.Printf("总粉丝数量: %d\n", totalFollowers)
	fmt.Printf("总关注数量: %d\n", totalFollowing)
	fmt.Printf("总获赞数量: %d\n", totalLikes)
}
