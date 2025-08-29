# 命名规范 (Naming Conventions)

本文档定义了项目中各种Manager和Registry的命名规范，确保代码的可读性和一致性。

## 🏷️ Manager 命名规范

### 核心管理器
- `RouterManager` - 路由管理器
- `WebSocketManager` - WebSocket连接管理器
- `TaskQueueManager` - 任务队列管理器
- `AI3DProcessor` - AI3D处理管理器

### 大模型管理器
- `LLMManager` - 大模型管理器接口
- `BaseLLMManager` - 基础大模型管理器
- `HunyuanManager` - 混元大模型管理器
- `AzureManager` - Azure OpenAI大模型管理器

### 配置管理器
- `LLMConfigManager` - 大模型配置管理器
- `RouteConfigManager` - 路由配置管理器

## 🏷️ Registry 命名规范

### 路由注册器
- `RouteRegistry` - 路由注册器
- `LLMRegistry` - 大模型注册器

## 📝 命名模式

### Manager 命名模式
```
[功能域][Manager]
例如：
- RouterManager (路由管理器)
- WebSocketManager (WebSocket管理器)
- TaskQueueManager (任务队列管理器)
- AI3DProcessor (AI3D处理器)
- LLMManager (大模型管理器)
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

## 🔄 重构建议

### 当前命名
- `websocket.Manager` → `websocket.WebSocketManager`
- `queue.Manager` → `queue.TaskQueueManager`
- `ai3d.Processor` → `ai3d.AI3DProcessor`
- `llm.ConfigManager` → `llm.LLMConfigManager`

### 重构后的命名
```go
// 路由管理器
type RouterManager struct {
    engine        *gin.Engine
    wsManager     *websocket.WebSocketManager      // WebSocket管理器
    queueManager  *queue.TaskQueueManager          // 任务队列管理器
    ai3dProcessor *ai3d.AI3DProcessor             // AI3D处理器
}

// 大模型管理器
type LLMManager interface {
    TextToModel(req *TextToModelRequest) (*ModelGenerationResponse, error)
    ImageToModel(req *ImageToModelRequest) (*ModelGenerationResponse, error)
    GetSupportedModels() []string
    CheckHealth() error
    GetConfig() *LLMConfig
}

// 基础大模型管理器
type BaseLLMManager struct {
    config *LLMConfig
    client *http.Client
}

// 混元大模型管理器
type HunyuanManager struct {
    *BaseLLMManager
}

// Azure大模型管理器
type AzureManager struct {
    *BaseLLMManager
}

// 大模型配置管理器
type LLMConfigManager struct {
    configPath string
    configs    map[LLMProvider]*LLMConfig
    mu         sync.RWMutex
}

// 路由注册器
type RouteRegistry struct {
    routes map[string]*RouteInfo
    mu     sync.RWMutex
}
```

## 📋 命名检查清单

- [ ] 所有Manager都有明确的功能标识
- [ ] 所有Registry都有明确的功能标识
- [ ] 接口和实现类命名一致
- [ ] 避免使用过于通用的名称（如Manager、Registry）
- [ ] 使用描述性的前缀来区分不同功能域

## 🚀 实施步骤

1. **第一阶段**: 更新核心管理器的命名
2. **第二阶段**: 更新大模型相关管理器的命名
3. **第三阶段**: 更新配置管理器的命名
4. **第四阶段**: 更新注册器的命名
5. **第五阶段**: 更新所有引用和文档

## 📚 相关文件

- `router/manager.go` - 路由管理器
- `websocket/manager.go` - WebSocket管理器
- `queue/manager.go` - 任务队列管理器
- `ai3d/processor.go` - AI3D处理器
- `llm/manager.go` - 大模型管理器
- `llm/config.go` - 大模型配置管理器
- `router/registry.go` - 路由注册器
