# 快速启动指南

## 🚀 快速开始（5分钟）

### 1. 启动后端服务

```bash
cd server
go run ./cmd/api/main.go
```

服务器将在 http://localhost:8080 启动

### 2. 测试API（使用curl）

#### 步骤1：注册用户

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "password123",
    "nickname": "张三"
  }'
```

**响应:** 获得token和用户信息

#### 步骤2：登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "password": "password123"
  }'
```

**保存返回的token，后续请求都需要**

#### 步骤3：创建记账

```bash
TOKEN="your_token_here"

curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "expense",
    "amount": 50.5,
    "category_id": 1,
    "description": "麦当劳午餐",
    "payment_method": "alipay"
  }'
```

**等待3秒后，AI会自动分类！**

#### 步骤4：查看记账列表

```bash
curl -X GET http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN"
```

#### 步骤5：查看统计

```bash
curl -X GET http://localhost:8080/api/v1/transactions/statistics \
  -H "Authorization: Bearer $TOKEN"
```

---

## 🔑 完整API示例

### 认证

```bash
# 注册
POST /api/v1/auth/register
{
  "phone": "13800138000",
  "password": "password123",
  "nickname": "张三"
}

# 登录
POST /api/v1/auth/login
{
  "phone": "13800138000",
  "password": "password123"
}
```

### 记账

```bash
# 获取分类列表
GET /api/v1/categories
Header: Authorization: Bearer {token}

# 创建记账
POST /api/v1/transactions
Header: Authorization: Bearer {token}
{
  "type": "expense",
  "amount": 50.5,
  "category_id": 1,
  "description": "午餐",
  "payment_method": "alipay"
}

# 查询列表（带筛选）
GET /api/v1/transactions?type=expense&start_date=2025-10-01&end_date=2025-10-31&page=1&page_size=20
Header: Authorization: Bearer {token}

# 更新记账
PUT /api/v1/transactions/1
Header: Authorization: Bearer {token}
{
  "amount": 55,
  "description": "午餐（已修改）"
}

# 删除记账
DELETE /api/v1/transactions/1
Header: Authorization: Bearer {token}

# 获取统计
GET /api/v1/transactions/statistics?start_date=2025-10-01&end_date=2025-10-31
Header: Authorization: Bearer {token}
```

### AI分类

```bash
# 手动触发AI分类
POST /api/v1/transactions/1/classify
Header: Authorization: Bearer {token}

# 手动调整分类
PUT /api/v1/transactions/1/category
Header: Authorization: Bearer {token}
{
  "category_id": 2
}

# 获取AI配置
GET /api/v1/ai/configs
Header: Authorization: Bearer {token}

# 更新AI配置（配置API Key）
PUT /api/v1/ai/configs
Header: Authorization: Bearer {token}
{
  "provider": "deepseek",
  "is_enabled": true,
  "api_key": "sk-your-api-key"
}
```

### 家庭管理

```bash
# 获取家庭信息
GET /api/v1/family
Header: Authorization: Bearer {token}

# 更新家庭名称（Owner only）
PUT /api/v1/family
Header: Authorization: Bearer {token}
{
  "name": "我的温馨小家"
}

# 获取成员列表
GET /api/v1/family/members
Header: Authorization: Bearer {token}

# 生成邀请码（Owner only）
POST /api/v1/family/invite
Header: Authorization: Bearer {token}

# 加入家庭
POST /api/v1/family/join
Header: Authorization: Bearer {token}
{
  "invite_code": "bf5cc46044f945b28cddd212dd6b878c",
  "role": "adult"
}

# 移除成员（Owner only）
DELETE /api/v1/family/members/2
Header: Authorization: Bearer {token}

# 更新成员角色（Owner only）
PUT /api/v1/family/members/role
Header: Authorization: Bearer {token}
{
  "user_id": 2,
  "role": "adult"
}
```

---

## 🧪 测试场景示例

### 场景1：个人记账

```bash
# 1. 注册并登录
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","password":"password123","nickname":"张三"}' \
  | jq -r '.data.token')

# 2. 创建几条记账
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":30,"category_id":1,"description":"外卖午餐"}'

curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"expense","amount":15,"category_id":2,"description":"地铁"}'

curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"income","amount":5000,"category_id":11,"description":"工资"}'

# 3. 等待AI分类（3秒）
sleep 3

# 4. 查看列表和统计
curl -X GET http://localhost:8080/api/v1/transactions \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 场景2：家庭协作

```bash
# 1. 张三创建家庭（注册时自动创建）
OWNER_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","password":"password123","nickname":"张三"}' \
  | jq -r '.data.token')

# 2. 张三生成邀请码
INVITE_CODE=$(curl -s -X POST http://localhost:8080/api/v1/family/invite \
  -H "Authorization: Bearer $OWNER_TOKEN" | jq -r '.data.invite_code')

echo "邀请码: $INVITE_CODE"

# 3. 李四注册
USER2_TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"phone":"13900139000","password":"password123","nickname":"李四"}' \
  | jq -r '.data.token')

# 4. 李四加入张三的家庭
curl -X POST http://localhost:8080/api/v1/family/join \
  -H "Authorization: Bearer $USER2_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"invite_code\":\"$INVITE_CODE\",\"role\":\"adult\"}"

# 5. 张三查看成员列表
curl -X GET http://localhost:8080/api/v1/family/members \
  -H "Authorization: Bearer $OWNER_TOKEN" | jq
```

---

## 🐛 常见问题

### Q1: 编译时出现 "exec format error"

**A:** Go环境配置问题，运行：
```bash
go env -w GOOS=darwin GOARCH=arm64 CC=clang
```

### Q2: AI分类不生效

**A:** 检查：
1. 描述是否为空（空描述不会触发AI）
2. 日志中AI队列是否启动
3. 规则引擎关键词是否匹配

### Q3: 加入家庭后无法操作新家庭

**A:** 这是已知问题。解决方法：
1. 加入家庭后重新登录
2. 使用新的token操作

### Q4: 统计数据不准确

**A:** 检查查询参数：
- start_date和end_date格式：YYYY-MM-DD
- 确认是否过滤了特定类型

---

## 📞 技术支持

### 日志位置
- 应用日志: `server/logs/app.log`
- 数据库文件: `server/storage/assistant.db`

### 调试技巧
1. 查看实时日志: `tail -f server/logs/app.log`
2. 查询数据库: `sqlite3 server/storage/assistant.db`
3. 检查AI队列: 日志中搜索 "Worker启动"

---

## 🎉 开始使用吧！

现在你已经有了一个功能完整的智能记账后端系统！

**特点：**
- ✨ AI自动分类（规则引擎）
- 👨‍👩‍👧‍👦 家庭协作
- 📊 实时统计
- 🔐 安全认证
- 🚀 高性能异步处理

**祝使用愉快！**

