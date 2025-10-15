# API 文档

## 基本信息

- 基础URL: `http://localhost:8080/api/v1`
- 响应格式: JSON
- 字符编码: UTF-8

## 通用响应格式

### 成功响应

```json
{
  "code": 0,
  "message": "操作成功",
  "data": {}
}
```

### 错误响应

```json
{
  "code": 1001,
  "message": "错误描述"
}
```

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 1001 | 系统错误 |
| 1002 | 参数错误 |
| 2001 | 未授权 |
| 2002 | Token已过期 |
| 2003 | Token无效 |
| 2004 | 权限不足 |
| 2005 | 用户不存在 |
| 2006 | 密码错误 |
| 2007 | 用户已存在 |
| 3001 | 记录不存在 |
| 4001 | AI服务错误 |

## 认证说明

除了注册和登录接口外，其他接口都需要在请求头中携带JWT Token：

```
Authorization: Bearer {token}
```

## API接口列表

### 健康检查

**GET** `/health`

检查服务是否正常运行

**响应示例:**

```json
{
  "code": 0,
  "message": "操作成功",
  "data": {
    "status": "ok",
    "message": "Service is running"
  }
}
```

---

## 后续接口

以下接口将在后续阶段实现：

### 用户认证

- `POST /auth/register` - 用户注册
- `POST /auth/login` - 用户登录
- `POST /auth/logout` - 用户登出
- `GET /auth/profile` - 获取用户信息
- `PUT /auth/profile` - 更新用户信息

### 记账管理

- `GET /transactions` - 获取记账列表
- `POST /transactions` - 创建记账记录
- `GET /transactions/:id` - 获取记账详情
- `PUT /transactions/:id` - 更新记账记录
- `DELETE /transactions/:id` - 删除记账记录

### 分类管理

- `GET /categories` - 获取分类列表
- `POST /categories` - 创建自定义分类
- `PUT /categories/:id` - 更新分类
- `DELETE /categories/:id` - 删除分类

### 家庭管理

- `GET /family` - 获取家庭信息
- `PUT /family` - 更新家庭信息
- `GET /family/members` - 获取家庭成员列表
- `POST /family/members/invite` - 邀请成员
- `DELETE /family/members/:id` - 移除成员

### 预算管理

- `GET /budgets` - 获取预算列表
- `POST /budgets` - 创建预算
- `PUT /budgets/:id` - 更新预算
- `DELETE /budgets/:id` - 删除预算
- `GET /budgets/:id/progress` - 获取预算进度

### 数据分析

- `GET /statistics/overview` - 获取消费概览
- `GET /statistics/category` - 获取分类统计
- `GET /statistics/trend` - 获取消费趋势
- `GET /statistics/suggestions` - 获取省钱建议

---

更详细的API文档请访问Swagger：`http://localhost:8080/swagger/index.html`

