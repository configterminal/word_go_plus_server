package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AzureManager 微软Azure OpenAI大模型管理器
type AzureManager struct {
	*BaseLLMManager
}

// NewAzureManager 创建微软Azure OpenAI大模型管理器
func NewAzureManager(config *LLMConfig) *AzureManager {
	return &AzureManager{
		BaseLLMManager: NewBaseLLMManager(config),
	}
}

// TextToModel 文字转模型
func (m *AzureManager) TextToModel(req *TextToModelRequest) (*ModelGenerationResponse, error) {
	prompt := m.buildTextToModelPrompt(req)

	azureReq := map[string]interface{}{
		"messages": []map[string]string{
			{"role": "system", "content": "你是一个专业的3D模型生成AI助手"},
			{"role": "user", "content": prompt},
		},
		"temperature": m.config.Temperature,
		"max_tokens":  m.config.MaxTokens,
	}

	respBody, err := m.makeRequest("POST", m.config.APIEndpoint, azureReq)
	if err != nil {
		return nil, fmt.Errorf("Azure OpenAI API请求失败: %v", err)
	}

	var azureResp map[string]interface{}
	if err := json.Unmarshal(respBody, &azureResp); err != nil {
		return nil, fmt.Errorf("解析Azure OpenAI响应失败: %v", err)
	}

	return m.processAzureResponse(azureResp, req)
}

// ImageToModel 图片转模型
func (m *AzureManager) ImageToModel(req *ImageToModelRequest) (*ModelGenerationResponse, error) {
	prompt := m.buildImageToModelPrompt(req)

	azureReq := map[string]interface{}{
		"messages": []map[string]string{
			{"role": "system", "content": "你是一个专业的3D模型生成AI助手"},
			{"role": "user", "content": prompt},
		},
		"temperature": m.config.Temperature,
		"max_tokens":  m.config.MaxTokens,
	}

	respBody, err := m.makeRequest("POST", m.config.APIEndpoint, azureReq)
	if err != nil {
		return nil, fmt.Errorf("Azure OpenAI API请求失败: %v", err)
	}

	var azureResp map[string]interface{}
	if err := json.Unmarshal(respBody, &azureResp); err != nil {
		return nil, fmt.Errorf("解析Azure OpenAI响应失败: %v", err)
	}

	return m.processAzureResponse(azureResp, req)
}

// buildTextToModelPrompt 构建文字转模型的提示词
func (m *AzureManager) buildTextToModelPrompt(req *TextToModelRequest) string {
	var prompt strings.Builder
	prompt.WriteString(fmt.Sprintf("请根据以下描述生成3D模型：\n\n"))
	prompt.WriteString(fmt.Sprintf("描述：%s\n", req.Prompt))
	prompt.WriteString(fmt.Sprintf("模型版本：%s\n", req.ModelVersion))
	prompt.WriteString(fmt.Sprintf("多边形数量：%s\n", req.PolygonCount))
	prompt.WriteString(fmt.Sprintf("类别：%s\n", req.Category))

	if req.Style != "" {
		prompt.WriteString(fmt.Sprintf("风格：%s\n", req.Style))
	}

	prompt.WriteString("\n请生成符合要求的3D模型数据。")
	return prompt.String()
}

// buildImageToModelPrompt 构建图片转模型的提示词
func (m *AzureManager) buildImageToModelPrompt(req *ImageToModelRequest) string {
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

	prompt.WriteString("\n请分析图片内容，并根据描述生成符合要求的3D模型数据。")
	return prompt.String()
}

// processAzureResponse 处理Azure OpenAI API响应
func (m *AzureManager) processAzureResponse(azureResp map[string]interface{}, req interface{}) (*ModelGenerationResponse, error) {
	choices, ok := azureResp["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return nil, fmt.Errorf("Azure OpenAI API未返回有效选择")
	}

	choice := choices[0].(map[string]interface{})
	message := choice["message"].(map[string]interface{})
	content := message["content"].(string)

	// 尝试从内容中提取模型数据
	modelData, modelFormat, previewImage, metadata := m.extractModelDataFromContent(content)

	response := &ModelGenerationResponse{
		Success:      true,
		ModelData:    modelData,
		ModelFormat:  modelFormat,
		PreviewImage: previewImage,
		Metadata:     metadata,
	}

	return response, nil
}

// extractModelDataFromContent 从Azure OpenAI返回的内容中提取模型数据
func (m *AzureManager) extractModelDataFromContent(content string) (modelData, modelFormat, previewImage string, metadata map[string]interface{}) {
	metadata = make(map[string]interface{})

	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(content), &jsonData); err == nil {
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
		modelData = content
		modelFormat = "glb"
		metadata["raw_response"] = content
	}

	return
}

// GetSupportedModels 获取支持的模型列表
func (m *AzureManager) GetSupportedModels() []string {
	return []string{
		"gpt-4",
		"gpt-4-turbo",
		"gpt-4-vision-preview",
		"gpt-3.5-turbo",
	}
}
