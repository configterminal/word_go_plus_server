let editingId = null;
let userCache = [];

function fetchUsers() {
    fetch('/users')
        .then(res => res.json())
        .then(users => {
            userCache = users;
            renderUserTable(users);
            renderUserCards(users);
        });
}

function renderUserTable(users) {
    const tbody = document.querySelector('#userTable tbody');
    tbody.innerHTML = users.length ? users.map(u => `
        <tr>
            <td>${u.ID}</td>
            <td>${u.Username}</td>
            <td>${u.Email || ''}</td>
            <td>${u.Role || ''}</td>
            <td>${u.CreatedAt ? new Date(u.CreatedAt).toLocaleString() : ''}</td>
            <td>
                <button class="btn btn-sm btn-outline-primary me-1" onclick="openEditUser(${u.ID})">编辑</button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteUser(${u.ID})">删除</button>
            </td>
        </tr>
    `).join('') : '<tr><td colspan="6" class="text-center">暂无用户数据</td></tr>';
}

function renderUserCards(users) {
    const cardDiv = document.getElementById('userCards');
    cardDiv.innerHTML = users.length ? users.map(u => `
        <div class="col-md-4 col-sm-6">
            <div class="card shadow-sm h-100">
                <div class="card-body">
                    <h5 class="card-title mb-2">${u.Username}</h5>
                    <div class="mb-1"><strong>ID：</strong>${u.ID}</div>
                    <div class="mb-1"><strong>邮箱：</strong>${u.Email || ''}</div>
                    <div class="mb-1"><strong>角色：</strong>${u.Role || ''}</div>
                    <div class="mb-1"><strong>注册时间：</strong>${u.CreatedAt ? new Date(u.CreatedAt).toLocaleString() : ''}</div>
                </div>
                <div class="card-footer bg-white border-0 d-flex justify-content-end gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="openEditUser(${u.ID})">编辑</button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteUser(${u.ID})">删除</button>
                </div>
            </div>
        </div>
    `).join('') : '<div class="text-center text-muted">暂无用户数据</div>';
}

function showUserCards() {
    document.getElementById('userCards').style.display = 'flex';
    document.getElementById('userTable').style.display = 'none';
    document.getElementById('cardViewBtn').classList.add('btn-primary');
    document.getElementById('tableViewBtn').classList.remove('btn-primary');
}

function showUserTable() {
    document.getElementById('userCards').style.display = 'none';
    document.getElementById('userTable').style.display = '';
    document.getElementById('cardViewBtn').classList.remove('btn-primary');
    document.getElementById('tableViewBtn').classList.add('btn-primary');
}

function openAddUser() {
    editingId = null;
    document.getElementById('userModalLabel').innerText = '新增用户';
    document.getElementById('userId').value = '';
    document.getElementById('username').value = '';
    document.getElementById('email').value = '';
    document.getElementById('role').value = '';
}

function openEditUser(id) {
    const user = userCache.find(u => u.ID === id);
    if (user) {
        editingId = id;
        document.getElementById('userModalLabel').innerText = '编辑用户';
        document.getElementById('userId').value = user.ID;
        document.getElementById('username').value = user.Username;
        document.getElementById('email').value = user.Email || '';
        document.getElementById('role').value = user.Role || '';
        const modal = bootstrap.Modal.getOrCreateInstance(document.getElementById('userModal'));
        modal.show();
    }
}

function submitUser() {
    const id = document.getElementById('userId').value;
    const username = document.getElementById('username').value.trim();
    const email = document.getElementById('email').value.trim();
    const role = document.getElementById('role').value.trim();
    if (!username) {
        alert('用户名不能为空');
        return;
    }
    const data = { Username: username, Email: email, Role: role };
    if (editingId || id) {
        // 编辑
        fetch(`/users/${editingId || id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('userModal')).hide();
                fetchUsers();
            } else {
                alert('编辑失败');
            }
        });
    } else {
        // 新增
        fetch('/users', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('userModal')).hide();
                fetchUsers();
            } else {
                alert('新增失败');
            }
        });
    }
}

function deleteUser(id) {
    if (!confirm('确定要删除该用户吗？')) return;
    fetch(`/users/${id}`, { method: 'DELETE' })
        .then(res => {
            if (res.ok) {
                fetchUsers();
            } else {
                alert('删除失败');
            }
        });
}

document.addEventListener('DOMContentLoaded', () => {
    fetchUsers();
    showUserTable();
}); 