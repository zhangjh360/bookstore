<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchBooks } from '@/api/book'
import { fetchCategories } from '@/api/category'
import { useCartStore } from '@/stores/cart'
import { useUserAuthStore } from '@/stores/auth'
import type { Book, Category, Pagination } from '@/types'

const router = useRouter()
const cartStore = useCartStore()
const authStore = useUserAuthStore()

const loading = ref(false)
const books = ref<Book[]>([])
const categories = ref<Category[]>([])
const pagination = ref<Pagination>({ page: 1, page_size: 12, total: 0, total_page: 1 })

const query = reactive({
  page: 1,
  page_size: 12,
  keyword: '',
  category_id: undefined as number | undefined,
  sort_by: 'created_at'
})

const sortOptions = [
  { label: '默认排序', value: 'created_at' },
  { label: '价格从低到高', value: 'price_asc' },
  { label: '价格从高到低', value: 'price_desc' }
]

async function loadBooks() {
  loading.value = true
  try {
    const { data, pagination: pager } = await fetchBooks(query)
    books.value = data
    pagination.value = pager
  } finally {
    loading.value = false
  }
}

async function loadCategories() {
  categories.value = await fetchCategories()
}

async function onSearch() {
  query.page = 1
  await loadBooks()
}

function toBook(id: number) {
  router.push(`/book/${id}`)
}

async function addBookToCart(book: Book) {
  if (!authStore.isLoggedIn) {
    router.push('/auth')
    return
  }
  await cartStore.add(book.id, 1)
  message.success('已加入购物车')
}

onMounted(async () => {
  try {
    await Promise.all([loadCategories(), loadBooks()])
  } catch (error) {
    message.error(error instanceof Error ? error.message : '加载首页失败')
  }
})
</script>

<template>
  <div class="page-container home-page">
    <div class="hero panel-card">
      <h1 class="section-title">发现下一本值得收藏的书</h1>
      <p class="section-subtitle">按分类与关键词快速检索，支持一键加入购物车。</p>
      <div class="search-bar">
        <a-input-search
          v-model:value="query.keyword"
          enter-button="搜索"
          placeholder="搜索书名、作者"
          size="large"
          @search="onSearch"
        />
      </div>
      <div class="filters">
        <a-select v-model:value="query.category_id" allow-clear placeholder="分类筛选" style="width: 180px" @change="onSearch">
          <a-select-option v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</a-select-option>
        </a-select>

        <a-select v-model:value="query.sort_by" style="width: 180px" @change="onSearch">
          <a-select-option v-for="item in sortOptions" :key="item.value" :value="item.value">{{ item.label }}</a-select-option>
        </a-select>
      </div>
    </div>

    <a-spin :spinning="loading">
      <div class="book-grid">
        <a-card
          v-for="book in books"
          :key="book.id"
          class="book-card panel-card"
          :body-style="{ padding: '14px' }"
          hoverable
        >
          <template #cover>
            <div class="book-cover" @click="toBook(book.id)">
              <img v-if="book.cover" :src="book.cover" :alt="book.title" />
              <div v-else class="cover-placeholder">暂无封面</div>
            </div>
          </template>

          <a-card-meta :title="book.title" :description="book.author" />
          <div class="book-footer">
            <strong>¥ {{ Number(book.price).toFixed(2) }}</strong>
            <a-button type="primary" size="small" @click="addBookToCart(book)">加入购物车</a-button>
          </div>
        </a-card>
      </div>

      <div class="pager">
        <a-pagination
          v-model:current="query.page"
          v-model:pageSize="query.page_size"
          :total="pagination.total"
          show-size-changer
          :page-size-options="['12', '24', '36']"
          @change="loadBooks"
        />
      </div>
    </a-spin>
  </div>
</template>

<style scoped>
.home-page {
  display: grid;
  gap: 18px;
}

.hero {
  padding: 24px;
}

.search-bar {
  margin: 16px 0 12px;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.book-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.book-card {
  overflow: hidden;
}

.book-cover {
  height: 220px;
  background: #f8fafc;
  display: grid;
  place-items: center;
  cursor: pointer;
}

.book-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.cover-placeholder {
  color: #94a3b8;
}

.book-footer {
  margin-top: 14px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.pager {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 1100px) {
  .book-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 860px) {
  .book-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .book-grid {
    grid-template-columns: 1fr;
  }
}
</style>
