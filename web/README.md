# 生活小助手 - H5 Web版本

基于Vue 3 + Vite + Vue Router + Pinia的H5 Web应用。

## 功能特性

- ✅ 用户登录注册
- ✅ 首页数据展示（本月收支统计）
- ✅ 快捷记账（支出/收入）
- ✅ 账单列表（筛选、分页）
- ✅ 我的页面（用户信息、退出登录）

## 技术栈

- **框架**: Vue 3
- **构建工具**: Vite
- **路由**: Vue Router 4
- **状态管理**: Pinia
- **HTTP客户端**: Axios
- **样式**: SCSS
- **时间处理**: dayjs

## 快速开始

### 1. 安装依赖

```bash
npm install
```

### 2. 启动开发服务器

```bash
npm run dev
```

服务器将在 `http://localhost:5173` 启动

### 3. 构建生产版本

```bash
npm run build
```

构建产物在 `dist/` 目录

## 项目结构

```
web/
├── src/
│   ├── api/              # API接口封装
│   │   ├── auth.js
│   │   ├── transaction.js
│   │   └── category.js
│   ├── store/            # Pinia状态管理
│   │   ├── modules/
│   │   │   ├── user.js
│   │   │   ├── transaction.js
│   │   │   └── app.js
│   │   └── index.js
│   ├── router/           # Vue Router配置
│   │   └── index.js
│   ├── views/            # 页面组件
│   │   ├── Login.vue
│   │   ├── Index.vue
│   │   ├── AddTransaction.vue
│   │   ├── Bill.vue
│   │   └── Mine.vue
│   ├── components/       # 公共组件
│   │   ├── TabBar.vue
│   │   ├── StatCard.vue
│   │   ├── TransactionItem.vue
│   │   └── CategoryGrid.vue
│   ├── utils/            # 工具函数
│   │   ├── request.js
│   │   ├── storage.js
│   │   ├── validate.js
│   │   ├── format.js
│   │   └── toast.js
│   ├── styles/           # 样式文件
│   │   ├── variables.scss
│   │   └── index.scss
│   ├── App.vue
│   └── main.js
├── index.html
├── vite.config.js
└── package.json
```

## 使用说明

### 前置条件

确保后端服务已启动在 `http://localhost:8080`

### 测试账号

可以注册新账号或使用测试账号：
- 手机号：13800138000
- 密码：password123

### 功能说明

**1. 登录注册**
- 支持手机号注册
- 密码要求：8-20位，包含字母和数字

**2. 首页**
- 显示本月收入、支出、结余
- 快捷记账按钮
- 最近5条交易记录

**3. 记账**
- 数字键盘输入金额
- 选择分类
- 添加备注（可选）
- 选择时间

**4. 账单**
- 按日期分组显示
- 筛选（类型、月份）
- 月度统计
- 删除记录

**5. 我的**
- 用户信息展示
- 退出登录

## 开发说明

### API代理配置

vite.config.js中配置了API代理：
```javascript
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true
  }
}
```

所有`/api`开头的请求会被代理到后端服务器。

### 移动端适配

- 使用rem/px单位
- 响应式布局
- 触摸友好的UI
- 桌面端自动居中显示（最大宽度414px）

## 后续计划

- [ ] 添加预算管理页面
- [ ] 添加数据分析页面（图表）
- [ ] 添加家庭管理功能
- [ ] 迁移到uni-app（支持小程序/App）

## 注意事项

- 本版本为H5 Web版本，仅支持浏览器访问
- 建议使用Chrome/Safari等现代浏览器
- 移动端体验最佳（可使用浏览器F12模拟移动设备）

