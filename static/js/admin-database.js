// 管理员数据库管理系统
let currentTable = 'users';
let currentPage = 1;
let pageSize = 10;

// 检查管理员权限
function checkAdminAuth() {
    const user = JSON.parse(localStorage.getItem('user') || 'null');
    if (!user || user.Role !== 'admin') {
        alert('您没有管理员权限，请使用管理员账号登录');
        window.location.href = '/login';
        return false;
    }
    return true;
}

// 初始化
async function init() {
    if (!checkAdminAuth()) return;
    
    bindEvents();
    // 初始化用户管理页面
    await switchTable('users');
    updateAdminInfo();
}

// 绑定事件
function bindEvents() {
    // 侧边栏导航
    document.querySelectorAll('.sidebar .nav-link').forEach(link => {
        link.addEventListener('click', async (e) => {
            e.preventDefault();
            const table = e.target.closest('.nav-link').dataset.table;
            await switchTable(table);
        });
    });

    // 搜索框
    document.getElementById('searchInput').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            searchData();
        }
    });

    // 页面大小选择
    document.getElementById('pageSizeSelect').addEventListener('change', (e) => {
        pageSize = parseInt(e.target.value);
        currentPage = 1;
        loadData();
    });
}

// 加载数据
async function loadData() {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        const params = new URLSearchParams({
            page: currentPage,
            page_size: pageSize
        });
        
        const response = await fetch(`/api/admin/${currentTable}?${params}`, {
            headers: {
                'User-ID': user.ID
            }
        });
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        renderTable(data.data || []);
        updateStats(data.total || 0);
        
    } catch (error) {
        console.error('加载数据失败:', error);
        showError('加载数据失败: ' + error.message);
        renderEmptyTable();
    }
}

// 渲染表格
function renderTable(data) {
    const tableHeader = document.getElementById('tableHeader');
    const tableBody = document.getElementById('tableBody');
    
    if (data.length === 0) {
        renderEmptyTable();
        return;
    }
    
    // 生成表头
    const headers = getTableHeaders();
    tableHeader.innerHTML = `
        <tr>
            ${headers.map(header => `<th>${header.label}</th>`).join('')}
            <th>操作</th>
        </tr>
    `;
    
    // 生成数据行
    tableBody.innerHTML = data.map(item => renderTableRow(item)).join('');
}

// 渲染空表格
function renderEmptyTable() {
    const tableHeader = document.getElementById('tableHeader');
    const tableBody = document.getElementById('tableBody');
    
    tableHeader.innerHTML = '';
    tableBody.innerHTML = `
        <tr>
            <td colspan="10" class="text-center">
                <div class="empty-state">
                    <i class="fas fa-inbox"></i>
                    <h4>暂无数据</h4>
                    <p>当前表格中没有数据记录</p>
                </div>
            </td>
        </tr>
    `;
}

