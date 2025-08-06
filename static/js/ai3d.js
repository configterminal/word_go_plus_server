// AI 3D 页面功能
class AI3DPage {
    constructor() {
        this.currentTab = 'image2model';
        this.currentSubTab = 'single';
        this.selectedModel = 'v2.5';
        this.selectedPolygon = 'default';
        this.selectedType = 'combined';
        this.isGenerating = false;
        this.uploadedImage = null;
        this.currentModelID = null;
        this.ws = null;
        this.userID = 1; // 模拟用户ID，实际应用中应该从登录状态获取
        
        this.init();
    }
    
    init() {
        this.bindEvents();
        this.loadInspirationModels();
        this.setupFileUpload();
        this.connectWebSocket();
    }
    
    bindEvents() {
        // 标签页切换
        document.addEventListener('click', (e) => {
            if (e.target.closest('.tab-btn')) {
                const tabBtn = e.target.closest('.tab-btn');
                const tab = tabBtn.dataset.tab;
                this.switchTab(tab);
            }
            
            if (e.target.closest('.sub-tab-btn')) {
                const subTabBtn = e.target.closest('.sub-tab-btn');
                const subTab = subTabBtn.dataset.subtab;
                this.switchSubTab(subTab);
            }
        });
        
        // 模型选择
        document.addEventListener('change', (e) => {
            if (e.target.classList.contains('model-select')) {
                this.selectedModel = e.target.value;
            }
        });
        
        // 面数选择
        document.addEventListener('click', (e) => {
            if (e.target.closest('.polygon-btn')) {
                const polygonBtn = e.target.closest('.polygon-btn');
                this.selectPolygon(polygonBtn);
            }
        });
        
        // 生成类型选择
        document.addEventListener('click', (e) => {
            if (e.target.closest('.type-btn')) {
                const typeBtn = e.target.closest('.type-btn');
                this.selectType(typeBtn);
            }
        });
        
        // 生成按钮
        document.addEventListener('click', (e) => {
            if (e.target.closest('#generateBtn') || e.target.closest('#generateTextBtn')) {
                this.startGeneration();
            }
        });
        
        // 分类标签切换
        document.addEventListener('click', (e) => {
            if (e.target.closest('.category-tab')) {
                const categoryTab = e.target.closest('.category-tab');
                const category = categoryTab.dataset.category;
                this.filterModels(category);
            }
        });
        
        // 模态框关闭
        document.addEventListener('click', (e) => {
            if (e.target.closest('#closeModal') || e.target.closest('.modal')) {
                if (e.target.closest('.modal') && !e.target.closest('.modal-content')) {
                    this.closeModal();
                } else if (e.target.closest('#closeModal')) {
                    this.closeModal();
                }
            }
        });
        
        // 返回按钮
        document.addEventListener('click', (e) => {
            if (e.target.closest('.back-btn')) {
                window.history.back();
            }
        });
    }
    
    connectWebSocket() {
        const wsUrl = `ws://${window.location.host}/ws?user_id=${this.userID}`;
        this.ws = new WebSocket(wsUrl);
        
        this.ws.onopen = () => {
            console.log('WebSocket连接已建立');
        };
        
        this.ws.onmessage = (event) => {
            this.handleWebSocketMessage(event.data);
        };
        
        this.ws.onclose = () => {
            console.log('WebSocket连接已关闭');
            // 尝试重新连接
            setTimeout(() => {
                this.connectWebSocket();
            }, 3000);
        };
        
        this.ws.onerror = (error) => {
            console.error('WebSocket错误:', error);
        };
    }
    
    handleWebSocketMessage(data) {
        try {
            const message = JSON.parse(data);
            console.log('收到WebSocket消息:', message);
            
            switch (message.type) {
                case 'progress':
                    this.updateProgress(message);
                    break;
                case 'status':
                    this.updateStatus(message);
                    break;
                default:
                    console.log('未知消息类型:', message.type);
            }
        } catch (error) {
            console.error('解析WebSocket消息失败:', error);
        }
    }
    
