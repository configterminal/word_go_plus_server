// 全局变量
let currentUser = null;
let currentModels = [];

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', function() {
    // 检查用户登录状态
    checkUserLogin();
    
    // 加载模型列表
    loadModels();
    
    // 绑定事件监听器
    bindEventListeners();
});

// 检查用户登录状态
function checkUserLogin() {
    const userId = localStorage.getItem('user_id');
    if (userId) {
        fetch(`/api/users/${userId}`)
            .then(res => res.json())
            .then(data => {
                if (data.code === 0) {
                    currentUser = data.user;
                    updateUserInfo();
                }
            })
            .catch(err => console.error('获取用户信息失败:', err));
    }
}

// 更新用户信息显示
function updateUserInfo() {
    if (currentUser) {
        // 获取用户生成次数信息
        fetch(`/api/ai3d/generation-count/${currentUser.ID}`)
            .then(res => res.json())
            .then(data => {
                if (data.role === 'admin' || data.role === 'vip') {
                    document.getElementById('userInfo').innerHTML = `
                        <div class="alert alert-info">
                            <strong>${data.role_name}</strong> - 无生成次数限制
                        </div>
                    `;
                } else if (data.show_count) {
                    document.getElementById('userInfo').innerHTML = `
                        <div class="alert alert-info">
                            <strong>${data.role_name}</strong> - 今日剩余生成次数: ${data.daily_count}/${data.daily_limit}
                        </div>
                    `;
                }
            })
            .catch(err => console.error('获取生成次数失败:', err));
    }
}

// 绑定事件监听器
function bindEventListeners() {
    // 文本转模型表单提交
    document.getElementById('text2modelForm').addEventListener('submit', handleText2Model);
    
    // 模型搜索表单提交
    document.getElementById('modelSearchForm').addEventListener('submit', handleModelSearch);
}

// 处理文本转模型
function handleText2Model(e) {
    e.preventDefault();
    
    if (!currentUser) {
        alert('请先登录');
        return;
    }
    
    const desc = document.getElementById('desc').value.trim();
    if (!desc) {
        alert('请输入模型描述');
        return;
    }
    
    // 显示进度
    document.getElementById('progress').style.display = '';
    document.getElementById('result').style.display = 'none';
    
    // 准备请求数据
    const requestData = {
        user_id: currentUser.ID,
        title: desc,
        description: desc,
        input_type: 'text',
        input_content: desc,
        model_version: 'v2.0', // 默认版本
        polygon_count: 'default', // 默认多边形数量
        generation_type: 'combined', // 默认生成类型
        category: 'general' // 默认分类
    };
    
    // 调用后端API
    fetch('/api/ai3d/generate', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestData)
    })
    .then(res => res.json())
    .then(data => {
        document.getElementById('progress').style.display = 'none';
        
        if (data.message) {
            document.getElementById('result').innerHTML = `
                <div class="alert alert-success">
                    <h5>生成任务已创建！</h5>
                    <p>${data.message}</p>
                    <p><strong>模型ID:</strong> ${data.model_id}</p>
                    <button class="btn btn-primary" onclick="checkModelProgress(${data.model_id})">查看进度</button>
                </div>
            `;
            
            // 清空输入框
            document.getElementById('desc').value = '';
            
            // 刷新模型列表
            loadModels();
        } else {
            document.getElementById('result').innerHTML = `
                <div class="alert alert-danger">
                    ${data.error || '生成失败'}
                </div>
            `;
        }
        
        document.getElementById('result').style.display = '';
    })
    .catch(err => {
        document.getElementById('progress').style.display = 'none';
        document.getElementById('result').innerHTML = `
            <div class="alert alert-danger">
                网络错误: ${err.message}
            </div>
        `;
        document.getElementById('result').style.display = '';
    });
}

// 检查模型生成进度
function checkModelProgress(modelId) {
    fetch(`/api/ai3d/models/${modelId}/progress`)
        .then(res => res.json())
        .then(logs => {
            if (logs && logs.length > 0) {
                const latestLog = logs[0];
                alert(`生成进度: ${latestLog.progress}% - ${latestLog.message}`);
            } else {
                alert('暂无进度信息');
            }
        })
        .catch(err => {
            alert('获取进度失败: ' + err.message);
        });
}

// 处理模型搜索
function handleModelSearch(e) {
    e.preventDefault();
    
    const theme = document.getElementById('searchTheme').value.trim();
    const username = document.getElementById('searchUsername').value.trim();
    const userId = document.getElementById('searchUserId').value.trim();
    const date = document.getElementById('searchDate').value;
    
    // 构建查询参数
    const params = new URLSearchParams();
    if (theme) params.append('search', theme);
    if (username) params.append('username', username);
    if (userId) params.append('user_id', userId);
    if (date) params.append('date', date);
    
    // 调用搜索API
    fetch(`/api/ai3d/models?${params.toString()}`)
        .then(res => res.json())
        .then(data => {
            if (Array.isArray(data)) {
                currentModels = data;
                renderModels(data);
            } else {
                console.error('搜索返回数据格式错误:', data);
            }
        })
        .catch(err => {
            console.error('搜索失败:', err);
            alert('搜索失败: ' + err.message);
        });
}

// 加载模型列表
function loadModels() {
    fetch('/api/ai3d/models')
        .then(res => res.json())
        .then(data => {
            if (Array.isArray(data)) {
                currentModels = data;
                renderModels(data);
            } else {
                console.error('获取模型列表失败:', data);
            }
        })
        .catch(err => {
            console.error('加载模型列表失败:', err);
        });
}

