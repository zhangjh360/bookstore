<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  DataAnalysis,
  Document,
  List,
  Management,
  Notebook,
  Operation,
  User,
  Fold,
  Expand
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const menuCollapsed = ref(false)
const isMobile = ref(false)
const showMobileMenu = ref(false)

const pageTitle = computed(() => (route.meta.title as string) ?? '管理后台')

const menus = computed(() => {
  const base = [
    { key: '/dashboard', label: '仪表盘', icon: DataAnalysis },
    { key: '/books', label: '图书管理', icon: Notebook },
    { key: '/categories', label: '分类管理', icon: List },
    { key: '/orders', label: '订单管理', icon: Operation },
    { key: '/users', label: '用户管理', icon: User }
  ]
  if (authStore.isSuperAdmin) {
    base.push({ key: '/audit-logs', label: '审计日志', icon: Document })
  }
  return base
})

function updateScreen() {
  isMobile.value = window.innerWidth < 992
  if (isMobile.value) {
    menuCollapsed.value = false
  }
}

function onNavigate(path: string) {
  router.push(path)
  showMobileMenu.value = false
}

function handleLogout() {
  authStore.clearAuth()
  router.replace('/login')
}

onMounted(() => {
  updateScreen()
  window.addEventListener('resize', updateScreen)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateScreen)
})
</script>

<template>
  <div class="admin-shell">
    <el-drawer
      v-model="showMobileMenu"
      :with-header="false"
      size="240px"
      class="mobile-menu"
      :close-on-click-modal="true"
    >
      <div class="brand">Bookstore Admin</div>
      <el-menu :default-active="route.path" @select="onNavigate">
        <el-menu-item v-for="item in menus" :key="item.key" :index="item.key">
          <el-icon><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
        </el-menu-item>
      </el-menu>
    </el-drawer>

    <el-container>
      <el-aside v-if="!isMobile" class="sidebar" :width="menuCollapsed ? '72px' : '240px'">
        <div class="brand" :class="{ collapsed: menuCollapsed }">
          <el-icon size="20"><Management /></el-icon>
          <span v-if="!menuCollapsed">Bookstore Admin</span>
        </div>
        <el-menu :default-active="route.path" :collapse="menuCollapsed" @select="onNavigate">
          <el-menu-item v-for="item in menus" :key="item.key" :index="item.key">
            <el-icon><component :is="item.icon" /></el-icon>
            <template #title>{{ item.label }}</template>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <el-container>
        <el-header class="header">
          <div class="header-left">
            <el-button
              v-if="!isMobile"
              :icon="menuCollapsed ? Expand : Fold"
              circle
              @click="menuCollapsed = !menuCollapsed"
            />
            <el-button v-else :icon="Fold" circle @click="showMobileMenu = true" />
            <div>
              <h1>{{ pageTitle }}</h1>
              <p>图书商城管理系统</p>
            </div>
          </div>

          <div class="header-right">
            <el-tag type="success">{{ authStore.user?.role ?? 'admin' }}</el-tag>
            <el-dropdown>
              <span class="user-name">
                <el-icon><User /></el-icon>
                {{ authStore.user?.username }}
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="router.push('/dashboard')">返回首页</el-dropdown-item>
                  <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <el-main class="content">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<style scoped>
.admin-shell {
  min-height: 100vh;
}

.sidebar {
  min-height: 100vh;
  border-right: 1px solid #e2e8f0;
  background: linear-gradient(180deg, #0f172a 0%, #1e293b 100%);
}

.sidebar :deep(.el-menu) {
  border-right: none;
  background: transparent;
}

.sidebar :deep(.el-menu-item) {
  color: #cbd5e1;
}

.sidebar :deep(.el-menu-item.is-active) {
  color: #f8fafc;
  background: rgba(59, 130, 246, 0.28);
}

.sidebar :deep(.el-menu-item:hover) {
  color: #fff;
  background: rgba(148, 163, 184, 0.18);
}

.brand {
  height: 62px;
  padding: 0 18px;
  display: flex;
  align-items: center;
  gap: 8px;
  color: #fff;
  font-weight: 700;
  letter-spacing: 0.2px;
}

.brand.collapsed {
  justify-content: center;
  padding: 0;
}

.mobile-menu .brand {
  color: #0f172a;
}

.header {
  height: auto;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 14px 20px;
  border-bottom: 1px solid #e2e8f0;
  background: rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(6px);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-left h1 {
  margin: 0;
  font-size: 20px;
  color: #0f172a;
}

.header-left p {
  margin: 2px 0 0;
  font-size: 12px;
  color: #64748b;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.user-name {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #1e293b;
  font-weight: 600;
  cursor: pointer;
}

.content {
  padding: 20px;
}

@media (max-width: 991px) {
  .header {
    padding: 10px 14px;
  }

  .header-left h1 {
    font-size: 18px;
  }

  .content {
    padding: 14px;
  }
}
</style>
