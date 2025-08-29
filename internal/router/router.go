package router

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由器，使用新的路由管理器
func SetupRouter() (*RouterManager, error) {
	fmt.Println("正在创建路由管理器...")
	log.Println("正在创建路由管理器...")

	// 创建路由管理器
	routerManager := NewRouterManager()

	// 初始化路由管理器
	if err := routerManager.Initialize(); err != nil {
		return nil, fmt.Errorf("初始化路由管理器失败: %v", err)
	}

	fmt.Println("路由器设置完成！")
	log.Println("路由器设置完成")

	return routerManager, nil
}

// SetupRouterLegacy 保持向后兼容的旧接口
func SetupRouterLegacy() *gin.Engine {
	routerManager, err := SetupRouter()
	if err != nil {
		log.Fatalf("设置路由器失败: %v", err)
	}
	return routerManager.GetEngine()
}