// 渲染模型列表
function renderModels(models) {
    const showcase = document.getElementById('modelShowcase');
    
    if (!models || models.length === 0) {
        showcase.innerHTML = '<div class="col-12"><div class="alert alert-info">暂无模型数据</div></div>';
        return;
    }
    
    showcase.innerHTML = models.map(model => `
        <div class="col-md-4 col-lg-3 mb-3">
            <div class="card h-100">
                <div class="card-body">
                    <h6 class="card-title">${model.Title || '未命名模型'}</h6>
                    <p class="card-text small text-muted">
                        ${model.Description || '暂无描述'}
                    </p>
                    
                    <div class="mb-2">
                        <span class="badge bg-primary">${model.Category || '未分类'}</span>
                        <span class="badge bg-secondary">${model.Status || 'unknown'}</span>
                    </div>
                    
                    <div class="mb-2">
                        <small class="text-muted">
                            <strong>作者:</strong> ${model.Author ? model.Author.Username : '未知'}<br>
                            <strong>创建时间:</strong> ${formatDate(model.CreatedAt)}<br>
                            <strong>输入类型:</strong> ${model.InputType || 'text'}<br>
                            <strong>模型版本:</strong> ${model.ModelVersion || 'v2.0'}
                        </small>
                    </div>
                    
                    <div class="d-flex justify-content-between align-items-center">
                        <div class="btn-group btn-group-sm">
                            ${model.OutputURL ? 
                                `<a href="${model.OutputURL}" class="btn btn-outline-primary btn-sm" target="_blank">下载</a>` : 
                                '<button class="btn btn-outline-secondary btn-sm" disabled>生成中</button>'
                            }
                            <button class="btn btn-outline-info btn-sm" onclick="viewModelDetails(${model.ID})">详情</button>
                        </div>
                        
                        <div class="text-muted small">
                            <i class="bi bi-eye"></i> ${model.ViewCount || 0}
                            <i class="bi bi-download ms-2"></i> ${model.DownloadCount || 0}
                            <i class="bi bi-heart ms-2"></i> ${model.LikeCount || 0}
                        </div>
                    </div>
                </div>
            </div>
        </div>
    `).join('');
}

// 查看模型详情
function viewModelDetails(modelId) {
    fetch(`/api/ai3d/models/${modelId}`)
        .then(res => res.json())
        .then(model => {
            const detailsHtml = `
                <div class="modal fade" id="modelDetailsModal" tabindex="-1">
                    <div class="modal-dialog modal-lg">
                        <div class="modal-content">
                            <div class="modal-header">
                                <h5 class="modal-title">模型详情</h5>
                                <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                            </div>
                            <div class="modal-body">
                                <div class="row">
                                    <div class="col-md-6">
                                        <h6>基本信息</h6>
                                        <p><strong>标题:</strong> ${model.Title || '未命名'}</p>
                                        <p><strong>描述:</strong> ${model.Description || '暂无描述'}</p>
                                        <p><strong>分类:</strong> ${model.Category || '未分类'}</p>
                                        <p><strong>状态:</strong> ${model.Status || 'unknown'}</p>
                                        <p><strong>创建时间:</strong> ${formatDate(model.CreatedAt)}</p>
                                    </div>
                                    <div class="col-md-6">
                                        <h6>技术参数</h6>
                                        <p><strong>输入类型:</strong> ${model.InputType || 'text'}</p>
                                        <p><strong>模型版本:</strong> ${model.ModelVersion || 'v2.0'}</p>
                                        <p><strong>多边形数量:</strong> ${model.PolygonCount || 'default'}</p>
                                        <p><strong>生成类型:</strong> ${model.GenerationType || 'combined'}</p>
                                        <p><strong>生成耗时:</strong> ${model.GenerationTime || 0}秒</p>
                                    </div>
                                </div>
                                
                                ${model.OutputURL ? `
                                    <div class="mt-3">
                                        <h6>模型文件</h6>
                                        <a href="${model.OutputURL}" class="btn btn-primary" target="_blank">
                                            下载3D模型
                                        </a>
                                    </div>
                                ` : ''}
                                
                                ${model.ThumbnailURL ? `
                                    <div class="mt-3">
                                        <h6>预览图</h6>
                                        <img src="${model.ThumbnailURL}" class="img-fluid" alt="模型预览">
                                    </div>
                                ` : ''}
                            </div>
                            <div class="modal-footer">
                                <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">关闭</button>
                            </div>
                        </div>
                    </div>
                </div>
            `;
            
            // 移除已存在的模态框
            const existingModal = document.getElementById('modelDetailsModal');
            if (existingModal) {
                existingModal.remove();
            }
            
            // 添加新的模态框
            document.body.insertAdjacentHTML('beforeend', detailsHtml);
            
            // 显示模态框
            const modal = new bootstrap.Modal(document.getElementById('modelDetailsModal'));
            modal.show();
        })
        .catch(err => {
            alert('获取模型详情失败: ' + err.message);
        });
}

// 格式化日期
function formatDate(dateString) {
    if (!dateString) return '未知';
    
    const date = new Date(dateString);
    return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

// 刷新模型列表
function refreshModels() {
    loadModels();
}

// 清空搜索条件
function clearSearch() {
    document.getElementById('searchTheme').value = '';
    document.getElementById('searchUsername').value = '';
    document.getElementById('searchUserId').value = '';
    document.getElementById('searchDate').value = '';
    
    // 重新加载所有模型
    loadModels();
} 