// 获取表头配置
function getTableHeaders() {
    const configs = {
        'users': [
            { key: 'checkbox', label: '<input type="checkbox" class="form-check-input" id="selectAllHeader" onchange="toggleSelectAll()">', type: 'checkbox' },
            { key: 'ID', label: 'ID' },
            { key: 'Avatar', label: '头像', type: 'avatar' },
            { key: 'Username', label: '用户名' },
            { key: 'Nickname', label: '昵称' },
            { key: 'Email', label: '邮箱' },
            { key: 'Role', label: '角色' },
            { key: 'Status', label: '状态' },
            { key: 'LastLoginAt', label: '最后登录' },
            { key: 'CreatedAt', label: '注册时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'ai3d_models': [
            { key: 'ID', label: 'ID' },
            { key: 'Title', label: '标题' },
            { key: 'Category', label: '分类' },
            { key: 'Status', label: '状态' },
            { key: 'UserID', label: '用户ID' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'videos': [
            { key: 'ID', label: 'ID' },
            { key: 'Title', label: '标题' },
            { key: 'Category', label: '分类' },
            { key: 'Status', label: '状态' },
            { key: 'UserID', label: '用户ID' },
            { key: 'ViewCount', label: '观看次数' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'courses': [
            { key: 'ID', label: 'ID' },
            { key: 'Title', label: '标题' },
            { key: 'Category', label: '分类' },
            { key: 'Instructor', label: '讲师' },
            { key: 'Price', label: '价格' },
            { key: 'Status', label: '状态' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'projects': [
            { key: 'ID', label: 'ID' },
            { key: 'Name', label: '项目名称' },
            { key: 'UserID', label: '用户ID' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'orders': [
            { key: 'ID', label: 'ID' },
            { key: 'OrderType', label: '订单类型' },
            { key: 'Amount', label: '金额' },
            { key: 'Status', label: '状态' },
            { key: 'UserID', label: '用户ID' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ],
        'logs': [
            { key: 'ID', label: 'ID' },
            { key: 'Action', label: '操作' },
            { key: 'Detail', label: '详情' },
            { key: 'UserID', label: '用户ID' },
            { key: 'CreatedAt', label: '创建时间' },
            { key: 'actions', label: '操作', type: 'actions' }
        ]
    };
    
    return configs[currentTable] || [];
}

// 渲染表格行
function renderTableRow(item) {
    const headers = getTableHeaders();
    const cells = headers.map(header => {
        if (header.type === 'checkbox') {
            return `<td><input type="checkbox" class="form-check-input row-checkbox" value="${item.ID}" onchange="updateSelectedCount()"></td>`;
        }
        if (header.type === 'avatar') {
            const avatar = item.Avatar || '/static/source/defalt_head_imag/defalt_1.webp';
            return `<td><img src="${avatar}" alt="头像" class="rounded-circle" width="32" height="32" onerror="this.src='/static/source/defalt_head_imag/defalt_1.webp'"></td>`;
        }
        if (header.type === 'actions') {
            let actionButtons = '';
            
            // 根据表格类型显示不同的操作按钮
            if (currentTable === 'users') {
                actionButtons = `
                    <button class="btn btn-sm btn-outline-info" onclick="viewUserDetails(${item.ID})" title="查看详情">
                        <i class="fas fa-eye"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-primary" onclick="editItem(${item.ID})" title="编辑">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-warning" onclick="resetPassword(${item.ID})" title="重置密码">
                        <i class="fas fa-key"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteItem(${item.ID})" title="删除">
                        <i class="fas fa-trash"></i>
                    </button>
                `;
            } else {
                // 其他表格的通用操作按钮
                actionButtons = `
                    <button class="btn btn-sm btn-outline-info" onclick="viewItemDetails(${item.ID})" title="查看详情">
                        <i class="fas fa-eye"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-primary" onclick="editItem(${item.ID})" title="编辑">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteItem(${item.ID})" title="删除">
                        <i class="fas fa-trash"></i>
                    </button>
                `;
            }
            
            return `<td>
                <div class="btn-group" role="group">
                    ${actionButtons}
                </div>
            </td>`;
        }
        const value = item[header.key];
        return `<td>${formatCellValue(value, header.key)}</td>`;
    }).join('');
    
    return `<tr>${cells}</tr>`;
}

// 格式化单元格值
function formatCellValue(value, key) {
    if (value === null || value === undefined) {
        return '<span class="text-muted">-</span>';
    }
    
    if (key === 'CreatedAt' || key === 'UpdatedAt') {
        return new Date(value).toLocaleString('zh-CN');
    }
    
    if (key === 'Status') {
        const statusMap = {
            'active': '<span class="badge badge-success">活跃</span>',
            'inactive': '<span class="badge badge-warning">非活跃</span>',
            'banned': '<span class="badge badge-danger">已禁用</span>',
            'completed': '<span class="badge badge-success">已完成</span>',
            'processing': '<span class="badge badge-warning">处理中</span>',
            'failed': '<span class="badge badge-danger">失败</span>'
        };
        return statusMap[value] || `<span class="badge badge-info">${value}</span>`;
    }
    
    if (key === 'Role') {
        const roleMap = {
            'admin': '<span class="badge badge-danger">管理员</span>',
            'vip': '<span class="badge badge-warning">VIP用户</span>',
            'user': '<span class="badge badge-info">普通用户</span>'
        };
        return roleMap[value] || value;
    }
    
    return value;
}

// 更新统计信息
function updateStats(total) {
    document.getElementById('totalCount').textContent = total;
    document.getElementById('currentPage').textContent = currentPage;
    document.getElementById('totalPages').textContent = Math.ceil(total / pageSize);
}

// 搜索数据
function searchData() {
    const searchQuery = document.getElementById('searchInput').value.trim();
    currentPage = 1;
    loadData();
}

// 刷新数据
function refreshData() {
    loadData();
}

// 编辑项目
async function editItem(id) {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        // 获取项目详情
        const response = await fetch(`/api/admin/${currentTable}/${id}`, {
            headers: {
                'User-ID': user.ID
            }
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const item = await response.json();
        showEditModal(item);
        
    } catch (error) {
        console.error('获取项目详情失败:', error);
        showError('获取项目详情失败: ' + error.message);
    }
}

// 删除项目
async function deleteItem(id) {
    if (!confirm('确定要删除这条记录吗？此操作不可撤销。')) {
        return;
    }
    
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        const response = await fetch(`/api/admin/${currentTable}/${id}`, {
            method: 'DELETE',
            headers: {
                'User-ID': user.ID
            }
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const result = await response.json();
        alert(result.message || '删除成功');
        loadData(); // 重新加载数据
        
    } catch (error) {
        console.error('删除失败:', error);
        showError('删除失败: ' + error.message);
    }
}

// 更新管理员信息
function updateAdminInfo() {
    const user = JSON.parse(localStorage.getItem('user') || 'null');
    if (user) {
        document.getElementById('adminName').textContent = user.Nickname || user.Username;
    }
}

// 退出登录
function logout() {
    localStorage.removeItem('user');
    window.location.href = '/login';
}

// 导出数据
function exportData() {
    alert('导出功能开发中...');
}

// 显示添加模态框
function showAddModal() {
    const modal = createModal('添加' + getTableTitle(), 'add');
    document.body.appendChild(modal);
    const modalInstance = new bootstrap.Modal(modal);
    modalInstance.show();
    
    modal.addEventListener('hidden.bs.modal', () => {
        document.body.removeChild(modal);
    });
}

// 显示编辑模态框
function showEditModal(item) {
    const modal = createModal('编辑' + getTableTitle(), 'edit', item);
    modal.dataset.itemId = item.ID; // 设置项目ID
    document.body.appendChild(modal);
    const modalInstance = new bootstrap.Modal(modal);
    modalInstance.show();
    
    modal.addEventListener('hidden.bs.modal', () => {
        document.body.removeChild(modal);
    });
}

// 创建模态框
function createModal(title, type, item = null) {
    const modal = document.createElement('div');
    modal.className = 'modal fade';
    modal.id = type + 'Modal';
    
    const formFields = getFormFields(type, item);
    
    modal.innerHTML = `
        <div class="modal-dialog modal-lg">
            <div class="modal-content">
                <div class="modal-header">
                    <h5 class="modal-title">${title}</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                </div>
                <div class="modal-body">
                    <form id="${type}Form">
                        ${formFields}
                    </form>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">取消</button>
                    <button type="button" class="btn btn-primary" onclick="save${type.charAt(0).toUpperCase() + type.slice(1)}()">保存</button>
                </div>
            </div>
        </div>
    `;
    
    return modal;
}

// 获取表单字段
function getFormFields(type, item) {
    const fields = {
        'users': [
            { name: 'username', label: '用户名', type: 'text', required: true, value: item?.Username || '' },
            { name: 'email', label: '邮箱', type: 'email', required: true, value: item?.Email || '' },
            { name: 'nickname', label: '昵称', type: 'text', required: false, value: item?.Nickname || '' },
            { name: 'role', label: '角色', type: 'select', required: false, value: item?.Role || 'user', options: [
                { value: 'user', label: '普通用户' },
                { value: 'vip', label: 'VIP用户' },
                { value: 'admin', label: '管理员' }
            ]},
            { name: 'status', label: '状态', type: 'select', required: false, value: item?.Status || 'active', options: [
                { value: 'active', label: '活跃' },
                { value: 'inactive', label: '非活跃' },
                { value: 'banned', label: '已禁用' }
            ]},
            { name: 'bio', label: '个人简介', type: 'textarea', required: false, value: item?.Bio || '' },
            { name: 'gender', label: '性别', type: 'select', required: false, value: item?.Gender || '', options: [
                { value: '', label: '请选择' },
                { value: 'male', label: '男' },
                { value: 'female', label: '女' },
                { value: 'other', label: '其他' }
            ]},
            { name: 'location', label: '所在地', type: 'text', required: false, value: item?.Location || '' },
            { name: 'website', label: '个人网站', type: 'url', required: false, value: item?.Website || '' }
        ],
        'ai3d_models': [
            { name: 'title', label: '标题', type: 'text', required: true, value: item?.Title || '' },
            { name: 'description', label: '描述', type: 'textarea', required: false, value: item?.Description || '' },
            { name: 'category', label: '分类', type: 'text', required: false, value: item?.Category || '' },
            { name: 'status', label: '状态', type: 'select', required: false, value: item?.Status || 'processing', options: [
                { value: 'processing', label: '处理中' },
                { value: 'completed', label: '已完成' },
                { value: 'failed', label: '失败' }
            ]},
            { name: 'tags', label: '标签', type: 'text', required: false, value: item?.Tags || '' },
            { name: 'is_public', label: '是否公开', type: 'checkbox', required: false, value: item?.IsPublic !== false }
        ],
        'videos': [
            { name: 'title', label: '标题', type: 'text', required: true, value: item?.Title || '' },
            { name: 'description', label: '描述', type: 'textarea', required: false, value: item?.Description || '' },
            { name: 'video_url', label: '视频URL', type: 'url', required: false, value: item?.VideoURL || '' },
            { name: 'thumbnail_url', label: '缩略图URL', type: 'url', required: false, value: item?.ThumbnailURL || '' },
            { name: 'category', label: '分类', type: 'text', required: false, value: item?.Category || '' },
            { name: 'tags', label: '标签', type: 'text', required: false, value: item?.Tags || '' },
            { name: 'status', label: '状态', type: 'select', required: false, value: item?.Status || 'active', options: [
                { value: 'active', label: '活跃' },
                { value: 'private', label: '私有' },
                { value: 'deleted', label: '已删除' }
            ]}
        ],
        'courses': [
            { name: 'title', label: '标题', type: 'text', required: true, value: item?.Title || '' },
            { name: 'description', label: '描述', type: 'textarea', required: false, value: item?.Description || '' },
            { name: 'category', label: '分类', type: 'text', required: false, value: item?.Category || '' },
            { name: 'instructor', label: '讲师', type: 'text', required: false, value: item?.Instructor || '' },
            { name: 'thumbnail_url', label: '缩略图URL', type: 'url', required: false, value: item?.ThumbnailURL || '' },
            { name: 'video_url', label: '视频URL', type: 'url', required: false, value: item?.VideoURL || '' },
            { name: 'duration', label: '时长(秒)', type: 'number', required: false, value: item?.Duration || 0 },
            { name: 'price', label: '价格', type: 'number', required: false, value: item?.Price || 0 },
            { name: 'status', label: '状态', type: 'select', required: false, value: item?.Status || 'active', options: [
                { value: 'active', label: '活跃' },
                { value: 'inactive', label: '非活跃' }
            ]}
        ],
        'projects': [
            { name: 'name', label: '项目名称', type: 'text', required: true, value: item?.Name || '' },
            { name: 'description', label: '描述', type: 'textarea', required: false, value: item?.Description || '' },
            { name: 'cover_image', label: '封面图片URL', type: 'url', required: false, value: item?.CoverImage || '' }
        ],
        'orders': [
            { name: 'order_type', label: '订单类型', type: 'text', required: true, value: item?.OrderType || '' },
            { name: 'amount', label: '金额', type: 'number', required: false, value: item?.Amount || 0 },
            { name: 'status', label: '状态', type: 'select', required: false, value: item?.Status || 'pending', options: [
                { value: 'pending', label: '待处理' },
                { value: 'completed', label: '已完成' },
                { value: 'cancelled', label: '已取消' }
            ]}
        ]
    };
    
    const currentFields = fields[currentTable] || [];
    let formHTML = '';
    
    currentFields.forEach(field => {
        if (field.type === 'select') {
            let optionsHTML = '';
            field.options.forEach(option => {
                const selected = option.value === field.value ? 'selected' : '';
                optionsHTML += `<option value="${option.value}" ${selected}>${option.label}</option>`;
            });
            formHTML += `
                <div class="mb-3">
                    <label class="form-label">${field.label}${field.required ? ' *' : ''}</label>
                    <select class="form-select" name="${field.name}" ${field.required ? 'required' : ''}>
                        ${optionsHTML}
                    </select>
                </div>
            `;
        } else if (field.type === 'textarea') {
            formHTML += `
                <div class="mb-3">
                    <label class="form-label">${field.label}${field.required ? ' *' : ''}</label>
                    <textarea class="form-control" name="${field.name}" rows="3" ${field.required ? 'required' : ''}>${field.value}</textarea>
                </div>
            `;
        } else if (field.type === 'checkbox') {
            const checked = field.value ? 'checked' : '';
            formHTML += `
                <div class="mb-3">
                    <div class="form-check">
                        <input class="form-check-input" type="checkbox" name="${field.name}" ${checked}>
                        <label class="form-check-label">${field.label}</label>
                    </div>
                </div>
            `;
        } else {
            formHTML += `
                <div class="mb-3">
                    <label class="form-label">${field.label}${field.required ? ' *' : ''}</label>
                    <input type="${field.type}" class="form-control" name="${field.name}" value="${field.value}" ${field.required ? 'required' : ''}>
                </div>
            `;
        }
    });
    
    return formHTML;
}

// 获取表格标题
function getTableTitle() {
    const titles = {
        'users': '用户',
        'ai3d_models': 'AI3D模型',
        'videos': '视频',
        'courses': '课程',
        'projects': '项目',
        'orders': '订单',
        'logs': '日志'
    };
    return titles[currentTable] || '项目';
}

// 保存添加
async function saveAdd() {
    try {
        const form = document.getElementById('addForm');
        const formData = new FormData(form);
        const data = {};
        
        for (let [key, value] of formData.entries()) {
            if (key === 'is_public') {
                data[key] = value === 'on';
            } else if (key === 'duration' || key === 'price' || key === 'amount') {
                data[key] = parseFloat(value) || 0;
            } else {
                data[key] = value;
            }
        }
        
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        const response = await fetch(`/api/admin/${currentTable}`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'User-ID': user.ID
            },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const result = await response.json();
        alert(result.message || '添加成功');
        
        // 关闭模态框并重新加载数据
        const modal = bootstrap.Modal.getInstance(document.getElementById('addModal'));
        modal.hide();
        loadData();
        
    } catch (error) {
        console.error('添加失败:', error);
        showError('添加失败: ' + error.message);
    }
}

// 保存编辑
async function saveEdit() {
    try {
        const form = document.getElementById('editForm');
        const formData = new FormData(form);
        const data = {};
        
        for (let [key, value] of formData.entries()) {
            if (key === 'is_public') {
                data[key] = value === 'on';
            } else if (key === 'duration' || key === 'price' || key === 'amount') {
                data[key] = parseFloat(value) || 0;
            } else {
                data[key] = value;
            }
        }
        
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        // 获取当前编辑的项目ID
        const editModal = document.getElementById('editModal');
        const itemId = editModal.dataset.itemId;
        
        const response = await fetch(`/api/admin/${currentTable}/${itemId}`, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'User-ID': user.ID
            },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const result = await response.json();
        alert(result.message || '更新成功');
        
        // 关闭模态框并重新加载数据
        const modal = bootstrap.Modal.getInstance(editModal);
        modal.hide();
        loadData();
        
    } catch (error) {
        console.error('更新失败:', error);
        showError('更新失败: ' + error.message);
    }
}

// 新增的用户管理功能函数

// 切换高级筛选显示
function toggleAdvancedFilter() {
    const filter = document.getElementById('advancedFilter');
    if (filter.style.display === 'none') {
        filter.style.display = 'block';
    } else {
        filter.style.display = 'none';
    }
}

// 应用高级筛选
function applyAdvancedFilter() {
    const roleFilter = document.getElementById('roleFilter').value;
    const statusFilter = document.getElementById('statusFilter').value;
    const dateFilter = document.getElementById('dateFilter').value;
    
    // 构建筛选参数
    const params = new URLSearchParams({
        page: currentPage,
        page_size: pageSize
    });
    
    if (roleFilter) params.append('role', roleFilter);
    if (statusFilter) params.append('status', statusFilter);
    if (dateFilter) params.append('date_filter', dateFilter);
    
    loadDataWithParams(params);
}

// 使用参数加载数据
async function loadDataWithParams(params) {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        const response = await fetch(`/api/admin/${currentTable}?${params}`, {
            headers: {
                'User-ID': user.ID
            }
        });
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        renderTable(data.data || []);
        updateStats(data.total || 0);
        
    } catch (error) {
        console.error('加载数据失败:', error);
        showError('加载数据失败: ' + error.message);
        renderEmptyTable();
    }
}

// 清除高级筛选
function clearAdvancedFilter() {
    document.getElementById('roleFilter').value = '';
    document.getElementById('statusFilter').value = '';
    document.getElementById('dateFilter').value = '';
    loadData();
}

// 切换全选
function toggleSelectAll() {
    const selectAll = document.getElementById('selectAll');
    const checkboxes = document.querySelectorAll('.row-checkbox');
    
    checkboxes.forEach(checkbox => {
        checkbox.checked = selectAll.checked;
    });
    
    updateSelectedCount();
}

// 更新选中数量
function updateSelectedCount() {
    const checkboxes = document.querySelectorAll('.row-checkbox:checked');
    const count = checkboxes.length;
    document.getElementById('selectedCount').textContent = count;
    
    // 显示/隐藏批量操作工具栏
    const toolbar = document.getElementById('batchToolbar');
    if (count > 0) {
        toolbar.style.display = 'block';
    } else {
        toolbar.style.display = 'none';
    }
}

// 批量更新状态
async function batchUpdateStatus(status) {
    const checkboxes = document.querySelectorAll('.row-checkbox:checked');
    if (checkboxes.length === 0) {
        alert('请选择要操作的用户');
        return;
    }
    
    if (!confirm(`确定要批量${status === 'active' ? '激活' : '禁用'}选中的 ${checkboxes.length} 个用户吗？`)) {
        return;
    }
    
    const userIds = Array.from(checkboxes).map(cb => cb.value);
    
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        const response = await fetch('/api/admin/users/batch-update-status', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'User-ID': user.ID
            },
            body: JSON.stringify({
                user_ids: userIds,
                status: status
            })
        });
        
        if (response.ok) {
            alert('批量操作成功');
            loadData();
        } else {
            alert('批量操作失败');
        }
    } catch (error) {
        console.error('批量操作失败:', error);
        alert('批量操作失败');
    }
}

// 批量删除
async function batchDelete() {
    const checkboxes = document.querySelectorAll('.row-checkbox:checked');
    if (checkboxes.length === 0) {
        alert('请选择要删除的用户');
        return;
    }
    
    if (!confirm(`确定要删除选中的 ${checkboxes.length} 个用户吗？此操作不可撤销！`)) {
        return;
    }
    
    const userIds = Array.from(checkboxes).map(cb => cb.value);
    
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        const response = await fetch('/api/admin/users/batch-delete', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'User-ID': user.ID
            },
            body: JSON.stringify({
                user_ids: userIds
            })
        });
        
        if (response.ok) {
            alert('批量删除成功');
            loadData();
        } else {
            alert('批量删除失败');
        }
    } catch (error) {
        console.error('批量删除失败:', error);
        alert('批量删除失败');
    }
}

// 导出选中的用户
function exportSelected() {
    const checkboxes = document.querySelectorAll('.row-checkbox:checked');
    if (checkboxes.length === 0) {
        alert('请选择要导出的用户');
        return;
    }
    
    const userIds = Array.from(checkboxes).map(cb => cb.value);
    exportUsers(userIds);
}

// 查看用户详情
async function viewUserDetails(userId) {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        const response = await fetch(`/api/admin/users/${userId}`, {
            headers: {
                'User-ID': user.ID
            }
        });
        
        if (response.ok) {
            const userData = await response.json();
            showUserDetailsModal(userData);
        } else {
            alert('获取用户详情失败');
        }
    } catch (error) {
        console.error('获取用户详情失败:', error);
        alert('获取用户详情失败');
    }
}

// 显示用户详情模态框
function showUserDetailsModal(userData) {
    const modal = document.createElement('div');
    modal.className = 'modal fade';
    modal.id = 'userDetailsModal';
    modal.innerHTML = `
        <div class="modal-dialog modal-lg">
            <div class="modal-content">
                <div class="modal-header">
                    <h5 class="modal-title">用户详情</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                </div>
                <div class="modal-body">
                    <div class="row">
                        <div class="col-md-3 text-center">
                            <img src="${userData.Avatar || '/static/source/defalt_head_imag/defalt_1.webp'}" alt="头像" class="rounded-circle" width="100" height="100">
                            <h6 class="mt-2">${userData.Nickname || userData.Username}</h6>
                        </div>
                        <div class="col-md-9">
                            <table class="table table-borderless">
                                <tr><td><strong>用户ID:</strong></td><td>${userData.ID}</td></tr>
                                <tr><td><strong>用户名:</strong></td><td>${userData.Username}</td></tr>
                                <tr><td><strong>昵称:</strong></td><td>${userData.Nickname || '-'}</td></tr>
                                <tr><td><strong>邮箱:</strong></td><td>${userData.Email || '-'}</td></tr>
                                <tr><td><strong>角色:</strong></td><td>${formatCellValue(userData.Role, 'Role')}</td></tr>
                                <tr><td><strong>状态:</strong></td><td>${formatCellValue(userData.Status, 'Status')}</td></tr>
                                <tr><td><strong>注册时间:</strong></td><td>${formatCellValue(userData.CreatedAt, 'CreatedAt')}</td></tr>
                                <tr><td><strong>最后登录:</strong></td><td>${formatCellValue(userData.LastLoginAt, 'LastLoginAt')}</td></tr>
                                <tr><td><strong>位置:</strong></td><td>${userData.Location || '-'}</td></tr>
                                <tr><td><strong>网站:</strong></td><td>${userData.Website || '-'}</td></tr>
                            </table>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">关闭</button>
                </div>
            </div>
        </div>
    `;
    
    document.body.appendChild(modal);
    const modalInstance = new bootstrap.Modal(modal);
    modalInstance.show();
    
    modal.addEventListener('hidden.bs.modal', () => {
        document.body.removeChild(modal);
    });
}

// 重置用户密码
async function resetPassword(userId) {
    if (!confirm('确定要重置该用户的密码吗？')) {
        return;
    }
    
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        const response = await fetch(`/api/admin/users/${userId}/reset-password`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'User-ID': user.ID
            }
        });
        
        if (response.ok) {
            const result = await response.json();
            alert(`密码重置成功！新密码: ${result.new_password}`);
        } else {
            alert('密码重置失败');
        }
    } catch (error) {
        console.error('密码重置失败:', error);
        alert('密码重置失败');
    }
}

// 加载用户统计数据
async function loadUserStats() {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            console.error('用户未登录，无法加载统计数据');
            return;
        }
        
        const response = await fetch('/api/admin/users/stats', {
            headers: {
                'User-ID': user.ID
            }
        });
        
        if (response.ok) {
            const stats = await response.json();
            // 确保元素存在后再更新内容
            const totalUsersEl = document.getElementById('totalUsers');
            const activeUsersEl = document.getElementById('activeUsers');
            const newUsersEl = document.getElementById('newUsers');
            const vipUsersEl = document.getElementById('vipUsers');
            
            if (totalUsersEl) totalUsersEl.textContent = stats.total_users || 0;
            if (activeUsersEl) activeUsersEl.textContent = stats.active_users || 0;
            if (newUsersEl) newUsersEl.textContent = stats.new_users || 0;
            if (vipUsersEl) vipUsersEl.textContent = stats.vip_users || 0;
        } else {
            console.error('加载统计数据失败:', response.status, response.statusText);
        }
    } catch (error) {
        console.error('加载统计数据失败:', error);
    }
}

