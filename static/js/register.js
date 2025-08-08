// 注册页面功能
class RegisterPage {
    constructor() {
        this.selectedAvatar = null;
        this.uploadedAvatar = null;
        this.defaultAvatars = [
            '/static/source/defalt_head_imag/defalt_1.webp',
            '/static/source/defalt_head_imag/defalt_2.webp',
            '/static/source/defalt_head_imag/defalt_3.webp'
        ];
        this.init();
    }

    init() {
        this.bindEvents();
        this.loadDefaultAvatars();
    }

    bindEvents() {
        // 注册表单提交
        document.getElementById('registerForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleRegister();
        });

        // 头像上传
        const avatarUploadBox = document.getElementById('avatarUploadBox');
        const avatarFile = document.getElementById('avatarFile');

        avatarUploadBox.addEventListener('click', () => {
            avatarFile.click();
        });

        avatarFile.addEventListener('change', (e) => {
            this.handleAvatarUpload(e.target.files[0]);
        });

        // 拖拽上传
        avatarUploadBox.addEventListener('dragover', (e) => {
            e.preventDefault();
            avatarUploadBox.style.borderColor = '#FB7299';
            avatarUploadBox.style.background = 'rgba(251, 114, 153, 0.1)';
        });

        avatarUploadBox.addEventListener('dragleave', (e) => {
            e.preventDefault();
            avatarUploadBox.style.borderColor = '#e3e5e7';
            avatarUploadBox.style.background = '#f8f9fa';
        });

