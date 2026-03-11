<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { message, Modal, type FormInstance } from 'ant-design-vue'
import { createAddress, deleteAddress, fetchAddresses, updateAddress } from '@/api/address'
import type { Address } from '@/types'

const loading = ref(false)
const saving = ref(false)
const apiUnavailable = ref(false)
const addresses = ref<Address[]>([])

const modalOpen = ref(false)
const isEdit = ref(false)
const currentId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const form = reactive<Omit<Address, 'id'>>({
  name: '',
  phone: '',
  province: '',
  city: '',
  district: '',
  detail: '',
  is_default: false
})

const rules = {
  name: [{ required: true, message: '请输入收件人姓名' }],
  phone: [{ required: true, message: '请输入手机号' }],
  province: [{ required: true, message: '请输入省份' }],
  city: [{ required: true, message: '请输入城市' }],
  district: [{ required: true, message: '请输入区县' }],
  detail: [{ required: true, message: '请输入详细地址' }]
}

async function loadAddresses() {
  loading.value = true
  apiUnavailable.value = false
  try {
    addresses.value = await fetchAddresses()
  } catch {
    apiUnavailable.value = true
    addresses.value = []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.name = ''
  form.phone = ''
  form.province = ''
  form.city = ''
  form.district = ''
  form.detail = ''
  form.is_default = false
}

function openCreate() {
  isEdit.value = false
  currentId.value = null
  resetForm()
  modalOpen.value = true
}

function openEdit(address: Address) {
  isEdit.value = true
  currentId.value = address.id
  form.name = address.name
  form.phone = address.phone
  form.province = address.province
  form.city = address.city
  form.district = address.district
  form.detail = address.detail
  form.is_default = address.is_default
  modalOpen.value = true
}

async function handleSave() {
  await formRef.value?.validate()
  saving.value = true
  try {
    if (isEdit.value && currentId.value) {
      await updateAddress(currentId.value, form)
      message.success('地址已更新')
    } else {
      await createAddress(form)
      message.success('地址已新增')
    }
    modalOpen.value = false
    await loadAddresses()
  } catch {
    message.error('地址接口暂不可用，请确认后端是否已实现 /addresses')
  } finally {
    saving.value = false
  }
}

function handleDelete(id: number) {
  Modal.confirm({
    title: '确认删除该地址吗？',
    async onOk() {
      try {
        await deleteAddress(id)
        message.success('地址已删除')
        await loadAddresses()
      } catch {
        message.error('地址接口暂不可用，请确认后端是否已实现 /addresses')
      }
    }
  })
}

onMounted(async () => {
  await loadAddresses()
})
</script>

<template>
  <div class="page-container profile-page">
    <div class="header-row">
      <div>
        <h1 class="section-title">个人中心</h1>
        <p class="section-subtitle">管理收货地址，用于结算下单。</p>
      </div>
      <a-button type="primary" @click="openCreate">新增地址</a-button>
    </div>

    <a-alert
      v-if="apiUnavailable"
      type="warning"
      show-icon
      message="当前后端未暴露地址接口"
      description="请在后端新增 /api/addresses 路由后使用地址管理与结算功能。"
    />

    <a-spin :spinning="loading">
      <div class="address-grid">
        <a-card v-for="item in addresses" :key="item.id" class="panel-card">
          <template #title>
            {{ item.name }}
            <a-tag v-if="item.is_default" color="green">默认</a-tag>
          </template>
          <p>电话：{{ item.phone }}</p>
          <p>地址：{{ item.province }}{{ item.city }}{{ item.district }}{{ item.detail }}</p>
          <a-space>
            <a-button type="link" @click="openEdit(item)">编辑</a-button>
            <a-button type="link" danger @click="handleDelete(item.id)">删除</a-button>
          </a-space>
        </a-card>
      </div>
    </a-spin>

    <a-modal v-model:open="modalOpen" :title="isEdit ? '编辑地址' : '新增地址'" :confirm-loading="saving" @ok="handleSave">
      <a-form ref="formRef" :model="form" :rules="rules" layout="vertical">
        <a-form-item label="收件人" name="name">
          <a-input v-model:value="form.name" />
        </a-form-item>
        <a-form-item label="手机号" name="phone">
          <a-input v-model:value="form.phone" />
        </a-form-item>
        <a-form-item label="省份" name="province">
          <a-input v-model:value="form.province" />
        </a-form-item>
        <a-form-item label="城市" name="city">
          <a-input v-model:value="form.city" />
        </a-form-item>
        <a-form-item label="区县" name="district">
          <a-input v-model:value="form.district" />
        </a-form-item>
        <a-form-item label="详细地址" name="detail">
          <a-input v-model:value="form.detail" />
        </a-form-item>
        <a-form-item>
          <a-checkbox v-model:checked="form.is_default">设为默认地址</a-checkbox>
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<style scoped>
.profile-page {
  display: grid;
  gap: 14px;
}

.header-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 10px;
}

.address-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

@media (max-width: 1000px) {
  .address-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 680px) {
  .address-grid {
    grid-template-columns: 1fr;
  }
}
</style>
