<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message, type FormInstance } from 'ant-design-vue'
import { useUserAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useUserAuthStore()

const activeTab = ref<'login' | 'register'>('login')
const loading = ref(false)

const loginFormRef = ref<FormInstance>()
const registerFormRef = ref<FormInstance>()

const loginForm = reactive({
  username: 'user1',
  password: 'admin123'
})

const registerForm = reactive({
  username: '',
  email: '',
  phone: '',
  password: '',
  confirm: ''
})

const loginRules = {
  username: [{ required: true, message: '请输入用户名' }],
  password: [{ required: true, message: '请输入密码' }]
}

const registerRules = {
  username: [{ required: true, message: '请输入用户名' }],
  email: [{ required: true, message: '请输入邮箱' }, { type: 'email' as const, message: '邮箱格式不正确' }],
  password: [{ required: true, message: '请输入密码' }, { min: 6, message: '密码不少于 6 位' }],
  confirm: [
    { required: true, message: '请确认密码' },
    {
      validator: async (_rule: unknown, value: string) => {
        if (value !== registerForm.password) {
          return Promise.reject('两次密码输入不一致')
        }
        return Promise.resolve()
      }
    }
  ]
}

async function handleLogin() {
  await loginFormRef.value?.validate()
  loading.value = true
  try {
    await authStore.loginWithPassword(loginForm)
    message.success('登录成功')
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    router.replace(redirect)
  } finally {
    loading.value = false
  }
}

async function handleRegister() {
  await registerFormRef.value?.validate()
  loading.value = true
  try {
    await authStore.registerUser({
      username: registerForm.username,
      email: registerForm.email,
      phone: registerForm.phone,
      password: registerForm.password
    })
    message.success('注册成功，已自动登录')
    router.replace('/')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="page-container">
      <div class="auth-card panel-card">
        <div class="left-panel">
          <h1>开启你的阅读之旅</h1>
          <p>探索好书、管理订单、维护收货地址，一站式完成。</p>
        </div>

        <div class="right-panel">
          <a-tabs v-model:activeKey="activeTab">
            <a-tab-pane key="login" tab="登录">
              <a-form ref="loginFormRef" :model="loginForm" :rules="loginRules" layout="vertical">
                <a-form-item label="用户名" name="username">
                  <a-input v-model:value="loginForm.username" placeholder="请输入用户名" />
                </a-form-item>
                <a-form-item label="密码" name="password">
                  <a-input-password v-model:value="loginForm.password" placeholder="请输入密码" />
                </a-form-item>
                <a-button type="primary" block :loading="loading" @click="handleLogin">登录</a-button>
              </a-form>
            </a-tab-pane>

            <a-tab-pane key="register" tab="注册">
              <a-form ref="registerFormRef" :model="registerForm" :rules="registerRules" layout="vertical">
                <a-form-item label="用户名" name="username">
                  <a-input v-model:value="registerForm.username" placeholder="请输入用户名" />
                </a-form-item>
                <a-form-item label="邮箱" name="email">
                  <a-input v-model:value="registerForm.email" placeholder="请输入邮箱" />
                </a-form-item>
                <a-form-item label="手机号" name="phone">
                  <a-input v-model:value="registerForm.phone" placeholder="请输入手机号" />
                </a-form-item>
                <a-form-item label="密码" name="password">
                  <a-input-password v-model:value="registerForm.password" placeholder="请输入密码" />
                </a-form-item>
                <a-form-item label="确认密码" name="confirm">
                  <a-input-password v-model:value="registerForm.confirm" placeholder="请再次输入密码" />
                </a-form-item>
                <a-button type="primary" block :loading="loading" @click="handleRegister">注册并登录</a-button>
              </a-form>
            </a-tab-pane>
          </a-tabs>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-page {
  padding: 18px 0;
}

.auth-card {
  overflow: hidden;
  display: grid;
  grid-template-columns: 42% 58%;
  min-height: 560px;
}

.left-panel {
  padding: 42px 34px;
  color: #f8fafc;
  background: linear-gradient(160deg, #0f172a 0%, #1d4ed8 65%, #0891b2 100%);
}

.left-panel h1 {
  margin: 0;
  font-size: 38px;
  line-height: 1.2;
}

.left-panel p {
  margin-top: 14px;
  color: rgba(241, 245, 249, 0.9);
}

.right-panel {
  padding: 30px 26px;
}

@media (max-width: 900px) {
  .auth-card {
    grid-template-columns: 1fr;
  }

  .left-panel {
    min-height: 180px;
  }

  .left-panel h1 {
    font-size: 30px;
  }
}
</style>