        avatarUploadBox.addEventListener('drop', (e) => {
            e.preventDefault();
            avatarUploadBox.style.borderColor = '#e3e5e7';
            avatarUploadBox.style.background = '#f8f9fa';
            
            const files = e.dataTransfer.files;
            if (files.length > 0) {
                this.handleAvatarUpload(files[0]);
            }
        });
    }

    loadDefaultAvatars() {
        const avatarDefaultGrid = document.getElementById('avatarDefaultGrid');
        
        this.defaultAvatars.forEach((avatarPath, index) => {
            const avatarItem = document.createElement('div');
            avatarItem.className = 'avatar-default-item';
            avatarItem.dataset.avatarIndex = index;
            
            avatarItem.innerHTML = `
                <img src="${avatarPath}" alt="默认头像 ${index + 1}" onerror="this.src='https://via.placeholder.com/60x60/FB7299/ffffff?text=${index + 1}'">
            `;
            
            avatarItem.addEventListener('click', () => {
                this.selectDefaultAvatar(index, avatarPath);
            });
            
            avatarDefaultGrid.appendChild(avatarItem);
        });
    }

    handleAvatarUpload(file) {
        if (!file) return;

        // 检查文件类型
        if (!file.type.startsWith('image/')) {
            this.showMessage('请选择图片文件', 'error');
            return;
        }

        // 检查文件大小 (2MB)
        if (file.size > 2 * 1024 * 1024) {
            this.showMessage('文件大小不能超过2MB', 'error');
            return;
        }

        const reader = new FileReader();
        reader.onload = (e) => {
            const avatarPreview = document.getElementById('avatarPreview');
            const avatarUploadPlaceholder = document.querySelector('.avatar-upload-placeholder');
            
            avatarPreview.src = e.target.result;
            avatarPreview.style.display = 'block';
            avatarUploadPlaceholder.style.display = 'none';
            
            this.uploadedAvatar = file;
            this.selectedAvatar = e.target.result;
            
            // 清除默认头像选择
            this.clearDefaultAvatarSelection();
            
            this.showMessage('头像上传成功', 'success');
        };
        reader.readAsDataURL(file);
    }

    selectDefaultAvatar(index, avatarPath) {
        // 清除上传的头像
        this.clearUploadedAvatar();
        
        // 清除之前的默认头像选择
        this.clearDefaultAvatarSelection();
        
        // 选中当前默认头像
        const avatarItem = document.querySelector(`[data-avatar-index="${index}"]`);
        if (avatarItem) {
            avatarItem.classList.add('selected');
            avatarItem.innerHTML += '<div class="selected-indicator"><i class="fas fa-check"></i></div>';
        }
        
        this.selectedAvatar = avatarPath;
        this.uploadedAvatar = null;
    }

    clearUploadedAvatar() {
        const avatarPreview = document.getElementById('avatarPreview');
        const avatarUploadPlaceholder = document.querySelector('.avatar-upload-placeholder');
        
        avatarPreview.style.display = 'none';
        avatarUploadPlaceholder.style.display = 'block';
        
        this.uploadedAvatar = null;
    }

    clearDefaultAvatarSelection() {
        document.querySelectorAll('.avatar-default-item').forEach(item => {
            item.classList.remove('selected');
            const indicator = item.querySelector('.selected-indicator');
            if (indicator) {
                indicator.remove();
            }
        });
    }

    async handleRegister() {
        const username = document.getElementById('username').value.trim();
        const nickname = document.getElementById('nickname').value.trim();
        const email = document.getElementById('email').value.trim();
        const password = document.getElementById('password').value;
        const confirmPassword = document.getElementById('confirmPassword').value;

        // 验证密码确认
        if (password !== confirmPassword) {
            this.showMessage('两次输入的密码不一致', 'error');
            return;
        }

        // 验证用户名格式
        if (!/^[a-zA-Z0-9_]{3,20}$/.test(username)) {
            this.showMessage('用户名只能包含字母、数字和下划线，长度为3-20个字符', 'error');
            return;
        }

        // 验证昵称格式
        if (nickname.length < 2 || nickname.length > 20) {
            this.showMessage('昵称长度为2-20个字符', 'error');
            return;
        }

        // 验证邮箱格式
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        if (!emailRegex.test(email)) {
            this.showMessage('请输入有效的邮箱地址', 'error');
            return;
        }

        // 验证密码强度
        if (password.length < 6) {
            this.showMessage('密码长度至少为6个字符', 'error');
            return;
        }

        // 禁用提交按钮
        const submitBtn = document.querySelector('.register-submit-btn');
        submitBtn.disabled = true;
        submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> 注册中...';

        try {
            // 处理头像
            let avatarData = null;
            if (this.uploadedAvatar) {
                // 如果有上传的头像，转换为base64
                avatarData = await this.convertFileToBase64(this.uploadedAvatar);
            } else if (this.selectedAvatar && this.selectedAvatar.startsWith('/static/')) {
                // 如果是默认头像，使用路径
                avatarData = this.selectedAvatar;
            } else {
                // 如果没有选择头像，随机选择一个默认头像
                const randomIndex = Math.floor(Math.random() * this.defaultAvatars.length);
                avatarData = this.defaultAvatars[randomIndex];
            }

            // 发送注册请求
            const response = await fetch('/api/auth/register', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    username,
                    nickname,
                    email,
                    password,
                    avatar: avatarData
                })
            });

            const data = await response.json();

            if (data && data.code === 0) {
                this.showMessage('注册成功！正在跳转到登录页面...', 'success');
                setTimeout(() => {
                    window.location.href = '/login';
                }, 2000);
            } else {
                this.showMessage(data.message || '注册失败', 'error');
                // 恢复提交按钮
                submitBtn.disabled = false;
                submitBtn.innerHTML = '<i class="fas fa-user-plus"></i> 立即注册';
            }
        } catch (error) {
            console.error('注册失败:', error);
            this.showMessage('网络错误，请稍后重试', 'error');
            // 恢复提交按钮
            submitBtn.disabled = false;
            submitBtn.innerHTML = '<i class="fas fa-user-plus"></i> 立即注册';
        }
    }

    convertFileToBase64(file) {
        return new Promise((resolve, reject) => {
            const reader = new FileReader();
            reader.onload = () => resolve(reader.result);
            reader.onerror = reject;
            reader.readAsDataURL(file);
        });
    }

    showMessage(message, type) {
        const msgElement = document.getElementById('registerMsg');
        msgElement.innerText = message;
        msgElement.className = `register-message ${type}`;
        msgElement.style.display = 'block';

        // 如果是成功消息，3秒后自动隐藏
        if (type === 'success') {
            setTimeout(() => {
                msgElement.style.display = 'none';
            }, 3000);
        }
    }
}

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    new RegisterPage();
}); 