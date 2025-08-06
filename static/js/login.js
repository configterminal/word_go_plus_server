document.getElementById('loginForm').addEventListener('submit', function(e) {
    e.preventDefault();
    const username = document.getElementById('username').value.trim();
    const password = document.getElementById('password').value;
    fetch('/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password })
    })
    .then(res => res.json())
    .then(data => {
        if (data && data.code === 0) {
            localStorage.setItem('user', JSON.stringify(data.user));
            window.location.href = '/static/html/index.html';
        } else {
            document.getElementById('loginMsg').innerText = data.message || '登录失败';
            document.getElementById('loginMsg').style.display = 'block';
        }
    })
    .catch(() => {
        document.getElementById('loginMsg').innerText = '网络错误';
        document.getElementById('loginMsg').style.display = 'block';
    });
}); 