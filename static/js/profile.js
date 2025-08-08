// 用户中心页面功能
class ProfilePage {
    constructor() {
        this.currentTab = 'profile';
        this.isEditing = false;
        this.currentUser = null;
        this.userID = null;
        this.init();
    }
    
    init() {
        this.checkLoginStatus();
        this.bindEvents();
    }
    
    checkLoginStatus() {
        // 检查用户是否已登录
        const userStr = localStorage.getItem('user');
        const token = localStorage.getItem('token');
        
        console.log('用户中心 - localStorage中的用户信息:', userStr);
        console.log('用户中心 - localStorage中的token:', token);
        
        if (!userStr || !token) {
            // 未登录，跳转到登录页面
            this.showNotification('请先登录', 'error');
            setTimeout(() => {
                window.location.href = '/login';
            }, 1500);
            return;
        }
        
        try {
            this.currentUser = JSON.parse(userStr);
            console.log('用户中心 - 解析后的用户信息:', this.currentUser);
            console.log('用户中心 - 用户信息的所有字段:', Object.keys(this.currentUser));
            
            // 检查用户ID字段 - 与AI 3D页面保持一致的逻辑
            this.userID = this.currentUser.ID || this.currentUser.id;
            console.log('用户中心 - 直接获取的用户ID:', this.userID);
            console.log('用户中心 - 用户ID类型:', typeof this.userID);
            
            // 如果用户ID是字符串，转换为数字
            if (typeof this.userID === 'string') {
                this.userID = parseInt(this.userID);
                console.log('用户中心 - 转换后的用户ID:', this.userID);
            }
            
            if (!this.userID || isNaN(this.userID)) {
                console.error('用户中心 - 用户ID无效:', this.userID);
                this.showNotification('用户信息格式错误，请重新登录', 'error');
                setTimeout(() => {
                    window.location.href = '/login';
                }, 1500);
                return;
            }
            
            console.log('用户中心 - 验证通过，最终用户ID:', this.userID);
            
            // 加载用户数据
            this.loadUserData();
            this.loadWorks();
            this.loadAI3DWorks();
            this.loadFavorites();
        } catch (error) {
            console.error('解析用户信息失败:', error);
            this.showNotification('用户信息解析失败', 'error');
            setTimeout(() => {
                window.location.href = '/login';
            }, 1500);
        }
    }
    
    bindEvents() {
        // 标签页切换
        document.addEventListener('click', (e) => {
            if (e.target.closest('.nav-link')) {
                const navLink = e.target.closest('.nav-link');
                const tab = navLink.dataset.tab;
                this.switchTab(tab);
            }
        });
        
        // 编辑个人资料
        document.addEventListener('click', (e) => {
            if (e.target.closest('#editProfileBtn')) {
                this.toggleEditMode();
            }
            
            if (e.target.closest('#saveProfileBtn')) {
                this.saveProfile();
            }
            
            if (e.target.closest('#cancelEditBtn')) {
                this.cancelEdit();
            }
        });
        
        // 头像编辑
        document.addEventListener('click', (e) => {
            if (e.target.closest('.edit-avatar-btn')) {
                this.editAvatar();
            }
        });
        
        // 设置页面功能
        document.addEventListener('click', (e) => {
            if (e.target.closest('.btn-danger')) {
                this.logout();
            }
        });
        
        // 筛选功能
        document.addEventListener('change', (e) => {
            if (e.target.closest('.form-select')) {
                const select = e.target;
                const tab = select.closest('.tab-content').id.replace('-tab', '');
                const filterValue = select.value;
                this.handleFilter(tab, filterValue);
            }
        });
    }
    
    switchTab(tab) {
        // 移除所有导航链接的激活状态
        document.querySelectorAll('.nav-link').forEach(link => {
            link.classList.remove('active');
        });
        
        // 隐藏所有标签页内容
        document.querySelectorAll('.tab-content').forEach(content => {
            content.classList.remove('active');
        });
        
        // 激活选中的标签页
        const activeNavLink = document.querySelector(`[data-tab="${tab}"]`);
        const activeTabContent = document.getElementById(`${tab}-tab`);
        
        if (activeNavLink && activeTabContent) {
            activeNavLink.classList.add('active');
            activeTabContent.classList.add('active');
            this.currentTab = tab;
        }
    }
    
