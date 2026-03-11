<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { fetchBooks } from '@/api/book'
import { fetchCategories } from '@/api/category'
import { fetchAdminOrders } from '@/api/order'
import { fetchUsers } from '@/api/admin'
import type { Order } from '@/types'

const loading = ref(false)
const bookTotal = ref(0)
const categoryTotal = ref(0)
const userTotal = ref<number | null>(null)
const orderTotal = ref(0)
const orderList = ref<Order[]>([])

const salesTotal = computed(() => orderList.value.reduce((sum, item) => sum + Number(item.total_amount || 0), 0))

const statusCards = computed(() => {
  const statuses: Array<{ key: string; label: string; color: string }> = [
    { key: 'pending', label: '待付款', color: '#f59e0b' },
    { key: 'paid', label: '待发货', color: '#2563eb' },
    { key: 'shipped', label: '已发货', color: '#10b981' },
    { key: 'cancelled', label: '已取消', color: '#ef4444' }
  ]

  return statuses.map((item) => ({
    ...item,
    count: orderList.value.filter((order) => order.status === item.key).length
  }))
})

async function loadDashboard() {
  loading.value = true
  try {
    const [bookRes, categoryRes, orderRes] = await Promise.all([
      fetchBooks({ page: 1, page_size: 1 }),
      fetchCategories(),
      fetchAdminOrders({ page: 1, page_size: 200 })
    ])

    bookTotal.value = bookRes.pagination.total
    categoryTotal.value = categoryRes.length
    orderTotal.value = orderRes.pagination.total
    orderList.value = orderRes.data

    try {
      const usersRes = await fetchUsers({ page: 1, page_size: 1 })
      userTotal.value = usersRes.pagination.total
    } catch {
      userTotal.value = null
    }
  } catch (error) {
    const msg = error instanceof Error ? error.message : '加载仪表盘失败'
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}

onMounted(loadDashboard)
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">仪表盘</h2>
        <p class="page-subtitle">核心经营指标、订单状态和系统总览。</p>
      </div>
      <el-button :loading="loading" type="primary" @click="loadDashboard">刷新</el-button>
    </div>

    <el-skeleton :loading="loading" animated>
      <template #template>
        <el-row :gutter="16">
          <el-col v-for="n in 4" :key="n" :span="6"><el-skeleton-item variant="rect" style="height: 110px" /></el-col>
        </el-row>
      </template>
      <template #default>
        <el-row :gutter="16" class="stat-grid">
          <el-col :xs="24" :sm="12" :lg="6">
            <div class="stat-card page-card">
              <p>图书总数</p>
              <h3>{{ bookTotal }}</h3>
            </div>
          </el-col>
          <el-col :xs="24" :sm="12" :lg="6">
            <div class="stat-card page-card">
              <p>分类数量</p>
              <h3>{{ categoryTotal }}</h3>
            </div>
          </el-col>
          <el-col :xs="24" :sm="12" :lg="6">
            <div class="stat-card page-card">
              <p>订单总量</p>
              <h3>{{ orderTotal }}</h3>
            </div>
          </el-col>
          <el-col :xs="24" :sm="12" :lg="6">
            <div class="stat-card page-card">
              <p>用户总量</p>
              <h3>{{ userTotal ?? '接口未提供' }}</h3>
            </div>
          </el-col>
        </el-row>

        <el-row :gutter="16">
          <el-col :xs="24" :lg="14">
            <div class="page-card panel">
              <div class="panel-title">
                <h4>订单状态分布</h4>
                <span>共 {{ orderTotal }} 笔订单</span>
              </div>
              <div class="status-list">
                <div v-for="item in statusCards" :key="item.key" class="status-row">
                  <div class="label-wrap">
                    <span class="dot" :style="{ background: item.color }" />
                    <span>{{ item.label }}</span>
                  </div>
                  <strong>{{ item.count }}</strong>
                </div>
              </div>
            </div>
          </el-col>

          <el-col :xs="24" :lg="10">
            <div class="page-card panel revenue">
              <div class="panel-title">
                <h4>累计销售额</h4>
                <span>已统计当前分页订单</span>
              </div>
              <div class="revenue-num">¥ {{ salesTotal.toFixed(2) }}</div>
              <el-progress
                :percentage="Math.min(100, Math.round((salesTotal / 50000) * 100))"
                :stroke-width="14"
                status="success"
              />
            </div>
          </el-col>
        </el-row>
      </template>
    </el-skeleton>
  </div>
</template>

<style scoped>
.stat-grid {
  margin-bottom: 16px;
}

.stat-card {
  padding: 18px;
}

.stat-card p {
  margin: 0;
  color: #64748b;
  font-size: 13px;
}

.stat-card h3 {
  margin: 10px 0 0;
  font-size: 30px;
  color: #0f172a;
}

.panel {
  padding: 18px;
  min-height: 260px;
}

.panel-title {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 16px;
}

.panel-title h4 {
  margin: 0;
  font-size: 18px;
}

.panel-title span {
  color: #64748b;
  font-size: 12px;
}

.status-list {
  display: grid;
  gap: 12px;
}

.status-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  border-radius: 10px;
  background: #f8fafc;
}

.label-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.revenue {
  display: flex;
  flex-direction: column;
}

.revenue-num {
  margin: 20px 0 18px;
  font-size: 34px;
  font-weight: 700;
  color: #0f172a;
}

@media (max-width: 900px) {
  .panel {
    min-height: auto;
    margin-bottom: 12px;
  }
}
</style>
