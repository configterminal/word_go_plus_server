// 用户中心页面功能
class ProfilePage {
    constructor() {
        this.currentTab = 'profile';
        this.isEditing = false;
        this.init();
    }
    
    init() {
        this.bindEvents();
        this.loadUserData();
        this.loadWorks();
        this.loadAI3DWorks();
        this.loadFavorites();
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
        // 收集表单数据
        const formData = {
            username: document.getElementById('username').value,
            email: document.getElementById('email').value,
            bio: document.getElementById('bio').value,
            gender: document.getElementById('gender').value,
            birthday: document.getElementById('birthday').value,
            location: document.getElementById('location').value
        };
        
        // 验证数据
        if (!formData.username.trim()) {
            this.showNotification('用户名不能为空', 'error');
            return;
        }
        
        if (!formData.email.trim()) {
            this.showNotification('邮箱不能为空', 'error');
            return;
        }
        
        // 模拟保存
        console.log('保存个人资料:', formData);
        
        // 更新显示
        document.querySelector('.user-name').textContent = formData.username;
        document.querySelector('.user-bio').textContent = formData.bio || '这个人很懒，什么都没有留下...';
        document.querySelector('.username').textContent = formData.username;
        
        // 退出编辑模式
        this.cancelEdit();
        
        this.showNotification('个人资料保存成功', 'success');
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
            // 更新所有头像
            const avatars = document.querySelectorAll('.user-avatar, .user-avatar-large img');
            avatars.forEach(avatar => {
                avatar.src = e.target.result;
            });
            
            this.showNotification('头像更新成功', 'success');
        };
        reader.readAsDataURL(file);
    }
    
    loadUserData() {
        // 模拟用户数据
        const userData = {
            username: '用户名',
            email: 'user@example.com',
            bio: '这个人很懒，什么都没有留下...',
            gender: '',
            birthday: '',
            location: '中国'
        };
        
        // 填充表单
        document.getElementById('username').value = userData.username;
        document.getElementById('email').value = userData.email;
        document.getElementById('bio').value = userData.bio;
        document.getElementById('gender').value = userData.gender;
        document.getElementById('birthday').value = userData.birthday;
        document.getElementById('location').value = userData.location;
        
        // 禁用表单输入
        const formInputs = document.querySelectorAll('.form-input, .form-textarea, .form-select');
        formInputs.forEach(input => {
            input.disabled = true;
            input.style.backgroundColor = '#f4f5f7';
        });
    }
    
    loadWorks() {
        // 模拟作品数据
        const works = [
            {
                id: 1,
                title: '我的第一个视频作品',
                type: 'video',
                thumbnail: 'https://via.placeholder.com/250x150/FF6B6B/ffffff?text=视频1',
                views: '1.2k',
                likes: '89',
                date: '2024-01-15'
            },
            {
                id: 2,
                title: '创意图片集',
                type: 'image',
                thumbnail: 'https://via.placeholder.com/250x150/4ECDC4/ffffff?text=图片1',
                views: '856',
                likes: '156',
                date: '2024-01-10'
            },
            {
                id: 3,
                title: '教程视频',
                type: 'video',
                thumbnail: 'https://via.placeholder.com/250x150/45B7D1/ffffff?text=视频2',
                views: '2.3k',
                likes: '234',
                date: '2024-01-05'
            }
        ];
        
        const worksGrid = document.getElementById('worksGrid');
        worksGrid.innerHTML = works.map(work => `
            <div class="work-card">
                <img src="${work.thumbnail}" alt="${work.title}">
                <div class="work-card-info">
                    <div class="work-card-title">${work.title}</div>
                    <div class="work-card-meta">
                        <span>${work.date}</span>
                        <div class="work-card-stats">
                            <span><i class="fas fa-eye"></i> ${work.views}</span>
                            <span><i class="fas fa-heart"></i> ${work.likes}</span>
                        </div>
                    </div>
                </div>
            </div>
        `).join('');
    }
    
    loadAI3DWorks() {
        // 模拟AI 3D作品数据
        const ai3dWorks = [
            {
                id: 1,
                title: '梦幻城堡',
                type: 'text2model',
                thumbnail: 'https://via.placeholder.com/250x150/9B59B6/ffffff?text=城堡',
                status: 'completed',
                date: '2024-01-20'
            },
            {
                id: 2,
                title: '可爱猫咪',
                type: 'image2model',
                thumbnail: 'https://via.placeholder.com/250x150/E74C3C/ffffff?text=猫咪',
                status: 'completed',
                date: '2024-01-18'
            },
            {
                id: 3,
                title: '未来汽车',
                type: 'text2model',
                thumbnail: 'https://via.placeholder.com/250x150/3498DB/ffffff?text=汽车',
                status: 'processing',
                date: '2024-01-22'
            }
        ];
        
        const ai3dWorksGrid = document.getElementById('ai3dWorksGrid');
        ai3dWorksGrid.innerHTML = ai3dWorks.map(work => `
            <div class="work-card">
                <img src="${work.thumbnail}" alt="${work.title}">
                <div class="work-card-info">
                    <div class="work-card-title">${work.title}</div>
                    <div class="work-card-meta">
                        <span>${work.date}</span>
                        <span class="status ${work.status}">${work.status === 'completed' ? '已完成' : '生成中'}</span>
                    </div>
                </div>
            </div>
        `).join('');
    }
    
    loadFavorites() {
        // 模拟收藏数据
        const favorites = [
            {
                id: 1,
                title: '超棒的3D模型',
                type: 'ai3d',
                thumbnail: 'https://via.placeholder.com/250x150/F39C12/ffffff?text=收藏1',
                author: '创作者A',
                date: '2024-01-15'
            },
            {
                id: 2,
                title: '精彩视频作品',
                type: 'video',
                thumbnail: 'https://via.placeholder.com/250x150/1ABC9C/ffffff?text=收藏2',
                author: '创作者B',
                date: '2024-01-12'
            },
            {
                id: 3,
                title: '创意设计',
                type: 'ai3d',
                thumbnail: 'https://via.placeholder.com/250x150/E67E22/ffffff?text=收藏3',
                author: '创作者C',
                date: '2024-01-10'
            }
        ];
        
        const favoritesGrid = document.getElementById('favoritesGrid');
        favoritesGrid.innerHTML = favorites.map(favorite => `
            <div class="work-card">
                <img src="${favorite.thumbnail}" alt="${favorite.title}">
                <div class="work-card-info">
                    <div class="work-card-title">${favorite.title}</div>
                    <div class="work-card-meta">
                        <span>${favorite.author}</span>
                        <span>${favorite.date}</span>
                    </div>
                </div>
            </div>
        `).join('');
    }
    
    logout() {
        if (confirm('确定要退出登录吗？')) {
            // 模拟退出登录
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
    new ProfilePage();
    console.log('用户中心页面已加载完成！');
}); 