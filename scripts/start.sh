#!/bin/bash

echo "=== 生活小助手 - 本地启动脚本 ==="
echo ""

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未安装Go，请先安装Go 1.21+"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✅ Go版本: $GO_VERSION"
echo ""

# 进入server目录
cd "$(dirname "$0")/../server" || exit 1

# 检查配置文件
if [ ! -f "config/config.yaml" ]; then
    echo "❌ 错误: 配置文件不存在 config/config.yaml"
    exit 1
fi

echo "✅ 配置文件检查通过"
echo ""

# 创建必要目录
mkdir -p storage logs uploads backups
echo "✅ 目录初始化完成"
echo ""

# 编译
echo "🔨 编译应用..."
go build -o assistant ./cmd/api

if [ $? -ne 0 ]; then
    echo "❌ 编译失败"
    exit 1
fi

echo "✅ 编译成功"
echo ""

# 启动服务
echo "🚀 启动服务..."
echo "📍 服务地址: http://localhost:8080"
echo "📖 API文档: 查看 docs/api.md"
echo ""
echo "按 Ctrl+C 停止服务"
echo "-----------------------------------"
echo ""

./assistant

