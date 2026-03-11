<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message, Modal } from 'ant-design-vue'
import { useCartStore } from '@/stores/cart'

const router = useRouter()
const cartStore = useCartStore()
const updatingId = ref<number | null>(null)

async function loadCart() {
  try {
    await cartStore.loadCart()
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载购物车失败')
  }
}

async function changeQuantity(id: number, quantity: number) {
  if (!quantity || quantity < 1) return
  updatingId.value = id
  try {
    await cartStore.changeQuantity(id, quantity)
  } catch (error) {
    message.error(error instanceof Error ? error.message : '更新数量失败')
  } finally {
    updatingId.value = null
  }
}

function removeItem(id: number) {
  Modal.confirm({
    title: '确认删除该商品吗？',
    async onOk() {
      await cartStore.remove(id)
      message.success('已从购物车移除')
    }
  })
}

function toCheckout() {
  if (!cartStore.items.length) {
    message.warning('购物车为空')
    return
  }
  router.push('/checkout')
}

onMounted(loadCart)
</script>

<template>
  <div class="page-container cart-page">
    <div class="header">
      <h1 class="section-title">购物车</h1>
      <p class="section-subtitle">核对商品后可直接去结算。</p>
    </div>

    <div class="cart-layout">
      <div class="panel-card list-panel">
        <a-table
          :data-source="cartStore.items"
          :pagination="false"
          :row-key="(record) => record.id"
          :loading="cartStore.loading"
          :scroll="{ x: 720 }"
        >
          <a-table-column title="图书" data-index="book_title" key="book_title" />
          <a-table-column title="单价" key="price" width="120">
            <template #default="{ record }">¥ {{ Number(record.price).toFixed(2) }}</template>
          </a-table-column>
          <a-table-column title="数量" key="quantity" width="160">
            <template #default="{ record }">
              <a-input-number
                :value="record.quantity"
                :min="1"
                :disabled="updatingId === record.id"
                @change="(value) => changeQuantity(record.id, Number(value))"
              />
            </template>
          </a-table-column>
          <a-table-column title="小计" key="subtotal" width="140">
            <template #default="{ record }">¥ {{ (record.price * record.quantity).toFixed(2) }}</template>
          </a-table-column>
          <a-table-column title="操作" key="action" width="100">
            <template #default="{ record }">
              <a-button type="link" danger @click="removeItem(record.id)">删除</a-button>
            </template>
          </a-table-column>
        </a-table>
      </div>

      <div class="panel-card summary">
        <h3>订单汇总</h3>
        <div class="line">
          <span>商品数量</span>
          <strong>{{ cartStore.totalCount }}</strong>
        </div>
        <div class="line total">
          <span>总金额</span>
          <strong>¥ {{ cartStore.totalPrice.toFixed(2) }}</strong>
        </div>
        <a-button type="primary" block size="large" @click="toCheckout">去结算</a-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cart-page {
  display: grid;
  gap: 14px;
}

.header {
  margin-bottom: 4px;
}

.cart-layout {
  display: grid;
  grid-template-columns: 1fr 300px;
  gap: 14px;
}

.list-panel,
.summary {
  padding: 14px;
}

.summary h3 {
  margin: 0 0 16px;
}

.line {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12px;
  color: #475569;
}

.line.total {
  font-size: 18px;
  color: #0f172a;
}

@media (max-width: 900px) {
  .cart-layout {
    grid-template-columns: 1fr;
  }
}
</style>
