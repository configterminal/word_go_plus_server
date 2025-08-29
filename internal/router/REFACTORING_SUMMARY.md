# 命名重构总结 (Naming Refactoring Summary)

本文档总结了项目中需要重构的命名，以提高代码的可读性和一致性。

## 🔄 已完成的命名重构

### ✅ 路由系统
- `router.RouterManager` - 路由管理器 ✅
- `router.RouteRegistry` - 路由注册器 ✅
- `router.RouteConfig` - 路由配置 ✅

### ✅ 大模型配置
- `llm.ConfigManager` → `llm.LLMConfigManager` ✅

## 🔄 待完成的命名重构

### 📝 核心管理器
- `websocket.Manager` → `websocket.WebSocketManager`
- `queue.Manager` → `queue.TaskQueueManager`
- `ai3d.Processor` → `ai3d.AI3DProcessor`

### 📝 大模型管理器
- `llm.LLMManager` - 大模型管理器接口 ✅
- `llm.BaseLLMManager` - 基础大模型管理器 ✅
- `llm.HunyuanManager` - 混元大模型管理器 ✅
- `llm.AzureManager` - Azure OpenAI大模型管理器 ✅

### 📝 配置管理器
- `llm.LLMConfigManager` - 大模型配置管理器 ✅
- `router.RouteConfigManager` - 路由配置管理器 ✅

## 🚀 重构优先级

### 🔴 高优先级 (立即重构)
1. **WebSocket管理器**: `websocket.Manager` → `websocket.WebSocketManager`
2. **任务队列管理器**: `queue.Manager` → `queue.TaskQueueManager`
3. **AI3D处理器**: `ai3d.Processor` → `ai3d.AI3DProcessor`

### 🟡 中优先级 (本周内重构)
1. **路由配置管理器**: 创建 `router.RouteConfigManager`
2. **中间件管理器**: 创建 `middleware.MiddlewareManager`

### 🟢 低优先级 (本月内重构)
1. **数据库管理器**: 创建 `db.DatabaseManager`
2. **缓存管理器**: 创建 `cache.CacheManager`
3. **日志管理器**: 创建 `logger.LogManager`

## 📋 重构检查清单

### 第一阶段: 核心管理器
- [ ] `websocket.Manager` → `websocket.WebSocketManager`
- [ ] `queue.Manager` → `queue.TaskQueueManager`
- [ ] `ai3d.Processor` → `ai3d.AI3DProcessor`
- [ ] 更新所有引用和导入

### 第二阶段: 配置管理器
- [ ] 创建 `router.RouteConfigManager`
- [ ] 创建 `middleware.MiddlewareManager`
- [ ] 更新配置相关代码

### 第三阶段: 扩展管理器
- [ ] 创建 `db.DatabaseManager`
- [ ] 创建 `cache.CacheManager`
- [ ] 创建 `logger.LogManager`

### 第四阶段: 文档和测试
- [ ] 更新所有文档
- [ ] 更新测试代码
- [ ] 验证重构后的功能

## 🛠️ 重构示例

### 重构前
```go
// 过于通用的命名
type Manager struct {
    // ...
}

type Processor struct {
    // ...
}

type Config struct {
    // ...
}
```

### 重构后
```go
// 明确的功能标识
type WebSocketManager struct {
    // ...
}

type TaskQueueManager struct {
    // ...
}

type AI3DProcessor struct {
    // ...
}

type LLMConfig struct {
    // ...
}
```

## 📚 相关文件列表

### 需要重构的文件
- `server/internal/websocket/manager.go`
- `server/internal/queue/manager.go`
- `server/internal/ai3d/processor.go`
- `server/internal/middleware/auth.go`
- `server/internal/db/db.go`

### 已重构的文件
- `server/internal/router/manager.go` ✅
- `server/internal/router/registry.go` ✅
- `server/internal/router/config.go` ✅
- `server/internal/llm/config.go` ✅

## 🎯 重构目标

1. **提高可读性**: 从命名就能清楚知道组件的功能
2. **避免冲突**: 不同功能域的组件不会命名冲突
3. **便于维护**: 新开发者能快速理解代码结构
4. **支持扩展**: 为未来功能预留清晰的命名空间

## 📝 命名规范

### Manager 命名模式
```
[功能域][Manager]
例如：
- WebSocketManager (WebSocket管理器)
- TaskQueueManager (任务队列管理器)
- AI3DProcessor (AI3D处理器)
- LLMConfigManager (大模型配置管理器)
```

### Registry 命名模式
```
[功能域][Registry]
例如：
- RouteRegistry (路由注册器)
- LLMRegistry (大模型注册器)
```

### 具体实现命名模式
```
[提供商/类型][Manager]
例如：
- HunyuanManager (混元管理器)
- AzureManager (Azure管理器)
- BaseLLMManager (基础大模型管理器)
```

## 🚨 注意事项

1. **向后兼容**: 重构过程中保持API的向后兼容性
2. **渐进式重构**: 分阶段进行，避免一次性大规模修改
3. **测试覆盖**: 每次重构后都要运行测试确保功能正常
4. **文档同步**: 及时更新相关文档和注释
5. **团队沟通**: 重构前与团队沟通，确保理解重构的必要性

## 📅 重构时间表

- **第1周**: 完成核心管理器重构
- **第2周**: 完成配置管理器重构
- **第3周**: 完成扩展管理器重构
- **第4周**: 完成文档更新和测试验证

## 🔗 相关链接

- [命名规范文档](./NAMING_CONVENTIONS.md)
- [路由系统说明](./README.md)
- [项目架构文档](../docs/架构设计文档.md)
