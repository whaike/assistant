#!/bin/bash

# 生活小助手项目初始化脚本

echo "====================================="
echo "生活小助手 - 项目初始化"
echo "====================================="

# 检查Go环境
echo ""
echo "检查Go环境..."
if ! command -v go &> /dev/null; then
    echo "错误: 未检测到Go环境，请先安装Go 1.21+"
    exit 1
fi
echo "Go版本: $(go version)"

# 检查Node环境
echo ""
echo "检查Node环境..."
if ! command -v node &> /dev/null; then
    echo "错误: 未检测到Node环境，请先安装Node.js 16+"
    exit 1
fi
echo "Node版本: $(node --version)"
echo "npm版本: $(npm --version)"

# 初始化后端
echo ""
echo "====================================="
echo "初始化后端项目..."
echo "====================================="
cd server || exit

echo "下载Go依赖..."
go mod download
go mod tidy

echo "创建必要的目录..."
mkdir -p storage logs uploads backups

echo "后端初始化完成！"

# 返回项目根目录
cd ..

# 初始化前端
echo ""
echo "====================================="
echo "初始化前端项目..."
echo "====================================="
cd client || exit

echo "安装npm依赖..."
npm install

echo "前端初始化完成！"

# 返回项目根目录
cd ..

echo ""
echo "====================================="
echo "项目初始化完成！"
echo "====================================="
echo ""
echo "后续步骤:"
echo "1. 配置后端: 编辑 server/config/config.yaml"
echo "2. 启动后端: cd server && go run cmd/api/main.go"
echo "3. 启动前端: cd client && npm run dev:h5"
echo ""
echo "API文档地址: http://localhost:8080/swagger/index.html"
echo "前端开发地址: http://localhost:8081"
echo ""

