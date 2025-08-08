package ai3d

import (
	"fmt"
	"log"
	"time"

	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
	"word_go_plus_server/internal/queue"
	"word_go_plus_server/internal/utils"
	"word_go_plus_server/internal/websocket"
)

// AI3D处理器
type Processor struct {
	wsManager    *websocket.Manager
	queueManager *queue.Manager
}

// 创建新的AI3D处理器
func NewProcessor(wsManager *websocket.Manager, queueManager *queue.Manager) *Processor {
	p := &Processor{
		wsManager:    wsManager,
		queueManager: queueManager,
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
		"input_type":     inputType,
		"input_content":  inputContent,
		"model_version":  modelVersion,
		"polygon_count":  polygonCount,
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

// 使用队列的模拟建模步骤
func (p *Processor) executeModelingStepsWithQueue(task *queue.Task) error {
	modelID := task.ModelID
	userID := task.UserID
	
	steps := []struct {
		name     string
		duration time.Duration
		progress int
	}{
		{"初始化模型", 2 * time.Second, 10},
		{"分析输入内容", 3 * time.Second, 25},
		{"生成3D结构", 5 * time.Second, 50},
		{"优化模型", 3 * time.Second, 75},
		{"生成纹理", 2 * time.Second, 90},
		{"完成生成", 1 * time.Second, 100},
	}

	for _, step := range steps {
		// 更新任务状态
		if p.queueManager != nil {
			p.queueManager.UpdateTaskProgress(task.ID, step.progress, step.name)
		}
		
		// 发送WebSocket通知
		if p.wsManager != nil {
			p.wsManager.SendProgress(userID, modelID, "processing", step.progress, step.name)
		}
		
		// 模拟处理时间
		time.Sleep(step.duration)
	}

	// 更新模型状态为完成（需要实际的模型文件路径）
	p.updateModelSuccess(modelID, "", "")
	
	// 更新用户作品统计
	if err := utils.UpdateUserWorksCount(userID); err != nil {
		log.Printf("更新用户作品统计失败: %v", err)
	}
	
	// 发送完成通知
	if p.wsManager != nil {
		p.wsManager.SendStatus(userID, modelID, "completed", "模型生成完成")
	}
	
	// 更新任务状态
	if p.queueManager != nil {
		p.queueManager.UpdateTaskProgress(task.ID, 100, "生成完成")
	}

	return nil
}

// 直接执行建模步骤（兼容性）
func (p *Processor) executeModelingSteps(modelID uint, userID uint, inputType string, inputContent string) {
	steps := []struct {
		name     string
		duration time.Duration
		progress int
	}{
		{"初始化模型", 2 * time.Second, 10},
		{"分析输入内容", 3 * time.Second, 25},
		{"生成3D结构", 5 * time.Second, 50},
		{"优化模型", 3 * time.Second, 75},
		{"生成纹理", 2 * time.Second, 90},
		{"完成生成", 1 * time.Second, 100},
	}

	for _, step := range steps {
		// 发送WebSocket通知
		if p.wsManager != nil {
			p.wsManager.SendProgress(userID, modelID, "processing", step.progress, step.name)
		}
		
		// 模拟处理时间
		time.Sleep(step.duration)
	}

	// 更新模型状态为完成（需要实际的模型文件路径）
	p.updateModelSuccess(modelID, "", "")
	
	// 更新用户作品统计
	if err := utils.UpdateUserWorksCount(userID); err != nil {
		log.Printf("更新用户作品统计失败: %v", err)
	}
	
	// 发送完成通知
	if p.wsManager != nil {
		p.wsManager.SendStatus(userID, modelID, "completed", "模型生成完成")
	}
}

// 更新模型成功状态
func (p *Processor) updateModelSuccess(modelID uint, outputURL, thumbnailURL string) {
	var model models.AI3DModel
	if err := db.DB.First(&model, modelID).Error; err != nil {
		log.Printf("查找模型失败: %v", err)
		return
	}

	model.Status = "completed"
	model.OutputURL = outputURL
	model.ThumbnailURL = thumbnailURL
	model.GenerationTime = int(time.Now().Unix())

	if err := db.DB.Save(&model).Error; err != nil {
		log.Printf("更新模型状态失败: %v", err)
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

	// 更新模型状态
	var model models.AI3DModel
	if err := db.DB.First(&model, modelID).Error; err != nil {
		return fmt.Errorf("查找模型失败: %v", err)
	}

	model.Status = "cancelled"
	if err := db.DB.Save(&model).Error; err != nil {
		return fmt.Errorf("更新模型状态失败: %v", err)
	}

	// 发送WebSocket通知
	if p.wsManager != nil {
		p.wsManager.SendStatus(userID, modelID, "cancelled", "任务已取消")
	}

	return nil
} 