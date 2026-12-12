import { createRouter, createWebHistory } from 'vue-router'


const routes = [
  {
    path: '/',
    name: 'login',
    component: () => import(/* webpackChunkName: "login" */ '../views/Login.vue')
  },
  {
    path: '/admin',
    name: 'admin',
    component: () => import(/* webpackChunkName: "admin" */ '../views/Admin.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/tenant',
    name: 'tenant',
    component: () => import(/* webpackChunkName: "tenant" */ '../views/Tenant.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/landlord',
    name: 'landlord',
    component: () => import(/* webpackChunkName: "landlord" */ '../views/Landlord.vue'),
    meta: { requiresAuth: true }
  },
]

const router = createRouter({
  history: createWebHistory(process.env.BASE_URL),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 检查路由是否需要登录
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)
  
  // 检查用户是否已登录
  const userInfo = localStorage.getItem('userInfo')
  const isLoggedIn = !!userInfo
  
  if (requiresAuth && !isLoggedIn) {
    // 未登录，重定向到登录页
    next('/')
  } else if (to.path === '/' && isLoggedIn) {
    // 已登录，访问登录页时重定向到相应的主页
    try {
      const user = JSON.parse(userInfo)
      switch (user.role) {
        case 'admin':
          next('/admin')
          break
        case 'tenant':
          next('/tenant')
          break
        case 'landlord':
          next('/landlord')
          break
        default:
          next()
      }
    } catch (error) {
      // 解析用户信息失败，重定向到登录页
      localStorage.removeItem('userInfo')
      next('/')
    }
  } else {
    // 其他情况，正常导航
    next()
  }
})

export default router
