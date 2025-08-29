package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// LLMProvider 大模型提供商类型
type LLMProvider string

const (
	ProviderHunyuan LLMProvider = "hunyuan" // 混元大模型
	ProviderAzure   LLMProvider = "azure"   // 微软Azure OpenAI
)

// LLMConfig 大模型配置
type LLMConfig struct {
	Provider    LLMProvider   `json:"provider"`
	APIKey      string        `json:"api_key"`
	APIEndpoint string        `json:"api_endpoint"`
	ModelName   string        `json:"model_name"`
	MaxTokens   int           `json:"max_tokens"`
	Temperature float64       `json:"temperature"`
	Timeout     time.Duration `json:"timeout"`
}

// TextToModelRequest 文字转模型请求
type TextToModelRequest struct {
	Prompt           string                 `json:"prompt"`
	ModelVersion     string                 `json:"model_version"`
	PolygonCount     string                 `json:"polygon_count"`
	Category         string                 `json:"category"`
	Style            string                 `json:"style"`
	AdditionalParams map[string]interface{} `json:"additional_params"`
}

// ImageToModelRequest 图片转模型请求
type ImageToModelRequest struct {
	ImageURL         string                 `json:"image_url"`
	ImageBase64      string                 `json:"image_base64"`
	Description      string                 `json:"description"`
	ModelVersion     string                 `json:"model_version"`
	PolygonCount     string                 `json:"polygon_count"`
	Category         string                 `json:"category"`
	Style            string                 `json:"style"`
	AdditionalParams map[string]interface{} `json:"additional_params"`
}

// ModelGenerationResponse 模型生成响应
type ModelGenerationResponse struct {
	Success      bool                   `json:"success"`
	ModelData    string                 `json:"model_data"`    // 生成的模型数据（GLB/GLTF格式的base64或URL）
	ModelFormat  string                 `json:"model_format"`  // 模型格式：glb, gltf等
	PreviewImage string                 `json:"preview_image"` // 预览图片
	Metadata     map[string]interface{} `json:"metadata"`      // 模型元数据
	Error        string                 `json:"error,omitempty"`
	Usage        *UsageInfo             `json:"usage,omitempty"`
}

// UsageInfo 使用信息
type UsageInfo struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// LLMManager 大模型管理器接口
type LLMManager interface {
	// 文字转模型
	TextToModel(req *TextToModelRequest) (*ModelGenerationResponse, error)

	// 图片转模型
	ImageToModel(req *ImageToModelRequest) (*ModelGenerationResponse, error)

	// 获取支持的模型列表
	GetSupportedModels() []string

	// 检查服务状态
	CheckHealth() error

	// 获取配置信息
	GetConfig() *LLMConfig
}

// BaseLLMManager 基础大模型管理器
type BaseLLMManager struct {
	config *LLMConfig
	client *http.Client
}

// NewBaseLLMManager 创建基础大模型管理器
func NewBaseLLMManager(config *LLMConfig) *BaseLLMManager {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &BaseLLMManager{
		config: config,
		client: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// GetConfig 获取配置信息
func (m *BaseLLMManager) GetConfig() *LLMConfig {
	return m.config
}

// CheckHealth 检查服务状态
func (m *BaseLLMManager) CheckHealth() error {
	// 基础健康检查实现
	if m.config.APIKey == "" {
		return fmt.Errorf("API密钥未配置")
	}
	if m.config.APIEndpoint == "" {
		return fmt.Errorf("API端点未配置")
	}
	return nil
}

// makeRequest 发送HTTP请求的通用方法
func (m *BaseLLMManager) makeRequest(method, url string, body interface{}) ([]byte, error) {
	var reqBody io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %v", err)
		}
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.config.APIKey)

	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
