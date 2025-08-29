# 路由系统 (Router System)

这是一个重构后的路由系统，采用模块化设计，将不同功能的路由分离到独立的子路由器中，提高了代码的可维护性和可扩展性。

## 🏗️ 架构设计

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  RouterManager  │    │  RouteRegistry  │    │  RouteConfig    │
│  (路由管理器)    │───▶│  (路由注册器)    │───▶│  (路由配置)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  AuthRoutes     │    │  AI3DRoutes     │    │  UserRoutes     │
│  (认证路由)      │    │  (AI3D路由)     │    │  (用户路由)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│CollectionRoutes │    │  LLMRoutes      │    │ExtensionRoutes │
│  (收藏路由)      │    │  (大模型路由)    │    │  (扩展路由)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 📁 文件结构

```
server/internal/router/
├── manager.go          # 路由管理器
├── router.go           # 主路由文件（重构后）
├── registry.go         # 路由注册器
├── config.go           # 路由配置
├── auth_routes.go      # 认证路由
├── ai3d_routes.go      # AI3D路由
├── user_routes.go      # 用户路由
├── collection_routes.go # 收藏路由
├── llm_routes.go       # 大模型路由
├── extension_routes.go # 扩展路由
└── README.md           # 说明文档
```

## 🚀 快速开始

### 1. 基本使用

```go
package main

import (
    "log"
    "word_go_plus_server/internal/router"
)

func main() {
    // 创建路由管理器
    routerManager, err := router.SetupRouter()
    if err != nil {
        log.Fatalf("初始化路由管理器失败: %v", err)
    }

    // 获取Gin引擎
    engine := routerManager.GetEngine()

    // 启动服务器
    if err := engine.Run(":8080"); err != nil {
        log.Fatalf("启动服务器失败: %v", err)
    }
}
```

### 2. 向后兼容

```go
// 使用旧的接口（向后兼容）
engine := router.SetupRouterLegacy()
engine.Run(":8080")
```

### 3. 获取管理器组件

```go
routerManager, _ := router.SetupRouter()

// 获取WebSocket管理器
wsManager := routerManager.GetWebSocketManager()

// 获取队列管理器
queueManager := routerManager.GetQueueManager()

// 获取AI3D处理器
ai3dProcessor := routerManager.GetAI3DProcessor()
```

## 🔧 配置管理

### 路由配置

```go
// 获取默认配置
config := router.DefaultRouteConfig()

// 自定义配置
config.StaticFiles.MaxFileSize = 50 * 1024 * 1024 // 50MB
config.Queue.WorkerCount = 5
config.WebSocket.MaxConnections = 2000

// 验证配置
if err := config.ValidateConfig(); err != nil {
    log.Printf("配置验证失败: %v", err)
}
```

### 中间件配置

```go
config.Middleware.EnableCORS = true
config.Middleware.EnableRateLimit = true
config.Middleware.EnableLogging = true
config.Middleware.EnableMetrics = false
```

## 📝 子路由器

### 认证路由 (AuthRoutes)

- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录
- `GET /api/auth/me` - 获取当前用户信息
- `PUT /api/auth/profile` - 更新用户资料
- `PUT /api/auth/password` - 修改密码
- `GET /api/auth/users/:id` - 获取指定用户信息

### AI3D路由 (AI3DRoutes)

- `POST /api/ai3d/models` - 创建AI3D模型
- `POST /api/ai3d/upload` - 上传图片
- `GET /api/ai3d/models` - 获取所有模型
- `GET /api/ai3d/models/:id` - 获取指定模型
- `PUT /api/ai3d/models/:id/status` - 更新模型状态
- `DELETE /api/ai3d/models/:id` - 删除模型

### 用户路由 (UserRoutes)

- `GET /api/users/:id` - 获取用户信息
- `GET /api/users/:id/ai3d-works` - 获取用户AI3D作品

### 收藏路由 (CollectionRoutes)

- `GET /api/users/:id/collections` - 获取用户收藏
- `POST /api/collections` - 添加收藏
- `DELETE /api/collections/:id` - 取消收藏

