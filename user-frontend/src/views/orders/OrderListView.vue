<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchOrders, payOrder } from '@/api/order'
import type { Order, Pagination } from '@/types'

const router = useRouter()
const loading = ref(false)
const orders = ref<Order[]>([])
const payLoadingId = ref<number | null>(null)

const query = reactive({
  status: '',
  page: 1,
  page_size: 10
})

const pagination = ref<Pagination>({ page: 1, page_size: 10, total: 0, total_page: 1 })

const statusOptions = [
  { label: '全部', value: '' },
  { label: '待付款', value: 'pending' },
  { label: '待发货', value: 'paid' },
  { label: '已发货', value: 'shipped' },
  { label: '已完成', value: 'completed' },
  { label: '已取消', value: 'cancelled' }
]

const statusTextMap: Record<string, string> = {
  pending: '待付款',
  paid: '待发货',
  shipped: '已发货',
  completed: '已完成',
  cancelled: '已取消'
}

const statusColorMap: Record<string, string> = {
  pending: 'orange',
  paid: 'blue',
  shipped: 'green',
  completed: 'default',
  cancelled: 'red'
}

async function loadOrders() {
  loading.value = true
  try {
    const { data, pagination: pager } = await fetchOrders(query)
    orders.value = data
    pagination.value = pager
  } finally {
    loading.value = false
  }
}

async function onSearch() {
  query.page = 1
  await loadOrders()
}

async function handlePay(order: Order) {
  payLoadingId.value = order.id
  try {
    await payOrder(order.id, { payment_method: 'mock' })
    message.success('支付成功')
    await loadOrders()
  } finally {
    payLoadingId.value = null
  }
}

function goDetail(orderId: number) {
  router.push(`/orders/${orderId}`)
}

onMounted(async () => {
  try {
    await loadOrders()
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载订单失败')
  }
})
</script>

<template>
  <div class="page-container order-page">
    <div class="top">
      <h1 class="section-title">我的订单</h1>
      <p class="section-subtitle">查看订单状态并可对待支付订单进行支付。</p>
    </div>

    <div class="panel-card block">
      <a-space wrap>
        <a-select v-model:value="query.status" style="width: 180px" @change="onSearch">
          <a-select-option v-for="item in statusOptions" :key="item.value" :value="item.value">{{ item.label }}</a-select-option>
        </a-select>
      </a-space>

      <a-table
        class="table"
        :data-source="orders"
        :loading="loading"
        :pagination="false"
        :row-key="(record) => record.id"
        :scroll="{ x: 900 }"
      >
        <a-table-column title="订单号" data-index="order_no" key="order_no" width="220" />
        <a-table-column title="下单时间" data-index="created_at" key="created_at" width="170" />
        <a-table-column title="金额" key="total_amount" width="120">
          <template #default="{ record }">¥ {{ Number(record.total_amount).toFixed(2) }}</template>
        </a-table-column>
        <a-table-column title="状态" key="status" width="120">
          <template #default="{ record }">
            <a-tag :color="statusColorMap[record.status]">{{ statusTextMap[record.status] }}</a-tag>
          </template>
        </a-table-column>
        <a-table-column title="操作" key="action" width="190">
          <template #default="{ record }">
            <a-button type="link" @click="goDetail(record.id)">详情</a-button>
            <a-button
              v-if="record.status === 'pending'"
              type="link"
              :loading="payLoadingId === record.id"
              @click="handlePay(record)"
            >
              立即支付
            </a-button>
          </template>
        </a-table-column>
      </a-table>

      <div class="pager">
        <a-pagination
          v-model:current="query.page"
          v-model:pageSize="query.page_size"
          :total="pagination.total"
          show-size-changer
          :page-size-options="['10', '20', '50']"
          @change="loadOrders"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.order-page {
  display: grid;
  gap: 14px;
}

.block {
  padding: 14px;
}

.table {
  margin-top: 12px;
}

.pager {
  margin-top: 14px;
  display: flex;
  justify-content: flex-end;
}
</style>
