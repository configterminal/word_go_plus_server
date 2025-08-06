// 视频播放器功能
class VideoPlayer {
    constructor() {
        this.video = document.getElementById('videoPlayer');
        this.playPauseBtn = document.querySelector('.play-pause');
        this.volumeBtn = document.querySelector('.volume');
        this.fullscreenBtn = document.querySelector('.fullscreen');
        this.progressBar = document.querySelector('.progress-bar');
        this.progressFill = document.querySelector('.progress-fill');
        this.currentTime = document.querySelector('.current-time');
        this.totalTime = document.querySelector('.total-time');
        this.isPlaying = false;
        this.isMuted = false;
        
        this.init();
    }
    
    init() {
        this.bindEvents();
        this.updateTimeDisplay();
    }
    
    bindEvents() {
        // 播放/暂停按钮
        this.playPauseBtn.addEventListener('click', () => {
            this.togglePlayPause();
        });
        
        // 音量按钮
        this.volumeBtn.addEventListener('click', () => {
            this.toggleMute();
        });
        
        // 全屏按钮
        this.fullscreenBtn.addEventListener('click', () => {
            this.toggleFullscreen();
        });
        
        // 进度条点击
        this.progressBar.addEventListener('click', (e) => {
            this.seekTo(e);
        });
        
        // 视频事件
        this.video.addEventListener('loadedmetadata', () => {
            this.updateTimeDisplay();
        });
        
        this.video.addEventListener('timeupdate', () => {
            this.updateProgress();
            this.updateTimeDisplay();
        });
        
        this.video.addEventListener('play', () => {
            this.isPlaying = true;
            this.updatePlayPauseIcon();
        });
        
        this.video.addEventListener('pause', () => {
            this.isPlaying = false;
            this.updatePlayPauseIcon();
        });
        
        this.video.addEventListener('ended', () => {
            this.isPlaying = false;
            this.updatePlayPauseIcon();
        });
    }
    
    togglePlayPause() {
        if (this.isPlaying) {
            this.video.pause();
        } else {
            this.video.play();
        }
    }
    
    toggleMute() {
        this.isMuted = !this.isMuted;
        this.video.muted = this.isMuted;
        this.updateVolumeIcon();
    }
    
    toggleFullscreen() {
        if (!document.fullscreenElement) {
            this.video.requestFullscreen();
        } else {
            document.exitFullscreen();
        }
    }
    
    seekTo(e) {
        const rect = this.progressBar.getBoundingClientRect();
        const clickX = e.clientX - rect.left;
        const percentage = clickX / rect.width;
        this.video.currentTime = percentage * this.video.duration;
    }
    
    updateProgress() {
        const percentage = (this.video.currentTime / this.video.duration) * 100;
        this.progressFill.style.width = percentage + '%';
    }
    
    updateTimeDisplay() {
        const current = this.formatTime(this.video.currentTime);
        const total = this.formatTime(this.video.duration);
        
        this.currentTime.textContent = current;
        this.totalTime.textContent = total;
    }
    
    formatTime(seconds) {
        if (isNaN(seconds)) return '00:00';
        
        const minutes = Math.floor(seconds / 60);
        const remainingSeconds = Math.floor(seconds % 60);
        return `${minutes.toString().padStart(2, '0')}:${remainingSeconds.toString().padStart(2, '0')}`;
    }
    
    updatePlayPauseIcon() {
        const icon = this.playPauseBtn.querySelector('i');
        if (this.isPlaying) {
            icon.className = 'fas fa-pause';
        } else {
            icon.className = 'fas fa-play';
        }
    }
    
    updateVolumeIcon() {
        const icon = this.volumeBtn.querySelector('i');
        if (this.isMuted) {
            icon.className = 'fas fa-volume-mute';
        } else {
            icon.className = 'fas fa-volume-up';
        }
    }
}

// 评论功能
class Comments {
    constructor() {
        this.commentInput = document.querySelector('.comment-input input');
        this.commentSubmit = document.querySelector('.comment-submit');
        this.commentsList = document.querySelector('.comments-list');
        this.commentCount = 1234;
        
        this.init();
    }
    
    init() {
        this.bindEvents();
    }
    
