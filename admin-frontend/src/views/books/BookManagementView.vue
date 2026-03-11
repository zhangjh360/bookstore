<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { createBook, deleteBook, fetchBooks, updateBook, type BookPayload } from '@/api/book'
import { fetchCategories } from '@/api/category'
import type { Book, Category, Pagination } from '@/types'

const loading = ref(false)
const tableData = ref<Book[]>([])
const categories = ref<Category[]>([])

const query = reactive({
  page: 1,
  page_size: 10,
  keyword: '',
  category_id: undefined as number | undefined
})

const pagination = ref<Pagination>({
  page: 1,
  page_size: 10,
  total: 0,
  total_page: 1
})

const dialogVisible = ref(false)
const saving = ref(false)
const isEdit = ref(false)
const currentId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const form = reactive<BookPayload>({
  title: '',
  author: '',
  isbn: '',
  publisher: '',
  publish_date: '',
  pages: 0,
  price: 0,
  stock: 0,
  description: '',
  cover: '',
  category_ids: []
})

const rules: FormRules<BookPayload> = {
  title: [{ required: true, message: '请输入图书标题', trigger: 'blur' }],
  author: [{ required: true, message: '请输入作者', trigger: 'blur' }],
  isbn: [{ required: true, message: '请输入 ISBN', trigger: 'blur' }],
  price: [{ required: true, message: '请输入价格', trigger: 'blur' }],
  stock: [{ required: true, message: '请输入库存', trigger: 'blur' }]
}

const categoryOptions = computed(() => categories.value.map((item) => ({ label: item.name, value: item.id })))

async function loadCategories() {
  categories.value = await fetchCategories()
}

async function loadBooks() {
  loading.value = true
  try {
    const { data, pagination: pager } = await fetchBooks(query)
    tableData.value = data
    pagination.value = pager
  } finally {
    loading.value = false
  }
}

function resetForm() {
  currentId.value = null
  form.title = ''
  form.author = ''
  form.isbn = ''
  form.publisher = ''
  form.publish_date = ''
  form.pages = 0
  form.price = 0
  form.stock = 0
  form.description = ''
  form.cover = ''
  form.category_ids = []
}

function openCreate() {
  isEdit.value = false
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: Book) {
  isEdit.value = true
  currentId.value = row.id
  form.title = row.title
  form.author = row.author
  form.isbn = row.isbn
  form.publisher = row.publisher ?? ''
  form.publish_date = row.publish_date ?? ''
  form.pages = Number(row.pages ?? 0)
  form.price = Number(row.price)
  form.stock = Number(row.stock)
  form.description = row.description ?? ''
  form.cover = row.cover ?? ''
  form.category_ids = row.categories?.map((item) => item.id) ?? []
  dialogVisible.value = true
}

async function submitForm() {
  if (!formRef.value) return
  await formRef.value.validate()
  saving.value = true
  try {
    const payload: BookPayload = {
      ...form,
      category_ids: form.category_ids?.length ? form.category_ids : undefined,
      pages: Number(form.pages || 0)
    }

    if (isEdit.value && currentId.value) {
      await updateBook(currentId.value, payload)
      ElMessage.success('图书已更新')
    } else {
      await createBook(payload)
      ElMessage.success('图书已创建')
    }

    dialogVisible.value = false
    await loadBooks()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: Book) {
  await ElMessageBox.confirm(`确认删除《${row.title}》吗？`, '删除确认', {
    type: 'warning'
  })
  await deleteBook(row.id)
  ElMessage.success('图书已删除')
  if (tableData.value.length === 1 && query.page > 1) {
    query.page -= 1
  }
  await loadBooks()
}

async function onSearch() {
  query.page = 1
  await loadBooks()
}

onMounted(async () => {
  try {
    await Promise.all([loadCategories(), loadBooks()])
  } catch (error) {
    const message = error instanceof Error ? error.message : '加载图书失败'
    ElMessage.error(message)
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">图书管理</h2>
        <p class="page-subtitle">维护图书信息，支持查询、新增、编辑、删除。</p>
      </div>
      <el-button type="primary" @click="openCreate">新增图书</el-button>
    </div>

    <el-card class="page-card">
      <el-form inline>
        <el-form-item>
          <el-input v-model="query.keyword" placeholder="搜索标题/作者" clearable @keyup.enter="onSearch" />
        </el-form-item>
        <el-form-item>
          <el-select v-model="query.category_id" placeholder="全部分类" clearable style="width: 180px">
            <el-option v-for="item in categoryOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="onSearch">查询</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="tableData" border v-loading="loading">
        <el-table-column label="封面" width="86">
          <template #default="{ row }">
            <el-image v-if="row.cover" :src="row.cover" fit="cover" style="width: 52px; height: 72px; border-radius: 4px" />
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="180" />
        <el-table-column prop="author" label="作者" min-width="120" />
        <el-table-column prop="isbn" label="ISBN" min-width="140" />
        <el-table-column label="价格" width="100">
          <template #default="{ row }">¥ {{ Number(row.price).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="stock" label="库存" width="90" />
        <el-table-column prop="publish_date" label="出版日期" width="130" />
        <el-table-column label="操作" width="170" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="onDelete(row)">删除</el-button>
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
          @change="loadBooks"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑图书' : '新增图书'" width="760px">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top" class="form-grid">
        <el-form-item label="图书标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入图书标题" />
        </el-form-item>
        <el-form-item label="作者" prop="author">
          <el-input v-model="form.author" placeholder="请输入作者" />
        </el-form-item>
        <el-form-item label="ISBN" prop="isbn">
          <el-input v-model="form.isbn" placeholder="请输入 ISBN" />
        </el-form-item>
        <el-form-item label="出版社">
          <el-input v-model="form.publisher" placeholder="请输入出版社" />
        </el-form-item>
        <el-form-item label="出版日期">
          <el-input v-model="form.publish_date" placeholder="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="页数">
          <el-input-number v-model="form.pages" :min="0" :controls="false" style="width: 100%" />
        </el-form-item>
        <el-form-item label="价格" prop="price">
          <el-input-number v-model="form.price" :precision="2" :min="0.01" :controls="false" style="width: 100%" />
        </el-form-item>
        <el-form-item label="库存" prop="stock">
          <el-input-number v-model="form.stock" :min="0" :controls="false" style="width: 100%" />
        </el-form-item>
        <el-form-item label="分类" class="full">
          <el-select v-model="form.category_ids" multiple clearable placeholder="可多选" style="width: 100%">
            <el-option v-for="item in categoryOptions" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="封面 URL" class="full">
          <el-input v-model="form.cover" placeholder="http://..." />
        </el-form-item>
        <el-form-item label="简介" class="full">
          <el-input v-model="form.description" type="textarea" :rows="4" placeholder="请输入图书简介" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitForm">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.pager {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-card__body) {
  padding: 18px;
}
</style>
