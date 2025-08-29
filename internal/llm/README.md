# 大模型管理器 (LLM Manager)

这是一个用于集成混元大模型和微软Azure OpenAI大模型的统一管理器，支持文字转模型和图片转模型功能。

## 功能特性

- 🚀 支持多种大模型提供商（混元、Azure OpenAI）
- 📝 文字转3D模型
- 🖼️ 图片转3D模型
- ⚙️ 灵活的配置管理
- 🔒 安全的API密钥管理
- 📊 健康状态监控
- 🔄 热配置更新

## 架构设计

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   LLMController │    │   LLMService    │    │  LLMFactory     │
│   (HTTP API)    │───▶│   (业务逻辑)     │───▶│  (工厂管理)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │                       │
                                ▼                       ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │ ConfigManager   │    │ HunyuanManager  │
                       │ (配置管理)      │    │ (混元实现)      │
                       └─────────────────┘    └─────────────────┘
                                                       │
                                                       ▼
                                              ┌─────────────────┐
                                              │  AzureManager   │
                                              │ (Azure实现)     │
                                              └─────────────────┘
```

## 快速开始

### 1. 基本使用

```go
package main

import (
    "word_go_plus_server/internal/llm"
    "word_go_plus_server/internal/services"
)

func main() {
    // 创建大模型服务
    llmService := services.NewLLMService()
    
    // 文字转模型
    req := &llm.TextToModelRequest{
        Prompt:       "一个可爱的小猫3D模型",
        ModelVersion: "v1.0",
        PolygonCount: "1000",
        Category:     "动物",
        Style:        "卡通",
    }
    
    response, err := llmService.TextToModel(llm.ProviderHunyuan, req)
    if err != nil {
        log.Printf("文字转模型失败: %v", err)
        return
    }
    
    log.Printf("模型生成成功: %+v", response)
}
```

### 2. 配置管理

```go
// 创建配置管理器
configManager := llm.NewConfigManager("configs/llm_config.json")

// 设置混元配置
hunyuanConfig := &llm.LLMConfig{
    Provider:    llm.ProviderHunyuan,
    APIKey:      "your_api_key_here",
    APIEndpoint: "https://api.hunyuan.tencent.com/v1/chat/completions",
    ModelName:   "hunyuan-pro",
    MaxTokens:   4000,
    Temperature: 0.7,
    Timeout:     60 * time.Second,
}

err := configManager.SetConfig(llm.ProviderHunyuan, hunyuanConfig)
```

### 3. 工厂管理

```go
// 创建工厂管理器
factory := llm.NewLLMFactory()

// 注册管理器
config := &llm.LLMConfig{...}
manager, err := factory.CreateManager(config)
if err != nil {
    log.Printf("创建管理器失败: %v", err)
    return
}

err = factory.RegisterManager(config.Provider, manager)
```

## API接口

### 文字转模型

```http
POST /api/llm/generation/text/:provider
Authorization: Bearer <token>
Content-Type: application/json

{
    "prompt": "一个可爱的小猫3D模型",
    "model_version": "v1.0",
    "polygon_count": "1000",
    "category": "动物",
    "style": "卡通",
    "additional_params": {
        "texture_quality": "high",
        "animation": false
    }
}
```

### 图片转模型

```http
POST /api/llm/generation/image/:provider
Authorization: Bearer <token>
Content-Type: application/json

{
    "image_url": "https://example.com/cat.jpg",
    "description": "根据这张图片生成3D模型",
    "model_version": "v1.0",
    "polygon_count": "1000",
    "category": "动物",
    "style": "写实"
}
```

### 获取提供商列表

```http
GET /api/llm/providers
Authorization: Bearer <token>
```

### 健康检查

```http
GET /api/llm/health
Authorization: Bearer <token>
```

### 配置管理

```http
GET /api/llm/config/:provider
Authorization: Bearer <token>

PUT /api/llm/config/:provider
Authorization: Bearer <token>
Content-Type: application/json

{
    "api_key": "new_api_key",
    "api_endpoint": "https://new.endpoint.com",
    "model_name": "new-model",
    "max_tokens": 8000,
    "temperature": 0.5,
    "timeout": 120
}
```

## 配置说明

### 混元大模型配置

```json
{
    "hunyuan": {
        "provider": "hunyuan",
        "api_key": "your_api_key_here",
        "api_endpoint": "https://api.hunyuan.tencent.com/v1/chat/completions",
        "model_name": "hunyuan-pro",
        "max_tokens": 4000,
        "temperature": 0.7,
        "timeout": 60
    }
}
```

### Azure OpenAI配置

```json
{
    "azure": {
        "provider": "azure",
        "api_key": "your_api_key_here",
        "api_endpoint": "https://your-resource.openai.azure.com/openai/deployments/your-deployment/chat/completions?api-version=2024-02-15-preview",
        "model_name": "gpt-4",
        "max_tokens": 4000,
        "temperature": 0.7,
        "timeout": 60
    }
}
```

## 环境变量

可以通过环境变量来配置API密钥：

```bash
export HUNYUAN_API_KEY="your_hunyuan_api_key"
export AZURE_API_KEY="your_azure_api_key"
```

## 错误处理

所有API调用都会返回统一的错误格式：

```json
{
    "code": 1,
    "message": "错误描述"
}
```

常见错误码：
- `1`: 业务错误
- `400`: 请求参数错误
- `401`: 未授权
- `500`: 服务器内部错误

## 扩展开发

### 添加新的提供商

1. 实现 `LLMManager` 接口
2. 在 `LLMFactory.CreateManager` 中添加新的case
3. 在配置管理器中添加默认配置

```go
// 示例：添加新的提供商
type NewProviderManager struct {
    *BaseLLMManager
}

func NewNewProviderManager(config *LLMConfig) *NewProviderManager {
    return &NewProviderManager{
        BaseLLMManager: NewBaseLLMManager(config),
    }
}

// 实现接口方法...
```

### 自定义提示词

可以通过继承现有的管理器来自定义提示词：

```go
type CustomHunyuanManager struct {
    *HunyuanManager
}

func (m *CustomHunyuanManager) buildTextToModelPrompt(req *TextToModelRequest) string {
    // 自定义提示词逻辑
    return "自定义提示词: " + req.Prompt
}
```

## 注意事项

1. **API密钥安全**: 请妥善保管API密钥，不要将其提交到代码仓库
2. **速率限制**: 注意各提供商的API调用频率限制
3. **错误重试**: 建议实现指数退避的重试机制
4. **日志记录**: 建议记录所有API调用的日志，便于问题排查
5. **监控告警**: 建议实现健康检查和告警机制

## 许可证

本项目采用 MIT 许可证。
