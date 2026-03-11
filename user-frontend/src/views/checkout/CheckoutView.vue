<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchAddresses } from '@/api/address'
import { createOrder } from '@/api/order'
import { useCartStore } from '@/stores/cart'
import type { Address } from '@/types'

const router = useRouter()
const cartStore = useCartStore()

const loading = ref(false)
const addresses = ref<Address[]>([])
const selectedAddressId = ref<number | null>(null)
const remark = ref('')
const submitting = ref(false)

const totalPrice = computed(() => cartStore.totalPrice)
const totalCount = computed(() => cartStore.totalCount)

async function loadData() {
  loading.value = true
  try {
    await cartStore.loadCart()
    addresses.value = await fetchAddresses()
    const defaultAddress = addresses.value.find((item) => item.is_default)
    selectedAddressId.value = defaultAddress?.id ?? addresses.value[0]?.id ?? null
  } finally {
    loading.value = false
  }
}

async function submitOrder() {
  if (!selectedAddressId.value) {
    message.warning('请先选择收货地址')
    return
  }
  if (!cartStore.items.length) {
    message.warning('购物车为空，无法结算')
    return
  }
  if (submitting.value) return  // 防止重复点击
  submitting.value = true
  try {
    const order = await createOrder({
      address_id: selectedAddressId.value,
      remark: remark.value
    })
    await cartStore.loadCart()
    message.success('订单创建成功')
    router.replace(`/orders/${order.id}`)
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  try {
    await loadData()
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载结算页失败')
  }
})
</script>

<template>
  <div class="page-container checkout-page">
    <div>
      <h1 class="section-title">结算</h1>
      <p class="section-subtitle">确认地址与订单信息后提交。</p>
    </div>

    <a-spin :spinning="loading">
      <div class="checkout-grid">
        <div class="left">
          <div class="panel-card section">
            <h3>选择收货地址</h3>
            <a-alert
              v-if="!addresses.length"
              type="warning"
              show-icon
              message="当前没有可用地址"
              description="请先到个人中心添加收货地址，然后再下单。"
            />
            <a-radio-group v-else v-model:value="selectedAddressId" class="address-list">
              <a-radio
                v-for="item in addresses"
                :key="item.id"
                :value="item.id"
                class="address-item"
              >
                <div>
                  <strong>{{ item.name }} {{ item.phone }}</strong>
                  <p>{{ item.province }}{{ item.city }}{{ item.district }}{{ item.detail }}</p>
                </div>
              </a-radio>
            </a-radio-group>
            <a-button type="link" @click="router.push('/profile')">去个人中心管理地址</a-button>
          </div>

          <div class="panel-card section">
            <h3>订单备注</h3>
            <a-textarea v-model:value="remark" :rows="4" placeholder="选填：可输入发票、送货时间等信息" />
          </div>
        </div>

        <div class="panel-card summary">
          <h3>订单汇总</h3>
          <div class="line">
            <span>商品数量</span>
            <strong>{{ totalCount }}</strong>
          </div>
          <div class="line total">
            <span>应付金额</span>
            <strong>¥ {{ totalPrice.toFixed(2) }}</strong>
          </div>
          <a-button type="primary" block size="large" :loading="submitting" :disabled="!addresses.length || submitting" @click="submitOrder">提交订单</a-button>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<style scoped>
.checkout-page {
  display: grid;
  gap: 14px;
}

.checkout-grid {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 14px;
}

.left {
  display: grid;
  gap: 14px;
}

.section,
.summary {
  padding: 16px;
}

.section h3,
.summary h3 {
  margin: 0 0 14px;
}

.address-list {
  display: grid;
  gap: 8px;
}

.address-item {
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  padding: 10px 12px;
  margin-right: 0;
}

.address-item p {
  margin: 6px 0 0;
  color: #475569;
}

.line {
  display: flex;
  justify-content: space-between;
  margin-bottom: 10px;
}

.line.total {
  margin: 14px 0 18px;
  font-size: 20px;
}

@media (max-width: 900px) {
  .checkout-grid {
    grid-template-columns: 1fr;
  }
}
</style>
