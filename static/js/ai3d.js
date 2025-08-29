// AI 3D 页面功能
class AI3DPage {
    constructor() {
        this.userID = null; // 从登录状态获取真实用户ID
        this.currentTab = 'image2model';
        this.currentSubTab = 'single';
        this.isGenerating = false;
        this.currentModelID = null;
        this.ws = null;
        this.generationCountInfo = null;
        this.currentUser = null; // 当前登录用户信息
        
        // 新增：分类相关状态管理
        this.currentCategory = 'all';
        this.categoryCache = new Map(); // 缓存不同分类的数据
        this.isLoading = false; // 防止重复请求
        
        // 3D查看器相关
        this.modelViewer = null;
        this.currentViewingModel = null;
    }

    // 初始化方法
    async init() {
        console.log('=== AI3D页面 - init函数被调用 ==='); // 调试信息
        this.bindEvents();
        console.log('AI3D页面 - bindEvents完成，准备调用updateLoginStatus'); // 调试信息
        this.updateLoginStatus(); // 初始化登录状态显示
        await this.loadGenerationCountInfo();
        this.connectWebSocket();
        await this.loadInspirationModels(); // 加载所有模型
        this.setupFileUpload();
        this.initSearchFeatures(); // 初始化搜索功能
        this.initModelViewer(); // 初始化3D查看器
        
        // 添加页面卸载时的清理
        window.addEventListener('beforeunload', () => {
            this.cleanupAllPreviews();
        });
    }

    // 加载用户生成次数信息
    async loadGenerationCountInfo() {
        if (!this.userID) {
            console.log('用户未登录，跳过生成次数信息加载');
            return;
        }
        
        try {
            const token = localStorage.getItem('token');
            const headers = {
                'Content-Type': 'application/json'
            };
            
            if (token) {
                headers['Authorization'] = `Bearer ${token}`;
            }
            
            const response = await fetch(`/api/ai3d/user/generation-count`, {
                method: 'GET',
                headers: headers
            });
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            
            if (data.code === 0 && data.data) {
                this.generationCountInfo = {
                    unlimited: data.data.remaining_count === -1,
                    show_count: true,
                    daily_count: data.data.remaining_count,
                    role_name: '普通用户'
                };
            } else {
                throw new Error(data.message || '获取生成次数信息失败');
            }
            
            this.updateGenerationCountDisplay();
        } catch (error) {
            console.error('获取生成次数信息失败:', error);
            // 设置默认值
            this.generationCountInfo = {
                unlimited: false,
                show_count: true,
                daily_count: 0,
                role_name: '普通用户'
            };
            this.updateGenerationCountDisplay();
        }
    }

