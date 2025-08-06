class TasksPage {
    constructor() {
        this.currentUserID = 1; // 模拟用户ID，实际应用中应该从登录状态获取
        this.tasks = [];
        this.filteredTasks = [];
        this.currentFilter = 'all';
        this.currentTimeRange = '7';
        this.page = 1;
        this.pageSize = 20;
        this.hasMore = true;
        
        this.init();
    }
    
    init() {
        this.bindEvents();
        this.loadTasks();
        this.startAutoRefresh();
    }
    
    bindEvents() {
        // 筛选选项点击事件
        document.querySelectorAll('.filter-option').forEach(option => {
            option.addEventListener('click', (e) => {
                this.setFilter(e.target.dataset.status);
            });
        });
        
        // 时间范围选择事件
        document.getElementById('timeRange').addEventListener('change', (e) => {
            this.currentTimeRange = e.target.value;
            this.loadTasks();
        });
    }
    
    // 加载任务列表
    async loadTasks() {
        try {
            const response = await fetch(`/api/tasks?user_id=${this.currentUserID}`);
            if (!response.ok) {
                throw new Error('加载任务失败');
            }
            
            this.tasks = await response.json();
            this.filterTasks();
            this.renderTasks();
            this.updateStats();
        } catch (error) {
            console.error('加载任务失败:', error);
            this.showNotification('加载任务失败: ' + error.message, 'error');
        }
    }
    
    // 筛选任务
    filterTasks() {
        this.filteredTasks = this.tasks.filter(task => {
            // 状态筛选
            if (this.currentFilter !== 'all' && task.status !== this.currentFilter) {
                return false;
            }
            
            // 时间范围筛选
            if (this.currentTimeRange !== 'all') {
                const days = parseInt(this.currentTimeRange);
                const cutoffDate = new Date();
                cutoffDate.setDate(cutoffDate.getDate() - days);
                
                const taskDate = new Date(task.created_at);
                if (taskDate < cutoffDate) {
                    return false;
                }
            }
            
            return true;
        });
    }
    
    // 设置筛选条件
    setFilter(status) {
        this.currentFilter = status;
        
        // 更新筛选按钮状态
        document.querySelectorAll('.filter-option').forEach(option => {
            option.classList.remove('active');
        });
        document.querySelector(`[data-status="${status}"]`).classList.add('active');
        
        this.filterTasks();
        this.renderTasks();
    }
    
    // 渲染任务列表
    renderTasks() {
        const tasksList = document.getElementById('tasksList');
        
        if (this.filteredTasks.length === 0) {
            tasksList.innerHTML = `
                <div class="task-item" style="grid-template-columns: 1fr; text-align: center; padding: 40px;">
                    <div style="color: #666; font-size: 14px;">
                        <i class="fas fa-inbox" style="font-size: 24px; margin-bottom: 8px; display: block;"></i>
                        暂无任务
                    </div>
                </div>
            `;
            return;
        }
        
        const tasksHTML = this.filteredTasks.map(task => this.renderTaskItem(task)).join('');
        tasksList.innerHTML = tasksHTML;
        
        // 绑定任务项事件
        this.bindTaskEvents();
    }
    
    // 渲染单个任务项
    renderTaskItem(task) {
        const statusClass = `status-${task.status}`;
        const statusText = this.getStatusText(task.status);
        const progress = task.progress || 0;
        const createdAt = new Date(task.created_at).toLocaleString();
        
        return `
            <div class="task-item" data-task-id="${task.id}">
                <div class="task-id">${task.id}</div>
                <div class="task-model-info">
                    <div class="task-model-title">模型 ${task.model_id}</div>
                    <div class="task-model-desc">${task.message || '暂无描述'}</div>
                </div>
                <div class="task-status">
                    <span class="status-badge ${statusClass}">${statusText}</span>
                </div>
                <div class="task-progress">
                    <div class="progress-bar">
                        <div class="progress-fill" style="width: ${progress}%"></div>
                    </div>
                    <div class="progress-text">${progress}%</div>
                </div>
                <div class="task-time">${createdAt}</div>
                <div class="task-actions">
                    <button class="action-btn" onclick="tasksPage.viewTask('${task.id}')">
                        <i class="fas fa-eye"></i>
                    </button>
                    ${task.status === 'pending' || task.status === 'running' ? 
                        `<button class="action-btn danger" onclick="tasksPage.cancelTask('${task.id}')">
                            <i class="fas fa-times"></i>
                        </button>` : ''
                    }
                </div>
            </div>
        `;
    }
    
    // 获取状态文本
    getStatusText(status) {
        const statusMap = {
            'pending': '等待中',
            'running': '运行中',
            'completed': '已完成',
            'failed': '失败',
            'cancelled': '已取消'
        };
        return statusMap[status] || status;
    }
    
    // 绑定任务项事件
    bindTaskEvents() {
        // 这里可以添加任务项的点击事件等
    }
    
    // 查看任务详情
    async viewTask(taskId) {
        try {
            const response = await fetch(`/api/tasks/${taskId}`);
            if (!response.ok) {
                throw new Error('获取任务详情失败');
            }
            
            const task = await response.json();
            this.showTaskModal(task);
        } catch (error) {
            console.error('获取任务详情失败:', error);
            this.showNotification('获取任务详情失败: ' + error.message, 'error');
        }
    }
    
    // 显示任务详情模态框
    showTaskModal(task) {
        const modal = document.getElementById('taskModal');
        const modalBody = document.getElementById('taskModalBody');
        
        const createdAt = new Date(task.created_at).toLocaleString();
        const startedAt = task.started_at ? new Date(task.started_at).toLocaleString() : '未开始';
        const completedAt = task.completed_at ? new Date(task.completed_at).toLocaleString() : '未完成';
        
        modalBody.innerHTML = `
            <div class="task-detail">
                <div class="detail-group">
                    <label>任务ID:</label>
                    <span>${task.id}</span>
                </div>
                <div class="detail-group">
                    <label>任务类型:</label>
                    <span>${task.type}</span>
                </div>
                <div class="detail-group">
                    <label>模型ID:</label>
                    <span>${task.model_id}</span>
                </div>
                <div class="detail-group">
                    <label>状态:</label>
                    <span class="status-badge status-${task.status}">${this.getStatusText(task.status)}</span>
                </div>
                <div class="detail-group">
                    <label>进度:</label>
                    <span>${task.progress || 0}%</span>
                </div>
                <div class="detail-group">
                    <label>消息:</label>
                    <span>${task.message || '暂无消息'}</span>
                </div>
                <div class="detail-group">
                    <label>创建时间:</label>
                    <span>${createdAt}</span>
                </div>
                <div class="detail-group">
                    <label>开始时间:</label>
                    <span>${startedAt}</span>
                </div>
                <div class="detail-group">
                    <label>完成时间:</label>
                    <span>${completedAt}</span>
                </div>
                ${task.error ? `
                <div class="detail-group">
                    <label>错误信息:</label>
                    <span style="color: #dc3545;">${task.error}</span>
                </div>
                ` : ''}
            </div>
        `;
        
        modal.classList.add('active');
    }
    
    // 关闭任务详情模态框
    closeTaskModal() {
        const modal = document.getElementById('taskModal');
        modal.classList.remove('active');
    }
    
    // 取消任务
    async cancelTask(taskId) {
        if (!confirm('确定要取消这个任务吗？')) {
            return;
        }
        
        try {
            const response = await fetch(`/api/tasks/${taskId}/cancel`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                }
            });
            
            if (!response.ok) {
                throw new Error('取消任务失败');
            }
            
            this.showNotification('任务已取消', 'success');
            this.loadTasks(); // 重新加载任务列表
        } catch (error) {
            console.error('取消任务失败:', error);
            this.showNotification('取消任务失败: ' + error.message, 'error');
        }
    }
    
    // 更新统计信息
    updateStats() {
        const totalTasks = this.tasks.length;
        const pendingTasks = this.tasks.filter(t => t.status === 'pending').length;
        const runningTasks = this.tasks.filter(t => t.status === 'running').length;
        const completedTasks = this.tasks.filter(t => t.status === 'completed').length;
        
        document.getElementById('totalTasks').textContent = totalTasks;
        document.getElementById('pendingTasks').textContent = pendingTasks;
        document.getElementById('runningTasks').textContent = runningTasks;
        document.getElementById('completedTasks').textContent = completedTasks;
    }
    
    // 切换筛选面板
    toggleFilter() {
        const filterPanel = document.getElementById('filterPanel');
        const isVisible = filterPanel.style.display !== 'none';
        filterPanel.style.display = isVisible ? 'none' : 'block';
    }
    
    // 开始自动刷新
    startAutoRefresh() {
        // 每30秒自动刷新一次
        setInterval(() => {
            this.loadTasks();
        }, 30000);
    }
    
    // 显示通知
    showNotification(message, type = 'info') {
        const notification = document.createElement('div');
        notification.className = 'notification';
        notification.textContent = message;
        
        const colors = {
            success: '#4caf50',
            error: '#f44336',
            info: '#FB7299'
        };
        
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            background: ${colors[type] || colors.info};
            color: white;
            padding: 12px 20px;
            border-radius: 6px;
            z-index: 10000;
            animation: slideIn 0.3s ease;
            font-size: 14px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
        `;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.style.animation = 'slideOut 0.3s ease';
            setTimeout(() => {
                if (document.body.contains(notification)) {
                    document.body.removeChild(notification);
                }
            }, 300);
        }, 3000);
    }
}

// 全局变量
let tasksPage;

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    tasksPage = new TasksPage();
});

// 全局函数
function loadTasks() {
    if (tasksPage) {
        tasksPage.loadTasks();
    }
}

function toggleFilter() {
    if (tasksPage) {
        tasksPage.toggleFilter();
    }
}

function closeTaskModal() {
    if (tasksPage) {
        tasksPage.closeTaskModal();
    }
}

// 添加CSS动画
const style = document.createElement('style');
style.textContent = `
    @keyframes slideIn {
        from {
            transform: translateX(100%);
            opacity: 0;
        }
        to {
            transform: translateX(0);
            opacity: 1;
        }
    }
    
    @keyframes slideOut {
        from {
            transform: translateX(0);
            opacity: 1;
        }
        to {
            transform: translateX(100%);
            opacity: 0;
        }
    }
    
    .task-detail {
        display: flex;
        flex-direction: column;
        gap: 16px;
    }
    
    .detail-group {
        display: flex;
        justify-content: space-between;
        align-items: center;
        padding: 8px 0;
        border-bottom: 1px solid #f0f0f0;
    }
    
    .detail-group:last-child {
        border-bottom: none;
    }
    
    .detail-group label {
        font-weight: 500;
        color: #333;
    }
    
    .detail-group span {
        color: #666;
    }
`;
document.head.appendChild(style); 