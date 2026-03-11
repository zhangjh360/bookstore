<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { cancelOrder, fetchAdminOrders, shipOrder } from '@/api/order'
import type { Order, Pagination } from '@/types'

const loading = ref(false)
const list = ref<Order[]>([])

const query = reactive({
  status: '',
  page: 1,
  page_size: 10
})

const pagination = ref<Pagination>({
  page: 1,
  page_size: 10,
  total: 0,
  total_page: 1
})

const statusOptions = [
  { label: '全部', value: '' },
  { label: '待付款', value: 'pending' },
  { label: '待发货', value: 'paid' },
  { label: '已发货', value: 'shipped' },
  { label: '已完成', value: 'completed' },
  { label: '已取消', value: 'cancelled' }
]

const statusTagMap: Record<string, 'warning' | 'primary' | 'success' | 'info' | 'danger'> = {
  pending: 'warning',
  paid: 'primary',
  shipped: 'success',
  completed: 'info',
  cancelled: 'danger'
}

const statusLabelMap: Record<string, string> = {
  pending: '待付款',
  paid: '待发货',
  shipped: '已发货',
  completed: '已完成',
  cancelled: '已取消'
}

async function loadOrders() {
  loading.value = true
  try {
    const { data, pagination: pager } = await fetchAdminOrders(query)
    list.value = data
    pagination.value = pager
  } finally {
    loading.value = false
  }
}

async function onSearch() {
  query.page = 1
  await loadOrders()
}

async function onShip(order: Order) {
  await ElMessageBox.confirm(`确认将订单 ${order.order_no} 标记为已发货吗？`, '发货确认', {
    type: 'info'
  })
  await shipOrder(order.id)
  ElMessage.success('订单已发货')
  await loadOrders()
}

async function onCancel(order: Order) {
  await ElMessageBox.confirm(`确认取消订单 ${order.order_no} 吗？`, '取消确认', {
    type: 'warning'
  })
  await cancelOrder(order.id)
  ElMessage.success('订单已取消')
  await loadOrders()
}

function canShip(order: Order) {
  return order.status === 'paid'
}

function canCancel(order: Order) {
  return order.status === 'pending' || order.status === 'paid'
}

onMounted(async () => {
  try {
    await loadOrders()
  } catch (error) {
    const message = error instanceof Error ? error.message : '加载订单失败'
    ElMessage.error(message)
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">订单管理</h2>
        <p class="page-subtitle">查看订单全量信息，支持发货和取消操作。</p>
      </div>
    </div>

    <el-card class="page-card">
      <el-form inline>
        <el-form-item>
          <el-select v-model="query.status" style="width: 180px">
            <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSearch">筛选</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="list" border v-loading="loading">
        <el-table-column type="expand">
          <template #default="{ row }">
            <el-table :data="row.order_items || row.items || []" size="small" border>
              <el-table-column prop="book_title" label="图书" min-width="180" />
              <el-table-column prop="price" label="单价" width="100">
                <template #default="{ row: item }">¥ {{ Number(item.price).toFixed(2) }}</template>
              </el-table-column>
              <el-table-column prop="quantity" label="数量" width="90" />
              <el-table-column prop="subtotal" label="小计" width="120">
                <template #default="{ row: item }">¥ {{ Number(item.subtotal || item.price * item.quantity).toFixed(2) }}</template>
              </el-table-column>
            </el-table>
          </template>
        </el-table-column>
        <el-table-column prop="order_no" label="订单号" min-width="200" />
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="statusTagMap[row.status] || 'info'">{{ statusLabelMap[row.status] || row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="金额" width="110">
          <template #default="{ row }">¥ {{ Number(row.total_amount).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="receiver_name" label="收件人" width="110" />
        <el-table-column prop="receiver_phone" label="手机号" width="130" />
        <el-table-column prop="created_at" label="创建时间" width="170" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!canShip(row)" @click="onShip(row)">发货</el-button>
            <el-button link type="danger" :disabled="!canCancel(row)" @click="onCancel(row)">取消</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pager">
        <el-pagination
          v-model:current-page="query.page"
          v-model:page-size="query.page_size"
          background
          layout="total, sizes, prev, pager, next"
          :page-sizes="[10, 20, 50]"
          :total="pagination.total"
          @change="loadOrders"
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
