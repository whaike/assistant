# 🔧 "一直显示加载中"问题解决方案

## 问题分析

**根本原因：** Token已过期，但前端状态仍显示"已登录"

### 问题流程
1. 用户之前登录过，Token保存在localStorage
2. 一段时间后Token过期，但前端不知道
3. 路由守卫检查`isLogin: !!getToken()`，因为有token所以返回true
4. 用户访问记账页面，通过了路由守卫
5. 页面加载时调用分类API，后端返回 `code: 2001` (未登录)
6. 前端显示Toast并准备跳转登录页

---

## ✅ 已修复内容

### 1. Request拦截器 (`src/utils/request.js`)
**修改前：** 只处理2002和2003错误码
```javascript
if (data.code === 2002 || data.code === 2003) {
  // 处理Token过期
}
```

**修改后：** 同时处理2001（未登录）
```javascript
if (data.code === 2001 || data.code === 2002 || data.code === 2003) {
  showToast('登录已过期，请重新登录', 'error')
  // 清除本地存储
  localStorage.removeItem('auth_token')
  localStorage.removeItem('userInfo')
  // 跳转到登录页
  setTimeout(() => {
    window.location.href = '/#/login'
  }, 1500)
}
```

### 2. 调试日志 (`src/views/AddTransaction.vue`)
添加了详细的console.log，方便排查问题

---

## 📋 验证步骤

### 方法1：使用诊断页面（推荐）

1. **访问诊断页面**
   ```
   http://localhost:5173/diagnose.html
   ```

2. **检查登录状态**
   - 点击"检查登录状态"按钮
   - 查看是否显示已登录

3. **检查Token**
   - 点击"显示Token"按钮
   - 查看Token是否存在

4. **测试分类API**
   - 点击"测试分类API"按钮
   - 查看带Token请求是否成功

5. **根据结果操作**
   - 如果Token无效：点击"清除所有数据"，然后"重新登录"
   - 如果API正常：检查浏览器Console的详细日志

### 方法2：手动验证

1. **清除浏览器缓存**
   ```
   Mac: Cmd + Shift + R
   Windows: Ctrl + Shift + R
   ```

2. **或手动清除数据**
   - 打开浏览器开发者工具（F12）
   - 在Console中执行：
   ```javascript
   localStorage.clear()
   location.reload()
   ```

3. **重新登录**
   - 访问 http://localhost:5173
   - 使用测试账号登录：
     - 手机号：13900139001  
     - 密码：password123

4. **测试记账**
   - 点击"记一笔"
   - 应该正常显示页面

### 方法3：查看Console日志

1. **打开开发者工具**
   - 按 F12
   - 切换到 Console 标签

2. **刷新页面并点击"记一笔"**
   - 查看日志输出

3. **预期日志**
   ```
   AddTransaction onMounted开始
   当前categories数量: 0
   Token: eyJhbGciOiJIUzI1NiIs...
   开始获取分类...
   分类获取成功: [...]
   设置pageLoading = false
   ```

4. **如果Token过期，会看到**
   ```
   AddTransaction onMounted开始
   当前categories数量: 0
   Token: null (或过期的token)
   开始获取分类...
   加载分类失败: Error: 请先登录
   设置pageLoading = false
   (然后跳转到登录页)
   ```

---

## 🚀 快速解决方案

### 如果您现在就遇到这个问题：

```bash
# 1. 打开浏览器Console (F12)

# 2. 执行以下命令清除数据
localStorage.clear()

# 3. 刷新页面
location.reload()

# 4. 重新登录
# 访问 http://localhost:5173/#/login
```

---

## 🔍 技术细节

### Token过期处理流程

```
用户操作 → 前端请求
           ↓
      携带Token请求API
           ↓
      后端验证Token
           ↓
   Token无效(code: 2001/2002/2003)
           ↓
      响应拦截器捕获
           ↓
      1. 显示Toast提示
      2. 清除localStorage
      3. 1.5秒后跳转登录页
```

### 为什么需要setTimeout?

```javascript
setTimeout(() => {
  window.location.href = '/#/login'
}, 1500)
```

- 给用户1.5秒时间看到Toast提示
- 避免突然跳转造成困惑
- 提供更好的用户体验

---

## 📝 后续优化建议

### 短期优化
- [ ] 在登录时保存过期时间
- [ ] 定时检查Token是否即将过期
- [ ] 提前刷新Token

### 长期优化
- [ ] 实现Token自动续期
- [ ] 添加离线模式
- [ ] 优化加载状态UI（避免遮挡Toast）

---

## ❓ 常见问题

**Q1: 为什么一直显示"加载中..."？**

A: Token已过期，API返回未登录错误。已修复：现在会显示Toast并自动跳转登录页。

**Q2: 如何确认Token是否有效？**

A: 
1. 访问 http://localhost:5173/diagnose.html
2. 点击"测试分类API"
3. 查看结果

**Q3: 清除数据后还是有问题？**

A:
1. 确认后端服务运行：`curl http://localhost:8080/api/v1/health`
2. 确认前端服务运行：`curl http://localhost:5173`
3. 查看浏览器Console是否有其他错误

**Q4: 如何避免这个问题？**

A: 
- 不要长时间挂着页面不刷新
- 如果长时间未操作，建议重新登录
- 后续版本会添加Token自动刷新功能

---

## 📞 需要帮助？

如果问题仍未解决，请提供：

1. **浏览器Console截图**
2. **诊断页面的测试结果**
3. **问题复现步骤**

---

**修复完成时间：** 2025-10-14  
**修复版本：** v1.0.2  
**相关文件：**
- `web/src/utils/request.js` - 响应拦截器
- `web/src/views/AddTransaction.vue` - 调试日志
- `web/diagnose.html` - 诊断工具

