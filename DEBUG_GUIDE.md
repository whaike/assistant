# 前端调试指南

## 问题：点击"记一笔"后页面白屏

### 1. 打开浏览器开发者工具

**Chrome/Edge:**
- Windows: 按 `F12` 或 `Ctrl + Shift + I`
- Mac: 按 `Cmd + Option + I`

**Safari:**
- 先在 Safari 偏好设置 → 高级 → 勾选"在菜单栏中显示开发菜单"
- 然后按 `Cmd + Option + I`

### 2. 查看Console（控制台）

1. 打开开发者工具后，点击"Console"标签
2. 重现问题（点击"记一笔"）
3. 查看是否有红色错误信息

#### 常见错误及解决方案

**错误1: Cannot read property 'xxx' of undefined**
```
原因：数据未加载完成
解决：已修复，添加了加载状态
```

**错误2: Failed to fetch**
```
原因：后端服务未启动或API地址错误
解决：
1. 检查后端是否运行：curl http://localhost:8080/api/v1/health
2. 重启后端：cd server && ./assistant
```

**错误3: Network Error**
```
原因：CORS或网络问题
解决：检查vite.config.js的proxy配置
```

### 3. 查看Network（网络）

1. 点击"Network"标签
2. 刷新页面
3. 点击"记一笔"
4. 查看API请求

#### 检查API响应

**成功的请求：**
- Status: 200 (绿色)
- Response: `{"code": 0, "data": {...}}`

**失败的请求：**
- Status: 4xx/5xx (红色)
- 查看Response内容

### 4. 清除缓存

如果页面显示异常：

**方法1：硬刷新**
- Windows: `Ctrl + Shift + R`
- Mac: `Cmd + Shift + R`

**方法2：清除localStorage**
```javascript
// 在Console中执行
localStorage.clear()
location.reload()
```

### 5. 检查后端日志

```bash
cd server
# 查看最近的日志
tail -f logs/*.log
```

### 6. 重启服务

**重启前端：**
```bash
cd web
# 停止当前服务 (Ctrl+C)
npm run dev
```

**重启后端：**
```bash
cd server
# 停止当前服务
pkill -f "assistant"
# 重新启动
./assistant
```

### 7. 常见问题排查清单

- [ ] 后端服务是否运行？`curl http://localhost:8080/api/v1/health`
- [ ] 前端服务是否运行？`curl http://localhost:5173`
- [ ] 浏览器Console有无错误？
- [ ] Network请求是否成功？
- [ ] Token是否有效？检查localStorage
- [ ] 是否需要重新登录？

### 8. 修复记录

**2025-10-14 修复：**

1. **AddTransaction页面白屏**
   - 问题：categories可能为undefined
   - 修复：添加默认值和加载状态
   
2. **CategoryGrid组件**
   - 问题：required属性太严格
   - 修复：改为default: () => []

3. **Index页面数据加载**
   - 问题：Promise.all解构错误
   - 修复：使用可选链操作符

### 9. 获取完整错误信息

在Console中运行：

```javascript
// 检查当前路由
console.log('当前路由:', window.location.hash)

// 检查Store状态
import { useTransactionStore } from './src/store'
const store = useTransactionStore()
console.log('分类数据:', store.categories)
console.log('加载状态:', store.loading)

// 检查Token
console.log('Token:', localStorage.getItem('auth_token'))
```

### 10. 截图上报

如果问题依然存在，请提供：
1. Console的错误信息截图
2. Network的请求截图
3. 问题复现步骤

---

## 快速测试

```bash
# 1. 确认后端运行
curl http://localhost:8080/api/v1/health

# 2. 确认前端运行
curl http://localhost:5173

# 3. 测试登录API
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"phone":"13900139001","password":"password123"}'

# 4. 测试分类API
curl http://localhost:8080/api/v1/categories
```

---

**提示：**
- 使用Chrome DevTools的移动设备模拟器测试移动端效果
- 建议使用Chrome浏览器进行开发调试
- 遇到问题先查看Console，90%的问题都会在那里显示

