<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchBookDetail } from '@/api/book'
import { useCartStore } from '@/stores/cart'
import { useUserAuthStore } from '@/stores/auth'
import type { Book } from '@/types'

const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()
const authStore = useUserAuthStore()

const loading = ref(false)
const book = ref<Book | null>(null)
const quantity = ref(1)
const adding = ref(false)

async function loadBook() {
  const id = Number(route.params.id)
  if (!id) {
    router.replace('/')
    return
  }
  loading.value = true
  try {
    book.value = await fetchBookDetail(id)
  } finally {
    loading.value = false
  }
}

async function addCurrentBook() {
  if (!book.value) return
  if (!authStore.isLoggedIn) {
    router.push('/auth')
    return
  }
  if (adding.value) return  // 防止重复点击
  adding.value = true
  try {
    await cartStore.add(book.value.id, quantity.value)
    message.success('已加入购物车')
  } finally {
    adding.value = false
  }
}

onMounted(async () => {
  try {
    await loadBook()
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载图书详情失败')
  }
})
</script>

<template>
  <div class="page-container">
    <a-spin :spinning="loading">
      <div v-if="book" class="detail panel-card">
        <div class="cover-wrap">
          <img v-if="book.cover" :src="book.cover" :alt="book.title" />
          <div v-else class="placeholder">暂无封面</div>
        </div>

        <div class="info-wrap">
          <h1>{{ book.title }}</h1>
          <p class="author">作者：{{ book.author }}</p>
          <p>出版社：{{ book.publisher || '-' }}</p>
          <p>ISBN：{{ book.isbn }}</p>
          <p>库存：{{ book.stock }}</p>
          <div class="price">¥ {{ Number(book.price).toFixed(2) }}</div>

          <div class="actions">
            <a-input-number v-model:value="quantity" :min="1" :max="Math.max(book.stock, 1)" />
            <a-button type="primary" :loading="adding" :disabled="adding" @click="addCurrentBook">加入购物车</a-button>
          </div>

          <div class="desc">
            <h3>图书简介</h3>
            <p>{{ book.description || '暂无简介' }}</p>
          </div>
        </div>
      </div>
    </a-spin>
  </div>
</template>

<style scoped>
.detail {
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 24px;
  padding: 24px;
}

.cover-wrap {
  background: #f8fafc;
  border-radius: 12px;
  overflow: hidden;
  min-height: 460px;
}

.cover-wrap img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.placeholder {
  display: grid;
  place-items: center;
  height: 100%;
  color: #94a3b8;
}

.info-wrap h1 {
  margin: 0;
  font-size: 30px;
}

.author {
  margin-top: 8px;
  color: #475569;
}

.price {
  margin-top: 18px;
  font-size: 32px;
  font-weight: 700;
  color: #dc2626;
}

.actions {
  margin-top: 16px;
  display: flex;
  gap: 10px;
}

.desc {
  margin-top: 24px;
}

.desc h3 {
  margin: 0 0 10px;
}

.desc p {
  margin: 0;
  color: #334155;
  line-height: 1.7;
}

@media (max-width: 900px) {
  .detail {
    grid-template-columns: 1fr;
  }

  .cover-wrap {
    min-height: 320px;
  }
}
</style>