    toggleEditMode() {
        const editBtn = document.getElementById('editProfileBtn');
        const saveBtn = document.getElementById('saveProfileBtn');
        const cancelBtn = document.getElementById('cancelEditBtn');
        const formInputs = document.querySelectorAll('.form-input, .form-textarea, .form-select');
        
        if (!this.isEditing) {
            // 进入编辑模式
            this.isEditing = true;
            editBtn.style.display = 'none';
            saveBtn.style.display = 'inline-flex';
            cancelBtn.style.display = 'inline-flex';
            
            // 启用表单输入
            formInputs.forEach(input => {
                input.disabled = false;
                input.style.backgroundColor = '#ffffff';
            });
            
            this.showNotification('已进入编辑模式', 'info');
        }
    }
    
    saveProfile() {
        if (this.userID === null || this.userID === undefined) {
            this.showNotification('用户ID不存在', 'error');
            return;
        }
        
        // 收集表单数据
        const formData = {
            nickname: document.getElementById('username').value, // 注意：表单字段是username，但API期望nickname
            bio: document.getElementById('bio').value,
            gender: document.getElementById('gender').value,
            location: document.getElementById('location').value
        };
        
        // 处理生日日期
        const birthdayValue = document.getElementById('birthday').value;
        if (birthdayValue) {
            formData.birthday = new Date(birthdayValue).toISOString();
        }
        
        // 验证数据
        if (!formData.nickname.trim()) {
            this.showNotification('昵称不能为空', 'error');
            return;
        }
        
        console.log('用户中心 - 保存用户资料:', formData);
        
        // 发送到API保存
        fetch(`/api/users/${this.userID}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'X-User-ID': this.userID.toString()
            },
            body: JSON.stringify(formData)
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('保存失败');
            }
            return response.json();
        })
        .then(data => {
            if (data.code !== 0) {
                throw new Error(data.message || '保存失败');
            }
            
            this.showNotification('个人资料保存成功', 'success');
            // 更新显示
            this.updateUserDisplay(data.user);
            // 退出编辑模式
            this.cancelEdit();
        })
        .catch(error => {
            console.error('保存用户资料失败:', error);
            this.showNotification('保存失败: ' + error.message, 'error');
        });
    }
    
    cancelEdit() {
        const editBtn = document.getElementById('editProfileBtn');
        const saveBtn = document.getElementById('saveProfileBtn');
        const cancelBtn = document.getElementById('cancelEditBtn');
        const formInputs = document.querySelectorAll('.form-input, .form-textarea, .form-select');
        
        // 退出编辑模式
        this.isEditing = false;
        editBtn.style.display = 'inline-flex';
        saveBtn.style.display = 'none';
        cancelBtn.style.display = 'none';
        
        // 禁用表单输入
        formInputs.forEach(input => {
            input.disabled = true;
            input.style.backgroundColor = '#f4f5f7';
        });
        
        // 恢复原始数据
        this.loadUserData();
    }
    
    editAvatar() {
        const input = document.createElement('input');
        input.type = 'file';
        input.accept = 'image/*';
        input.onchange = (e) => {
            this.handleAvatarSelect(e.target.files[0]);
        };
        input.click();
    }
    
    handleAvatarSelect(file) {
        if (!file) return;
        
        // 检查文件类型
        if (!file.type.startsWith('image/')) {
            this.showNotification('请选择图片文件', 'error');
            return;
        }
        
        // 检查文件大小 (5MB)
        if (file.size > 5 * 1024 * 1024) {
            this.showNotification('文件大小不能超过5MB', 'error');
            return;
        }
        
        const reader = new FileReader();
        reader.onload = (e) => {
            // 更新所有头像显示
            const avatars = document.querySelectorAll('.user-avatar, .user-avatar-large img');
            avatars.forEach(avatar => {
                avatar.src = e.target.result;
            });
            
            // 保存头像到后端
            this.saveAvatarToServer(e.target.result);
        };
        reader.readAsDataURL(file);
    }
    
    saveAvatarToServer(avatarData) {
        if (this.userID === null || this.userID === undefined) {
            this.showNotification('用户ID不存在', 'error');
            return;
        }
        
        // 发送头像数据到后端
        fetch(`/api/users/${this.userID}/avatar`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'X-User-ID': this.userID.toString()
            },
            body: JSON.stringify({
                avatar: avatarData
            })
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('保存头像失败');
            }
            return response.json();
        })
        .then(data => {
            if (data.code !== 0) {
                throw new Error(data.message || '保存头像失败');
            }
            
            this.showNotification('头像更新成功', 'success');
            
            // 更新localStorage中的用户信息
            if (this.currentUser) {
                this.currentUser.Avatar = data.user.Avatar;
                localStorage.setItem('user', JSON.stringify(this.currentUser));
            }
        })
        .catch(error => {
            console.error('保存头像失败:', error);
            this.showNotification('保存头像失败: ' + error.message, 'error');
        });
    }
    
    loadUserData() {
        if (this.userID === null || this.userID === undefined) {
            console.error('用户ID不存在');
            return;
        }
        
        console.log('用户中心 - 加载用户数据，用户ID:', this.userID);
        
        // 从API获取用户数据
        fetch(`/api/users/${this.userID}`, {
            headers: {
                'X-User-ID': this.userID.toString()
            }
        })
            .then(response => {
                console.log('用户中心 - 用户数据API响应状态:', response.status);
                if (!response.ok) {
                    throw new Error('获取用户数据失败');
                }
                return response.json();
            })
            .then(data => {
                console.log('用户中心 - 用户数据API响应:', data);
                
                if (data.code !== 0) {
                    throw new Error(data.message || '获取用户数据失败');
                }
                
                const userData = data.user;
                console.log('用户中心 - 获取到的用户数据:', userData);
                
                // 填充表单 - 注意字段名映射
                document.getElementById('username').value = userData.Nickname || userData.Username || '';
                document.getElementById('email').value = userData.Email || '';
                document.getElementById('bio').value = userData.Bio || '';
                document.getElementById('gender').value = userData.Gender || '';
                
                // 处理生日日期
                if (userData.Birthday) {
                    const birthday = new Date(userData.Birthday);
                    document.getElementById('birthday').value = birthday.toISOString().split('T')[0];
                }
                
                document.getElementById('location').value = userData.Location || '';
                
                // 更新用户信息显示
                this.updateUserDisplay(userData);
                
                // 禁用表单输入
                const formInputs = document.querySelectorAll('.form-input, .form-textarea, .form-select');
                formInputs.forEach(input => {
                    input.disabled = true;
                    input.style.backgroundColor = '#f4f5f7';
                });
            })
            .catch(error => {
                console.error('获取用户数据失败:', error);
                this.showNotification('获取用户数据失败: ' + error.message, 'error');
            });
    }
    
    updateUserDisplay(userData) {
        // 更新用户卡片显示
        const userAvatar = document.querySelector('.user-avatar-large img');
        const userName = document.querySelector('.user-name');
        const userBio = document.querySelector('.user-bio');
        const headerUsername = document.querySelector('.username');
        const headerAvatar = document.querySelector('.user-avatar');
        
        // 生成头像URL
        let avatarURL = userData.Avatar;
        if (!avatarURL) {
            // 如果没有头像，生成基于用户名的默认头像
            const username = userData.Nickname || userData.Username || 'U';
            const color = this.getAvatarColor(username);
            avatarURL = Utils.generateAvatarPlaceholder(username, 80);
        }
        
        if (userAvatar) {
            userAvatar.src = avatarURL;
            userAvatar.alt = `${userData.Nickname || userData.Username || '用户'}的头像`;
        }
        if (headerAvatar) {
            // 头部头像使用较小的尺寸
            let headerAvatarURL = userData.Avatar;
            if (!headerAvatarURL) {
                const username = userData.Nickname || userData.Username || 'U';
                const color = this.getAvatarColor(username);
                headerAvatarURL = Utils.generateAvatarPlaceholder(username, 32);
            }
            headerAvatar.src = headerAvatarURL;
            headerAvatar.alt = `${userData.Nickname || userData.Username || '用户'}的头像`;
        }
        if (userName) {
            userName.textContent = userData.Nickname || userData.Username || '用户';
        }
        if (userBio) {
            userBio.textContent = userData.Bio || '这个人很懒，什么都没有留下...';
        }
        if (headerUsername) {
            headerUsername.textContent = userData.Nickname || userData.Username || '用户';
        }
        
        // 更新统计信息
        const worksCount = document.querySelector('.stat-item:nth-child(1) .stat-number');
        const followersCount = document.querySelector('.stat-item:nth-child(2) .stat-number');
        const likesCount = document.querySelector('.stat-item:nth-child(3) .stat-number');
        
        if (worksCount) {
            worksCount.textContent = this.formatNumber(userData.WorksCount || 0);
        }
        if (followersCount) {
            followersCount.textContent = this.formatNumber(userData.FollowersCount || 0);
        }
        if (likesCount) {
            likesCount.textContent = this.formatNumber(userData.LikesCount || 0);
        }
        
        // 增强左侧用户卡片，添加更多用户信息
        const userInfoDiv = document.querySelector('.user-info');
        if (userInfoDiv) {
            // 移除已存在的详细信息（如果存在）
            const existingDetails = userInfoDiv.querySelector('.user-details');
            if (existingDetails) {
                existingDetails.remove();
            }
            
            // 在用户统计信息后添加详细信息
            const userStats = userInfoDiv.querySelector('.user-stats');
            if (userStats) {
                const detailsHTML = `
                    <div class="user-details">
                        <div class="detail-item">
                            <i class="fas fa-user-tag"></i>
                            <span>${this.getRoleText(userData.Role)}</span>
                        </div>
                        <div class="detail-item">
                            <i class="fas fa-envelope"></i>
                            <span>${userData.Email || '未设置邮箱'}</span>
                        </div>
                        <div class="detail-item">
                            <i class="fas fa-map-marker-alt"></i>
                            <span>${userData.Location || '未设置位置'}</span>
                        </div>
                        <div class="detail-item">
                            <i class="fas fa-calendar"></i>
                            <span>${userData.Birthday ? new Date(userData.Birthday).toLocaleDateString() : '未设置生日'}</span>
                        </div>
                        <div class="detail-item">
                            <i class="fas fa-globe"></i>
                            <span>${userData.Website || '未设置网站'}</span>
                        </div>
                        <div class="detail-item">
                            <i class="fas fa-clock"></i>
                            <span>加入时间: ${userData.CreatedAt ? new Date(userData.CreatedAt).toLocaleDateString() : '未知'}</span>
                        </div>
                    </div>
                `;
                
                userStats.insertAdjacentHTML('afterend', detailsHTML);
            }
        }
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
    
    // 获取用户角色显示文本
    getRoleText(role) {
        const roleMap = {
            'admin': '管理员',
            'vip': 'VIP用户',
            'user': '普通用户'
        };
        return roleMap[role] || '普通用户';
    }
    
    formatNumber(num) {
        if (num >= 1000) {
            return (num / 1000).toFixed(1) + 'k';
        }
        return num.toString();
    }
    
    loadWorks() {
        if (this.userID === null || this.userID === undefined) {
            console.error('用户ID不存在');
            return;
        }
        
        // 从API获取用户作品数据
        fetch(`/api/users/${this.userID}/works`, {
            headers: {
                'X-User-ID': this.userID.toString()
            }
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('获取作品数据失败');
                }
                return response.json();
            })
            .then(data => {
                console.log('用户中心 - 获取作品数据响应:', data);
                
                if (data.code !== 0) {
                    throw new Error(data.message || '获取作品数据失败');
                }
                
                const works = Array.isArray(data.works) ? data.works : [];
                console.log('用户中心 - 处理后的作品数据:', works);
                
                const worksGrid = document.getElementById('worksGrid');
                
                if (works.length === 0) {
                    worksGrid.innerHTML = `
                        <div class="empty-state">
                            <i class="fas fa-images"></i>
                            <h3>暂无作品</h3>
                            <p>您还没有上传任何作品</p>
                        </div>
                    `;
                } else {
                    // 显示作品列表
                    worksGrid.innerHTML = works.map(work => `
                        <div class="work-card">
                            <div class="work-image">
                                                <img src="${work.Thumbnail || work.ImageURL || Utils.generateWorkThumbnail(work.Title || '作品', 300, 200)}"
                     alt="${work.Title || '作品'}"
                     onerror="this.src='${Utils.generateWorkThumbnail(work.Title || '作品', 300, 200)}'">
                            </div>
                            <div class="work-info">
                                <h4 class="work-title">${work.Title || '未命名作品'}</h4>
                                <p class="work-description">${work.Description || '暂无描述'}</p>
                                <div class="work-stats">
                                    <span class="work-date">${work.CreatedAt ? new Date(work.CreatedAt).toLocaleDateString() : '未知时间'}</span>
                                    <span class="work-views">${work.Views || 0} 次浏览</span>
                                </div>
                            </div>
                        </div>
                    `).join('');
                }
            })
            .catch(error => {
                console.error('获取作品数据失败:', error);
                const worksGrid = document.getElementById('worksGrid');
                worksGrid.innerHTML = `
                    <div class="empty-state">
                        <i class="fas fa-exclamation-triangle"></i>
                        <h3>加载失败</h3>
                        <p>${error.message}</p>
                    </div>
                `;
            });
    }
    
    loadAI3DWorks() {
        if (this.userID === null || this.userID === undefined) {
            console.error('用户ID不存在');
            return;
        }
        
        // 获取AI 3D作品数据
        fetch(`/api/users/${this.userID}/ai3d-works`, {
            headers: {
                'X-User-ID': this.userID.toString()
            }
        })
        .then(response => {
            if (!response.ok) {
                throw new Error('获取AI 3D作品数据失败');
            }
            return response.json();
        })
        .then(data => {
            console.log('用户中心 - 获取AI 3D数据响应:', data);
            
            if (data.code !== 0) {
                throw new Error(data.message || '获取AI 3D作品数据失败');
            }
            
            const works = Array.isArray(data.works) ? data.works : [];
            console.log('用户中心 - 处理后的AI 3D数据:', works);
            
            const ai3dWorksGrid = document.getElementById('ai3dWorksGrid');
            
            if (works.length === 0) {
                ai3dWorksGrid.innerHTML = `
                    <div class="empty-state">
                        <i class="fas fa-cube"></i>
                        <h3>暂无AI 3D作品</h3>
                        <p>您还没有生成任何AI 3D作品</p>
                    </div>
                `;
            } else {
                // 显示AI 3D作品列表
                ai3dWorksGrid.innerHTML = works.map(work => `
                    <div class="ai3d-work-card">
                        <div class="work-image">
                            <img src="${work.Thumbnail || work.ImageURL || '/static/demo/thumbnail.jpg'}" 
                                 alt="${work.Title || 'AI 3D作品'}" 
                                 onerror="this.src='/static/demo/thumbnail.jpg'">
                            <div class="work-overlay">
                                <button class="btn btn-primary btn-sm" onclick="window.open('${work.ModelURL || '#'}', '_blank')">
                                    <i class="fas fa-eye"></i> 查看
                                </button>
                            </div>
                        </div>
                        <div class="work-info">
                            <h4 class="work-title">${work.Title || '未命名作品'}</h4>
                            <p class="work-description">${work.Description || '暂无描述'}</p>
                            <div class="work-stats">
                                <span class="work-status ${work.Status}">${this.getStatusText(work.Status)}</span>
                                <span class="work-date">${work.CreatedAt ? new Date(work.CreatedAt).toLocaleDateString() : '未知时间'}</span>
                            </div>
                        </div>
                    </div>
                `).join('');
            }
        })
        .catch(error => {
            console.error('获取AI 3D数据失败:', error);
            const ai3dWorksGrid = document.getElementById('ai3dWorksGrid');
            ai3dWorksGrid.innerHTML = `
                <div class="empty-state">
                    <i class="fas fa-exclamation-triangle"></i>
                    <h3>加载失败</h3>
                    <p>${error.message}</p>
                </div>
            `;
        });
    }
    
    getStatusText(status) {
        const statusMap = {
            'pending': '等待中',
            'processing': '生成中',
            'completed': '已完成',
            'failed': '生成失败'
        };
        return statusMap[status] || status;
    }
    
    handleFilter(tab, filterValue) {
        console.log(`筛选 ${tab} 标签页，筛选值: ${filterValue}`);
        
        // 根据不同的标签页处理筛选
        switch(tab) {
            case 'works':
                this.filterWorks(filterValue);
                break;
            case 'ai3d':
                this.filterAI3DWorks(filterValue);
                break;
            case 'favorites':
                this.filterFavorites(filterValue);
                break;
        }
    }
    
    filterWorks(filterValue) {
        // 这里可以实现作品筛选逻辑
        console.log('筛选作品:', filterValue);
        // 暂时重新加载所有作品，后续可以根据筛选条件过滤
        this.loadWorks();
    }
    
    filterAI3DWorks(filterValue) {
        // 这里可以实现AI 3D作品筛选逻辑
        console.log('筛选AI 3D作品:', filterValue);
        // 暂时重新加载所有AI 3D作品，后续可以根据筛选条件过滤
        this.loadAI3DWorks();
    }
    
    filterFavorites(filterValue) {
        // 这里可以实现收藏筛选逻辑
        console.log('筛选收藏:', filterValue);
        // 暂时重新加载所有收藏，后续可以根据筛选条件过滤
        this.loadFavorites();
    }
    
    loadFavorites() {
        if (this.userID === null || this.userID === undefined) {
            console.error('用户ID不存在');
            return;
        }
        
        // 从API获取用户基本信息
        fetch(`/api/users/${this.userID}`, {
            headers: {
                'X-User-ID': this.userID.toString()
            }
        })
            .then(response => {
                if (!response.ok) {
                    throw new Error('获取用户数据失败');
                }
                return response.json();
            })
            .then(data => {
                console.log('用户中心 - 获取收藏数据响应:', data);
                
                if (data.code !== 0) {
                    throw new Error(data.message || '获取用户数据失败');
                }
                
                const favoritesGrid = document.getElementById('favoritesGrid');
                
                // 显示简单的收藏页面
                favoritesGrid.innerHTML = `
                    <div class="empty-state">
                        <i class="fas fa-heart"></i>
                        <h3>暂无收藏内容</h3>
                        <p>您还没有收藏任何内容</p>
                    </div>
                `;
            })
            .catch(error => {
                console.error('获取收藏数据失败:', error);
                const favoritesGrid = document.getElementById('favoritesGrid');
                favoritesGrid.innerHTML = `
                    <div class="empty-state">
                        <i class="fas fa-exclamation-triangle"></i>
                        <h3>加载失败</h3>
                        <p>${error.message}</p>
                    </div>
                `;
            });
    }
    
    logout() {
        if (confirm('确定要退出登录吗？')) {
            
            // 清理用户状态
            localStorage.removeItem('user');
            localStorage.removeItem('token');
            
            this.showNotification('正在退出登录...', 'info');
            
            setTimeout(() => {
                window.location.href = '/login';
            }, 1000);
        }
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
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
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
    
    .status.completed {
        color: #4caf50;
    }
    
    .status.processing {
        color: #ff9800;
    }
`;
document.head.appendChild(style);

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    // 创建ProfilePage实例并暴露到全局作用域
    window.profilePage = new ProfilePage();
    console.log('用户中心页面已加载完成！');
    console.log('ProfilePage实例已暴露到全局:', window.profilePage);
}); 