// 导出用户数据
function exportUsers(userIds = null) {
    const params = new URLSearchParams();
    if (userIds) {
        params.append('user_ids', userIds.join(','));
    }
    
    const user = JSON.parse(localStorage.getItem('user') || 'null');
    const url = `/api/admin/users/export?${params}`;
    
    // 创建一个隐藏的下载链接
    const link = document.createElement('a');
    link.href = url;
    link.download = `users_export_${new Date().toISOString().split('T')[0]}.csv`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

// 更新switchTable函数以显示用户管理特定功能
async function switchTable(table) {
    currentTable = table;
    currentPage = 1;
    
    // 更新侧边栏激活状态
    document.querySelectorAll('.sidebar .nav-link').forEach(link => {
        link.classList.remove('active');
    });
    document.querySelector(`[data-table="${table}"]`).classList.add('active');
    
    // 更新页面标题
    const titles = {
        'users': '用户管理',
        'ai3d_models': 'AI3D模型',
        'videos': '视频管理',
        'courses': '课程管理',
        'projects': '项目管理',
        'orders': '订单管理',
        'logs': '系统日志'
    };
    document.getElementById('pageTitle').textContent = titles[table] || '数据管理';
    
    // 清空搜索框
    document.getElementById('searchInput').value = '';
    
    // 显示/隐藏用户管理特定功能
    const advancedFilter = document.getElementById('advancedFilter');
    const statsSection = document.getElementById('statsSection');
    const batchToolbar = document.getElementById('batchToolbar');
    
    if (table === 'users') {
        // 先显示统计卡片，然后加载数据
        advancedFilter.style.display = 'block';
        statsSection.style.display = 'block';
        batchToolbar.style.display = 'none';
        
        // 异步加载统计数据
        try {
            await loadUserStats();
        } catch (error) {
            console.error('加载用户统计数据失败:', error);
        }
    } else {
        advancedFilter.style.display = 'none';
        statsSection.style.display = 'none';
        batchToolbar.style.display = 'none';
    }
    
    loadData();
}

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', () => {
    init().catch(error => {
        console.error('初始化失败:', error);
    });
});

