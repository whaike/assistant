# 生活小助手 - 部署指南

本文档提供生活小助手后端服务的详细部署说明。

---

## 📋 部署前准备

### 系统要求
- **操作系统**: Linux / macOS / Windows (推荐Ubuntu 20.04+)
- **Go版本**: 1.21+ (本地运行)
- **Docker**: 20.10+ (Docker部署)
- **内存**: 最低512MB，推荐1GB+
- **磁盘**: 最低100MB，推荐1GB+（存储数据库和日志）

### 端口要求
- **8080**: 后端API服务

---

## 🚀 部署方式

### 方式一：Docker Compose 部署（**推荐**）

**优点**: 
- 环境隔离，无需安装Go
- 一键部署，配置简单
- 适合生产环境

**步骤:**

1. **安装Docker和Docker Compose**
   ```bash
   # Ubuntu/Debian
   sudo apt-get update
   sudo apt-get install docker.io docker-compose
   
   # macOS (使用Homebrew)
   brew install docker docker-compose
   
   # 或下载Docker Desktop
   # https://www.docker.com/products/docker-desktop
   ```

2. **克隆项目**
   ```bash
   git clone <repository-url>
   cd assistant
   ```

3. **配置环境变量（可选）**
   ```bash
   # 编辑 server/config/config.yaml
   # 配置AI API密钥等
   ```

4. **使用部署脚本**
   ```bash
   chmod +x scripts/deploy.sh
   ./scripts/deploy.sh
   ```

5. **验证部署**
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

**常用命令:**
```bash
# 查看日志
docker-compose logs -f backend

# 重启服务
docker-compose restart

# 停止服务
docker-compose down

# 重新构建
docker-compose build --no-cache
```

---

### 方式二：本地直接运行

**优点**: 
- 开发调试方便
- 无需Docker
- 适合开发环境

**步骤:**

1. **安装Go 1.21+**
   ```bash
   # 下载并安装
   # https://golang.org/dl/
   ```

2. **克隆项目**
   ```bash
   git clone <repository-url>
   cd assistant
   ```

3. **安装依赖**
   ```bash
   cd server
   go mod download
   ```

4. **配置文件**
   ```bash
   # 编辑 config/config.yaml
   # 根据需要调整配置
   ```

5. **使用启动脚本**
   ```bash
   chmod +x ../scripts/start.sh
   ../scripts/start.sh
   ```

   或手动启动：
   ```bash
   go run ./cmd/api/main.go
   ```

6. **验证服务**
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

---

### 方式三：编译二进制部署

**优点**: 
- 无需Go环境
- 单文件部署
- 性能最佳

**步骤:**

1. **编译应用**
   ```bash
   cd server
   
   # Linux
   GOOS=linux GOARCH=amd64 go build -o assistant-linux ./cmd/api
   
   # macOS
   GOOS=darwin GOARCH=arm64 go build -o assistant-macos ./cmd/api
   
   # Windows
   GOOS=windows GOARCH=amd64 go build -o assistant.exe ./cmd/api
   ```

2. **打包部署**
   ```bash
   # 创建部署包
   mkdir -p deploy
   cp assistant-linux deploy/assistant
   cp -r config deploy/
   mkdir -p deploy/{storage,logs,uploads,backups}
   
   # 打包
   tar -czf assistant-deploy.tar.gz deploy/
   ```

3. **服务器部署**
   ```bash
   # 上传到服务器
   scp assistant-deploy.tar.gz user@server:/opt/
   
   # 解压运行
   ssh user@server
   cd /opt
   tar -xzf assistant-deploy.tar.gz
   cd deploy
   ./assistant
   ```

---

## 🔧 配置说明

### 核心配置文件: `config/config.yaml`

```yaml
server:
  port: 8080
  mode: release  # debug/release

database:
  path: storage/assistant.db

jwt:
  secret: your-secret-key-change-in-production
  expiry_hours: 168  # 7天

# AI配置（可选）
# 如需使用AI分类，配置API密钥
```

### 环境变量（优先级高于配置文件）

```bash
# 可选环境变量
export GIN_MODE=release
export SERVER_PORT=8080
export JWT_SECRET=your-secret-key
export TZ=Asia/Shanghai
```

---

## 🌐 生产环境建议

### 1. 反向代理（Nginx）

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

### 2. HTTPS配置

```bash
# 使用Let's Encrypt
sudo certbot --nginx -d your-domain.com
```

### 3. 系统服务（systemd）

创建 `/etc/systemd/system/assistant.service`:

```ini
[Unit]
Description=Life Assistant API Server
After=network.target

[Service]
Type=simple
User=appuser
WorkingDirectory=/opt/assistant
ExecStart=/opt/assistant/assistant
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务:
```bash
sudo systemctl daemon-reload
sudo systemctl enable assistant
sudo systemctl start assistant
sudo systemctl status assistant
```

### 4. 日志管理

```bash
# 日志轮转配置 /etc/logrotate.d/assistant
/opt/assistant/logs/*.log {
    daily
    rotate 30
    compress
    delaycompress
    notifempty
    create 0640 appuser appuser
    sharedscripts
}
```

### 5. 数据库备份

```bash
# 定时备份脚本
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
cp /opt/assistant/storage/assistant.db \
   /opt/assistant/backups/assistant_${DATE}.db

# 保留最近30天备份
find /opt/assistant/backups -name "*.db" -mtime +30 -delete

# 添加到crontab
# 0 2 * * * /opt/assistant/scripts/backup.sh
```

---

## 📊 监控与维护

### 健康检查
```bash
# 检查服务状态
curl http://localhost:8080/api/v1/health

# 预期响应
{
  "code": 0,
  "message": "操作成功",
  "data": {
    "status": "ok",
    "message": "Service is running"
  }
}
```

### 性能监控

**关键指标:**
- API响应时间
- 数据库大小
- 内存使用
- CPU使用率

**推荐工具:**
- Prometheus + Grafana
- 云服务监控（阿里云、腾讯云）

### 日志查看
```bash
# Docker部署
docker-compose logs -f --tail=100 backend

# 本地部署
tail -f logs/app.log

# 实时监控
watch -n 1 'tail -20 logs/app.log'
```

---

## 🔒 安全建议

### 1. 修改默认配置
- ✅ 修改JWT密钥为强随机字符串
- ✅ 使用环境变量存储敏感信息
- ✅ 禁用调试模式（GIN_MODE=release）

### 2. 网络安全
- ✅ 只暴露必要端口（8080）
- ✅ 使用防火墙限制访问
- ✅ 启用HTTPS

### 3. 数据安全
- ✅ 定期备份数据库
- ✅ 设置文件权限（600）
- ✅ 加密存储敏感数据

### 4. API安全
- ✅ JWT Token过期机制
- ✅ 请求频率限制
- ✅ 输入验证

---

## 🐛 常见问题

### 1. 端口被占用
```bash
# 检查端口占用
lsof -i :8080

# 修改端口
# 编辑 config/config.yaml
server:
  port: 8081
```

### 2. 数据库权限错误
```bash
# 修复权限
chmod 755 storage
chmod 644 storage/assistant.db
```

### 3. Docker构建失败
```bash
# 清理缓存重新构建
docker-compose build --no-cache
docker system prune -a
```

### 4. 内存不足
```bash
# 限制容器内存
# 编辑 docker-compose.yml
services:
  backend:
    deploy:
      resources:
        limits:
          memory: 512M
```

### 5. AI分类不工作
- 检查API密钥是否配置
- 规则引擎默认启用，无需配置
- 查看日志确认AI服务状态

---

## 📈 性能优化

### 1. 数据库优化
```sql
-- 添加索引（已在代码中自动创建）
-- transactions表已有索引：
-- - family_id
-- - user_id
-- - transaction_time
-- - final_category_id
```

### 2. 缓存策略（可选）
```bash
# 使用Redis缓存热数据
# 需要额外配置
```

### 3. 并发优化
```yaml
# config/config.yaml
ai:
  queue:
    worker_num: 5  # 增加worker数量
```

---

## 📝 更新部署

### 更新流程
```bash
# 1. 备份数据
cp storage/assistant.db storage/assistant.db.backup

# 2. 拉取最新代码
git pull

# 3. Docker部署
docker-compose down
docker-compose build
docker-compose up -d

# 4. 验证
curl http://localhost:8080/api/v1/health
```

### 版本回滚
```bash
# 恢复数据库
cp storage/assistant.db.backup storage/assistant.db

# 回滚代码
git checkout <previous-version>
docker-compose down
docker-compose build
docker-compose up -d
```

---

## 🎯 快速开始

### 最简单的部署（3步）

1. **安装Docker**
2. **运行部署脚本**
   ```bash
   chmod +x scripts/deploy.sh
   ./scripts/deploy.sh
   ```
3. **访问服务**
   ```bash
   http://localhost:8080
   ```

---

## 📞 获取帮助

- 📖 查看 [README.md](./README.md) 了解功能
- 📘 查看 [QUICK_START.md](./QUICK_START.md) 快速上手
- 📗 查看 [docs/api.md](./docs/api.md) API文档

---

**部署成功后，建议进行完整的功能测试！** ✅

