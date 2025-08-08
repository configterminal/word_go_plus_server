@echo off
echo ========================================
echo 创建管理员账号
echo ========================================
echo.

set /p username=请输入管理员用户名: 
set /p password=请输入管理员密码: 
set /p email=请输入管理员邮箱: 

echo.
echo 正在创建管理员账号...
echo.

go run cmd/create_admin/main.go %username% %password% %email%

echo.
echo 按任意键退出...
pause > nul 