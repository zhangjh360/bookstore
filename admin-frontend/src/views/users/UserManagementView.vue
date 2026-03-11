<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { fetchUsers } from '@/api/admin'
import { useAuthStore } from '@/stores/auth'
import type { Pagination, User } from '@/types'

const authStore = useAuthStore()
const loading = ref(false)
const list = ref<User[]>([])
const unsupported = ref(false)

const query = reactive({
  page: 1,
  page_size: 10
})

const pagination = ref<Pagination>({
  page: 1,
  page_size: 10,
  total: 0,
  total_page: 1
})

async function loadUsers() {
  loading.value = true
  unsupported.value = false
  try {
    const { data, pagination: pager } = await fetchUsers(query)
    list.value = data
    pagination.value = pager
  } catch {
    unsupported.value = true
    list.value = authStore.user ? [authStore.user] : []
    pagination.value = {
      page: 1,
      page_size: query.page_size,
      total: list.value.length,
      total_page: 1
    }
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    await loadUsers()
  } catch (error) {
    const message = error instanceof Error ? error.message : '加载用户失败'
    ElMessage.error(message)
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">用户管理</h2>
        <p class="page-subtitle">仅查看用户信息，不提供编辑和删除操作。</p>
      </div>
    </div>

    <el-alert
      v-if="unsupported"
      title="当前后端未暴露 /admin/users 接口，页面已降级展示当前登录用户。"
      type="warning"
      show-icon
      class="alert"
    />

    <el-card class="page-card">
      <el-table :data="list" border v-loading="loading">
        <el-table-column prop="id" label="用户ID" width="90" />
        <el-table-column prop="username" label="用户名" min-width="160" />
        <el-table-column prop="email" label="邮箱" min-width="220" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column prop="role" label="角色" width="120" />
        <el-table-column prop="created_at" label="创建时间" width="170" />
      </el-table>

      <div class="pager" v-if="!unsupported">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          background
          layout="total, sizes, prev, pager, next"
          :page-sizes="[10, 20, 50]"
          :total="pagination.total"
          @change="loadUsers"
        />
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.alert {
  margin-bottom: 14px;
}

.pager {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
