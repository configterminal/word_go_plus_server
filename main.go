package main

import (
	"fmt"
	"log"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/router"
)

func main() {
	// sk-6vfkpGHMcPlqS92mhAfJpATYQBgTip87GQVCV6FaDRkSooU8
	fmt.Println("=== 简化版服务器启动开始 ===")

	// 添加 panic 恢复
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("程序发生 panic: %v\n", r)
			log.Printf("程序发生 panic: %v\n", r)
		}
	}()

	// 数据库初始化
	fmt.Println("=== 开始初始化数据库 ===")
	log.Println("开始初始化数据库...")
	fmt.Println("正在调用 db.InitDB()...")

	db.InitDB()

	fmt.Println("数据库初始化完成！")
	log.Println("数据库初始化完成")
	fmt.Println("=== 数据库初始化结束 ===")

	// 路由器初始化
	fmt.Println("=== 开始初始化路由器 ===")
	log.Println("开始初始化路由器...")
	fmt.Println("正在调用 router.SetupRouter()...")

	// 创建路由管理器
	routerManager, err := router.SetupRouter()
	if err != nil {
		log.Fatalf("初始化路由管理器失败: %v", err)
	}

	// 获取Gin引擎
	r := routerManager.GetEngine()

	fmt.Println("路由器初始化完成！")
	log.Println("路由器初始化完成")
	fmt.Println("=== 路由器初始化结束 ===")

	// 启动服务器
	fmt.Println("=== 开始启动服务器 ===")
	log.Println("服务器正在启动，监听端口 :8080")
	fmt.Println("服务器正在启动，监听端口 :8080...")
	fmt.Println("访问地址: http://localhost:8080")

	r.Run(":8080")
}
