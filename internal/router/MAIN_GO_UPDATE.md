# main.go 更新说明

本文档说明了如何更新 `main.go` 文件以使用新的路由管理器系统。

## 🔄 主要变更

### 重构前
```go
// 旧的用法
r := router.SetupRouter()
r.Run(":8080")
```

### 重构后
```go
// 新的用法
// 创建路由管理器
routerManager, err := router.SetupRouter()
if err != nil {
    log.Fatalf("初始化路由管理器失败: %v", err)
}

// 获取Gin引擎
engine := routerManager.GetEngine()

// 启动服务器
engine.Run(":8080")
```

## 📝 详细修改步骤

### 1. 更新路由器初始化
```go
// 旧代码
r := router.SetupRouter()

// 新代码
routerManager, err := router.SetupRouter()
if err != nil {
    log.Fatalf("初始化路由管理器失败: %v", err)
}
r := routerManager.GetEngine()
```

### 2. 添加错误处理
```go
// 必须添加错误处理
if err != nil {
    log.Fatalf("初始化路由管理器失败: %v", err)
}
```

### 3. 使用路由管理器
```go
// 获取Gin引擎
engine := routerManager.GetEngine()

// 启动服务器
if err := engine.Run(":8080"); err != nil {
    log.Fatalf("启动服务器失败: %v", err)
}
```

## 🚀 完整示例

```go
package main

import (
    "log"
    "word_go_plus_server/internal/db"
    "word_go_plus_server/internal/router"
)

func main() {
    // 设置日志格式
    log.SetFlags(log.LstdFlags | log.Lshortfile)
    
    // 初始化数据库
    log.Println("开始初始化数据库...")
    if err := db.InitDB(); err != nil {
        log.Fatalf("数据库初始化失败: %v", err)
    }
    log.Println("数据库初始化完成")
    
    // 初始化路由器
    log.Println("开始初始化路由器...")
    
    // 创建路由管理器
    routerManager, err := router.SetupRouter()
    if err != nil {
        log.Fatalf("初始化路由管理器失败: %v", err)
    }
    
    // 获取Gin引擎
    engine := routerManager.GetEngine()
    
    log.Println("路由器初始化完成")
    
    // 启动服务器
    log.Println("服务器正在启动，监听端口 :8080")
    if err := engine.Run(":8080"); err != nil {
        log.Fatalf("启动服务器失败: %v", err)
    }
}
```

## 🔧 可选功能

### 访问管理器组件
如果需要访问其他管理器组件，可以使用以下方法：

```go
func exampleUsage(routerManager *router.RouterManager) {
    // 获取WebSocket管理器
    wsManager := routerManager.GetWebSocketManager()
    
    // 获取队列管理器
    queueManager := routerManager.GetQueueManager()
    
    // 获取AI3D处理器
    ai3dProcessor := routerManager.GetAI3DProcessor()
    
    // 使用这些管理器...
}
```

### 向后兼容
如果需要向后兼容，可以使用：

```go
// 向后兼容的用法
engine := router.SetupRouterLegacy()
engine.Run(":8080")
```

## ⚠️ 注意事项

1. **错误处理**: 必须检查 `SetupRouter()` 的返回值
2. **导入包**: 确保导入了 `log` 包用于错误处理
3. **变量命名**: 建议使用描述性的变量名（如 `routerManager`, `engine`）
4. **资源管理**: 路由管理器会自动管理所有子组件的生命周期

## 🔍 验证修改

修改完成后，可以通过以下方式验证：

1. **编译检查**: `go build`
2. **运行测试**: `go test ./...`
3. **启动服务器**: `go run main.go`
4. **检查日志**: 确认所有初始化步骤都成功

## 📚 相关文档

- [路由系统说明](./README.md)
- [命名规范](./NAMING_CONVENTIONS.md)
- [重构总结](./REFACTORING_SUMMARY.md)
