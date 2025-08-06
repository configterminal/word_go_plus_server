let editingProjectId = null;
let projectCache = [];

function fetchProjects() {
    fetch('/projects')
        .then(res => res.json())
        .then(projects => {
            projectCache = projects;
            renderProjectTable(projects);
            renderProjectCards(projects);
        });
}

function renderProjectTable(projects) {
    const tbody = document.querySelector('#projectTable tbody');
    tbody.innerHTML = projects.length ? projects.map(p => `
        <tr>
            <td>${p.ID}</td>
            <td>${p.Name}</td>
            <td>${p.Description || ''}</td>
            <td>${p.CoverImage ? `<img src="${p.CoverImage}" alt="封面" style="max-width:60px;max-height:40px;">` : ''}</td>
            <td>${p.CreatedAt ? new Date(p.CreatedAt).toLocaleString() : ''}</td>
            <td>
                <button class="btn btn-sm btn-outline-primary me-1" onclick="openEditProject(${p.ID})">编辑</button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteProject(${p.ID})">删除</button>
            </td>
        </tr>
    `).join('') : '<tr><td colspan="6" class="text-center">暂无项目数据</td></tr>';
}

function renderProjectCards(projects) {
    const cardDiv = document.getElementById('projectCards');
    cardDiv.innerHTML = projects.length ? projects.map(p => `
        <div class="col-md-4 col-sm-6">
            <div class="card shadow-sm h-100">
                <div class="card-body">
                    <h5 class="card-title mb-2">${p.Name}</h5>
                    <div class="mb-1"><strong>ID：</strong>${p.ID}</div>
                    <div class="mb-1"><strong>描述：</strong>${p.Description || ''}</div>
                    <div class="mb-1"><strong>封面：</strong>${p.CoverImage ? `<img src="${p.CoverImage}" alt="封面" style="max-width:60px;max-height:40px;">` : '无'}</div>
                    <div class="mb-1"><strong>创建时间：</strong>${p.CreatedAt ? new Date(p.CreatedAt).toLocaleString() : ''}</div>
                </div>
                <div class="card-footer bg-white border-0 d-flex justify-content-end gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="openEditProject(${p.ID})">编辑</button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteProject(${p.ID})">删除</button>
                </div>
            </div>
        </div>
    `).join('') : '<div class="text-center text-muted">暂无项目数据</div>';
}

function showProjectCards() {
    document.getElementById('projectCards').style.display = 'flex';
    document.getElementById('projectTable').style.display = 'none';
    document.getElementById('cardViewBtn').classList.add('btn-primary');
    document.getElementById('tableViewBtn').classList.remove('btn-primary');
}

function showProjectTable() {
    document.getElementById('projectCards').style.display = 'none';
    document.getElementById('projectTable').style.display = '';
    document.getElementById('cardViewBtn').classList.remove('btn-primary');
    document.getElementById('tableViewBtn').classList.add('btn-primary');
}

function openAddProject() {
    editingProjectId = null;
    document.getElementById('projectModalLabel').innerText = '新增项目';
    document.getElementById('projectId').value = '';
    document.getElementById('projectName').value = '';
    document.getElementById('projectDesc').value = '';
    document.getElementById('coverImage').value = '';
}

function openEditProject(id) {
    const project = projectCache.find(p => p.ID === id);
    if (project) {
        editingProjectId = id;
        document.getElementById('projectModalLabel').innerText = '编辑项目';
        document.getElementById('projectId').value = project.ID;
        document.getElementById('projectName').value = project.Name;
        document.getElementById('projectDesc').value = project.Description || '';
        document.getElementById('coverImage').value = project.CoverImage || '';
        const modal = bootstrap.Modal.getOrCreateInstance(document.getElementById('projectModal'));
        modal.show();
    }
}

function submitProject() {
    const id = document.getElementById('projectId').value;
    const name = document.getElementById('projectName').value.trim();
    const desc = document.getElementById('projectDesc').value.trim();
    const cover = document.getElementById('coverImage').value.trim();
    if (!name) {
        alert('项目名称不能为空');
        return;
    }
    const data = { Name: name, Description: desc, CoverImage: cover };
    if (editingProjectId || id) {
        // 编辑
        fetch(`/projects/${editingProjectId || id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('projectModal')).hide();
                fetchProjects();
            } else {
                alert('编辑失败');
            }
        });
    } else {
        // 新增
        fetch('/projects', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('projectModal')).hide();
                fetchProjects();
            } else {
                alert('新增失败');
            }
        });
    }
}

function deleteProject(id) {
    if (!confirm('确定要删除该项目吗？')) return;
    fetch(`/projects/${id}`, { method: 'DELETE' })
        .then(res => {
            if (res.ok) {
                fetchProjects();
            } else {
                alert('删除失败');
            }
        });
}

document.addEventListener('DOMContentLoaded', () => {
    fetchProjects();
    showProjectTable();
}); 