    updateProgress(message) {
        if (message.model_id !== this.currentModelID) return;
        
        const progressFill = document.getElementById('progressFill');
        const progressText = document.getElementById('progressText');
        const progressPercent = document.getElementById('progressPercent');
        const steps = document.querySelectorAll('.step');
        
        // 更新进度条
        progressFill.style.width = `${message.progress}%`;
        progressPercent.textContent = `${message.progress}%`;
        progressText.textContent = message.message;
        
        // 更新步骤状态
        this.updateStepStatus(message.step, steps);
    }
    
    updateStatus(message) {
        if (message.model_id !== this.currentModelID) return;
        
        if (message.status === 'completed') {
            this.completeGeneration();
            // 获取模型详情并展示
            this.fetchAndShowModelResult(message.model_id);
        } else if (message.status === 'failed') {
            this.handleGenerationError(message.message);
        }
    }
    
    // 获取并展示模型结果
    fetchAndShowModelResult(modelID) {
        fetch(`/api/ai3d/models/${modelID}`)
            .then(response => response.json())
            .then(model => {
                if (model.OutputURL) {
                    this.showModelResult(model);
                } else {
                    console.error('模型数据不完整:', model);
                }
            })
            .catch(error => {
                console.error('获取模型详情失败:', error);
            });
    }
    
    // 展示模型结果
    showModelResult(model) {
        // 创建结果展示区域
        const resultContainer = document.createElement('div');
        resultContainer.className = 'model-result-container';
        resultContainer.innerHTML = `
            <div class="model-result-header">
                <h3>🎉 模型生成完成！</h3>
                <button class="close-result-btn" onclick="this.parentElement.parentElement.remove()">
                    <i class="fas fa-times"></i>
                </button>
            </div>
            <div class="model-result-content">
                <div class="model-preview">
                    ${model.ThumbnailURL ? 
                        `<img src="${model.ThumbnailURL}" alt="模型预览" class="model-thumbnail">` : 
                        `<div class="model-placeholder">暂无预览图</div>`
                    }
                </div>
                <div class="model-info">
                    <h4>${model.Title || '未命名模型'}</h4>
                    <p class="model-description">${model.Description || '暂无描述'}</p>
                    <div class="model-details">
                        <div class="detail-item">
                            <span class="label">模型ID:</span>
                            <span class="value">${model.ID}</span>
                        </div>
                        <div class="detail-item">
                            <span class="label">生成时间:</span>
                            <span class="value">${model.GenerationTime || 0}秒</span>
                        </div>
                        <div class="detail-item">
                            <span class="label">模型版本:</span>
                            <span class="value">${model.ModelVersion || 'v2.5'}</span>
                        </div>
                        <div class="detail-item">
                            <span class="label">面数:</span>
                            <span class="value">${model.PolygonCount || 'default'}</span>
                        </div>
                    </div>
                    <div class="model-actions">
                        <a href="${model.OutputURL}" class="btn btn-primary" target="_blank" download>
                            <i class="fas fa-download"></i>
                            下载模型文件
                        </a>
                        <button class="btn btn-secondary" onclick="ai3dPage.showModelInViewer('${model.OutputURL}')">
                            <i class="fas fa-eye"></i>
                            在线预览
                        </button>
                        <button class="btn btn-outline-primary" onclick="ai3dPage.shareModel(${model.ID})">
                            <i class="fas fa-share"></i>
                            分享模型
                        </button>
                    </div>
                </div>
            </div>
        `;
        
        // 添加到页面
        const mainContent = document.querySelector('.content-area');
        mainContent.appendChild(resultContainer);
        
        // 滚动到结果区域
        resultContainer.scrollIntoView({ behavior: 'smooth' });
    }
    
    // 在线预览模型（简单实现）
    showModelInViewer(modelURL) {
        // 这里可以集成3D模型查看器，如Three.js
        window.open(modelURL, '_blank');
    }
    
