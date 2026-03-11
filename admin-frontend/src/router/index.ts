import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'admin-login',
      component: () => import('@/views/auth/AdminLoginView.vue'),
      meta: { guestOnly: true }
    },
    {
      path: '/',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          redirect: '/dashboard'
        },
        {
          path: 'dashboard',
          name: 'admin-dashboard',
          component: () => import('@/views/dashboard/AdminDashboardView.vue'),
          meta: { title: '仪表盘', requiresAuth: true }
        },
        {
          path: 'books',
          name: 'admin-books',
          component: () => import('@/views/books/BookManagementView.vue'),
          meta: { title: '图书管理', requiresAuth: true }
        },
        {
          path: 'categories',
          name: 'admin-categories',
          component: () => import('@/views/categories/CategoryManagementView.vue'),
          meta: { title: '分类管理', requiresAuth: true }
        },
        {
          path: 'orders',
          name: 'admin-orders',
          component: () => import('@/views/orders/OrderManagementView.vue'),
          meta: { title: '订单管理', requiresAuth: true }
        },
        {
          path: 'users',
          name: 'admin-users',
          component: () => import('@/views/users/UserManagementView.vue'),
          meta: { title: '用户管理', requiresAuth: true }
        },
        {
          path: 'audit-logs',
          name: 'admin-audit-logs',
          component: () => import('@/views/audit/AuditLogView.vue'),
          meta: { title: '审计日志', requiresAuth: true, requiresSuperAdmin: true }
        }
      ]
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/dashboard'
    }
  ]
})

router.beforeEach(async (to) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (to.meta.guestOnly && authStore.isLoggedIn) {
    return '/dashboard'
  }

  if (authStore.isLoggedIn && !authStore.user) {
    try {
      await authStore.refreshMe()
    } catch {
      authStore.clearAuth()
      return '/login'
    }
  }

  if (to.meta.requiresSuperAdmin && !authStore.isSuperAdmin) {
    return '/dashboard'
  }

  return true
})

export default router