    bindEvents() {
        this.commentSubmit.addEventListener('click', () => {
            this.addComment();
        });
        
        this.commentInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.addComment();
            }
        });
        
        // 评论点赞功能
        document.addEventListener('click', (e) => {
            if (e.target.closest('.like-comment')) {
                this.likeComment(e.target.closest('.like-comment'));
            }
        });
    }
    
    addComment() {
        const text = this.commentInput.value.trim();
        if (!text) return;
        
        const comment = this.createCommentElement(text);
        this.commentsList.insertBefore(comment, this.commentsList.firstChild);
        
        this.commentInput.value = '';
        this.updateCommentCount(1);
        
        // 显示成功提示
        this.showNotification('评论发布成功！');
    }
    
    createCommentElement(text) {
        const commentItem = document.createElement('div');
        commentItem.className = 'comment-item';
        commentItem.innerHTML = `
            <img src="https://via.placeholder.com/32x32" alt="用户头像" class="user-avatar-small">
            <div class="comment-content">
                <div class="comment-header">
                    <span class="comment-author">我</span>
                    <span class="comment-time">刚刚</span>
                </div>
                <p class="comment-text">${text}</p>
                <div class="comment-actions">
                    <button class="like-comment">
                        <i class="fas fa-thumbs-up"></i>
                        <span>0</span>
                    </button>
                    <button class="reply-comment">回复</button>
                </div>
            </div>
        `;
        
        return commentItem;
    }
    
    likeComment(button) {
        const countSpan = button.querySelector('span');
        const icon = button.querySelector('i');
        let count = parseInt(countSpan.textContent);
        
        if (button.classList.contains('liked')) {
            count--;
            button.classList.remove('liked');
            icon.style.color = '#666';
        } else {
            count++;
            button.classList.add('liked');
            icon.style.color = '#00a1d6';
        }
        
        countSpan.textContent = count;
    }
    
    updateCommentCount(increment) {
        this.commentCount += increment;
        const title = document.querySelector('.comments-title');
        title.innerHTML = `<i class="fas fa-comments"></i> 评论 (${this.commentCount})`;
    }
    
    showNotification(message) {
        const notification = document.createElement('div');
        notification.className = 'notification';
        notification.textContent = message;
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            background: #00a1d6;
            color: white;
            padding: 12px 20px;
            border-radius: 6px;
            z-index: 10000;
            animation: slideIn 0.3s ease;
        `;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.style.animation = 'slideOut 0.3s ease';
            setTimeout(() => {
                document.body.removeChild(notification);
            }, 300);
        }, 2000);
    }
}

// 视频描述展开/收起功能
class VideoDescription {
    constructor() {
        this.descriptionContent = document.querySelector('.description-content');
        this.expandBtn = document.querySelector('.expand-desc');
        this.isExpanded = false;
        
        this.init();
    }
    
    init() {
        this.bindEvents();
    }
    
    bindEvents() {
        this.expandBtn.addEventListener('click', () => {
            this.toggleExpand();
        });
    }
    
    toggleExpand() {
        this.isExpanded = !this.isExpanded;
        
        if (this.isExpanded) {
            this.descriptionContent.classList.add('expanded');
            this.expandBtn.textContent = '收起';
        } else {
            this.descriptionContent.classList.remove('expanded');
            this.expandBtn.textContent = '展开';
        }
    }
}

// 视频卡片交互
class VideoCards {
    constructor() {
        this.videoCards = document.querySelectorAll('.video-card');
        
        this.init();
    }
    
    init() {
        this.bindEvents();
    }
    
    bindEvents() {
        this.videoCards.forEach(card => {
            card.addEventListener('click', () => {
                this.handleCardClick(card);
            });
        });
    }
    
    handleCardClick(card) {
        // 模拟视频切换
        const title = card.querySelector('.video-card-title').textContent;
        const mainTitle = document.querySelector('.video-title');
        
        // 添加切换动画
        mainTitle.style.opacity = '0';
        setTimeout(() => {
            mainTitle.textContent = title;
            mainTitle.style.opacity = '1';
        }, 200);
        
        // 更新视频源（这里只是示例）
        console.log('切换到视频:', title);
    }
}

// 点赞、收藏等功能
class VideoActions {
    constructor() {
        this.likeBtn = document.querySelector('.like-btn');
        this.dislikeBtn = document.querySelector('.dislike-btn');
        this.shareBtn = document.querySelector('.share-btn');
        this.collectBtn = document.querySelector('.collect-btn');
        this.downloadBtn = document.querySelector('.download-btn');
        this.followBtn = document.querySelector('.follow-btn');
        
        this.init();
    }
    
    init() {
        this.bindEvents();
    }
    
    bindEvents() {
        this.likeBtn.addEventListener('click', () => this.handleLike());
        this.dislikeBtn.addEventListener('click', () => this.handleDislike());
        this.shareBtn.addEventListener('click', () => this.handleShare());
        this.collectBtn.addEventListener('click', () => this.handleCollect());
        this.downloadBtn.addEventListener('click', () => this.handleDownload());
        this.followBtn.addEventListener('click', () => this.handleFollow());
    }
    
    handleLike() {
        const span = this.likeBtn.querySelector('span');
        const icon = this.likeBtn.querySelector('i');
        
        if (this.likeBtn.classList.contains('liked')) {
            this.likeBtn.classList.remove('liked');
            icon.style.color = '#666';
            span.textContent = '12.3万';
        } else {
            this.likeBtn.classList.add('liked');
            icon.style.color = '#00a1d6';
            span.textContent = '12.4万';
        }
    }
    
    handleDislike() {
        const icon = this.dislikeBtn.querySelector('i');
        
        if (this.dislikeBtn.classList.contains('disliked')) {
            this.dislikeBtn.classList.remove('disliked');
            icon.style.color = '#666';
        } else {
            this.dislikeBtn.classList.add('disliked');
            icon.style.color = '#ff6b6b';
        }
    }
    
    handleShare() {
        if (navigator.share) {
            navigator.share({
                title: 'NaNa视频分享',
                text: '看看这个精彩的视频！',
                url: window.location.href
            });
        } else {
            // 复制链接到剪贴板
            navigator.clipboard.writeText(window.location.href).then(() => {
                this.showNotification('链接已复制到剪贴板');
            });
        }
    }
    
    handleCollect() {
        const icon = this.collectBtn.querySelector('i');
        
        if (this.collectBtn.classList.contains('collected')) {
            this.collectBtn.classList.remove('collected');
            icon.style.color = '#666';
            this.showNotification('已取消收藏');
        } else {
            this.collectBtn.classList.add('collected');
            icon.style.color = '#ffd700';
            this.showNotification('已添加到收藏');
        }
    }
    
    handleDownload() {
        this.showNotification('下载功能开发中...');
    }
    
    handleFollow() {
        if (this.followBtn.textContent === '+ 关注') {
            this.followBtn.textContent = '已关注';
            this.followBtn.style.background = '#666';
            this.showNotification('关注成功！');
        } else {
            this.followBtn.textContent = '+ 关注';
            this.followBtn.style.background = '#00a1d6';
            this.showNotification('已取消关注');
        }
    }
    
    showNotification(message) {
        const notification = document.createElement('div');
        notification.className = 'notification';
        notification.textContent = message;
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            background: #00a1d6;
            color: white;
            padding: 12px 20px;
            border-radius: 6px;
            z-index: 10000;
            animation: slideIn 0.3s ease;
        `;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.style.animation = 'slideOut 0.3s ease';
            setTimeout(() => {
                document.body.removeChild(notification);
            }, 300);
        }, 2000);
    }
}

