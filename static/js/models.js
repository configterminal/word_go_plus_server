let editingModelId = null;
let modelCache = [];

function fetchModels() {
    fetch('/models')
        .then(res => res.json())
        .then(models => {
            modelCache = models;
            renderModelTable(models);
            renderModelCards(models);
        });
}

function renderModelTable(models) {
    const tbody = document.querySelector('#modelTable tbody');
    tbody.innerHTML = models.length ? models.map(m => `
        <tr>
            <td>${m.ID}</td>
            <td>${m.Theme || ''}</td>
            <td>${m.ProjectID}</td>
            <td>${m.UserID}</td>
            <td>${m.ModelFormat || ''}</td>
            <td>${m.ModelURL ? `<a href="${m.ModelURL}" target="_blank">下载</a>` : ''}</td>
            <td>${m.Status || ''}</td>
            <td>${m.CreatedAt ? new Date(m.CreatedAt).toLocaleString() : ''}</td>
            <td>
                <button class="btn btn-sm btn-outline-primary me-1" onclick="openEditModel(${m.ID})">编辑</button>
                <button class="btn btn-sm btn-outline-danger" onclick="deleteModel(${m.ID})">删除</button>
            </td>
        </tr>
    `).join('') : '<tr><td colspan="9" class="text-center">暂无模型数据</td></tr>';
}

function renderModelCards(models) {
    const cardDiv = document.getElementById('modelCards');
    cardDiv.innerHTML = models.length ? models.map(m => `
        <div class="col-md-4 col-sm-6">
            <div class="card shadow-sm h-100">
                <div class="card-body">
                    <h5 class="card-title mb-2">模型ID: ${m.ID}</h5>
                    <div class="mb-1"><strong>主题：</strong>${m.Theme || ''}</div>
                    <div class="mb-1"><strong>所属项目ID：</strong>${m.ProjectID}</div>
                    <div class="mb-1"><strong>用户ID：</strong>${m.UserID}</div>
                    <div class="mb-1"><strong>格式：</strong>${m.ModelFormat || ''}</div>
                    <div class="mb-1"><strong>文件地址：</strong>${m.ModelURL ? `<a href="${m.ModelURL}" target="_blank">下载</a>` : '无'}</div>
                    <div class="mb-1"><strong>状态：</strong>${m.Status || ''}</div>
                    <div class="mb-1"><strong>创建时间：</strong>${m.CreatedAt ? new Date(m.CreatedAt).toLocaleString() : ''}</div>
                </div>
                <div class="card-footer bg-white border-0 d-flex justify-content-end gap-2">
                    <button class="btn btn-sm btn-outline-primary" onclick="openEditModel(${m.ID})">编辑</button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteModel(${m.ID})">删除</button>
                </div>
            </div>
        </div>
    `).join('') : '<div class="text-center text-muted">暂无模型数据</div>';
}

function showModelCards() {
    document.getElementById('modelCards').style.display = 'flex';
    document.getElementById('modelTable').style.display = 'none';
    document.getElementById('cardViewBtn').classList.add('btn-primary');
    document.getElementById('tableViewBtn').classList.remove('btn-primary');
}

function showModelTable() {
    document.getElementById('modelCards').style.display = 'none';
    document.getElementById('modelTable').style.display = '';
    document.getElementById('cardViewBtn').classList.remove('btn-primary');
    document.getElementById('tableViewBtn').classList.add('btn-primary');
}

function openAddModel() {
    editingModelId = null;
    document.getElementById('modelModalLabel').innerText = '新增模型';
    document.getElementById('modelId').value = '';
    document.getElementById('theme').value = '';
    document.getElementById('projectId').value = '';
    document.getElementById('userId').value = '';
    document.getElementById('modelFormat').value = '';
    document.getElementById('modelURL').value = '';
    document.getElementById('status').value = '';
}

function openEditModel(id) {
    const model = modelCache.find(m => m.ID === id);
    if (model) {
        editingModelId = id;
        document.getElementById('modelModalLabel').innerText = '编辑模型';
        document.getElementById('modelId').value = model.ID;
        document.getElementById('theme').value = model.Theme || '';
        document.getElementById('projectId').value = model.ProjectID;
        document.getElementById('userId').value = model.UserID;
        document.getElementById('modelFormat').value = model.ModelFormat || '';
        document.getElementById('modelURL').value = model.ModelURL || '';
        document.getElementById('status').value = model.Status || '';
        const modal = bootstrap.Modal.getOrCreateInstance(document.getElementById('modelModal'));
        modal.show();
    }
}

function submitModel() {
    const id = document.getElementById('modelId').value;
    const theme = document.getElementById('theme').value.trim();
    const projectId = document.getElementById('projectId').value.trim();
    const userId = document.getElementById('userId').value.trim();
    const modelFormat = document.getElementById('modelFormat').value.trim();
    const modelURL = document.getElementById('modelURL').value.trim();
    const status = document.getElementById('status').value.trim();
    const data = { Theme: theme, ProjectID: Number(projectId), UserID: Number(userId), ModelFormat: modelFormat, ModelURL: modelURL, Status: status };
    if (!projectId || !userId) {
        alert('项目ID和用户ID不能为空');
        return;
    }
    if (editingModelId || id) {
        // 编辑
        fetch(`/models/${editingModelId || id}`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('modelModal')).hide();
                fetchModels();
            } else {
                alert('编辑失败');
            }
        });
    } else {
        // 新增
        fetch('/models', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        }).then(res => {
            if (res.ok) {
                bootstrap.Modal.getOrCreateInstance(document.getElementById('modelModal')).hide();
                fetchModels();
            } else {
                alert('新增失败');
            }
        });
    }
}

function deleteModel(id) {
    if (!confirm('确定要删除该模型吗？')) return;
    fetch(`/models/${id}`, { method: 'DELETE' })
        .then(res => {
            if (res.ok) {
                fetchModels();
            } else {
                alert('删除失败');
            }
        });
}

document.addEventListener('DOMContentLoaded', () => {
    fetchModels();
    showModelTable();
}); 