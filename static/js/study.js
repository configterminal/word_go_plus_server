// 学习板块功能
class StudyPage {
    constructor() {
        this.currentCategory = null;
        this.coursesData = [];
        this.init();
    }
    
    init() {
        this.bindEvents();
        this.loadPopularCourses();
    }
    
    bindEvents() {
        // 分类卡片点击事件
        document.addEventListener('click', (e) => {
            const categoryCard = e.target.closest('.category-card');
            if (categoryCard) {
                const category = categoryCard.dataset.category;
                this.handleCategoryClick(category, categoryCard);
            }
        });
        
        // 课程卡片点击事件
        document.addEventListener('click', (e) => {
            const courseCard = e.target.closest('.course-card');
            if (courseCard) {
                const courseId = courseCard.dataset.courseId;
                this.handleCourseClick(courseId);
            }
        });
        
        // 搜索功能
        const searchInput = document.querySelector('.search-bar input');
        const searchBtn = document.querySelector('.search-btn');
        
        if (searchInput && searchBtn) {
            searchBtn.addEventListener('click', () => {
                this.performSearch(searchInput.value);
            });
            
            searchInput.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') {
                    this.performSearch(searchInput.value);
                }
            });
        }
    }
    
    handleCategoryClick(category, card) {
        // 移除所有卡片的选中状态
        document.querySelectorAll('.category-card').forEach(c => {
            c.classList.remove('selected');
        });
        
        // 添加选中状态
        card.classList.add('selected');
        this.currentCategory = category;
        
        // 显示加载动画
        this.showLoading();
        
        // 模拟加载该分类的课程
        setTimeout(() => {
            this.loadCoursesByCategory(category);
        }, 500);
    }
    
    handleCourseClick(courseId) {
        // 跳转到课程详情页面
        window.location.href = `/video?course=${courseId}`;
    }
    
    loadPopularCourses() {
        // 模拟热门课程数据
        const popularCourses = [
            {
                id: 1,
                title: "Python零基础入门到实战",
                instructor: "张老师",
                thumbnail: Utils.generateWorkThumbnail("Python零基础入门到实战", 300, 180),
                duration: "12:34:56",
                students: 12345,
                rating: 4.8,
                price: "¥299"
            },
            {
                id: 2,
                title: "Java企业级开发实战",
                instructor: "李老师",
                thumbnail: "https://via.placeholder.com/300x180",
                duration: "15:20:30",
                students: 9876,
                rating: 4.9,
                price: "¥399"
            },
            {
                id: 3,
                title: "JavaScript高级编程",
                instructor: "王老师",
                thumbnail: "https://via.placeholder.com/300x180",
                duration: "08:45:12",
                students: 15678,
                rating: 4.7,
                price: "¥199"
            },
            {
                id: 4,
                title: "Docker容器化部署",
                instructor: "陈老师",
                thumbnail: "https://via.placeholder.com/300x180",
                duration: "06:30:45",
                students: 5432,
                rating: 4.6,
                price: "¥249"
            },
            {
                id: 5,
                title: "机器学习算法实战",
                instructor: "刘老师",
                thumbnail: "https://via.placeholder.com/300x180",
                duration: "20:15:30",
                students: 8765,
                rating: 4.9,
                price: "¥499"
            },
            {
                id: 6,
                title: "Android应用开发",
                instructor: "赵老师",
                thumbnail: "https://via.placeholder.com/300x180",
                duration: "18:25:10",
                students: 6543,
                rating: 4.5,
                price: "¥349"
            }
        ];
        
        this.renderCourses(popularCourses);
    }
    
    loadCoursesByCategory(category) {
        // 模拟根据分类加载课程
        const categoryCourses = {
            python: [
                {
                    id: 101,
                    title: "Python数据分析实战",
                    instructor: "数据分析专家",
                    thumbnail: "https://via.placeholder.com/300x180",
                    duration: "10:30:00",
                    students: 5678,
                    rating: 4.8,
                    price: "¥299"
                },
                {
                    id: 102,
                    title: "Python爬虫技术",
                    instructor: "爬虫工程师",
                    thumbnail: "https://via.placeholder.com/300x180",
                    duration: "08:45:00",
                    students: 4321,
                    rating: 4.7,
                    price: "¥199"
                }
            ],
            java: [
                {
                    id: 201,
                    title: "Spring Boot微服务",
                    instructor: "架构师",
                    thumbnail: "https://via.placeholder.com/300x180",
                    duration: "12:00:00",
                    students: 3456,
                    rating: 4.9,
                    price: "¥399"
                }
            ],
            javascript: [
                {
                    id: 301,
                    title: "Vue.js前端开发",
                    instructor: "前端专家",
                    thumbnail: "https://via.placeholder.com/300x180",
                    duration: "09:30:00",
                    students: 7890,
                    rating: 4.8,
                    price: "¥249"
                }
            ]
        };
        
        const courses = categoryCourses[category] || [];
        this.renderCourses(courses);
        this.hideLoading();
    }
    
    renderCourses(courses) {
        const coursesGrid = document.getElementById('coursesGrid');
        if (!coursesGrid) return;
        
        coursesGrid.innerHTML = courses.map(course => `
            <div class="course-card" data-course-id="${course.id}">
                <div class="course-thumbnail">
                    <img src="${course.thumbnail}" alt="${course.title}">
                    <span class="course-duration">${course.duration}</span>
                </div>
                <div class="course-info">
                    <h3 class="course-title">${course.title}</h3>
                    <p class="course-instructor">${course.instructor}</p>
                    <div class="course-stats">
                        <span>${course.students} 学员</span>
                        <div class="course-rating">
                            <span class="stars">★★★★★</span>
                            <span>${course.rating}</span>
                        </div>
                    </div>
                    <div class="course-price">${course.price}</div>
                </div>
            </div>
        `).join('');
    }
    
    performSearch(query) {
        if (!query.trim()) return;
        
        this.showNotification(`搜索: ${query}`);
        console.log('执行搜索:', query);
        
        // 这里可以添加实际的搜索逻辑
        // 比如调用API搜索课程
    }
    
    showLoading() {
        const coursesGrid = document.getElementById('coursesGrid');
        if (coursesGrid) {
            coursesGrid.innerHTML = `
                <div class="loading-container">
                    <div class="loading-spinner"></div>
                    <p>正在加载课程...</p>
                </div>
            `;
        }
    }
    
    hideLoading() {
        // 加载完成后的处理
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
    
    .loading-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        padding: 40px;
        grid-column: 1 / -1;
    }
    
    .loading-spinner {
        width: 40px;
        height: 40px;
        border: 4px solid #f3f3f3;
        border-top: 4px solid #00a1d6;
        border-radius: 50%;
        animation: spin 1s linear infinite;
        margin-bottom: 15px;
    }
    
    @keyframes spin {
        0% { transform: rotate(0deg); }
        100% { transform: rotate(360deg); }
    }
    
    .category-card.selected {
        border-color: #00a1d6;
        background: #e3f2fd;
    }
    
    .category-card.selected::before {
        transform: scaleX(1);
    }
    
    .course-price {
        color: #ff6b6b;
        font-weight: bold;
        font-size: 16px;
        margin-top: 10px;
    }
`;
document.head.appendChild(style);

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    new StudyPage();
    console.log('NaNa学习页面已加载完成！');
}); 