package queue

import (
	"log"
	"sync"
	"time"
)

// 任务状态
const (
	TaskStatusPending   = "pending"   // 等待中
	TaskStatusRunning   = "running"   // 运行中
	TaskStatusCompleted = "completed" // 已完成
	TaskStatusFailed    = "failed"    // 失败
	TaskStatusCancelled = "cancelled" // 已取消
)

// 任务类型
const (
	TaskType3DModel = "3d_model" // 3D模型生成
)

// 任务结构
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	UserID      uint                   `json:"user_id"`
	ModelID     uint                   `json:"model_id"`
	Status      string                 `json:"status"`
	Progress    int                    `json:"progress"`
	Message     string                 `json:"message"`
	Data        map[string]interface{} `json:"data"`
	CreatedAt   time.Time              `json:"created_at"`
	StartedAt   *time.Time             `json:"started_at,omitempty"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

// 队列管理器
type Manager struct {
	tasks    map[string]*Task
	queue    chan *Task
	workers  int
	mutex    sync.RWMutex
	handlers map[string]TaskHandler
}

// 任务处理器接口
type TaskHandler func(*Task) error

// 创建新的队列管理器
func NewManager(workers int) *Manager {
	m := &Manager{
		tasks:    make(map[string]*Task),
		queue:    make(chan *Task, 1000),
		workers:  workers,
		handlers: make(map[string]TaskHandler),
	}
	
	// 启动工作协程
	for i := 0; i < workers; i++ {
		go m.worker()
	}
	
	return m
}

// 注册任务处理器
func (m *Manager) RegisterHandler(taskType string, handler TaskHandler) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.handlers[taskType] = handler
}

// 添加任务到队列
func (m *Manager) AddTask(task *Task) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	// 检查任务是否已存在
	if _, exists := m.tasks[task.ID]; exists {
		return ErrTaskAlreadyExists
	}
	
	// 设置任务状态
	task.Status = TaskStatusPending
	task.Progress = 0
	task.CreatedAt = time.Now()
	
	// 保存任务
	m.tasks[task.ID] = task
	
	// 发送到队列
	select {
	case m.queue <- task:
		log.Printf("任务 %s 已添加到队列", task.ID)
		return nil
	default:
		return ErrQueueFull
	}
}

// 获取任务状态
func (m *Manager) GetTask(taskID string) (*Task, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	task, exists := m.tasks[taskID]
	return task, exists
}

// 获取用户的所有任务
func (m *Manager) GetUserTasks(userID uint) []*Task {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	var tasks []*Task
	for _, task := range m.tasks {
		if task.UserID == userID {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

// 取消任务
func (m *Manager) CancelTask(taskID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	task, exists := m.tasks[taskID]
	if !exists {
		return ErrTaskNotFound
	}
	
	if task.Status == TaskStatusCompleted || task.Status == TaskStatusFailed {
		return ErrTaskAlreadyFinished
	}
	
	task.Status = TaskStatusCancelled
	task.Message = "任务已取消"
	now := time.Now()
	task.CompletedAt = &now
	
	log.Printf("任务 %s 已取消", taskID)
	return nil
}

// 更新任务进度
func (m *Manager) UpdateTaskProgress(taskID string, progress int, message string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	task, exists := m.tasks[taskID]
	if !exists {
		return ErrTaskNotFound
	}
	
	task.Progress = progress
	task.Message = message
	
	return nil
}

// 工作协程
func (m *Manager) worker() {
	for task := range m.queue {
		m.processTask(task)
	}
}

// 处理任务
func (m *Manager) processTask(task *Task) {
	m.mutex.Lock()
	task.Status = TaskStatusRunning
	now := time.Now()
	task.StartedAt = &now
	m.mutex.Unlock()
	
	log.Printf("开始处理任务 %s", task.ID)
	
	// 获取任务处理器
	m.mutex.RLock()
	handler, exists := m.handlers[task.Type]
	m.mutex.RUnlock()
	
	if !exists {
		m.finishTask(task, TaskStatusFailed, "未找到任务处理器")
		return
	}
	
	// 执行任务
	err := handler(task)
	if err != nil {
		m.finishTask(task, TaskStatusFailed, err.Error())
		return
	}
	
	m.finishTask(task, TaskStatusCompleted, "任务完成")
}

// 完成任务
func (m *Manager) finishTask(task *Task, status string, message string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	task.Status = status
	task.Message = message
	task.Progress = 100
	now := time.Now()
	task.CompletedAt = &now
	
	if status == TaskStatusFailed {
		task.Error = message
	}
	
	log.Printf("任务 %s 已完成，状态: %s", task.ID, status)
}

// 清理已完成的任务（保留最近7天）
func (m *Manager) CleanupTasks() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	cutoff := time.Now().AddDate(0, 0, -7)
	for id, task := range m.tasks {
		if task.Status == TaskStatusCompleted || task.Status == TaskStatusFailed || task.Status == TaskStatusCancelled {
			if task.CreatedAt.Before(cutoff) {
				delete(m.tasks, id)
				log.Printf("清理过期任务: %s", id)
			}
		}
	}
}

// 错误定义
var (
	ErrTaskNotFound      = &QueueError{"任务不存在"}
	ErrTaskAlreadyExists = &QueueError{"任务已存在"}
	ErrTaskAlreadyFinished = &QueueError{"任务已完成"}
	ErrQueueFull         = &QueueError{"队列已满"}
)

type QueueError struct {
	message string
}

func (e *QueueError) Error() string {
	return e.message
} 