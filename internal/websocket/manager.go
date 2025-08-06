package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// 升级器配置
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境中应该更严格
	},
}

// 消息类型
const (
	MessageTypeProgress = "progress"
	MessageTypeStatus   = "status"
	MessageTypeError    = "error"
	MessageTypeComplete = "complete"
)

// 进度消息结构
type ProgressMessage struct {
	Type      string `json:"type"`
	ModelID   uint   `json:"model_id"`
	Step      string `json:"step"`
	Progress  int    `json:"progress"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// 状态消息结构
type StatusMessage struct {
	Type      string `json:"type"`
	ModelID   uint   `json:"model_id"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// 客户端连接
type Client struct {
	ID       string
	UserID   uint
	Conn     *websocket.Conn
	Send     chan []byte
	Manager  *Manager
}

// WebSocket管理器
type Manager struct {
	clients    map[string]*Client
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
}

// 创建新的管理器
func NewManager() *Manager {
	return &Manager{
		clients:    make(map[string]*Client),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// 启动管理器
func (m *Manager) Start() {
	for {
		select {
		case client := <-m.register:
			m.mutex.Lock()
			m.clients[client.ID] = client
			m.mutex.Unlock()
			log.Printf("客户端 %s 已连接", client.ID)

		case client := <-m.unregister:
			m.mutex.Lock()
			if _, ok := m.clients[client.ID]; ok {
				delete(m.clients, client.ID)
				close(client.Send)
			}
			m.mutex.Unlock()
			log.Printf("客户端 %s 已断开", client.ID)

		case message := <-m.broadcast:
			m.mutex.RLock()
			for _, client := range m.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(m.clients, client.ID)
				}
			}
			m.mutex.RUnlock()
		}
	}
}

// 向特定用户发送消息
func (m *Manager) SendToUser(userID uint, message []byte) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	for _, client := range m.clients {
		if client.UserID == userID {
			select {
			case client.Send <- message:
			default:
				close(client.Send)
				delete(m.clients, client.ID)
			}
		}
	}
}

// 向所有用户广播消息
func (m *Manager) Broadcast(message []byte) {
	m.broadcast <- message
}

// 发送进度消息
func (m *Manager) SendProgress(userID uint, modelID uint, step string, progress int, message string) {
	progressMsg := ProgressMessage{
		Type:      MessageTypeProgress,
		ModelID:   modelID,
		Step:      step,
		Progress:  progress,
		Message:   message,
		Timestamp: getCurrentTimestamp(),
	}
	
	msgBytes, err := json.Marshal(progressMsg)
	if err != nil {
		log.Printf("序列化进度消息失败: %v", err)
		return
	}
	
	m.SendToUser(userID, msgBytes)
}

// 发送状态消息
func (m *Manager) SendStatus(userID uint, modelID uint, status string, message string) {
	statusMsg := StatusMessage{
		Type:      MessageTypeStatus,
		ModelID:   modelID,
		Status:    status,
		Message:   message,
		Timestamp: getCurrentTimestamp(),
	}
	
	msgBytes, err := json.Marshal(statusMsg)
	if err != nil {
		log.Printf("序列化状态消息失败: %v", err)
		return
	}
	
	m.SendToUser(userID, msgBytes)
}

// 客户端读取消息
func (c *Client) readPump() {
	defer func() {
		c.Manager.unregister <- c
		c.Conn.Close()
	}()
	
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("读取消息错误: %v", err)
			}
			break
		}
		
		// 处理接收到的消息
		log.Printf("收到来自客户端 %s 的消息: %s", c.ID, string(message))
	}
}

// 客户端写入消息
func (c *Client) writePump() {
	defer func() {
		c.Conn.Close()
	}()
	
	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			
			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

// 处理WebSocket连接
func (m *Manager) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 从查询参数获取用户ID
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "缺少用户ID", http.StatusBadRequest)
		return
	}
	
	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("升级WebSocket连接失败: %v", err)
		return
	}
	
	// 创建客户端
	client := &Client{
		ID:      userID,
		UserID:  parseUint(userID),
		Conn:    conn,
		Send:    make(chan []byte, 256),
		Manager: m,
	}
	
	// 注册客户端
	m.register <- client
	
	// 启动读写协程
	go client.writePump()
	go client.readPump()
}

// 辅助函数
func getCurrentTimestamp() int64 {
	return time.Now().Unix()
}

func parseUint(s string) uint {
	if i, err := strconv.ParseUint(s, 10, 32); err == nil {
		return uint(i)
	}
	return 0
} 