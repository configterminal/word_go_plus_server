// 工具函数库
class Utils {
    // 生成本地占位图片URL
    static generatePlaceholderImage(width = 200, height = 150, text = '', bgColor = '4CAF50', textColor = 'ffffff') {
        // 使用Canvas API生成占位图片
        const canvas = document.createElement('canvas');
        canvas.width = width;
        canvas.height = height;
        const ctx = canvas.getContext('2d');
        
        // 设置背景色
        ctx.fillStyle = `#${bgColor}`;
        ctx.fillRect(0, 0, width, height);
        
        // 设置文字
        ctx.fillStyle = `#${textColor}`;
        ctx.font = `${Math.min(width, height) / 8}px Arial`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        
        // 绘制文字
        const displayText = text || `${width}×${height}`;
        ctx.fillText(displayText, width / 2, height / 2);
        
        return canvas.toDataURL();
    }
    
    // 生成用户头像占位图片
    static generateAvatarPlaceholder(username, size = 80) {
        const colors = ['FF6B6B', '4ECDC4', '45B7D1', '96CEB4', 'FFEAA7', 'DDA0DD', '98D8C8', 'F7DC6F'];
        const color = colors[username.length % colors.length];
        const text = (username || 'U').charAt(0).toUpperCase();
        return this.generatePlaceholderImage(size, size, text, color, 'ffffff');
    }
    
    // 生成工作缩略图占位图片
    static generateWorkThumbnail(text = '作品', width = 300, height = 200) {
        const colors = ['4CAF50', 'FF9800', 'FF5722', '2196F3', '9C27B0', '607D8B', '795548', '3F51B5'];
        const color = colors[text.length % colors.length];
        return this.generatePlaceholderImage(width, height, text, color, 'ffffff');
    }
    

    
    // 获取用户头像颜色
    static getAvatarColor(username) {
        const colors = ['FF6B6B', '4ECDC4', '45B7D1', '96CEB4', 'FFEAA7', 'DDA0DD', '98D8C8', 'F7DC6F'];
        return colors[username.length % colors.length];
    }
    
    // 格式化文件大小
    static formatFileSize(bytes) {
        if (bytes === 0) return '0 Bytes';
        const k = 1024;
        const sizes = ['Bytes', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    }
    
    // 格式化时间
    static formatTime(seconds) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;
        
        if (hours > 0) {
            return `${hours}:${minutes.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
        } else {
            return `${minutes}:${secs.toString().padStart(2, '0')}`;
        }
    }
    
    // 防抖函数
    static debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }
    
    // 节流函数
    static throttle(func, limit) {
        let inThrottle;
        return function() {
            const args = arguments;
            const context = this;
            if (!inThrottle) {
                func.apply(context, args);
                inThrottle = true;
                setTimeout(() => inThrottle = false, limit);
            }
        };
    }
    
    // 显示加载状态
    static showLoading(element, text = '加载中...') {
        if (element) {
            element.innerHTML = `<div class="text-center text-muted"><i class="fas fa-spinner fa-spin"></i> ${text}</div>`;
        }
    }
    
    // 显示错误信息
    static showError(element, message = '加载失败') {
        if (element) {
            element.innerHTML = `<div class="text-center text-danger"><i class="fas fa-exclamation-triangle"></i> ${message}</div>`;
        }
    }
    
    // 显示空状态
    static showEmpty(element, message = '暂无数据') {
        if (element) {
            element.innerHTML = `<div class="text-center text-muted"><i class="fas fa-inbox"></i> ${message}</div>`;
        }
    }
}

// 全局工具函数
window.Utils = Utils; 