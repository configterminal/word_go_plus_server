@echo off
echo ========================================
echo 启动 Word Go Plus 开发环境服务器
echo ========================================
echo.
echo 注意：这是开发环境，将使用生产环境数据库初始化（无测试数据）
echo.

REM 启动后端服务
start cmd /k "cd /d %~dp0 && go run main.go"
REM 启动前端服务
start cmd /k "cd /d %~dp0static\react-app && npm start"

REM 可根据需要关闭本窗口 