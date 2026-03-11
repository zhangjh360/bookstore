<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchOrderDetail, payOrder } from '@/api/order'
import type { Order } from '@/types'

const route = useRoute()
const loading = ref(false)
const payLoading = ref(false)
const order = ref<Order | null>(null)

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

async function loadOrder() {
  const id = Number(route.params.id)
  if (!id) return
  loading.value = true
  try {
    order.value = await fetchOrderDetail(id)
  } finally {
    loading.value = false
  }
}

async function handlePay() {
  if (!order.value) return
  payLoading.value = true
  try {
    await payOrder(order.value.id, { payment_method: 'mock' })
    message.success('支付成功')
    await loadOrder()
  } finally {
    payLoading.value = false
  }
}

onMounted(async () => {
  try {
    await loadOrder()
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载订单详情失败')
  }
})
</script>

<template>
  <div class="page-container">
    <a-spin :spinning="loading">
      <div v-if="order" class="panel-card detail">
        <div class="head">
          <div>
            <h1>订单详情</h1>
            <p>订单号：{{ order.order_no }}</p>
          </div>
          <div>
            <a-tag :color="statusColorMap[order.status]">{{ statusTextMap[order.status] }}</a-tag>
            <a-button v-if="order.status === 'pending'" type="primary" :loading="payLoading" @click="handlePay">立即支付</a-button>
          </div>
        </div>

        <a-descriptions bordered :column="1" class="desc">
          <a-descriptions-item label="下单时间">{{ order.created_at }}</a-descriptions-item>
          <a-descriptions-item label="收件人">{{ order.receiver_name || '-' }}</a-descriptions-item>
          <a-descriptions-item label="联系方式">{{ order.receiver_phone || '-' }}</a-descriptions-item>
          <a-descriptions-item label="收货地址">{{ order.address || '-' }}</a-descriptions-item>
          <a-descriptions-item label="备注">{{ order.remark || '-' }}</a-descriptions-item>
        </a-descriptions>

        <a-table :data-source="order.order_items || order.items || []" :pagination="false" :row-key="(record) => record.id" class="table">
          <a-table-column title="图书" data-index="book_title" key="book_title" />
          <a-table-column title="单价" key="price" width="120">
            <template #default="{ record }">¥ {{ Number(record.price).toFixed(2) }}</template>
          </a-table-column>
          <a-table-column title="数量" data-index="quantity" key="quantity" width="100" />
          <a-table-column title="小计" key="subtotal" width="120">
            <template #default="{ record }">¥ {{ Number(record.subtotal || record.price * record.quantity).toFixed(2) }}</template>
          </a-table-column>
        </a-table>

        <div class="total">合计：¥ {{ Number(order.total_amount).toFixed(2) }}</div>
      </div>
    </a-spin>
  </div>
</template>

<style scoped>
.detail {
  padding: 18px;
}

.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
}

.head h1 {
  margin: 0;
  font-size: 28px;
}

.head p {
  margin: 8px 0 0;
  color: #64748b;
}

.head > div:last-child {
  display: flex;
  align-items: center;
  gap: 8px;
}

.desc {
  margin-top: 16px;
}

.table {
  margin-top: 16px;
}

.total {
  margin-top: 12px;
  text-align: right;
  font-size: 24px;
  font-weight: 700;
}

@media (max-width: 768px) {
  .head {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
