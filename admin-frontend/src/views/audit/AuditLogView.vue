<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { fetchAuditLogs } from '@/api/admin'
import type { AuditLog, Pagination } from '@/types'

const loading = ref(false)
const list = ref<AuditLog[]>([])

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

async function loadLogs() {
  loading.value = true
  try {
    const { data, pagination: pager } = await fetchAuditLogs(query)
    list.value = data
    pagination.value = pager
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    await loadLogs()
  } catch (error) {
    const message = error instanceof Error ? error.message : '加载审计日志失败'
    ElMessage.error(message)
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">审计日志</h2>
        <p class="page-subtitle">仅超级管理员可见，追踪关键操作记录。</p>
      </div>
    </div>

    <el-card class="page-card">
      <el-table :data="list" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="90" />
        <el-table-column prop="username" label="操作人" width="120" />
        <el-table-column prop="action" label="动作" width="110" />
        <el-table-column prop="resource" label="资源" width="120" />
        <el-table-column prop="resource_id" label="资源ID" width="100" />
        <el-table-column prop="details" label="详情" min-width="220" show-overflow-tooltip />
        <el-table-column prop="ip_address" label="IP" width="130" />
        <el-table-column prop="created_at" label="时间" width="170" />
      </el-table>

      <div class="pager">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          background
          layout="total, sizes, prev, pager, next"
          :page-sizes="[10, 20, 50]"
          :total="pagination.total"
          @change="loadLogs"
        />
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.pager {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}
</style>
