#!/bin/bash

echo "=== 生活小助手 - 部署脚本 ==="
echo ""

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ 错误: 未安装Docker，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "❌ 错误: 未安装Docker Compose，请先安装"
    exit 1
fi

echo "✅ Docker环境检查通过"
echo ""

# 停止并清理旧容器
echo "🧹 清理旧容器..."
docker-compose down 2>/dev/null

# 构建并启动
echo ""
echo "🔨 构建Docker镜像..."
docker-compose build

echo ""
echo "🚀 启动服务..."
docker-compose up -d

# 等待服务启动
echo ""
echo "⏳ 等待服务启动..."
sleep 5

# 检查服务状态
if docker-compose ps | grep -q "Up"; then
    echo ""
    echo "✅ 部署成功！"
    echo ""
    echo "📍 服务地址: http://localhost:8080"
    echo "📖 API文档: http://localhost:8080/api/v1/health"
    echo ""
    echo "🔍 查看日志: docker-compose logs -f backend"
    echo "🛑 停止服务: docker-compose down"
    echo ""
    
    # 测试健康检查
    echo "🏥 健康检查..."
    sleep 2
    HEALTH=$(curl -s http://localhost:8080/api/v1/health 2>/dev/null)
    if [ $? -eq 0 ]; then
        echo "✅ 服务运行正常！"
        echo "响应: $HEALTH"
    else
        echo "⚠️  服务可能需要更多时间启动，请稍后访问"
    fi
else
    echo ""
    echo "❌ 部署失败，请查看日志:"
    docker-compose logs
    exit 1
fi