// 搜索功能
class Search {
    constructor() {
        this.searchInput = document.querySelector('.search-bar input');
        this.searchBtn = document.querySelector('.search-btn');
        
        this.init();
    }
    
    init() {
        this.bindEvents();
    }
    
    bindEvents() {
        this.searchBtn.addEventListener('click', () => {
            this.performSearch();
        });
        
        this.searchInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.performSearch();
            }
        });
    }
    
    performSearch() {
        const query = this.searchInput.value.trim();
        if (!query) return;
        
        console.log('搜索:', query);
        // 这里可以添加实际的搜索逻辑
        this.showNotification(`搜索: ${query}`);
    }
    
    showNotification(message) {
        const notification = document.createElement('div');
        notification.className = 'notification';
        notification.textContent = message;
        notification.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            background: #00a1d6;
            color: white;
            padding: 12px 20px;
            border-radius: 6px;
            z-index: 10000;
            animation: slideIn 0.3s ease;
        `;
        
        document.body.appendChild(notification);
        
        setTimeout(() => {
            notification.style.animation = 'slideOut 0.3s ease';
            setTimeout(() => {
                document.body.removeChild(notification);
            }, 300);
        }, 2000);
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
    
    .video-title {
        transition: opacity 0.2s ease;
    }
`;
document.head.appendChild(style);

// 页面加载完成后初始化所有功能
document.addEventListener('DOMContentLoaded', () => {
    new VideoPlayer();
    new Comments();
    new VideoDescription();
    new VideoCards();
    new VideoActions();
    new Search();
    
    console.log('NaNa视频播放页面已加载完成！');
}); 