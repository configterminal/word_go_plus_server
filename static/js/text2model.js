document.getElementById('text2modelForm').addEventListener('submit', function(e) {
    e.preventDefault();
    const desc = document.getElementById('desc').value.trim();
    if (!desc) return;
    document.getElementById('progress').style.display = '';
    document.getElementById('result').style.display = 'none';
    // 模拟请求，实际应调用后端接口
    fetch('/api/text2model', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ desc })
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