    // 更新生成次数显示
    updateGenerationCountDisplay() {
        const countElement = document.getElementById('userGenerationCount');
        const countContainer = document.querySelector('.generation-count');
        
        if (!countElement || !countContainer) return;

        // 如果用户未登录或没有生成次数信息，显示默认值
        if (!this.userID || !this.generationCountInfo) {
            countElement.textContent = '0';
            countContainer.title = '请先登录';
            return;
        }

        if (this.generationCountInfo.unlimited) {
            // 无限制用户显示无限符号
            countElement.textContent = '∞';
            countContainer.title = `${this.generationCountInfo.role_name} - 无限生成`;
        } else if (this.generationCountInfo.show_count) {
            // 普通用户显示具体次数
            countElement.textContent = this.generationCountInfo.daily_count;
            countContainer.title = `${this.generationCountInfo.role_name} - 今日剩余${this.generationCountInfo.daily_count}次`;
        } else {
            // 不显示次数
            countElement.textContent = '';
            countContainer.title = `${this.generationCountInfo.role_name}`;
        }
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

        // 搜索表单提交
        const searchForm = document.getElementById('modelSearchForm');
        if (searchForm) {
            searchForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.performSearch();
            });
        }
        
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
        
        // 登录相关事件
        this.bindLoginEvents();
    }
    
    // 绑定登录相关事件
    bindLoginEvents() {
        // 登录按钮点击事件
        const loginBtn = document.getElementById('loginBtn');
        if (loginBtn) {
            loginBtn.addEventListener('click', () => {
                this.showLoginModal();
            });
        }

        // 关闭登录模态框
        const closeLoginModal = document.getElementById('closeLoginModal');
        if (closeLoginModal) {
            closeLoginModal.addEventListener('click', () => {
                this.hideLoginModal();
            });
        }

        // 登录表单提交
        const loginForm = document.getElementById('loginForm');
        if (loginForm) {
            loginForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.handleLogin();
            });
        }

        // 退出登录
        const logoutBtn = document.getElementById('logoutBtn');
        if (logoutBtn) {
            logoutBtn.addEventListener('click', () => {
                this.handleLogout();
            });
        }

        // 点击模态框外部关闭
        const loginModal = document.getElementById('loginModal');
        if (loginModal) {
            loginModal.addEventListener('click', (e) => {
                if (e.target === loginModal) {
                    this.hideLoginModal();
                }
            });
        }
    }

    // 显示登录模态框
    showLoginModal() {
        const loginModal = document.getElementById('loginModal');
        if (loginModal) {
            loginModal.classList.add('active');
            document.getElementById('loginUsername').focus();
        }
    }

    // 隐藏登录模态框
    hideLoginModal() {
        const loginModal = document.getElementById('loginModal');
        if (loginModal) {
            loginModal.classList.remove('active');
            // 清空表单
            document.getElementById('loginForm').reset();
            document.getElementById('loginMsg').style.display = 'none';
        }
    }

    // 处理登录
    async handleLogin() {
        const username = document.getElementById('loginUsername').value.trim();
        const password = document.getElementById('loginPassword').value;
        
        if (!username || !password) {
            this.showLoginMessage('请输入用户名和密码', 'error');
            return;
        }
        
        try {
            const response = await fetch('/api/auth/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });
            
            const data = await response.json();
            
            if (data && data.code === 0) {
                // 保存用户信息和token
                localStorage.setItem('user', JSON.stringify(data.user));
                localStorage.setItem('token', data.token);
                this.showLoginMessage('登录成功！', 'success');
                
                // 更新UI显示
                this.updateLoginStatus();
                
                // 延迟关闭模态框
                setTimeout(() => {
                    this.hideLoginModal();
                }, 1500);
            } else {
                this.showLoginMessage(data.message || '登录失败', 'error');
            }
        } catch (error) {
            this.showLoginMessage('网络错误，请稍后重试', 'error');
        }
    }

    // 处理退出登录
    handleLogout() {
        localStorage.removeItem('user');
        localStorage.removeItem('token');
        
        // 清理用户状态
        this.currentUser = null;
        this.userID = null;
        this.generationCountInfo = null;
        
        // 更新UI显示
        this.updateLoginStatus();
        
        // 关闭WebSocket连接
        if (this.ws) {
            this.ws.close();
            this.ws = null;
        }
        
        this.showNotification('已退出登录', 'info');
    }

    // 显示登录消息
    showLoginMessage(message, type) {
        const msgElement = document.getElementById('loginMsg');
        if (msgElement) {
            msgElement.innerText = message;
            msgElement.className = `login-message ${type}`;
            msgElement.style.display = 'block';
            
            // 如果是成功消息，3秒后自动隐藏
            if (type === 'success') {
                setTimeout(() => {
                    msgElement.style.display = 'none';
                }, 3000);
            }
        }
    }

    // 更新登录状态显示
    updateLoginStatus() {
        console.log('=== AI3D页面 - updateLoginStatus函数被调用 ==='); // 调试信息
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        console.log('AI3D页面 - updateLoginStatus - 用户信息:', user); // 调试信息
        
        const loginSection = document.getElementById('loginSection');
        const userSection = document.getElementById('userSection');
        
        if (user) {
            // 用户已登录
            console.log('AI3D页面 - 用户已登录，角色:', user.Role); // 调试信息
            if (loginSection) loginSection.style.display = 'none';
            if (userSection) userSection.style.display = 'flex';
            
            // 更新用户信息显示
            console.log('AI3D页面 - 准备调用updateUserInfo函数'); // 调试信息
            this.updateUserInfo(user);
        } else {
            // 用户未登录
            console.log('AI3D页面 - 用户未登录'); // 调试信息
            if (loginSection) loginSection.style.display = 'flex';
            if (userSection) userSection.style.display = 'none';
        }
    }

    // 更新用户信息显示
    updateUserInfo(user) {
        console.log('=== AI3D页面 - updateUserInfo函数被调用 ==='); // 调试信息
        console.log('AI3D页面 - 更新用户信息:', user);
        
        this.currentUser = user;
        // 检查用户ID字段
        this.userID = user.ID || user.id;
        console.log('AI3D页面 - 用户ID:', this.userID);
        
        // 更新用户昵称
        const userNickname = document.getElementById('userNickname');
        if (userNickname) {
            userNickname.textContent = user.Nickname || user.Username || '用户';
        }
        
        // 更新用户角色
        const userRole = document.getElementById('userRole');
        if (userRole) {
            const roleNames = {
                'user': '普通用户',
                'admin': '管理员',
                'vip': 'VIP用户'
            };
            userRole.textContent = roleNames[user.Role] || '普通用户';
        }
        
        // 显示数据库管理入口（只有管理员可以访问）
        const adminDbLink = document.getElementById('adminDbLink');
        console.log('AI3D页面 - 查找adminDbLink元素:', adminDbLink); // 调试信息
        if (adminDbLink) {
            if (user.Role === 'admin') {
                console.log('AI3D页面 - 找到adminDbLink元素，用户是管理员，正在显示...'); // 调试信息
                adminDbLink.style.display = 'inline-block';
                // 设置链接的href，包含用户ID
                adminDbLink.href = `/admin-database?user_id=${this.userID}`;
                console.log('AI3D页面 - 数据库管理入口已显示'); // 调试信息
            } else {
                console.log('AI3D页面 - 用户不是管理员，隐藏数据库管理入口'); // 调试信息
                adminDbLink.style.display = 'none';
            }
        } else {
            console.error('AI3D页面 - 未找到adminDbLink元素'); // 调试信息
        }
        
        // 更新用户头像
        const userAvatar = document.getElementById('userAvatar');
        if (userAvatar && user.Avatar) {
            userAvatar.src = user.Avatar;
            userAvatar.alt = `${user.Nickname || user.Username || '用户'}的头像`;
        } else if (userAvatar) {
            // 如果没有头像，使用默认头像或生成基于用户名的头像
            userAvatar.src = Utils.generateAvatarPlaceholder(user.Username, 32);
            userAvatar.alt = `${user.Nickname || user.Username || '用户'}的头像`;
        }
        
        // 更新生成次数信息
        this.loadGenerationCountInfo();
    }
    
    // 根据用户名生成头像颜色
    getAvatarColor(username) {
        if (!username) return 'FB7299';
        const colors = ['FB7299', '4ECDC4', '45B7D1', '96CEB4', 'FFEAA7', 'DDA0DD', '98D8C8', 'F7DC6F'];
        let hash = 0;
        for (let i = 0; i < username.length; i++) {
            hash = username.charCodeAt(i) + ((hash << 5) - hash);
        }
        return colors[Math.abs(hash) % colors.length];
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
    
    // 在线预览模型（暂时使用测试模式）
    showModelInViewer(modelURL) {
        // 暂时使用测试模式，不传递模型URL
        const viewerUrl = `/viewer?title=模型预览`;
        window.open(viewerUrl, '_blank');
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
        
        // 显示预览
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
        
        // 上传文件到服务器
        this.uploadFileToServer(file);
    }
    
    // 上传文件到服务器
    async uploadFileToServer(file) {
        try {
            const formData = new FormData();
            formData.append('image', file);
            
            const token = localStorage.getItem('token');
            const headers = {};
            
            if (token) {
                headers['Authorization'] = `Bearer ${token}`;
            }
            
            const response = await fetch('/api/ai3d/upload', {
                method: 'POST',
                headers: headers,
                body: formData
            });
            
            if (!response.ok) {
                throw new Error(`上传失败: ${response.status}`);
            }
            
            const data = await response.json();
            if (data.code === 0) {
                this.uploadedImageURL = data.data.url;
                this.showNotification('图片已上传到服务器', 'success');
            } else {
                throw new Error(data.message || '上传失败');
            }
        } catch (error) {
            console.error('文件上传失败:', error);
            this.showNotification('图片上传失败: ' + error.message, 'error');
        }
    }
    
    startGeneration() {
        if (this.isGenerating) {
            this.showNotification('正在生成中，请稍候...', 'warning');
            return;
        }

        // 验证输入
        if (this.currentTab === 'text2model') {
            const textInput = document.querySelector('.text-input');
            if (!textInput || !textInput.value.trim()) {
                this.showNotification('请输入模型描述', 'error');
                return;
            }
        } else {
            const uploadedImage = document.getElementById('uploadedImage');
            if (!uploadedImage || uploadedImage.src.includes('placeholder')) {
                this.showNotification('请先上传图片', 'error');
                return;
            }
        }
        
        this.isGenerating = true;
        this.showModal();
        
        // 准备请求数据
        const requestData = this.prepareGenerationRequest();
        
        // 调用后端API
        this.callGenerationAPI(requestData);
    }
    
    // 准备生成请求
    prepareGenerationRequest() {
        const inputType = this.currentTab === 'text2model' ? 'text' : 'image';
        let inputContent = '';
        
        if (inputType === 'text') {
            const textInput = document.querySelector('.text-input');
            inputContent = textInput ? textInput.value.trim() : '';
        } else {
            // 对于图片，使用上传后的URL
            if (this.uploadedImageURL) {
                inputContent = this.uploadedImageURL;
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
            title: `3D模型 - ${inputType === 'text' ? '文本生成' : '图片生成'}`,
            description: inputContent.substring(0, 100) + (inputContent.length > 100 ? '...' : ''),
            input_type: inputType,
            input_content: inputContent,
            model_version: modelVersion,
            polygon_count: polygonCount,
            generation_type: generationType,
            category: 'general',
            is_public: true
        };
    }
    
    callGenerationAPI(requestData) {
        const token = localStorage.getItem('token');
        const headers = {
            'Content-Type': 'application/json'
        };
        
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }
        
        // 第一步：创建模型
        fetch('/api/ai3d/models', {
            method: 'POST',
            headers: headers,
            body: JSON.stringify(requestData)
        })
        .then(response => response.json())
        .then(data => {
            if (data.code === 0 && data.data && data.data.model_id) {
                this.currentModelID = data.data.model_id;
                this.showNotification('模型创建成功，开始生成...', 'info');
                
                // 第二步：立即触发模型生成
                return this.triggerModelGeneration(this.currentModelID);
            } else {
                throw new Error(data.message || '创建建模任务失败');
            }
        })
        .then(() => {
            // 生成成功后重新加载次数信息
            this.loadGenerationCountInfo();
        })
        .catch(error => {
            console.error('API调用失败:', error);
            this.handleGenerationError(error.message || '网络错误，请重试');
        });
    }
    
    // 新增：触发模型生成的方法
    async triggerModelGeneration(modelId) {
        const token = localStorage.getItem('token');
        const headers = {
            'Content-Type': 'application/json'
        };
        
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }
        
        try {
            const response = await fetch(`/api/ai3d/models/${modelId}/generate`, {
                method: 'POST',
                headers: headers
            });
            
            const data = await response.json();
            if (response.ok && data.message) {
                this.showNotification('模型生成已启动，请等待...', 'info');
                console.log('模型生成接口调用成功:', data);
            } else {
                throw new Error(data.error || data.message || '触发模型生成失败');
            }
        } catch (error) {
            console.error('触发模型生成失败:', error);
            throw error;
        }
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
    
    // 优化后的分类标签切换
    async filterModels(category) {
        // 防止重复请求
        if (this.isLoading || this.currentCategory === category) {
            return;
        }
        
        this.isLoading = true;
        
        try {
            // 移除所有分类标签的激活状态
            document.querySelectorAll('.category-tab').forEach(tab => {
                tab.classList.remove('active');
            });
            
            // 激活选中的分类标签
            const activeTab = document.querySelector(`[data-category="${category}"]`);
            if (activeTab) {
                activeTab.classList.add('active');
            }
            
            // 更新当前分类状态
            this.currentCategory = category;
            
            // 同步URL参数
            this.updateURLParams();
            
            // 显示加载状态
            this.showLoadingState();
            
            // 检查缓存
            if (this.categoryCache.has(category)) {
                console.log('使用缓存数据:', category);
                this.displayModels(this.categoryCache.get(category));
                this.showCacheIndicator('使用缓存数据', 1500);
                this.isLoading = false;
                return;
            }
            
            // 构建API请求URL
            let url = '/api/ai3d/models';
            if (category !== 'all') {
                url += `?category=${encodeURIComponent(category)}`;
            }
            
            console.log('筛选请求URL:', url);
            
            const response = await fetch(url);
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            
            const models = await response.json();
            console.log('筛选结果:', models);
            
            // 缓存数据
            this.categoryCache.set(category, models);
            
            // 显示结果
            this.displayModels(models);
            
            // 更新缓存状态显示
            this.updateCacheStatus();
            
        } catch (error) {
            console.error('筛选模型数据失败:', error);
            this.showErrorState('筛选模型数据失败，请稍后重试');
        } finally {
            this.isLoading = false;
        }
    }
    
    // 显示加载状态
    showLoadingState() {
        const modelsGrid = document.getElementById('modelsGrid');
        if (modelsGrid) {
            modelsGrid.innerHTML = `
                <div class="loading-state">
                    <div class="loading-spinner"></div>
                    <p>正在加载模型数据...</p>
                </div>
            `;
        }
    }
    
    // 显示错误状态
    showErrorState(message) {
        const modelsGrid = document.getElementById('modelsGrid');
        if (modelsGrid) {
            modelsGrid.innerHTML = `
                <div class="error-state">
                    <i class="fas fa-exclamation-triangle"></i>
                    <p>${message}</p>
                    <button class="retry-btn" onclick="ai3dPage.retryLoad()">
                        <i class="fas fa-redo"></i>
                        重试
                    </button>
                </div>
            `;
        }
    }
    
    // 重试加载
    async retryLoad() {
        await this.filterModels(this.currentCategory);
    }
    
    // 显示模型数据
    displayModels(models) {
        const modelsGrid = document.getElementById('modelsGrid');
        if (!modelsGrid) return;

        if (!models || models.length === 0) {
            const categoryName = this.getCategoryName(this.currentCategory);
            modelsGrid.innerHTML = `
                <div class="no-models">
                    <i class="fas fa-search"></i>
                    <p>该分类暂无模型数据</p>
                    <small>分类：${categoryName}</small>
                </div>
            `;
            return;
        }

        // 使用DocumentFragment优化渲染性能
        const fragment = document.createDocumentFragment();
        
        models.forEach(model => {
            const modelCard = this.createModelCard(model);
            fragment.appendChild(modelCard);
        });
        
        modelsGrid.innerHTML = '';
        modelsGrid.appendChild(fragment);
        
        // 显示成功通知
        this.showNotification(`已加载 ${models.length} 个模型`, 'success');
    }
    
    // 更新URL参数
    updateURLParams() {
        const url = new URL(window.location);
        if (this.currentCategory === 'all') {
            url.searchParams.delete('category');
        } else {
            url.searchParams.set('category', this.currentCategory);
        }
        
        // 使用history API更新URL，不刷新页面
        window.history.replaceState({}, '', url);
    }
    
    // 从URL恢复分类状态
    restoreCategoryFromURL() {
        const url = new URL(window.location);
        const category = url.searchParams.get('category') || 'all';
        
        if (category !== this.currentCategory) {
            this.filterModels(category);
        }
    }
    
    // 优化后的加载灵感模型函数
    async loadInspirationModels() {
        try {
            // 检查是否有URL参数需要恢复
            this.restoreCategoryFromURL();
            
            // 如果没有URL参数，加载默认分类
            if (this.currentCategory === 'all') {
                await this.filterModels('all');
            }
            
        } catch (error) {
            console.error('加载模型数据失败:', error);
            this.showErrorState('加载模型数据失败，请刷新页面重试');
        }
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
    
    getStatusText(status) {
        const statusNames = {
            'processing': '生成中',
            'completed': '已完成',
            'failed': '生成失败',
            'cancelled': '已取消'
        };
        return statusNames[status] || '未知状态';
    }
    
    openModelViewer(modelTitle, modelUrl) {
        // 打开模型查看器页面
        const viewerUrl = `/viewer?title=模型预览`;
        window.open(viewerUrl, '_blank');
    }
    
    downloadModel(modelUrl, modelTitle) {
        // 下载模型文件
        const link = document.createElement('a');
        link.href = modelUrl;
        link.download = `${modelTitle}.glb`;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        this.showNotification('开始下载模型文件', 'success');
    }
    
    likeModel(modelId) {
        // 点赞模型
        if (!this.userID) {
            this.showNotification('请先登录', 'error');
            return;
        }
        
        // 这里应该调用后端API来记录点赞
        this.showNotification('点赞成功', 'success');
        // TODO: 实现点赞API调用
    }
    
    collectModel(modelId) {
        // 收藏模型
        if (!this.userID) {
            this.showNotification('请先登录', 'error');
            return;
        }
        
        // 这里应该调用后端API来记录收藏
        this.showNotification('收藏成功', 'success');
        // TODO: 实现收藏API调用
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

    // 执行搜索
    async performSearch() {
        const searchTheme = document.getElementById('searchTheme').value.trim();
        const searchUsername = document.getElementById('searchUsername').value.trim();
        const searchUserId = document.getElementById('searchUserId').value.trim();
        const searchDate = document.getElementById('searchDate').value;

        // 构建搜索参数
        const searchParams = {};
        if (searchTheme) searchParams.theme = searchTheme;
        if (searchUsername) searchParams.username = searchUsername;
        if (searchUserId) searchParams.user_id = searchUserId;
        if (searchDate) searchParams.date = searchDate;

        console.log('执行搜索，参数:', searchParams);
        
        // 添加搜索历史
        if (searchTheme) {
            this.addSearchHistory(searchTheme);
        }
        
        // 更新搜索统计
        this.updateSearchStats(searchParams);
        
        // 显示搜索状态
        this.showSearchingState();
        
        // 调用搜索API
        await this.searchModels(searchParams);
        
        // 隐藏搜索状态
        this.hideSearchingState();
    }

    // 搜索模型
    async searchModels(searchParams) {
        try {
            const queryString = new URLSearchParams(searchParams).toString();
            const response = await fetch(`/api/ai3d/models/search?${queryString}`, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json'
                }
            });

            if (!response.ok) {
                throw new Error(`搜索失败: ${response.status}`);
            }

            const data = await response.json();
            console.log('搜索结果:', data);
            
            // 更新模型显示
            this.displaySearchResults(data);
            
        } catch (error) {
            console.error('搜索模型失败:', error);
            this.showNotification('搜索失败，请稍后重试', 'error');
        }
    }

    // 显示搜索结果
    displaySearchResults(searchResults) {
        const modelsGrid = document.getElementById('modelsGrid');
        if (!modelsGrid) return;

        // 清空现有内容
        modelsGrid.innerHTML = '';

        if (!searchResults || searchResults.length === 0) {
            modelsGrid.innerHTML = '<div class="no-results">没有找到匹配的模型</div>';
            return;
        }

        // 显示搜索结果
        searchResults.forEach(model => {
            const modelCard = this.createModelCard(model);
            modelsGrid.appendChild(modelCard);
        });

        this.showNotification(`找到 ${searchResults.length} 个匹配的模型`, 'success');
    }

    // 清空搜索时保持当前分类
    clearSearch() {
        document.getElementById('searchTheme').value = '';
        document.getElementById('searchUsername').value = '';
        document.getElementById('searchUserId').value = '';
        document.getElementById('searchDate').value = '';
        
        // 重新加载当前分类的模型，而不是重置为全部
        this.filterModels(this.currentCategory);
        this.showNotification('搜索条件已清空', 'info');
    }

    // 刷新模型时保持当前分类
    refreshModels() {
        // 清除当前分类的缓存，强制重新加载
        this.categoryCache.delete(this.currentCategory);
        this.filterModels(this.currentCategory);
        this.showNotification('模型列表已刷新', 'success');
    }

    // 创建模型卡片
    createModelCard(model) {
        const modelCard = document.createElement('div');
        modelCard.className = 'model-card';
        modelCard.setAttribute('data-category', model.Category);
        
        modelCard.innerHTML = `
            <div class="model-card-preview-section">
                <div class="model-preview-container">
                    <img src="${model.ThumbnailURL || '/static/models/models_image/model_1.webp'}" alt="${model.Title}" class="model-static-image" onerror="this.src='/static/models/models_image/model_1.webp'">
                    <canvas class="model-3d-preview" style="display: none;"></canvas>
                </div>
                <div class="model-card-overlay">
                    <div class="model-card-stats">
                        <span class="stat-item"><i class="fas fa-eye"></i> ${model.ViewCount || 0}</span>
                        <span class="stat-item"><i class="fas fa-download"></i> ${model.DownloadCount || 0}</span>
                        <span class="stat-item"><i class="fas fa-heart"></i> ${model.LikeCount || 0}</span>
                        <span class="stat-item"><i class="fas fa-bookmark"></i> ${model.CollectCount || 0}</span>
                    </div>
                </div>
                <div class="preview-hint">双击进入3D预览</div>
            </div>
            <div class="model-card-info-section">
                <div class="model-card-content">
                    <div class="model-card-title">${model.Title}</div>
                    <div class="model-card-description">${model.Description ? (model.Description.length > 120 ? model.Description.substring(0, 120) + '...' : model.Description) : '暂无描述'}</div>
                    <div class="model-card-meta">
                        <div class="model-card-author">
                            <img src="${model.User?.Avatar || '/static/source/defalt_head_imag/defalt_1.webp'}" alt="${model.User?.Nickname || '未知用户'}" class="author-avatar" onerror="this.src='/static/source/defalt_head_imag/defalt_1.webp'">
                            <span class="author-name">${model.User?.Nickname || model.User?.Username || '未知用户'}</span>
                        </div>
                        <div class="model-card-category">${this.getCategoryName(model.Category)}</div>
                    </div>
                    <div class="model-card-tags">
                        ${model.Tags ? model.Tags.split(',').map(tag => `<span class="tag">${tag.trim()}</span>`).join('') : ''}
                    </div>
                    <div class="model-card-status">${this.getStatusText(model.Status)}</div>
                </div>
                <div class="model-card-actions">
                    ${model.Status === 'completed' ? 
                        `<div class="action-buttons">
                            <button class="action-btn view-btn" onclick="ai3dPage.openModelViewer('${model.Title}', '${model.OutputURL}')" title="查看模型">
                                <i class="fas fa-eye"></i>
                            </button>
                            <button class="action-btn download-btn" onclick="ai3dPage.downloadModel('${model.OutputURL}', '${model.Title}')" title="下载模型">
                                <i class="fas fa-download"></i>
                            </button>
                            <button class="action-btn like-btn" onclick="ai3dPage.likeModel(${model.ID})" title="点赞">
                                <i class="fas fa-heart"></i>
                            </button>
                            <button class="action-btn collect-btn" onclick="ai3dPage.collectModel(${model.ID})" title="收藏">
                                <i class="fas fa-bookmark"></i>
                            </button>
                        </div>` : 
                        `<button class="view-model-btn disabled" disabled>
                            <i class="fas fa-clock"></i>
                            ${this.getStatusText(model.Status)}
                        </button>`
                    }
                </div>
            </div>
        `;
        
        // 设置卡片标题属性，用于3D预览时显示
        modelCard.setAttribute('data-title', model.Title);
        
        // 添加悬停预览功能
        if (model.Status === 'completed' && model.OutputURL) {
            this.setupCardPreview(modelCard, model);
        }
        
        return modelCard;
    }

    // 设置卡片预览功能
    setupCardPreview(modelCard, model) {
        const previewSection = modelCard.querySelector('.model-card-preview-section');
        const staticImage = modelCard.querySelector('.model-static-image');
        const canvas3D = modelCard.querySelector('.model-3d-preview');
        let preview3D = null;
        let isPreviewMode = false;
        let escKeyHandler = null;
        let isInitializing = false; // 防止重复初始化的标志

        // 初始化预览状态
        previewSection.dataset.previewMode = 'false';

                // 只对预览区域添加3D预览功能
        previewSection.addEventListener('dblclick', () => {
            console.log(`卡片 ${model.Title} 被双击，当前预览状态:`, isPreviewMode, '初始化状态:', isInitializing);
            
            // 防止重复初始化
            if (isInitializing) {
                console.log(`卡片 ${model.Title} 正在初始化中，跳过双击事件`);
                return;
            }
            
            if (!isPreviewMode) {
                console.log(`开始显示3D预览: ${model.Title}`);
                isInitializing = true;
                
                this.show3DPreview(canvas3D, staticImage, model.OutputURL, modelCard).then(() => {
                    isPreviewMode = true;
                    previewSection.dataset.previewMode = 'true';
                    isInitializing = false;
                    console.log(`3D预览初始化完成: ${model.Title}`);
                    
                    // 为当前卡片添加ESC键监听器
                    escKeyHandler = (event) => {
                        if (event.key === 'Escape' && isPreviewMode && modelCard.classList.contains('previewing')) {
                            console.log(`卡片 ${model.Title} 的ESC键被触发`);
                            this.hide3DPreview(canvas3D, staticImage, preview3D, modelCard);
                            isPreviewMode = false;
                            previewSection.dataset.previewMode = 'false';
                            // 移除当前卡片的ESC键监听器
                            document.removeEventListener('keydown', escKeyHandler);
                            escKeyHandler = null;
                        }
                    };
                    document.addEventListener('keydown', escKeyHandler);
                    
                }).catch((error) => {
                    console.error(`3D预览初始化失败: ${model.Title}`, error);
                    isInitializing = false;
                });
                
            } else {
                console.log(`隐藏3D预览: ${model.Title}`);
                this.hide3DPreview(canvas3D, staticImage, preview3D, modelCard);
                isPreviewMode = false;
                previewSection.dataset.previewMode = 'false';
                // 移除ESC键监听器
                if (escKeyHandler) {
                    document.removeEventListener('keydown', escKeyHandler);
                    escKeyHandler = null;
                }
            }
        });
        
        // 清理函数
        const cleanup = () => {
            console.log(`清理函数被调用，卡片: ${model.Title}, 预览状态:`, isPreviewMode);
            
            // 防护机制：如果卡片正在预览中，不要清理
            if (modelCard.classList.contains('previewing')) {
                console.log(`卡片 ${model.Title} 正在预览中，跳过清理`);
                return;
            }
            
            if (escKeyHandler) {
                document.removeEventListener('keydown', escKeyHandler);
                escKeyHandler = null;
            }
            if (isPreviewMode) {
                console.log(`清理函数正在隐藏预览: ${model.Title}`);
                this.hide3DPreview(canvas3D, staticImage, preview3D, modelCard);
                isPreviewMode = false;
                previewSection.dataset.previewMode = 'false';
            }
        };

        // 存储清理函数到卡片元素上，方便后续清理
        modelCard._previewCleanup = cleanup;
    }
    
    // 清理所有预览
    cleanupAllPreviews() {
        const allCards = document.querySelectorAll('.model-card');
        allCards.forEach(card => {
            if (card._previewCleanup && typeof card._previewCleanup === 'function') {
                card._previewCleanup();
            }
        });
        console.log('已清理所有卡片预览');
    }

    // 显示3D预览
    async show3DPreview(canvas3D, staticImage, modelUrl, modelCard) {
        console.log('show3DPreview 开始，模型URL:', modelUrl);
        try {
            // 添加预览状态类
            if (modelCard) {
                modelCard.classList.add('previewing');
                console.log('已添加previewing类');
            }
            
            // 显示3D画布
            canvas3D.style.display = 'block';
            console.log('3D画布已显示');
            
            // 显示加载提示
            this.showLoadingIndicator(modelCard);
            
            // 为每个卡片创建独立的预览器实例
            if (!canvas3D.cardPreview3D) {
                console.log('创建新的CardPreview3D实例');
                canvas3D.cardPreview3D = new CardPreview3D(canvas3D);
            } else {
                console.log('使用现有的CardPreview3D实例');
            }
            
            // 加载模型
            console.log('开始加载模型...');
            await canvas3D.cardPreview3D.loadModel(modelUrl);
            console.log('模型加载完成');
            
            // 隐藏加载提示
            this.hideLoadingIndicator(modelCard);
            
            // 调整画布尺寸以适应新的容器大小
            setTimeout(() => {
                if (canvas3D.cardPreview3D && canvas3D.cardPreview3D.isInitialized) {
                    console.log('调整画布尺寸');
                    canvas3D.cardPreview3D.resizeCanvas();
                } else {
                    console.log('画布尺寸调整跳过：CardPreview3D未就绪');
                }
            }, 100);
            
            console.log('show3DPreview 完成');
            
        } catch (error) {
            console.error('3D预览加载失败:', error);
            this.hideLoadingIndicator(modelCard);
            // 不要在这里调用hide3DPreview，因为可能导致循环调用
            // 直接隐藏画布即可
            canvas3D.style.display = 'none';
            if (modelCard) {
                modelCard.classList.remove('previewing');
            }
        }
    }
    
    // 显示加载指示器
    showLoadingIndicator(modelCard) {
        if (!modelCard) return;
        
        const loadingDiv = document.createElement('div');
        loadingDiv.className = 'card-loading-indicator';
        loadingDiv.innerHTML = `
            <div class="loading-spinner"></div>
            <div class="loading-text">正在加载3D模型...</div>
        `;
        
        modelCard.appendChild(loadingDiv);
    }
    
    // 隐藏加载指示器
    hideLoadingIndicator(modelCard) {
        if (!modelCard) return;
        
        const loadingDiv = modelCard.querySelector('.card-loading-indicator');
        if (loadingDiv) {
            loadingDiv.remove();
        }
    }

    // 隐藏3D预览
    hide3DPreview(canvas3D, staticImage, preview3D = null, modelCard = null) {
        console.log('hide3DPreview 开始');
        
        // 获取正确的卡片元素
        let targetCard = modelCard;
        if (!targetCard && staticImage) {
            targetCard = staticImage.closest('.model-card');
        }
        
        if (targetCard) {
            // 移除预览状态类
            targetCard.classList.remove('previewing');
            console.log('已移除previewing类');
            
            // 重置卡片的预览状态
            const previewSection = targetCard.querySelector('.model-card-preview-section');
            if (previewSection) {
                previewSection.dataset.previewMode = 'false';
                console.log('已重置预览状态');
            }
        }
        
        // 隐藏3D画布
        canvas3D.style.display = 'none';
        console.log('3D画布已隐藏');
        
        // 清理3D预览资源
        if (canvas3D.cardPreview3D) {
            console.log('开始清理CardPreview3D实例');
            canvas3D.cardPreview3D.dispose();
            canvas3D.cardPreview3D = null;
            console.log('CardPreview3D实例已清理');
        }
        
        // 延迟调整画布尺寸，等待CSS过渡完成
        setTimeout(() => {
            // 此时cardPreview3D已经被清理，不需要再调整尺寸
            // 画布尺寸会在下次显示时自动调整
        }, 350);
        
        console.log('hide3DPreview 完成');
    }

    // 清除所有缓存
    clearCache() {
        this.categoryCache.clear();
        console.log('已清除所有分类缓存');
        this.showCacheIndicator('已清除所有缓存', 2000);
    }
    
    // 获取缓存状态信息
    getCacheInfo() {
        const cacheInfo = {
            totalCategories: this.categoryCache.size,
            currentCategory: this.currentCategory,
            cachedCategories: Array.from(this.categoryCache.keys())
        };
        console.log('缓存状态:', cacheInfo);
        return cacheInfo;
    }
    
    // 显示缓存状态指示器
    showCacheIndicator(message, duration = 3000) {
        const indicator = document.getElementById('cacheIndicator');
        const status = document.getElementById('cacheStatus');
        
        if (indicator && status) {
            status.textContent = message;
            indicator.classList.add('show');
            
            setTimeout(() => {
                indicator.classList.remove('show');
            }, duration);
        }
    }
    
    // 更新缓存状态显示
    updateCacheStatus() {
        const cacheCount = this.categoryCache.size;
        if (cacheCount > 0) {
            this.showCacheIndicator(`已缓存 ${cacheCount} 个分类`, 2000);
        }
    }
    
    // 搜索建议功能
    showSearchSuggestions() {
        const suggestions = [
            '人物角色', '动物', '建筑', '植物', '场景', '商品', '游戏道具', '交通工具',
            '可爱', '科幻', '写实', '卡通', '古风', '现代', '未来', '奇幻'
        ];
        
        let suggestionsHTML = `
            <div class="search-suggestions show">
                <h4><i class="fas fa-lightbulb"></i> 搜索建议</h4>
                <div class="suggestion-tags">
        `;
        
        suggestions.forEach(suggestion => {
            suggestionsHTML += `<span class="suggestion-tag" onclick="ai3dPage.setSearchSuggestion('${suggestion}')">${suggestion}</span>`;
        });
        
        suggestionsHTML += '</div></div>';
        
        // 在搜索栏下方插入建议
        const searchSection = document.querySelector('.search-section');
        const existingSuggestions = document.querySelector('.search-suggestions');
        
        if (existingSuggestions) {
            existingSuggestions.remove();
        }
        
        searchSection.insertAdjacentHTML('afterend', suggestionsHTML);
    }
    
    // 设置搜索建议
    setSearchSuggestion(suggestion) {
        const searchTheme = document.getElementById('searchTheme');
        if (searchTheme) {
            searchTheme.value = suggestion;
            searchTheme.focus();
        }
    }
    
    // 搜索历史功能
    addSearchHistory(searchTerm) {
        if (!searchTerm || searchTerm.trim() === '') return;
        
        let history = JSON.parse(localStorage.getItem('ai3d_search_history') || '[]');
        
        // 移除重复项
        history = history.filter(item => item !== searchTerm);
        
        // 添加到开头
        history.unshift(searchTerm);
        
        // 限制历史记录数量
        if (history.length > 10) {
            history = history.slice(0, 10);
        }
        
        localStorage.setItem('ai3d_search_history', JSON.stringify(history));
        this.showSearchHistory();
    }
    
    // 显示搜索历史
    showSearchHistory() {
        const history = JSON.parse(localStorage.getItem('ai3d_search_history') || '[]');
        
        if (history.length === 0) return;
        
        let historyHTML = `
            <div class="search-history show">
                <h4><i class="fas fa-history"></i> 搜索历史</h4>
                <div class="history-items">
        `;
        
        history.forEach(item => {
            historyHTML += `
                <span class="history-item" onclick="ai3dPage.setSearchSuggestion('${item}')">
                    ${item}
                    <i class="fas fa-times remove" onclick="ai3dPage.removeSearchHistory('${item}', event)"></i>
                </span>
            `;
        });
        
        historyHTML += '</div></div>';
        
        // 在搜索建议下方插入历史
        const existingHistory = document.querySelector('.search-history');
        if (existingHistory) {
            existingHistory.remove();
        }
        
        const suggestions = document.querySelector('.search-suggestions');
        if (suggestions) {
            suggestions.insertAdjacentHTML('afterend', historyHTML);
        } else {
            const searchSection = document.querySelector('.search-section');
            searchSection.insertAdjacentHTML('afterend', historyHTML);
        }
    }
    
    // 移除搜索历史
    removeSearchHistory(item, event) {
        event.stopPropagation();
        
        let history = JSON.parse(localStorage.getItem('ai3d_search_history') || '[]');
        history = history.filter(h => h !== item);
        localStorage.setItem('ai3d_search_history', JSON.stringify(history));
        
        this.showSearchHistory();
    }
    
    // 搜索统计功能
    updateSearchStats(searchParams) {
        const stats = {
            totalSearches: parseInt(localStorage.getItem('ai3d_total_searches') || '0'),
            todaySearches: parseInt(localStorage.getItem('ai3d_today_searches') || '0'),
            lastSearch: localStorage.getItem('ai3d_last_search') || '从未搜索'
        };
        
        // 更新统计数据
        stats.totalSearches++;
        stats.todaySearches++;
        
        const today = new Date().toDateString();
        const lastSearchDate = localStorage.getItem('ai3d_last_search_date');
        
        if (lastSearchDate !== today) {
            stats.todaySearches = 1;
            localStorage.setItem('ai3d_last_search_date', today);
        }
        
        localStorage.setItem('ai3d_total_searches', stats.totalSearches.toString());
        localStorage.setItem('ai3d_today_searches', stats.todaySearches.toString());
        localStorage.setItem('ai3d_last_search', new Date().toLocaleString());
        
        this.showSearchStats(stats);
    }
    
    // 显示搜索统计
    showSearchStats(stats) {
        const statsHTML = `
            <div class="search-stats">
                <div class="stat-item">
                    <i class="fas fa-search"></i>
                    总搜索次数: <span class="stat-value">${stats.totalSearches}</span>
                </div>
                <div class="stat-item">
                    <i class="fas fa-calendar-day"></i>
                    今日搜索: <span class="stat-value">${stats.todaySearches}</span>
                </div>
                <div class="stat-item">
                    <i class="fas fa-clock"></i>
                    上次搜索: <span class="stat-value">${stats.lastSearch}</span>
                </div>
            </div>
        `;
        
        // 在搜索历史下方插入统计
        const existingStats = document.querySelector('.search-stats');
        if (existingStats) {
            existingStats.remove();
        }
        
        const history = document.querySelector('.search-history');
        if (history) {
            history.insertAdjacentHTML('afterend', statsHTML);
        } else {
            const suggestions = document.querySelector('.search-suggestions');
            if (suggestions) {
                suggestions.insertAdjacentHTML('afterend', statsHTML);
            } else {
                const searchSection = document.querySelector('.search-section');
                searchSection.insertAdjacentHTML('afterend', statsHTML);
            }
        }
    }
    
    // 增强的搜索功能
    async performSearch() {
        const searchTheme = document.getElementById('searchTheme').value.trim();
        const searchUsername = document.getElementById('searchUsername').value.trim();
        const searchUserId = document.getElementById('searchUserId').value.trim();
        const searchDate = document.getElementById('searchDate').value;

        // 构建搜索参数
        const searchParams = {};
        if (searchTheme) searchParams.theme = searchTheme;
        if (searchUsername) searchParams.username = searchUsername;
        if (searchUserId) searchParams.user_id = searchUserId;
        if (searchDate) searchParams.date = searchDate;

        console.log('执行搜索，参数:', searchParams);
        
        // 添加搜索历史
        if (searchTheme) {
            this.addSearchHistory(searchTheme);
        }
        
        // 更新搜索统计
        this.updateSearchStats(searchParams);
        
        // 显示搜索状态
        this.showSearchingState();
        
        // 调用搜索API
        await this.searchModels(searchParams);
        
        // 隐藏搜索状态
        this.hideSearchingState();
    }
    
    // 显示搜索中状态
    showSearchingState() {
        const searchSection = document.querySelector('.search-section');
        const searchBtn = document.querySelector('.search-btn');
        
        if (searchSection) {
            searchSection.classList.add('searching');
        }
        
        if (searchBtn) {
            searchBtn.classList.add('searching');
            searchBtn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> 搜索中...';
            searchBtn.disabled = true;
        }
    }
    
    // 隐藏搜索中状态
    hideSearchingState() {
        const searchSection = document.querySelector('.search-section');
        const searchBtn = document.querySelector('.search-btn');
        
        if (searchSection) {
            searchSection.classList.remove('searching');
        }
        
        if (searchBtn) {
            searchBtn.classList.remove('searching');
            searchBtn.innerHTML = '<i class="fas fa-search"></i> 搜索';
            searchBtn.disabled = false;
        }
    }
    
    // 初始化搜索功能
    initSearchFeatures() {
        // 显示搜索建议
        this.showSearchSuggestions();
        
        // 显示搜索历史
        this.showSearchHistory();
        
        // 显示搜索统计
        const stats = {
            totalSearches: parseInt(localStorage.getItem('ai3d_total_searches') || '0'),
            todaySearches: parseInt(localStorage.getItem('ai3d_today_searches') || '0'),
            lastSearch: localStorage.getItem('ai3d_last_search') || '从未搜索'
        };
        this.showSearchStats(stats);
        
        // 为搜索输入框添加焦点事件
        const searchInputs = document.querySelectorAll('.search-input');
        searchInputs.forEach(input => {
            input.addEventListener('focus', () => {
                this.showSearchSuggestions();
                this.showSearchHistory();
            });
        });
    }
    
    // 3D查看器相关功能
    initModelViewer() {
        // 绑定3D查看器事件
        this.bindModelViewerEvents();
    }
    
    // 绑定3D查看器事件
    bindModelViewerEvents() {
        // 关闭3D查看器模态框
        const closeBtn = document.getElementById('closeModelViewerModal');
        if (closeBtn) {
            closeBtn.addEventListener('click', () => {
                this.closeModelViewer();
            });
        }
        
        // 点击模态框外部关闭
        const modal = document.getElementById('modelViewerModal');
        if (modal) {
            modal.addEventListener('click', (e) => {
                if (e.target === modal) {
                    this.closeModelViewer();
                }
            });
        }
        
        // 控制按钮事件
        this.bindControlButtons();
        
        // 操作按钮事件
        this.bindActionButtons();
    }
    
    // 绑定控制按钮事件
    bindControlButtons() {
        // 重置相机
        const resetCameraBtn = document.getElementById('resetCamera');
        if (resetCameraBtn) {
            resetCameraBtn.addEventListener('click', () => {
                if (this.modelViewer) {
                    this.modelViewer.resetCamera();
                }
            });
        }
        
        // 切换线框模式
        const toggleWireframeBtn = document.getElementById('toggleWireframe');
        if (toggleWireframeBtn) {
            toggleWireframeBtn.addEventListener('click', () => {
                if (this.modelViewer) {
                    this.modelViewer.toggleWireframe();
                    toggleWireframeBtn.classList.toggle('active');
                }
            });
        }
        
        // 切换法线显示
        const toggleNormalsBtn = document.getElementById('toggleNormals');
        if (toggleNormalsBtn) {
            toggleNormalsBtn.addEventListener('click', () => {
                if (this.modelViewer) {
                    this.modelViewer.toggleNormals();
                    toggleNormalsBtn.classList.toggle('active');
                }
            });
        }
        
        // 调整光照
        const adjustBrightnessBtn = document.getElementById('adjustBrightness');
        if (adjustBrightnessBtn) {
            adjustBrightnessBtn.addEventListener('click', () => {
                if (this.modelViewer) {
                    // 循环调整光照强度
                    const currentIntensity = this.modelViewer.light.intensity;
                    const newIntensity = currentIntensity >= 1.5 ? 0.5 : currentIntensity + 0.3;
                    this.modelViewer.adjustLighting(newIntensity);
                }
            });
        }
    }
    
    // 绑定操作按钮事件
    bindActionButtons() {
        // 下载模型
        const downloadBtn = document.getElementById('downloadModelBtn');
        if (downloadBtn) {
            downloadBtn.addEventListener('click', () => {
                if (this.currentViewingModel) {
                    this.downloadModel(this.currentViewingModel.OutputURL, this.currentViewingModel.Title);
                }
            });
        }
        
        // 分享模型
        const shareBtn = document.getElementById('shareModelBtn');
        if (shareBtn) {
            shareBtn.addEventListener('click', () => {
                if (this.currentViewingModel) {
                    this.shareModel(this.currentViewingModel);
                }
            });
        }
    }
    
    // 打开3D模型查看器
    async openModelViewer(modelTitle, modelUrl, modelInfo = {}) {
        try {
            // 显示模态框
            const modal = document.getElementById('modelViewerModal');
            if (modal) {
                modal.classList.add('active');
            }
            
            // 更新标题
            const titleElement = document.getElementById('modelViewerTitle');
            if (titleElement) {
                titleElement.textContent = `3D模型查看器 - ${modelTitle}`;
            }
            
            // 更新模型信息
            this.updateModelInfo(modelInfo);
            
            // 初始化3D查看器（Babylon.js）
            if (!this.modelViewer) {
                if (typeof ModelViewer !== 'undefined') {
                    this.modelViewer = new ModelViewer('modelViewerCanvas');
                    console.log('初始化3D查看器（Babylon.js）');
                } else {
                    throw new Error('ModelViewer类未定义，请检查Babylon.js文件是否正确加载');
                }
            }
            
            // 等待初始化完成
            let attempts = 0;
            while (!this.modelViewer.isInitialized && attempts < 50) {
                await new Promise(resolve => setTimeout(resolve, 100));
                attempts++;
            }
            
            if (!this.modelViewer.isInitialized) {
                throw new Error('3D查看器初始化超时');
            }
            
            // 加载模型
            const success = await this.modelViewer.loadModel(modelUrl, modelInfo);
            
            if (success) {
                // 保存当前查看的模型信息
                this.currentViewingModel = {
                    Title: modelTitle,
                    OutputURL: modelUrl,
                    ...modelInfo
                };
                
                // 获取模型统计信息（仅高级查看器支持）
                if (this.modelViewer.getModelStats) {
                    const stats = this.modelViewer.getModelStats();
                    if (stats) {
                        this.updateModelStats(stats);
                    }
                }
                
                console.log('3D模型加载成功:', modelTitle);
            } else {
                throw new Error('模型加载失败');
            }
            
        } catch (error) {
            console.error('打开3D查看器失败:', error);
            this.showNotification('打开3D查看器失败: ' + error.message, 'error');
            this.closeModelViewer();
        }
    }
    
    // 关闭3D模型查看器
    closeModelViewer() {
        const modal = document.getElementById('modelViewerModal');
        if (modal) {
            modal.classList.remove('active');
        }
        
        // 清理当前模型
        this.currentViewingModel = null;
        
        // 重置控制按钮状态
        this.resetControlButtons();
        
        console.log('3D查看器已关闭');
    }
    
    // 重置控制按钮状态
    resetControlButtons() {
        const buttons = document.querySelectorAll('.control-btn');
        buttons.forEach(btn => {
            btn.classList.remove('active');
        });
    }
    
    // 更新模型信息
    updateModelInfo(modelInfo) {
        const nameElement = document.getElementById('modelName');
        const categoryElement = document.getElementById('modelCategory');
        
        if (nameElement) {
            nameElement.textContent = modelInfo.Title || '-';
        }
        
        if (categoryElement) {
            categoryElement.textContent = this.getCategoryName(modelInfo.Category) || '-';
        }
    }
    
    // 更新模型统计信息
    updateModelStats(stats) {
        const polygonsElement = document.getElementById('modelPolygons');
        const materialsElement = document.getElementById('modelMaterials');
        
        if (polygonsElement) {
            polygonsElement.textContent = stats.faces.toLocaleString() || '-';
        }
        
        if (materialsElement) {
            materialsElement.textContent = stats.materials || '-';
        }
    }
    
    // 分享模型
    shareModel(model) {
        try {
            if (navigator.share) {
                navigator.share({
                    title: model.Title,
                    text: `查看这个3D模型: ${model.Title}`,
                    url: window.location.href
                });
            } else {
                // 复制链接到剪贴板
                const url = window.location.href;
                navigator.clipboard.writeText(url).then(() => {
                    this.showNotification('模型链接已复制到剪贴板', 'success');
                }).catch(() => {
                    this.showNotification('无法复制链接', 'error');
                });
            }
        } catch (error) {
            console.error('分享模型失败:', error);
            this.showNotification('分享失败', 'error');
        }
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
    window.ai3dPage.init().then(() => {
        console.log('NaNa AI 3D页面已加载完成！');
    });
}); 