// 显示错误消息
function showError(message) {
    alert(message);
}

// 查看项目详情（通用）
async function viewItemDetails(id) {
    try {
        const user = JSON.parse(localStorage.getItem('user') || 'null');
        if (!user) {
            showError('用户未登录');
            return;
        }
        
        // 获取项目详情
        const response = await fetch(`/api/admin/${currentTable}/${id}`, {
            headers: {
                'User-ID': user.ID
            }
        });
        
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const item = await response.json();
        showItemDetailsModal(item);
        
    } catch (error) {
        console.error('获取项目详情失败:', error);
        showError('获取项目详情失败: ' + error.message);
    }
}

// 显示项目详情模态框（通用）
function showItemDetailsModal(item) {
    const modal = document.createElement('div');
    modal.className = 'modal fade';
    modal.id = 'itemDetailsModal';
    
    const detailsHTML = generateDetailsHTML(item);
    
    modal.innerHTML = `
        <div class="modal-dialog modal-lg">
            <div class="modal-content">
                <div class="modal-header">
                    <h5 class="modal-title">${getTableTitle()}详情</h5>
                    <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                </div>
                <div class="modal-body">
                    ${detailsHTML}
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">关闭</button>
                </div>
            </div>
        </div>
    `;
    
    document.body.appendChild(modal);
    const modalInstance = new bootstrap.Modal(modal);
    modalInstance.show();
    
    modal.addEventListener('hidden.bs.modal', () => {
        document.body.removeChild(modal);
    });
}

