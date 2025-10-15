import { createRouter, createWebHashHistory } from 'vue-router'
import { useUserStore } from '@/store'

// 路由配置
const routes = [
  {
    path: '/',
    redirect: '/index'
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/index',
    name: 'Index',
    component: () => import('@/views/Index.vue'),
    meta: { requiresAuth: true, keepAlive: true }
  },
  {
    path: '/add',
    name: 'AddTransaction',
    component: () => import('@/views/AddTransaction.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/bill',
    name: 'Bill',
    component: () => import('@/views/Bill.vue'),
    meta: { requiresAuth: true, keepAlive: true }
  },
  {
    path: '/mine',
    name: 'Mine',
    component: () => import('@/views/Mine.vue'),
    meta: { requiresAuth: true }
  },
      {
        path: '/analytics',
        name: 'Analytics',
        component: () => import('@/views/Analytics.vue'),
        meta: { requiresAuth: true, keepAlive: true }
      },
      {
        path: '/budget',
        name: 'Budget',
        component: () => import('@/views/Budget.vue'),
        meta: { requiresAuth: true, keepAlive: true }
      },
      {
        path: '/family-info',
        name: 'FamilyInfo',
        component: () => import('@/views/FamilyInfo.vue'),
        meta: { requiresAuth: true }
      },
      {
        path: '/family-list',
        name: 'FamilyList',
        component: () => import('@/views/FamilyList.vue'),
        meta: { requiresAuth: true }
      },
      {
        path: '/join-family',
        name: 'JoinFamily',
        component: () => import('@/views/JoinFamily.vue'),
        meta: { requiresAuth: true }
      }
]

// 创建路由实例
const router = createRouter({
  history: createWebHashHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  
  // 需要登录的页面
  if (to.meta.requiresAuth && !userStore.isLogin) {
    next('/login')
  } else if (to.path === '/login' && userStore.isLogin) {
    // 已登录用户访问登录页，跳转到首页
    next('/index')
  } else {
    next()
  }
})

export default router

