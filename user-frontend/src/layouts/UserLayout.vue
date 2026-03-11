<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { BookOutlined, MenuOutlined, ShoppingCartOutlined, UserOutlined } from '@ant-design/icons-vue'
import { useUserAuthStore } from '@/stores/auth'
import { useCartStore } from '@/stores/cart'

const route = useRoute()
const router = useRouter()
const authStore = useUserAuthStore()
const cartStore = useCartStore()

const drawerVisible = ref(false)

const navs = computed(() => [
  { key: '/', label: '首页' },
  { key: '/orders', label: '我的订单', auth: true },
  { key: '/profile', label: '个人中心', auth: true }
])

const activeNav = computed(() => {
  if (route.path.startsWith('/orders')) return '/orders'
  if (route.path.startsWith('/profile')) return '/profile'
  return '/'
})

function toPath(path: string) {
  if ((path === '/orders' || path === '/profile') && !authStore.isLoggedIn) {
    router.push('/auth')
    return
  }
  drawerVisible.value = false
  router.push(path)
}

function toCart() {
  if (!authStore.isLoggedIn) {
    router.push('/auth')
    return
  }
  router.push('/cart')
}

function onLogout() {
  authStore.clear()
  cartStore.clearLocal()
  router.push('/')
}

onMounted(async () => {
  if (authStore.isLoggedIn) {
    try {
      await cartStore.loadCart()
    } catch {
      cartStore.clearLocal()
    }
  }
})

watch(
  () => authStore.isLoggedIn,
  async (loggedIn) => {
    if (loggedIn) {
      try {
        await cartStore.loadCart()
      } catch {
        cartStore.clearLocal()
      }
    } else {
      cartStore.clearLocal()
    }
  }
)
</script>

<template>
  <a-layout class="shell">
    <a-layout-header class="header">
      <div class="page-container header-inner">
        <div class="brand" @click="router.push('/')">
          <BookOutlined />
          <span>BOOKSTORE</span>
        </div>

        <div class="desktop-nav">
          <a-menu mode="horizontal" :selected-keys="[activeNav]">
            <a-menu-item v-for="item in navs" :key="item.key" @click="toPath(item.key)">
              {{ item.label }}
            </a-menu-item>
          </a-menu>
        </div>

        <div class="actions">
          <a-badge :count="cartStore.totalCount" :offset="[-4, 4]">
            <a-button shape="circle" @click="toCart">
              <template #icon><ShoppingCartOutlined /></template>
            </a-button>
          </a-badge>

          <template v-if="authStore.isLoggedIn">
            <a-dropdown>
              <a-button>
                <template #icon><UserOutlined /></template>
                {{ authStore.user?.username }}
              </a-button>
              <template #overlay>
                <a-menu>
                  <a-menu-item @click="toPath('/profile')">个人中心</a-menu-item>
                  <a-menu-item @click="toPath('/orders')">我的订单</a-menu-item>
                  <a-menu-item danger @click="onLogout">退出登录</a-menu-item>
                </a-menu>
              </template>
            </a-dropdown>
          </template>
          <a-button v-else type="primary" @click="router.push('/auth')">登录 / 注册</a-button>

          <a-button class="mobile-menu-btn" shape="circle" @click="drawerVisible = true">
            <template #icon><MenuOutlined /></template>
          </a-button>
        </div>
      </div>
    </a-layout-header>

    <a-drawer v-model:open="drawerVisible" placement="right" :width="240" title="菜单">
      <a-menu :selected-keys="[activeNav]">
        <a-menu-item v-for="item in navs" :key="item.key" @click="toPath(item.key)">{{ item.label }}</a-menu-item>
        <a-menu-item key="cart" @click="toCart">购物车</a-menu-item>
        <a-menu-item v-if="authStore.isLoggedIn" key="logout" danger @click="onLogout">退出登录</a-menu-item>
      </a-menu>
    </a-drawer>

    <a-layout-content class="content">
      <router-view />
    </a-layout-content>
  </a-layout>
</template>

<style scoped>
.shell {
  min-height: 100vh;
}

.header {
  position: sticky;
  top: 0;
  z-index: 40;
  height: 72px;
  padding: 0;
  background: rgba(255, 255, 255, 0.92);
  border-bottom: 1px solid #e2e8f0;
  backdrop-filter: blur(8px);
}

.header-inner {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.brand {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 800;
  color: #0f172a;
  cursor: pointer;
  letter-spacing: 0.6px;
}

.desktop-nav {
  flex: 1;
}

.desktop-nav :deep(.ant-menu) {
  border: none;
  background: transparent;
}

.actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.mobile-menu-btn {
  display: none;
}

.content {
  padding: 22px 0;
}

@media (max-width: 900px) {
  .desktop-nav {
    display: none;
  }

  .actions > .ant-dropdown-trigger,
  .actions > .ant-btn-primary {
    display: none;
  }

  .mobile-menu-btn {
    display: inline-flex;
  }
}
</style>