// 生成详情HTML
function generateDetailsHTML(item) {
    let html = '<div class="row">';
    
    // 根据表格类型生成不同的详情显示
    switch (currentTable) {
        case 'ai3d_models':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>标题:</strong></td><td>${item.Title || '-'}</td></tr>
                        <tr><td><strong>描述:</strong></td><td>${item.Description || '-'}</td></tr>
                        <tr><td><strong>分类:</strong></td><td>${item.Category || '-'}</td></tr>
                        <tr><td><strong>状态:</strong></td><td>${formatCellValue(item.Status, 'Status')}</td></tr>
                        <tr><td><strong>用户ID:</strong></td><td>${item.UserID}</td></tr>
                        <tr><td><strong>标签:</strong></td><td>${item.Tags || '-'}</td></tr>
                        <tr><td><strong>是否公开:</strong></td><td>${item.IsPublic ? '是' : '否'}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        case 'videos':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>标题:</strong></td><td>${item.Title || '-'}</td></tr>
                        <tr><td><strong>描述:</strong></td><td>${item.Description || '-'}</td></tr>
                        <tr><td><strong>分类:</strong></td><td>${item.Category || '-'}</td></tr>
                        <tr><td><strong>状态:</strong></td><td>${formatCellValue(item.Status, 'Status')}</td></tr>
                        <tr><td><strong>用户ID:</strong></td><td>${item.UserID}</td></tr>
                        <tr><td><strong>观看次数:</strong></td><td>${item.ViewCount || 0}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        case 'courses':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>标题:</strong></td><td>${item.Title || '-'}</td></tr>
                        <tr><td><strong>描述:</strong></td><td>${item.Description || '-'}</td></tr>
                        <tr><td><strong>分类:</strong></td><td>${item.Category || '-'}</td></tr>
                        <tr><td><strong>讲师:</strong></td><td>${item.Instructor || '-'}</td></tr>
                        <tr><td><strong>价格:</strong></td><td>${item.Price || 0}</td></tr>
                        <tr><td><strong>状态:</strong></td><td>${formatCellValue(item.Status, 'Status')}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        case 'projects':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>项目名称:</strong></td><td>${item.Name || '-'}</td></tr>
                        <tr><td><strong>描述:</strong></td><td>${item.Description || '-'}</td></tr>
                        <tr><td><strong>用户ID:</strong></td><td>${item.UserID}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        case 'orders':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>订单类型:</strong></td><td>${item.OrderType || '-'}</td></tr>
                        <tr><td><strong>金额:</strong></td><td>${item.Amount || 0}</td></tr>
                        <tr><td><strong>状态:</strong></td><td>${formatCellValue(item.Status, 'Status')}</td></tr>
                        <tr><td><strong>用户ID:</strong></td><td>${item.UserID}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        case 'logs':
            html += `
                <div class="col-md-12">
                    <table class="table table-borderless">
                        <tr><td><strong>ID:</strong></td><td>${item.ID}</td></tr>
                        <tr><td><strong>操作:</strong></td><td>${item.Action || '-'}</td></tr>
                        <tr><td><strong>详情:</strong></td><td>${item.Detail || '-'}</td></tr>
                        <tr><td><strong>用户ID:</strong></td><td>${item.UserID}</td></tr>
                        <tr><td><strong>创建时间:</strong></td><td>${formatCellValue(item.CreatedAt, 'CreatedAt')}</td></tr>
                    </table>
                </div>
            `;
            break;
        default:
            html += `
                <div class="col-md-12">
                    <p>暂无详细信息</p>
                </div>
            `;
    }
    
    html += '</div>';
    return html;
}
