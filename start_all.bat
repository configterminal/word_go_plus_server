@echo off
REM 启动后端服务
start cmd /k "cd /d %~dp0 && go run main.go"
REM 启动前端服务
start cmd /k "cd /d %~dp0static\react-app && npm start"

REM 可根据需要关闭本窗口 