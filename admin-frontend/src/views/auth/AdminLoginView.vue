<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const formRef = ref()
const form = reactive({
  username: 'admin',
  password: 'admin123'
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

async function onSubmit() {
  await formRef.value.validate()
  loading.value = true
  try {
    await authStore.loginWithPassword(form)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    router.replace(redirect)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="bg-shape" />
    <div class="bg-shape second" />

    <el-card class="login-card">
      <div class="title-wrap">
        <h1>图书商城管理端</h1>
        <p>登录后可管理图书、订单、分类及系统审计。</p>
      </div>

      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" @keyup.enter="onSubmit">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="请输入用户名" size="large" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="form.password" type="password" show-password placeholder="请输入密码" size="large" />
        </el-form-item>
        <el-button type="primary" class="submit-btn" size="large" :loading="loading" @click="onSubmit">
          立即登录
        </el-button>
      </el-form>

      <div class="hint">
        默认账号：`superadmin/admin`，默认密码：`admin123`
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  position: relative;
  overflow: hidden;
  padding: 20px;
  background: linear-gradient(140deg, #0f172a 0%, #1d4ed8 45%, #0891b2 100%);
}

.bg-shape {
  position: absolute;
  width: 400px;
  height: 400px;
  border-radius: 50%;
  top: -140px;
  right: -120px;
  background: rgba(255, 255, 255, 0.12);
}

.bg-shape.second {
  width: 320px;
  height: 320px;
  left: -90px;
  bottom: -100px;
  top: auto;
  background: rgba(125, 211, 252, 0.25);
}

.login-card {
  position: relative;
  width: min(460px, 100%);
  border-radius: 20px;
  border: none;
}

.title-wrap h1 {
  margin: 0;
  font-size: 28px;
  color: #0f172a;
}

.title-wrap p {
  margin: 10px 0 18px;
  color: #475569;
}

.submit-btn {
  width: 100%;
  margin-top: 6px;
}

.hint {
  margin-top: 14px;
  font-size: 12px;
  color: #64748b;
  text-align: center;
}
</style>
