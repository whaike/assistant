# 生活小助手 - 智能记账系统

[![开发阶段](https://img.shields.io/badge/阶段-第二阶段进行中-brightgreen)]()
[![API接口](https://img.shields.io/badge/API接口-35个-blue)]()
[![Go版本](https://img.shields.io/badge/Go-1.21+-00ADD8)]()
[![测试覆盖](https://img.shields.io/badge/测试用例-98个-success)]()
[![完成度](https://img.shields.io/badge/后端完成度-90%25-brightgreen)]()
[![License](https://img.shields.io/badge/license-MIT-green)]()

## 项目介绍

生活小助手是一个智能记账应用，支持多种输入方式（文字、截图、语音），通过AI自动分类记账信息，帮助用户和家庭更好地管理财务。

**当前状态:** 🎉 第二阶段开发进行中！已完成家庭切换、预算管理、数据分析三大功能，后端核心功能完成度90%。

## 功能特性

### ✅ 已完成功能（第一阶段）

#### 用户系统
- ✅ 手机号注册登录
- ✅ JWT Token认证（7天有效期）
- ✅ 密码bcrypt加密
- ✅ 参数验证（手机号、密码强度）

#### 记账功能
- ✅ 文字记账（收入/支出）
- ✅ 14个预设分类（10个支出+4个收入）
- ✅ 查询列表（分页+筛选）
- ✅ 统计分析（总收入、总支出、结余）
- ✅ 多维度筛选（类型、分类、日期、支付方式）

#### AI智能分类
- ✅ 规则引擎（60+关键词，100%准确率）
- ✅ DeepSeek API集成（需配置Key）
- ✅ 通义千问API集成（需配置Key）
- ✅ 三级降级策略
- ✅ 异步分类队列（3个worker）
- ✅ 手动触发/调整分类
- ✅ AI配置管理

#### 家庭协作
- ✅ 家庭信息管理
- ✅ 邀请码系统
- ✅ 成员加入/移除
- ✅ 角色权限（owner/adult/child）
- ✅ 成员列表查询
- ✅ 家庭切换（Phase 2.1）

#### 预算管理 ⭐新增
- ✅ 月度/半年度/年度预算设置
- ✅ 分类预算和总预算
- ✅ 实时预算进度计算
- ✅ 自动预警机制（接近预警线、超标）
- ✅ 预算CRUD管理
- ✅ 预警列表查询

#### 数据分析 ⭐新增
- ✅ 消费趋势分析（最近N个月）
- ✅ 分类占比分析（饼图数据）
- ✅ 环比对比（本月vs上月）
- ✅ 同比对比（本月vs去年同月）
- ✅ 智能趋势判断（增长/下降/稳定）

### 🚧 规划中功能（第二阶段）

#### 高优先级
- 📱 uni-app移动端开发
- ✅ 家庭切换功能（Phase 2.1已完成）
- ✅ 预算管理（Phase 2.2已完成）
- ✅ 数据分析（Phase 2.3已完成）
- 💡 AI省钱建议（可选扩展）

#### 中优先级
- 📸 截图识别记账（AI多模态）
- 🎤 语音输入记账
- 📈 数据可视化图表
- 💾 数据导出（Excel/JSON）

#### 低优先级
- 🔔 消费提醒通知
- 🏷️ 自定义分类
- 📋 记账模板
- 🌙 定时备份

## 技术栈

### 后端
- **语言**: Go 1.21
- **框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite (可迁移至 PostgreSQL/MySQL)
- **认证**: JWT
- **日志**: Zap
- **配置**: Viper

### 前端
- **框架**: uni-app + Vue 3
- **状态管理**: Pinia
- **HTTP客户端**: Axios
- **UI组件**: uni-ui

### AI服务
- DeepSeek API (主)
- 通义千问 (备)
- 规则引擎 (降级)

## 快速开始

> 📖 详细使用教程请查看 [QUICK_START.md](./QUICK_START.md)  
> 🚀 生产部署指南请查看 [DEPLOYMENT.md](./DEPLOYMENT.md)

### 环境要求

- Go 1.21+（本地运行）
- Docker & Docker Compose（Docker部署，推荐）
- Node.js 16+ (前端开发)
- SQLite (自动安装)

### 一键启动（推荐）

#### 方式一：Docker部署（生产环境）

```bash
# 一键部署
chmod +x scripts/deploy.sh
./scripts/deploy.sh

# 服务将在 http://localhost:8080 启动
```

#### 方式二：本地运行（开发环境）

```bash
# 一键启动
chmod +x scripts/start.sh
./scripts/start.sh

# 或手动启动
cd server
go run ./cmd/api/main.go
```

服务器将在 `http://localhost:8080` 启动

### 快速测试

```bash
# 1. 健康检查
curl http://localhost:8080/api/v1/health

# 2. 注册用户
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","password":"password123","nickname":"测试用户"}'

# 3. 登录获取token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","password":"password123"}' | jq -r '.data.token')

# 4. 创建记账
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":50,"description":"午餐"}'

# 等待3秒，AI会自动分类！
```

### 详细安装步骤

#### 后端设置

```bash
cd server
go mod download
# config/config.yaml已有默认配置，可直接运行
go run cmd/api/main.go
```

后端服务将在 `http://localhost:8080` 启动

#### 前端设置（待开发）

```bash
# 使用HBuilderX创建uni-app项目
# 或使用Vue CLI
cd client
npm install
npm run dev:h5
```

#### 使用Docker运行

```bash
docker-compose up -d
```

## 项目结构

```
assistant/
├── server/              # 后端Go服务
│   ├── cmd/            # 程序入口
│   ├── internal/       # 内部代码
│   │   ├── controller/ # 控制器层
│   │   ├── service/    # 服务层
│   │   ├── dao/        # 数据访问层
│   │   ├── model/      # 数据模型
│   │   ├── middleware/ # 中间件
│   │   └── pkg/        # 工具包
│   ├── config/         # 配置文件
│   ├── database/       # 数据库初始化
│   └── go.mod
├── client/             # 前端uni-app应用
│   ├── pages/          # 页面
│   ├── components/     # 组件
│   ├── store/          # 状态管理
│   ├── utils/          # 工具函数
│   └── package.json
├── shared/             # 共享代码
├── scripts/            # 构建脚本
├── docs/               # 文档
└── docker-compose.yml  # Docker编排
```

## 开发指南

### 代码规范

- 后端：遵循Go官方代码规范，使用 golangci-lint 检查
- 前端：使用 ESLint + Prettier 格式化

### API文档

API文档使用Swagger自动生成，启动后端服务后访问：

```
http://localhost:8080/swagger/index.html
```

### 数据库迁移

GORM自动迁移在启动时执行，无需手动操作。

### 备份策略

- 自动备份：每天凌晨3点自动备份数据库
- 备份位置：`server/backups/`
- 保留策略：最近30天

## 📚 文档

- 📖 [快速启动指南](./QUICK_START.md) - 5分钟快速上手
- 📋 [API文档](./docs/api.md) - 完整的API接口文档
- 🎯 [第一阶段总结](./PHASE_1_COMPLETE_SUMMARY.md) - 开发成果和技术细节
- 🚀 [第二阶段进度](./PHASE_2_PROGRESS_SUMMARY.md) - Phase 2.1-2.2完成情况
- 🧪 [环境测试报告](./ENVIRONMENT_TEST.md) - 环境配置和测试
- 📊 Phase测试报告:
  - [Phase 1.3 测试报告](./PHASE_1.3_TEST_REPORT.md)
  - [Phase 1.4 测试报告](./PHASE_1.4_TEST_REPORT.md)
  - [Phase 2.1 测试报告](./PHASE_2.1_TEST_REPORT.md) - 家庭切换功能
  - [Phase 2.2 测试报告](./PHASE_2.2_TEST_REPORT.md) - 预算管理功能
  - [Phase 2.3 测试报告](./PHASE_2.3_TEST_REPORT.md) - 数据分析功能

## API接口

**总计: 35个API接口**

详细API文档请参考 [docs/api.md](./docs/api.md)

### 认证接口 (3个)
- POST /api/v1/auth/register - 用户注册
- POST /api/v1/auth/login - 用户登录
- GET /api/v1/user/profile - 用户信息

### 用户接口 (2个) ⭐新增
- GET /api/v1/user/families - 获取用户家庭列表
- POST /api/v1/user/switch-family - 切换家庭

### 记账接口 (9个)
- GET /api/v1/categories - 分类列表
- POST /api/v1/transactions - 创建记账
- GET /api/v1/transactions - 查询列表
- GET /api/v1/transactions/:id - 获取详情
- PUT /api/v1/transactions/:id - 更新记账
- DELETE /api/v1/transactions/:id - 删除记账
- GET /api/v1/transactions/statistics - 统计数据
- POST /api/v1/transactions/:id/classify - 手动分类
- PUT /api/v1/transactions/:id/category - 调整分类

### AI接口 (2个)
- GET /api/v1/ai/configs - 获取AI配置
- PUT /api/v1/ai/configs - 更新AI配置

### 预算接口 (7个) ⭐新增
- POST /api/v1/budgets - 创建预算
- GET /api/v1/budgets - 预算列表
- GET /api/v1/budgets/:id - 获取详情
- PUT /api/v1/budgets/:id - 更新预算
- DELETE /api/v1/budgets/:id - 删除预算
- GET /api/v1/budgets/progress - 预算进度
- GET /api/v1/budgets/alerts - 预警列表

### 数据分析接口 (3个) ⭐新增
- GET /api/v1/analytics/trends - 消费趋势
- GET /api/v1/analytics/categories - 分类占比
- GET /api/v1/analytics/comparison - 对比分析

### 家庭接口 (7个)
- GET /api/v1/family - 家庭信息
- PUT /api/v1/family - 更新家庭
- GET /api/v1/family/members - 成员列表
- POST /api/v1/family/invite - 生成邀请码
- POST /api/v1/family/join - 加入家庭
- DELETE /api/v1/family/members/:user_id - 移除成员
- PUT /api/v1/family/members/role - 更新角色

### 系统接口 (1个)
- GET /api/v1/health - 健康检查

## 部署

### 本地部署

1. 配置 `server/config/config.yaml`
2. 运行 `docker-compose up -d`
3. 使用内网穿透工具（如frp、ngrok）暴露服务

### 生产环境建议

- 使用PostgreSQL或MySQL替代SQLite
- 配置HTTPS证书
- 使用Nginx反向代理
- 配置日志收集和监控

## 许可证

MIT License

## 联系方式

如有问题或建议，欢迎提Issue。

