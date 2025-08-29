package ai3d

import (
	"fmt"
	"log"
	"time"

	"word_go_plus_server/internal/llm"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/services"
	"word_go_plus_server/internal/utils"
	"word_go_plus_server/internal/websocket"
)

// AI3D处理器
type Processor struct {
	wsManager     *websocket.Manager
	queueManager  *queue.Manager
	ai3dService   *services.AI3DService
	llmFactory    *llm.LLMFactory
	configManager *ConfigManager
}

// 创建新的AI3D处理器
func NewProcessor(wsManager *websocket.Manager, queueManager *queue.Manager) *Processor {
	p := &Processor{
		wsManager:     wsManager,
		queueManager:  queueManager,
		ai3dService:   services.NewAI3DService(),
		llmFactory:    llm.NewLLMFactory(),
		configManager: NewConfigManager(""),
	}

	if queueManager != nil {
		queueManager.RegisterHandler(queue.TaskType3DModel, p.handle3DModelTask)
	}
	return p
}

// 处理3D模型任务
func (p *Processor) ProcessModel(modelID uint, userID uint, inputType string, inputContent string, modelVersion string, polygonCount string) error {
	// 创建任务数据
	taskData := map[string]interface{}{
		"input_type":    inputType,
		"input_content": inputContent,
		"model_version": modelVersion,
		"polygon_count": polygonCount,
	}

	// 添加到队列
	task := &queue.Task{
		ID:       fmt.Sprintf("task_%d_%d", modelID, time.Now().Unix()),
		Type:     queue.TaskType3DModel,
		UserID:   userID,
		ModelID:  modelID,
		Status:   "pending",
		Progress: 0,
		Message:  "任务已创建，等待处理",
		Data:     taskData,
	}

	if p.queueManager != nil {
		p.queueManager.AddTask(task)
		log.Printf("任务已添加到队列: %s", task.ID)
	} else {
		// 如果没有队列管理器，直接处理
		go p.executeModelingSteps(modelID, userID, inputType, inputContent)
	}

	// 发送WebSocket通知
	if p.wsManager != nil {
		p.wsManager.SendStatus(userID, modelID, "pending", "任务已创建，等待处理")
	}

	return nil
}

// 使用LLM生成3D模型
func (p *Processor) generateModelWithLLM(modelID uint, userID uint, inputType string, inputContent string, modelVersion string, polygonCount string) error {
	// 根据输入类型选择LLM提供商
	var provider llm.LLMProvider
	var err error

	switch inputType {
	case "text":
		// 文字转模型，优先使用混元
		provider = llm.ProviderHunyuan
		// 检查混元是否可用，如果不可用则使用Azure
		if manager, err := p.llmFactory.GetManager(provider); err != nil || manager.CheckHealth() != nil {
			provider = llm.ProviderAzure
		}
	case "image":
		// 图片转模型，优先使用Azure（支持多模态）
		provider = llm.ProviderAzure
		// 检查Azure是否可用，如果不可用则使用混元
		if manager, err := p.llmFactory.GetManager(provider); err != nil || manager.CheckHealth() != nil {
			provider = llm.ProviderHunyuan
		}
	default:
		provider = llm.ProviderHunyuan
	}

	// 获取LLM管理器
	manager, err := p.llmFactory.GetManager(provider)
	if err != nil {
		return fmt.Errorf("获取LLM管理器失败: %v", err)
	}

	// 构建请求
	var llmResponse *llm.ModelGenerationResponse

	if inputType == "text" {
		// 文字转模型
		textReq := &llm.TextToModelRequest{
			Prompt:       inputContent,
			ModelVersion: modelVersion,
			PolygonCount: polygonCount,
			Style:        "realistic",
			Category:     "3d_model",
			AdditionalParams: map[string]interface{}{
				"quality": "high",
				"format":  "glb",
			},
		}

		llmResponse, err = manager.TextToModel(textReq)
	} else if inputType == "image" {
		// 图片转模型
		imageReq := &llm.ImageToModelRequest{
			ImageBase64:  inputContent, // 这里应该是base64编码的图片数据
			Description:  "基于图片生成3D模型",
			ModelVersion: modelVersion,
			PolygonCount: polygonCount,
			Style:        "realistic",
			Category:     "3d_model",
			AdditionalParams: map[string]interface{}{
				"quality": "high",
				"format":  "glb",
			},
		}

		llmResponse, err = manager.ImageToModel(imageReq)
	}

	if err != nil {
		return fmt.Errorf("LLM模型生成失败: %v", err)
	}

	// 处理LLM响应
	if llmResponse != nil && llmResponse.Success {
		// 更新模型状态为成功
		modelData := llmResponse.ModelData
		previewImage := llmResponse.PreviewImage

		if err := p.ai3dService.UpdateModelSuccess(modelID, modelData, previewImage); err != nil {
			log.Printf("更新模型状态失败: %v", err)
		}

		// 发送WebSocket通知
		if p.wsManager != nil {
			p.wsManager.SendStatus(userID, modelID, "completed", "模型生成完成")
		}

		log.Printf("模型生成成功，模型ID: %d, 提供商: %s", modelID, provider)
	} else {
		// 生成失败
		errorMsg := "模型生成失败"
		if llmResponse != nil {
			errorMsg = llmResponse.Error
		}

		if err := p.ai3dService.UpdateModelStatus(modelID, "failed"); err != nil {
			log.Printf("更新模型状态失败: %v", err)
		}

		// 发送WebSocket通知
		if p.wsManager != nil {
			p.wsManager.SendStatus(userID, modelID, "failed", errorMsg)
		}

		return fmt.Errorf("模型生成失败: %s", errorMsg)
	}

	// 更新用户作品统计
	if err := utils.UpdateUserWorksCount(userID); err != nil {
		log.Printf("更新用户作品统计失败: %v", err)
	}

	return nil
}

