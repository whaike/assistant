/**
 * Toast提示工具
 */

let toastInstance = null

export const showToast = (message, type = 'info', duration = 2000) => {
  // 移除已存在的toast
  if (toastInstance) {
    document.body.removeChild(toastInstance)
    toastInstance = null
  }
  
  // 创建toast元素
  const toast = document.createElement('div')
  toast.className = `app-toast app-toast--${type}`
  toast.textContent = message
  
  // 添加到body
  document.body.appendChild(toast)
  toastInstance = toast
  
  // 触发显示动画
  setTimeout(() => {
    toast.classList.add('app-toast--show')
  }, 10)
  
  // 自动移除
  setTimeout(() => {
    toast.classList.remove('app-toast--show')
    setTimeout(() => {
      if (toast.parentNode) {
        document.body.removeChild(toast)
      }
      toastInstance = null
    }, 300)
  }, duration)
}

// 添加全局样式
const style = document.createElement('style')
style.textContent = `
  .app-toast {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    background: rgba(0, 0, 0, 0.8);
    color: #ffffff;
    padding: 12px 24px;
    border-radius: 8px;
    font-size: 14px;
    z-index: 9999;
    opacity: 0;
    transition: opacity 0.3s;
    max-width: 80%;
    text-align: center;
  }
  
  .app-toast--show {
    opacity: 1;
  }
  
  .app-toast--success {
    background: rgba(7, 193, 96, 0.9);
  }
  
  .app-toast--error {
    background: rgba(255, 107, 107, 0.9);
  }
`
document.head.appendChild(style)

export default {
  showToast
}