### 大模型路由 (LLMRoutes)

- `POST /api/llm/generation/text/:provider` - 文字转模型
- `POST /api/llm/generation/image/:provider` - 图片转模型
- `GET /api/llm/providers` - 获取可用提供商
- `GET /api/llm/health` - 健康检查

## 🔄 动态路由管理

### 路由注册器

```go
// 创建路由注册器
registry := router.NewRouteRegistry()

// 注册路由
routeInfo := &router.RouteInfo{
    Name:        "custom_route",
    Path:        "/api/custom",
    Method:      "GET",
    Handler:     customHandler,
    Description: "自定义路由",
    Group:       "custom",
    Tags:        []string{"custom", "api"},
}

err := registry.RegisterRoute(routeInfo)

// 应用路由到引擎
err = registry.ApplyRoutes(engine)
```

### 路由查询

```go
// 获取所有路由
allRoutes := registry.GetAllRoutes()

// 根据组获取路由
authRoutes := registry.GetRoutesByGroup("auth")

// 根据标签获取路由
apiRoutes := registry.GetRoutesByTag("api")

// 获取路由数量
count := registry.GetRouteCount()
```

## 🛠️ 扩展开发

### 添加新的子路由器

1. 创建新的路由文件，例如 `video_routes.go`
2. 实现路由设置方法
3. 在路由管理器中注册

```go
// video_routes.go
func (rm *RouterManager) setupVideoRoutes(api *gin.RouterGroup) {
    // 视频相关路由
    api.GET("/videos", videoController.GetVideos)
    api.GET("/videos/:id", videoController.GetVideo)
    // ... 更多路由
}

// 在manager.go中注册
func (rm *RouterManager) setupAPIRoutes() {
    api := rm.engine.Group("/api")
    
    rm.setupAuthRoutes(api)
    rm.setupAI3DRoutes(api)
    rm.setupUserRoutes(api)
    rm.setupCollectionRoutes(api)
    rm.setupLLMRoutes(api)
    rm.setupExtensionRoutes(api)
    rm.setupVideoRoutes(api) // 新增
}
```

### 自定义中间件

```go
// 在子路由器中添加中间件
func (rm *RouterManager) setupCustomRoutes(api *gin.RouterGroup) {
    // 使用自定义中间件
    customGroup := api.Group("/custom")
    customGroup.Use(customMiddleware())
    
    customGroup.GET("/data", customHandler)
}
```

## 📊 监控和调试

### 路由统计

```go
// 获取路由数量
count := registry.GetRouteCount()

// 获取特定组的路由数量
authRoutes := registry.GetRoutesByGroup("auth")
authCount := len(authRoutes)

// 获取所有路由信息
allRoutes := registry.GetAllRoutes()
for key, route := range allRoutes {
    log.Printf("路由: %s, 方法: %s, 路径: %s", route.Name, route.Method, route.Path)
}
```

### 健康检查

```go
// 检查WebSocket管理器状态
wsManager := routerManager.GetWebSocketManager()

// 检查队列管理器状态
queueManager := routerManager.GetQueueManager()

// 检查AI3D处理器状态
ai3dProcessor := routerManager.GetAI3DProcessor()
```

## 🔒 安全特性

- 认证中间件保护敏感路由
- 静态文件路径验证
- 文件类型和大小限制
- CORS配置支持
- 速率限制支持

## 📝 注意事项

1. **路由顺序**: 路由的注册顺序会影响匹配优先级
2. **中间件**: 确保中间件的正确顺序和依赖关系
3. **错误处理**: 所有路由都应该有适当的错误处理
4. **性能**: 避免在路由处理函数中执行耗时操作
5. **日志**: 重要操作应该记录日志

## 🚀 未来计划

- [ ] 支持路由版本控制
- [ ] 添加路由性能监控
- [ ] 支持路由热重载
- [ ] 添加路由缓存机制
- [ ] 支持路由A/B测试

## 📄 许可证

本项目采用 MIT 许可证。
