document.getElementById('loginForm').addEventListener('submit', function(e) {
    e.preventDefault();
    const username = document.getElementById('username').value.trim();
    const password = document.getElementById('password').value;
    
    if (!username || !password) {
        showMessage('请输入用户名和密码', 'error');
        return;
    }
    
    // 禁用提交按钮
    const submitBtn = document.querySelector('.register-submit-btn');
    submitBtn.disabled = true;
    submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> 登录中...';
    
    fetch('/api/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password })
    })
    .then(res => res.json())
    .then(data => {
        if (data && data.code === 0) {
            // 保存用户信息和token
            localStorage.setItem('user', JSON.stringify(data.user));
            localStorage.setItem('token', data.token);
            showMessage('登录成功！正在跳转...', 'success');
            setTimeout(() => {
                window.location.href = '/';
            }, 1000);
        } else {
            showMessage(data.message || '登录失败', 'error');
            // 恢复提交按钮
            submitBtn.disabled = false;
            submitBtn.innerHTML = '<i class="fas fa-sign-in-alt"></i> 立即登录';
        }
    })
    .catch(() => {
        showMessage('网络错误，请稍后重试', 'error');
        // 恢复提交按钮
        submitBtn.disabled = false;
        submitBtn.innerHTML = '<i class="fas fa-sign-in-alt"></i> 立即登录';
    });
});

function showMessage(message, type) {
    const msgElement = document.getElementById('loginMsg');
    msgElement.innerText = message;
    msgElement.className = `register-message ${type}`;
    msgElement.style.display = 'block';
    
    // 如果是成功消息，3秒后自动隐藏
    if (type === 'success') {
        setTimeout(() => {
            msgElement.style.display = 'none';
        }, 3000);
    }
} 