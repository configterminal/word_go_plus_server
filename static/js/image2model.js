document.getElementById('image2modelForm').addEventListener('submit', function(e) {
    e.preventDefault();
    const fileInput = document.getElementById('imgFile');
    if (!fileInput.files.length) return;
    const formData = new FormData();
    formData.append('image', fileInput.files[0]);
    document.getElementById('progress').style.display = '';
    document.getElementById('result').style.display = 'none';
    // 模拟请求，实际应调用后端接口
    fetch('/api/image2model', {
        method: 'POST',
        body: formData
    })
    .then(res => res.json())
    .then(data => {
        document.getElementById('progress').style.display = 'none';
        if (data && data.code === 0 && data.modelURL) {
            document.getElementById('result').innerHTML = `
                <div class="alert alert-success">模型生成成功！</div>
                <a href="${data.modelURL}" class="btn btn-success" target="_blank">下载模型文件</a>
            `;
        } else {
            document.getElementById('result').innerHTML = `<div class="alert alert-danger">${data.message || '生成失败'}</div>`;
        }
        document.getElementById('result').style.display = '';
    })
    .catch(() => {
        document.getElementById('progress').style.display = 'none';
        document.getElementById('result').innerHTML = '<div class="alert alert-danger">网络错误</div>';
        document.getElementById('result').style.display = '';
    });
});

// 展示区相关
function renderModelShowcase(models) {
    const showcase = document.getElementById('modelShowcase');
    showcase.innerHTML = models.length ? models.map(m => `
        <div class="col-md-4 col-sm-6">
            <div class="card shadow-sm h-100">
                <div class="card-body">
                    <h5 class="card-title mb-2">${m.Theme || ''} - ${m.SourceContent || ''}</h5>
                    <div class="mb-1"><strong>模型ID：</strong>${m.ID}</div>
                    <div class="mb-1"><strong>用户名：</strong>${m.username || ''}</div>
                    <div class="mb-1"><strong>用户ID：</strong>${m.UserID}</div>
                    <div class="mb-1"><strong>格式：</strong>${m.ModelFormat || ''}</div>
                    <div class="mb-1"><strong>文件地址：</strong>${m.ModelURL ? `<a href="${m.ModelURL}" target="_blank">下载</a>` : '无'}</div>
                    <div class="mb-1"><strong>状态：</strong>${m.Status || ''}</div>
                    <div class="mb-1"><strong>创建时间：</strong>${m.CreatedAt ? new Date(m.CreatedAt).toLocaleString() : ''}</div>
                </div>
            </div>
        </div>
    `).join('') : '<div class="text-center text-muted">暂无模型数据</div>';
}

function fetchModelShowcase(params = {}) {
    fetch('/api/modelsearch', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(params)
    })
    .then(res => res.json())
    .then(data => {
        if (data && data.code === 0 && Array.isArray(data.models)) {
            renderModelShowcase(data.models);
        } else {
            renderModelShowcase([]);
        }
    })
    .catch(() => {
        renderModelShowcase([]);
    });
}

document.getElementById('modelSearchForm').addEventListener('submit', function(e) {
    e.preventDefault();
    const theme = document.getElementById('searchTheme').value.trim();
    const username = document.getElementById('searchUsername').value.trim();
    const userId = document.getElementById('searchUserId').value.trim();
    const date = document.getElementById('searchDate').value.trim();
    fetchModelShowcase({ theme, username, userId, date });
});

document.addEventListener('DOMContentLoaded', function() {
    fetchModelShowcase();
}); 