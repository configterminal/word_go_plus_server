/**
 * 简化版3D模型查看器
 * 不依赖Babylon.js，提供基本的模型预览功能
 */

class SimpleModelViewer {
    constructor(canvasId) {
        this.canvas = document.getElementById(canvasId);
        this.ctx = this.canvas.getContext('2d');
        this.isInitialized = false;
        this.currentModel = null;
        
        this.init();
    }
    
    init() {
        try {
            // 设置canvas尺寸
            this.resizeCanvas();
            
            // 设置事件监听
            this.setupEventListeners();
            
            // 绘制初始界面
            this.drawInitialInterface();
            
            this.isInitialized = true;
            console.log('SimpleModelViewer初始化成功');
            
        } catch (error) {
            console.error('SimpleModelViewer初始化失败:', error);
        }
    }
    
    resizeCanvas() {
        const rect = this.canvas.getBoundingClientRect();
        this.canvas.width = rect.width;
        this.canvas.height = rect.height;
    }
    
    setupEventListeners() {
        // 窗口大小改变时调整canvas大小
        window.addEventListener('resize', () => {
            this.resizeCanvas();
            this.drawCurrentView();
        });
        
        // 鼠标事件
        this.canvas.addEventListener('mousedown', this.onMouseDown.bind(this));
        this.canvas.addEventListener('mousemove', this.onMouseMove.bind(this));
        this.canvas.addEventListener('mouseup', this.onMouseUp.bind(this));
        this.canvas.addEventListener('wheel', this.onWheel.bind(this));
    }
    
    onMouseDown(e) {
        this.isDragging = true;
        this.lastX = e.clientX;
        this.lastY = e.clientY;
    }
    
    onMouseMove(e) {
        if (!this.isDragging) return;
        
        const deltaX = e.clientX - this.lastX;
        const deltaY = e.clientY - this.lastY;
        
        // 简单的旋转逻辑
        if (this.currentModel) {
            this.currentModel.rotationY += deltaX * 0.01;
            this.currentModel.rotationX += deltaY * 0.01;
        }
        
        this.lastX = e.clientX;
        this.lastY = e.clientY;
        
        this.drawCurrentView();
    }
    
    onMouseUp() {
        this.isDragging = false;
    }
    
    onWheel(e) {
        e.preventDefault();
        
        if (this.currentModel) {
            // 缩放
            const scale = e.deltaY > 0 ? 0.9 : 1.1;
            this.currentModel.scale *= scale;
            this.currentModel.scale = Math.max(0.1, Math.min(5, this.currentModel.scale));
            
            this.drawCurrentView();
        }
    }
    
    drawInitialInterface() {
        this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
        
        // 绘制背景
        this.ctx.fillStyle = '#f8f9fa';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);
        
        // 绘制网格
        this.drawGrid();
        
        // 绘制提示文字
        this.ctx.fillStyle = '#6c757d';
        this.ctx.font = '16px Arial';
        this.ctx.textAlign = 'center';
        this.ctx.fillText('请选择3D模型文件进行预览', this.canvas.width / 2, this.canvas.height / 2);
        
