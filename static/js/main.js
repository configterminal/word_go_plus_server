async function fetchUsers() {
    const tableBody = document.querySelector('#userTable tbody');
    tableBody.innerHTML = '<tr><td colspan="5">加载中...</td></tr>';
    try {
        const res = await fetch('/users');
        const users = await res.json();
        if (Array.isArray(users) && users.length > 0) {
            tableBody.innerHTML = users.map(u => `
                <tr>
                    <td>${u.ID}</td>
                    <td>${u.Username}</td>
                    <td>${u.Email || ''}</td>
                    <td>${u.Role || ''}</td>
                    <td>${u.CreatedAt ? new Date(u.CreatedAt).toLocaleString() : ''}</td>
                </tr>
            `).join('');
        } else {
            tableBody.innerHTML = '<tr><td colspan="5">暂无用户数据</td></tr>';
        }
    } catch (e) {
        tableBody.innerHTML = '<tr><td colspan="5">加载失败</td></tr>';
    }
}
// 页面加载时自动拉取一次
fetchUsers(); 