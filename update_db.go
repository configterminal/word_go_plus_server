//go:build ignore
// +build ignore

package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// 连接数据库
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}
	defer db.Close()

	fmt.Println("开始更新数据库中的媒体文件路径...")

	// 更新用户头像
	fmt.Println("\n1. 更新用户头像...")
	updateUserAvatars(db)

	// 更新AI3D模型缩略图
	fmt.Println("\n2. 更新AI3D模型缩略图...")
	updateModelThumbnails(db)

	// 更新AI3D模型输出文件
	fmt.Println("\n3. 更新AI3D模型输出文件...")
	updateModelOutputs(db)

	fmt.Println("\n数据库更新完成！")
}

// 更新用户头像
func updateUserAvatars(db *sql.DB) {
	// 头像文件列表
	avatars := []string{
		"/static/source/defalt_head_imag/defalt_1.webp",
		"/static/source/defalt_head_imag/defalt_2.webp",
		"/static/source/defalt_head_imag/defalt_3.webp",
	}

	// 获取所有用户
	rows, err := db.Query("SELECT id, username FROM users ORDER BY id")
	if err != nil {
		log.Printf("查询用户失败: %v", err)
		return
	}
	defer rows.Close()

	userCount := 0
	for rows.Next() {
		var id int
		var username string
		if err := rows.Scan(&id, &username); err != nil {
			log.Printf("读取用户数据失败: %v", err)
			continue
		}

		// 为每个用户分配一个头像
		avatarIndex := userCount % len(avatars)
		avatarPath := avatars[avatarIndex]

		// 更新用户头像
		_, err := db.Exec("UPDATE users SET avatar = ? WHERE id = ?", avatarPath, id)
		if err != nil {
			log.Printf("更新用户 %s 头像失败: %v", username, err)
		} else {
			fmt.Printf("  用户 %s (ID: %d) 头像已更新为: %s\n", username, id, avatarPath)
		}
		userCount++
	}

	fmt.Printf("  共更新了 %d 个用户的头像\n", userCount)
}

// 更新AI3D模型缩略图
func updateModelThumbnails(db *sql.DB) {
	// 缩略图文件列表
	thumbnails := []string{
		"/static/models/models_image/model_1.webp",
		"/static/models/models_image/model_2.webp",
		"/static/models/models_image/model_3.webp",
	}

	// 获取所有AI3D模型
	rows, err := db.Query("SELECT id, title FROM ai3_d_models ORDER BY id")
	if err != nil {
		log.Printf("查询AI3D模型失败: %v", err)
		return
	}
	defer rows.Close()

	modelCount := 0
	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			log.Printf("读取模型数据失败: %v", err)
			continue
		}

		// 为每个模型分配一个缩略图
		thumbnailIndex := modelCount % len(thumbnails)
		thumbnailPath := thumbnails[thumbnailIndex]

		// 更新模型缩略图
		_, err := db.Exec("UPDATE ai3_d_models SET thumbnail_url = ? WHERE id = ?", thumbnailPath, id)
		if err != nil {
			log.Printf("更新模型 %s 缩略图失败: %v", title, err)
		} else {
			fmt.Printf("  模型 %s (ID: %d) 缩略图已更新为: %s\n", title, id, thumbnailPath)
		}
		modelCount++
	}

	fmt.Printf("  共更新了 %d 个模型的缩略图\n", modelCount)
}

// 更新AI3D模型输出文件
func updateModelOutputs(db *sql.DB) {
	// 模型文件列表（从static/models目录中选择一些.glb文件）
	modelFiles := []string{
		"/static/models/Anchor.glb",
		"/static/models/Anne.glb",
		"/static/models/Axe.glb",
		"/static/models/Barrel.glb",
		"/static/models/Bird.glb",
		"/static/models/Bomb.glb",
		"/static/models/Bucket.glb",
		"/static/models/Cannon.glb",
		"/static/models/Chest Closed.glb",
		"/static/models/Coins.glb",
		"/static/models/Cutlass.glb",
		"/static/models/Dagger.glb",
		"/static/models/Dock.glb",
		"/static/models/Fish Mackerel.glb",
		"/static/models/Gem Blue.glb",
		"/static/models/Gold Bag.glb",
		"/static/models/Henry.glb",
		"/static/models/House.glb",
		"/static/models/Lute.glb",
		"/static/models/Mako.glb",
		"/static/models/Palm Tree.glb",
		"/static/models/Paper.glb",
		"/static/models/Pirate Captain.glb",
		"/static/models/Pistol.glb",
		"/static/models/Post.glb",
		"/static/models/Prop Bottle.glb",
		"/static/models/Rifle.glb",
		"/static/models/Rock.glb",
		"/static/models/Sawmill.glb",
		"/static/models/Shark.glb",
		"/static/models/Ship.glb",
		"/static/models/Shotgun.glb",
		"/static/models/Skeleton.glb",
		"/static/models/Skull.glb",
		"/static/models/Sword.glb",
		"/static/models/Swords.glb",
		"/static/models/Tentacle.glb",
		"/static/models/Wood.glb",
	}

	// 获取所有已完成的AI3D模型
	rows, err := db.Query("SELECT id, title FROM ai3_d_models WHERE status = 'completed' ORDER BY id")
	if err != nil {
		log.Printf("查询已完成的AI3D模型失败: %v", err)
		return
	}
	defer rows.Close()

	modelCount := 0
	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			log.Printf("读取模型数据失败: %v", err)
			continue
		}

		// 为每个模型分配一个输出文件
		modelFileIndex := modelCount % len(modelFiles)
		modelFilePath := modelFiles[modelFileIndex]

		// 更新模型输出文件
		_, err := db.Exec("UPDATE ai3_d_models SET output_url = ? WHERE id = ?", modelFilePath, id)
		if err != nil {
			log.Printf("更新模型 %s 输出文件失败: %v", title, err)
		} else {
			fmt.Printf("  模型 %s (ID: %d) 输出文件已更新为: %s\n", title, id, modelFilePath)
		}
		modelCount++
	}

	fmt.Printf("  共更新了 %d 个模型的输出文件\n", modelCount)
}