        // 绘制坐标轴
        this.drawAxes();
    }
    
    drawGrid() {
        const gridSize = 50;
        this.ctx.strokeStyle = '#e9ecef';
        this.ctx.lineWidth = 1;
        
        // 垂直线
        for (let x = 0; x <= this.canvas.width; x += gridSize) {
            this.ctx.beginPath();
            this.ctx.moveTo(x, 0);
            this.ctx.lineTo(x, this.canvas.height);
            this.ctx.stroke();
        }
        
        // 水平线
        for (let y = 0; y <= this.canvas.height; y += gridSize) {
            this.ctx.beginPath();
            this.ctx.moveTo(0, y);
            this.ctx.lineTo(this.canvas.width, y);
            this.ctx.stroke();
        }
    }
    
    drawAxes() {
        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;
        const axisLength = 100;
        
        // X轴（红色）
        this.ctx.strokeStyle = '#dc3545';
        this.ctx.lineWidth = 3;
        this.ctx.beginPath();
        this.ctx.moveTo(centerX, centerY);
        this.ctx.lineTo(centerX + axisLength, centerY);
        this.ctx.stroke();
        
        // Y轴（绿色）
        this.ctx.strokeStyle = '#28a745';
        this.ctx.beginPath();
        this.ctx.moveTo(centerX, centerY);
        this.ctx.lineTo(centerX, centerY - axisLength);
        this.ctx.stroke();
        
        // Z轴（蓝色）- 用斜线表示
        this.ctx.strokeStyle = '#007bff';
        this.ctx.beginPath();
        this.ctx.moveTo(centerX, centerY);
        this.ctx.lineTo(centerX + axisLength * 0.7, centerY - axisLength * 0.7);
        this.ctx.stroke();
    }
    
    drawCurrentView() {
        if (!this.currentModel) {
            this.drawInitialInterface();
            return;
        }
        
        this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
        
        // 绘制背景
        this.ctx.fillStyle = '#f8f9fa';
        this.ctx.fillRect(0, 0, this.canvas.width, this.canvas.height);
        
        // 绘制网格
        this.drawGrid();
        
        // 绘制模型（简化表示）
        this.drawModel();
        
        // 绘制坐标轴
        this.drawAxes();
    }
    
    drawModel() {
        const centerX = this.canvas.width / 2;
        const centerY = this.canvas.height / 2;
        
        this.ctx.save();
        this.ctx.translate(centerX, centerY);
        this.ctx.rotate(this.currentModel.rotationY);
        this.ctx.scale(this.currentModel.scale, this.currentModel.scale);
        
        // 绘制简化的3D模型表示
        this.drawSimpleModel();
        
        this.ctx.restore();
    }
    
    drawSimpleModel() {
        // 绘制一个简化的立方体
        const size = 50;
        
        // 前面
        this.ctx.fillStyle = 'rgba(251, 114, 153, 0.8)';
        this.ctx.fillRect(-size/2, -size/2, size, size);
        
        // 边框
        this.ctx.strokeStyle = '#FB7299';
        this.ctx.lineWidth = 2;
        this.ctx.strokeRect(-size/2, -size/2, size, size);
        
        // 添加一些细节
        this.ctx.fillStyle = '#e91e63';
        this.ctx.fillRect(-size/4, -size/4, size/2, size/2);
    }
    
    loadModel(modelUrl, modelInfo = {}) {
        return new Promise((resolve) => {
            // 创建模拟的模型数据
            this.currentModel = {
                url: modelUrl,
                info: modelInfo,
                rotationX: 0,
                rotationY: 0,
                scale: 1
            };
            
            // 绘制模型
            this.drawCurrentView();
            
            // 显示模型信息
            this.showModelInfo(modelInfo);
            
            resolve(true);
        });
    }
    
    showModelInfo(modelInfo) {
        // 在canvas上显示模型信息
        this.ctx.fillStyle = 'rgba(0, 0, 0, 0.7)';
        this.ctx.fillRect(10, 10, 200, 80);
        
        this.ctx.fillStyle = 'white';
        this.ctx.font = '12px Arial';
        this.ctx.textAlign = 'left';
        this.ctx.fillText(`模型: ${modelInfo.Title || '未命名'}`, 20, 30);
        this.ctx.fillText(`分类: ${modelInfo.Category || '未知'}`, 20, 50);
        this.ctx.fillText(`状态: 已加载`, 20, 70);
    }
    
    clearModel() {
        this.currentModel = null;
        this.drawInitialInterface();
    }
    
    resetCamera() {
        if (this.currentModel) {
            this.currentModel.rotationX = 0;
            this.currentModel.rotationY = 0;
            this.currentModel.scale = 1;
            this.drawCurrentView();
        }
    }
    
    dispose() {
        // 清理事件监听器
        window.removeEventListener('resize', this.resizeCanvas);
        this.canvas.removeEventListener('mousedown', this.onMouseDown);
        this.canvas.removeEventListener('mousemove', this.onMouseMove);
        this.canvas.removeEventListener('mouseup', this.onMouseUp);
        this.canvas.removeEventListener('wheel', this.onWheel);
        
        this.isInitialized = false;
        console.log('SimpleModelViewer已销毁');
    }
}

// 导出到全局作用域
window.SimpleModelViewer = SimpleModelViewer;
