package llm

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// HunyuanManager 混元大模型管理器
type HunyuanManager struct {
	*BaseLLMManager
}

// NewHunyuanManager 创建混元大模型管理器
func NewHunyuanManager(config *LLMConfig) *HunyuanManager {
	return &HunyuanManager{
		BaseLLMManager: NewBaseLLMManager(config),
	}
}

// HunyuanTextRequest 混元文字转模型请求
type HunyuanTextRequest struct {
	Model       string                 `json:"model"`
	Messages    []HunyuanMessage       `json:"messages"`
	Temperature float64                `json:"temperature"`
	MaxTokens   int                    `json:"max_tokens"`
	Stream      bool                   `json:"stream"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// HunyuanMessage 混元消息结构
type HunyuanMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// HunyuanResponse 混元响应结构
type HunyuanResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// TextToModel 文字转模型
func (m *HunyuanManager) TextToModel(req *TextToModelRequest) (*ModelGenerationResponse, error) {
	log.Printf("🔵 [混元] 开始文字转模型...")
	log.Printf("📝 [混元] 请求参数: %+v", req)

	// 构建混元API的提示词
	prompt := m.buildTextToModelPrompt(req)
	log.Printf("💬 [混元] 构建的提示词: %s", prompt)

	// 构建混元API请求
	hunyuanReq := &HunyuanTextRequest{
		Model: m.config.ModelName,
		Messages: []HunyuanMessage{
			{
				Role:    "system",
				Content: "你是一个专业的3D模型生成AI助手，能够根据文字描述生成高质量的3D模型。请根据用户的需求生成相应的3D模型数据。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: m.config.Temperature,
		MaxTokens:   m.config.MaxTokens,
		Stream:      false,
		Parameters: map[string]interface{}{
			"model_version":     req.ModelVersion,
			"polygon_count":     req.PolygonCount,
			"category":          req.Category,
			"style":             req.Style,
			"additional_params": req.AdditionalParams,
		},
	}

	log.Printf("📤 [混元] 发送请求到API端点: %s", m.config.APIEndpoint)
	log.Printf("⚙️ [混元] 请求配置: 模型=%s, 温度=%.2f, 最大令牌=%d",
		m.config.ModelName, m.config.Temperature, m.config.MaxTokens)

	// 发送请求到混元API
	respBody, err := m.makeRequest("POST", m.config.APIEndpoint, hunyuanReq)
	if err != nil {
		log.Printf("❌ [混元] API请求失败: %v", err)
		return nil, fmt.Errorf("混元API请求失败: %v", err)
	}

	log.Printf("✅ [混元] API请求成功，响应长度: %d bytes", len(respBody))

	// 解析响应
	var hunyuanResp HunyuanResponse
	if err := json.Unmarshal(respBody, &hunyuanResp); err != nil {
		log.Printf("❌ [混元] 解析响应失败: %v", err)
		return nil, fmt.Errorf("解析混元响应失败: %v", err)
	}

	log.Printf("📊 [混元] 响应解析成功: ID=%s, 模型=%s, 选择数=%d",
		hunyuanResp.ID, hunyuanResp.Model, len(hunyuanResp.Choices))

	// 处理响应并转换为标准格式
	return m.processHunyuanResponse(&hunyuanResp, req)
}

// ImageToModel 图片转模型
func (m *HunyuanManager) ImageToModel(req *ImageToModelRequest) (*ModelGenerationResponse, error) {
	log.Printf("🖼️ [混元] 开始图片转模型...")
	log.Printf("📝 [混元] 请求参数: %+v", req)

	// 构建混元API的提示词
	prompt := m.buildImageToModelPrompt(req)
	log.Printf("💬 [混元] 构建的提示词: %s", prompt)

	// 构建混元API请求（支持多模态）
	hunyuanReq := &HunyuanTextRequest{
		Model: m.config.ModelName,
		Messages: []HunyuanMessage{
			{
				Role:    "system",
				Content: "你是一个专业的3D模型生成AI助手，能够根据图片和描述生成高质量的3D模型。请根据用户提供的图片和需求生成相应的3D模型数据。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: m.config.Temperature,
		MaxTokens:   m.config.MaxTokens,
		Stream:      false,
		Parameters: map[string]interface{}{
			"image_url":         req.ImageURL,
			"image_base64":      req.ImageBase64,
			"model_version":     req.ModelVersion,
			"polygon_count":     req.PolygonCount,
			"category":          req.Category,
			"style":             req.Style,
			"additional_params": req.AdditionalParams,
		},
	}

	log.Printf("📤 [混元] 发送图片转模型请求到API端点: %s", m.config.APIEndpoint)
	log.Printf("🖼️ [混元] 图片信息: URL=%s, Base64长度=%d",
		req.ImageURL, len(req.ImageBase64))
	log.Printf("⚙️ [混元] 模型参数: 版本=%s, 面数=%s, 分类=%s, 风格=%s",
		req.ModelVersion, req.PolygonCount, req.Category, req.Style)

	// 发送请求到混元API
	respBody, err := m.makeRequest("POST", m.config.APIEndpoint, hunyuanReq)
	if err != nil {
		log.Printf("❌ [混元] 图片转模型API请求失败: %v", err)
		return nil, fmt.Errorf("混元API请求失败: %v", err)
	}

	log.Printf("✅ [混元] 图片转模型API请求成功，响应长度: %d bytes", len(respBody))

	// 解析响应
	var hunyuanResp HunyuanResponse
	if err := json.Unmarshal(respBody, &hunyuanResp); err != nil {
		log.Printf("❌ [混元] 图片转模型响应解析失败: %v", err)
		return nil, fmt.Errorf("解析混元响应失败: %v", err)
	}

	log.Printf("📊 [混元] 图片转模型响应解析成功: ID=%s, 模型=%s, 选择数=%d",
		hunyuanResp.ID, hunyuanResp.Model, len(hunyuanResp.Choices))

	// 处理响应并转换为标准格式
	return m.processHunyuanResponse(&hunyuanResp, req)
}

// buildTextToModelPrompt 构建文字转模型的提示词
func (m *HunyuanManager) buildTextToModelPrompt(req *TextToModelRequest) string {
	var prompt strings.Builder

	prompt.WriteString(fmt.Sprintf("请根据以下描述生成3D模型：\n\n"))
	prompt.WriteString(fmt.Sprintf("描述：%s\n", req.Prompt))
	prompt.WriteString(fmt.Sprintf("模型版本：%s\n", req.ModelVersion))
	prompt.WriteString(fmt.Sprintf("多边形数量：%s\n", req.PolygonCount))
	prompt.WriteString(fmt.Sprintf("类别：%s\n", req.Category))

	if req.Style != "" {
		prompt.WriteString(fmt.Sprintf("风格：%s\n", req.Style))
	}

	if len(req.AdditionalParams) > 0 {
		prompt.WriteString("额外参数：\n")
		for key, value := range req.AdditionalParams {
			prompt.WriteString(fmt.Sprintf("- %s: %v\n", key, value))
		}
	}

	prompt.WriteString("\n请生成符合要求的3D模型数据，包括模型文件、预览图片和元数据信息。")

	return prompt.String()
}

// buildImageToModelPrompt 构建图片转模型的提示词
func (m *HunyuanManager) buildImageToModelPrompt(req *ImageToModelRequest) string {
	var prompt strings.Builder

	prompt.WriteString(fmt.Sprintf("请根据以下图片和描述生成3D模型：\n\n"))

	if req.ImageURL != "" {
		prompt.WriteString(fmt.Sprintf("图片URL：%s\n", req.ImageURL))
	}

	if req.Description != "" {
		prompt.WriteString(fmt.Sprintf("描述：%s\n", req.Description))
	}

	prompt.WriteString(fmt.Sprintf("模型版本：%s\n", req.ModelVersion))
	prompt.WriteString(fmt.Sprintf("多边形数量：%s\n", req.PolygonCount))
	prompt.WriteString(fmt.Sprintf("类别：%s\n", req.Category))

	if req.Style != "" {
		prompt.WriteString(fmt.Sprintf("风格：%s\n", req.Style))
	}

	if len(req.AdditionalParams) > 0 {
		prompt.WriteString("额外参数：\n")
		for key, value := range req.AdditionalParams {
			prompt.WriteString(fmt.Sprintf("- %s: %v\n", key, value))
		}
	}

	prompt.WriteString("\n请分析图片内容，并根据描述生成符合要求的3D模型数据，包括模型文件、预览图片和元数据信息。")

	return prompt.String()
}

// processHunyuanResponse 处理混元API响应
func (m *HunyuanManager) processHunyuanResponse(hunyuanResp *HunyuanResponse, req interface{}) (*ModelGenerationResponse, error) {
	if len(hunyuanResp.Choices) == 0 {
		return nil, fmt.Errorf("混元API未返回有效选择")
	}

	choice := hunyuanResp.Choices[0]
	content := choice.Message.Content

	// 这里需要根据混元API的实际返回格式来解析模型数据
	// 由于混元API可能返回的是文本描述，我们需要进一步处理

	// 尝试从内容中提取模型数据（这里需要根据实际API响应格式调整）
	modelData, modelFormat, previewImage, metadata := m.extractModelDataFromContent(content)

	response := &ModelGenerationResponse{
		Success:      true,
		ModelData:    modelData,
		ModelFormat:  modelFormat,
		PreviewImage: previewImage,
		Metadata:     metadata,
		Usage: &UsageInfo{
			PromptTokens:     hunyuanResp.Usage.PromptTokens,
			CompletionTokens: hunyuanResp.Usage.CompletionTokens,
			TotalTokens:      hunyuanResp.Usage.TotalTokens,
		},
	}

	return response, nil
}

// extractModelDataFromContent 从混元API返回的内容中提取模型数据
func (m *HunyuanManager) extractModelDataFromContent(content string) (modelData, modelFormat, previewImage string, metadata map[string]interface{}) {
	// 这里需要根据混元API的实际返回格式来实现
	// 可能返回的是JSON格式的模型数据，或者是文本描述

	metadata = make(map[string]interface{})

	// 尝试解析JSON格式的响应
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(content), &jsonData); err == nil {
		// 成功解析JSON，提取模型数据
		if modelDataVal, ok := jsonData["model_data"].(string); ok {
			modelData = modelDataVal
		}
		if formatVal, ok := jsonData["model_format"].(string); ok {
			modelFormat = formatVal
		}
		if previewVal, ok := jsonData["preview_image"].(string); ok {
			previewImage = previewVal
		}
		if metadataVal, ok := jsonData["metadata"].(map[string]interface{}); ok {
			metadata = metadataVal
		}
	} else {
		// 如果不是JSON格式，尝试从文本中提取信息
		// 这里可以根据实际需要实现文本解析逻辑
		modelData = content // 暂时使用原始内容
		modelFormat = "glb" // 默认格式
		metadata["raw_response"] = content
	}

	return
}

// GetSupportedModels 获取支持的模型列表
func (m *HunyuanManager) GetSupportedModels() []string {
	return []string{
		"hunyuan-pro",
		"hunyuan-plus",
		"hunyuan-standard",
	}
}
