import { createRouter, createWebHistory } from 'vue-router'
import { useUserAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/auth',
      name: 'user-auth',
      component: () => import('@/views/auth/AuthView.vue'),
      meta: { guestOnly: true }
    },
    {
      path: '/',
      component: () => import('@/layouts/UserLayout.vue'),
      children: [
        {
          path: '',
          name: 'user-home',
          component: () => import('@/views/home/HomeView.vue')
        },
        {
          path: 'book/:id',
          name: 'user-book-detail',
          component: () => import('@/views/book/BookDetailView.vue')
        },
        {
          path: 'cart',
          name: 'user-cart',
          component: () => import('@/views/cart/CartView.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'checkout',
          name: 'user-checkout',
          component: () => import('@/views/checkout/CheckoutView.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'orders',
          name: 'user-orders',
          component: () => import('@/views/orders/OrderListView.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'orders/:id',
          name: 'user-order-detail',
          component: () => import('@/views/orders/OrderDetailView.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: 'profile',
          name: 'user-profile',
          component: () => import('@/views/profile/ProfileView.vue'),
          meta: { requiresAuth: true }
        }
      ]
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/'
    }
  ]
})

router.beforeEach(async (to) => {
  const authStore = useUserAuthStore()

  if (to.meta.requiresAuth && !authStore.isLoggedIn) {
    return { path: '/auth', query: { redirect: to.fullPath } }
  }

  if (to.meta.guestOnly && authStore.isLoggedIn) {
    return '/'
  }

  if (authStore.isLoggedIn && !authStore.user) {
    try {
      await authStore.refreshMe()
    } catch {
      authStore.clear()
      return '/auth'
    }
  }

  return true
})

export default router