    // 分享模型
    shareModel(modelID) {
        const shareURL = `${window.location.origin}/ai3d/model/${modelID}`;
        if (navigator.share) {
            navigator.share({
                title: '查看我的3D模型',
                url: shareURL
            });
        } else {
            // 复制链接到剪贴板
            navigator.clipboard.writeText(shareURL).then(() => {
                this.showNotification('链接已复制到剪贴板', 'success');
            });
        }
    }
    
    updateStepStatus(currentStep, steps) {
        const stepMap = {
            'analyzing': 0,
            'geometry': 1,
            'texture': 2,
            'optimization': 3,
            'finalizing': 4
        };
        
        const currentStepIndex = stepMap[currentStep] || 0;
        
        steps.forEach((step, index) => {
            step.classList.remove('active', 'completed');
            if (index < currentStepIndex) {
                step.classList.add('completed');
            } else if (index === currentStepIndex) {
                step.classList.add('active');
            }
        });
    }
    
    switchTab(tab) {
        // 移除所有标签页的激活状态
        document.querySelectorAll('.tab-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        
        // 隐藏所有面板内容
        document.querySelectorAll('.panel-content').forEach(content => {
            content.style.display = 'none';
        });
        
        // 激活选中的标签页
        const activeTabBtn = document.querySelector(`[data-tab="${tab}"]`);
        const activePanel = document.getElementById(`${tab}-panel`);
        
        if (activeTabBtn && activePanel) {
            activeTabBtn.classList.add('active');
            activePanel.style.display = 'block';
            this.currentTab = tab;
        }
    }
    
    switchSubTab(subTab) {
        // 移除所有子标签页的激活状态
        document.querySelectorAll('.sub-tab-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        
        // 激活选中的子标签页
        const activeSubTabBtn = document.querySelector(`[data-subtab="${subTab}"]`);
        if (activeSubTabBtn) {
            activeSubTabBtn.classList.add('active');
            this.currentSubTab = subTab;
        }
    }
    
    selectPolygon(polygonBtn) {
        // 移除所有面数按钮的激活状态
        document.querySelectorAll('.polygon-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        
        // 激活选中的面数按钮
        polygonBtn.classList.add('active');
        this.selectedPolygon = polygonBtn.dataset.polygon;
    }
    
    selectType(typeBtn) {
        // 移除所有类型按钮的激活状态
        document.querySelectorAll('.type-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        
        // 激活选中的类型按钮
        typeBtn.classList.add('active');
        this.selectedType = typeBtn.dataset.type;
    }
    
    setupFileUpload() {
        const uploadBox = document.getElementById('uploadBox');
        const uploadedImage = document.getElementById('uploadedImage');
        const uploadPlaceholder = document.querySelector('.upload-placeholder');
        
        // 点击上传
        uploadBox.addEventListener('click', () => {
            const input = document.createElement('input');
            input.type = 'file';
            input.accept = 'image/*';
            input.onchange = (e) => {
                this.handleFileSelect(e.target.files[0]);
            };
            input.click();
        });
        
        // 拖拽上传
        uploadBox.addEventListener('dragover', (e) => {
            e.preventDefault();
            uploadBox.style.borderColor = '#00d4ff';
            uploadBox.style.background = 'rgba(0, 212, 255, 0.1)';
        });
        
        uploadBox.addEventListener('dragleave', (e) => {
            e.preventDefault();
            uploadBox.style.borderColor = '#444';
            uploadBox.style.background = 'transparent';
        });
        
        uploadBox.addEventListener('drop', (e) => {
            e.preventDefault();
            uploadBox.style.borderColor = '#444';
            uploadBox.style.background = 'transparent';
            
            const files = e.dataTransfer.files;
            if (files.length > 0) {
                this.handleFileSelect(files[0]);
            }
        });
    }
    
    handleFileSelect(file) {
        if (!file) return;
        
        // 检查文件类型
        if (!file.type.startsWith('image/')) {
            this.showNotification('请选择图片文件', 'error');
            return;
        }
        
        // 检查文件大小 (10MB)
        if (file.size > 10 * 1024 * 1024) {
            this.showNotification('文件大小不能超过10MB', 'error');
            return;
        }
        
        const reader = new FileReader();
        reader.onload = (e) => {
            const uploadedImage = document.getElementById('uploadedImage');
            const uploadPlaceholder = document.querySelector('.upload-placeholder');
            
            uploadedImage.src = e.target.result;
            uploadedImage.style.display = 'block';
            uploadPlaceholder.style.display = 'none';
            
            this.uploadedImage = file;
            this.showNotification('图片上传成功', 'success');
        };
        reader.readAsDataURL(file);
    }
    
    startGeneration() {
        if (this.isGenerating) return;
        
        // 验证输入
        if (this.currentTab === 'image2model' && !this.uploadedImage) {
            this.showNotification('请先上传图片', 'error');
            return;
        }
        
        if (this.currentTab === 'text2model') {
            const textInput = document.querySelector('.text-input');
            if (!textInput.value.trim()) {
                this.showNotification('请输入模型描述', 'error');
                return;
            }
        }
        
        // 检查生成次数
        const countElement = document.querySelector('.count');
        const currentCount = parseInt(countElement.textContent);
        if (currentCount <= 0) {
            this.showNotification('今日生成次数已用完', 'error');
            return;
        }
        
        this.isGenerating = true;
        this.showModal();
        
        // 准备请求数据
        const requestData = this.prepareGenerationRequest();
        
        // 调用后端API
        this.callGenerationAPI(requestData);
        
        // 减少生成次数
        countElement.textContent = currentCount - 1;
    }
    
    // 准备生成请求
    prepareGenerationRequest() {
        const inputType = this.currentTab === 'text2model' ? 'text' : 'image';
        let inputContent = '';
        
        if (inputType === 'text') {
            const textInput = document.querySelector('.text-input');
            inputContent = textInput ? textInput.value.trim() : '';
        } else {
            // 对于图片，这里应该处理图片上传
            const uploadedImage = document.getElementById('uploadedImage');
            if (uploadedImage && uploadedImage.src && !uploadedImage.src.includes('placeholder')) {
                inputContent = uploadedImage.src;
            } else {
                throw new Error('请先上传图片');
            }
        }
        
        if (!inputContent) {
            throw new Error('请输入内容');
        }
        
        // 获取模型版本
        const modelSelect = document.querySelector('.model-select');
        const modelVersion = modelSelect ? modelSelect.value : 'v2.5';
        
        // 获取面数设置
        const activePolygonBtn = document.querySelector('.polygon-btn.active');
        const polygonCount = activePolygonBtn ? activePolygonBtn.dataset.polygon : 'default';
        
        // 获取生成类型
        const activeTypeBtn = document.querySelector('.type-btn.active');
        const generationType = activeTypeBtn ? activeTypeBtn.dataset.type : 'combined';
        
        return {
            user_id: this.userID,
            title: `3D模型 - ${inputType === 'text' ? '文本生成' : '图片生成'}`,
            description: inputContent.substring(0, 100) + (inputContent.length > 100 ? '...' : ''),
            input_type: inputType,
            input_content: inputContent,
            model_version: modelVersion,
            polygon_count: polygonCount,
            generation_type: generationType,
            category: 'general'
        };
    }
    
    callGenerationAPI(requestData) {
        fetch('/api/ai3d/generate', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(requestData)
        })
        .then(response => response.json())
        .then(data => {
            if (data.model_id) {
                this.currentModelID = data.model_id;
                this.showNotification('建模任务已开始，请等待...', 'info');
            } else {
                this.handleGenerationError('创建建模任务失败');
            }
        })
        .catch(error => {
            console.error('API调用失败:', error);
            this.handleGenerationError('网络错误，请重试');
        });
    }
    

    
    completeGeneration() {
        setTimeout(() => {
            this.closeModal();
            this.isGenerating = false;
            this.showNotification('3D模型生成完成！', 'success');
            
            // 重置当前模型ID
            this.currentModelID = null;
            
            // 这里可以添加跳转到结果页面的逻辑
            // window.location.href = '/result?modelId=xxx';
        }, 1000);
    }
    
    handleGenerationError(errorMessage) {
        setTimeout(() => {
            this.closeModal();
            this.isGenerating = false;
            this.showNotification(errorMessage, 'error');
            
            // 重置当前模型ID
            this.currentModelID = null;
        }, 1000);
    }
    
    showModal() {
        const modal = document.getElementById('generationModal');
        modal.classList.add('active');
    }
    
    closeModal() {
        const modal = document.getElementById('generationModal');
        modal.classList.remove('active');
    }
    
    filterModels(category) {
        // 移除所有分类标签的激活状态
        document.querySelectorAll('.category-tab').forEach(tab => {
            tab.classList.remove('active');
        });
        
        // 激活选中的分类标签
        const activeTab = document.querySelector(`[data-category="${category}"]`);
        if (activeTab) {
            activeTab.classList.add('active');
        }
        
        // 这里可以添加实际的模型过滤逻辑
        console.log('过滤分类:', category);
    }
    
    loadInspirationModels() {
        // 模拟灵感广场的模型数据
        const models = [
            {
                id: 1,
                title: '绿巨人战士',
                category: 'character',
                image: 'https://via.placeholder.com/200x150/4CAF50/ffffff?text=绿巨人'
            },
            {
                id: 2,
                title: '矮人战士',
                category: 'character',
                image: 'https://via.placeholder.com/200x150/FF9800/ffffff?text=矮人'
            },
            {
                id: 3,
                title: '琥珀玫瑰',
                category: 'plant',
                image: 'https://via.placeholder.com/200x150/FF5722/ffffff?text=玫瑰'
            },
            {
                id: 4,
                title: '抽象雕塑',
                category: 'scene',
                image: 'https://via.placeholder.com/200x150/2196F3/ffffff?text=雕塑'
            },
            {
                id: 5,
                title: '神秘号角',
                category: 'prop',
                image: 'https://via.placeholder.com/200x150/9C27B0/ffffff?text=号角'
            },
            {
                id: 6,
                title: '未来汽车',
                category: 'vehicle',
                image: 'https://via.placeholder.com/200x150/607D8B/ffffff?text=汽车'
            },
            {
                id: 7,
                title: '可爱猫咪',
                category: 'animal',
                image: 'https://via.placeholder.com/200x150/795548/ffffff?text=猫咪'
            },
            {
                id: 8,
                title: '现代建筑',
                category: 'building',
                image: 'https://via.placeholder.com/200x150/3F51B5/ffffff?text=建筑'
            }
        ];
        
        const modelsGrid = document.getElementById('modelsGrid');
        modelsGrid.innerHTML = models.map(model => `
            <div class="model-card" data-category="${model.category}">
                <img src="${model.image}" alt="${model.title}">
                <div class="model-card-info">
                    <div class="model-card-title">${model.title}</div>
                    <div class="model-card-category">${this.getCategoryName(model.category)}</div>
                </div>
            </div>
        `).join('');
    }
    
    getCategoryName(category) {
        const categoryNames = {
            'character': '人物角色',
            'plant': '植物',
            'scene': '场景',
            'product': '商品',
            'prop': '游戏道具',
            'vehicle': '交通工具',
            'animal': '动物',
            'building': '建筑'
        };
        return categoryNames[category] || '其他';
    }
    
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
        `;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.style.animation = 'slideOut 0.3s ease';
            setTimeout(() => {
                document.body.removeChild(notification);
            }, 300);
        }, 3000);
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
    
    .notification {
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
    }
`;
document.head.appendChild(style);

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    window.ai3dPage = new AI3DPage();
    console.log('NaNa AI 3D页面已加载完成！');
}); 