// 处理3D模型任务（队列处理器）
func (p *Processor) handle3DModelTask(task *queue.Task) error {
	modelID := task.ModelID
	userID := task.UserID

	// 获取输入数据（用于日志记录）
	inputType, _ := task.Data["input_type"].(string)
	inputContent, _ := task.Data["input_content"].(string)

	log.Printf("开始处理3D模型任务: %s, 模型ID: %d, 用户ID: %d, 输入类型: %s, 输入内容: %s",
		task.ID, modelID, userID, inputType, inputContent)

	// 使用模拟处理
	return p.executeModelingStepsWithQueue(task)
}

// 使用队列的LLM模型生成
func (p *Processor) executeModelingStepsWithQueue(task *queue.Task) error {
	modelID := task.ModelID
	userID := task.UserID

	// 获取输入数据
	inputType, _ := task.Data["input_type"].(string)
	inputContent, _ := task.Data["input_content"].(string)
	modelVersion, _ := task.Data["model_version"].(string)
	polygonCount, _ := task.Data["polygon_count"].(string)

	// 更新任务状态为处理中
	if p.queueManager != nil {
		p.queueManager.UpdateTaskProgress(task.ID, 10, "正在初始化LLM模型生成")
	}

	// 发送WebSocket通知
	if p.wsManager != nil {
		p.wsManager.SendProgress(userID, modelID, "processing", 10, "正在初始化LLM模型生成")
	}

	// 使用LLM生成模型
	err := p.generateModelWithLLM(modelID, userID, inputType, inputContent, modelVersion, polygonCount)
	if err != nil {
		// 更新任务状态为失败
		if p.queueManager != nil {
			p.queueManager.UpdateTaskProgress(task.ID, 0, "生成失败: "+err.Error())
		}
		return err
	}

	// 更新任务状态为完成
	if p.queueManager != nil {
		p.queueManager.UpdateTaskProgress(task.ID, 100, "生成完成")
	}

	return nil
}

// 直接执行LLM模型生成（兼容性）
func (p *Processor) executeModelingSteps(modelID uint, userID uint, inputType string, inputContent string) {
	// 发送WebSocket通知
	if p.wsManager != nil {
		p.wsManager.SendProgress(userID, modelID, "processing", 10, "正在初始化LLM模型生成")
	}

	// 使用默认参数
	modelVersion := "1.0"
	polygonCount := "medium"

	// 使用LLM生成模型
	err := p.generateModelWithLLM(modelID, userID, inputType, inputContent, modelVersion, polygonCount)
	if err != nil {
		log.Printf("模型生成失败: %v", err)

		// 发送失败通知
		if p.wsManager != nil {
			p.wsManager.SendStatus(userID, modelID, "failed", "模型生成失败: "+err.Error())
		}
	}
}

// 取消模型生成
func (p *Processor) CancelModel(modelID uint, userID uint) error {
	// 尝试取消队列中的任务
	if p.queueManager != nil {
		// 查找相关的任务
		tasks := p.queueManager.GetUserTasks(userID)
		for _, task := range tasks {
			if task.ModelID == modelID && (task.Status == "pending" || task.Status == "processing") {
				p.queueManager.CancelTask(task.ID)
				break
			}
		}
	}

	// 通过Service层更新模型状态
	err := p.ai3dService.UpdateModelStatus(modelID, "cancelled")
	if err != nil {
		return fmt.Errorf("更新模型状态失败: %v", err)
	}

	// 发送WebSocket通知
	if p.wsManager != nil {
		p.wsManager.SendStatus(userID, modelID, "cancelled", "任务已取消")
	}

	return nil
}
