<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { createCategory, deleteCategory, fetchCategories, updateCategory, type CategoryPayload } from '@/api/category'
import type { Category } from '@/types'

const loading = ref(false)
const list = ref<Category[]>([])

const dialogVisible = ref(false)
const isEdit = ref(false)
const currentId = ref<number | null>(null)
const formRef = ref<FormInstance>()
const saving = ref(false)

const form = reactive<CategoryPayload>({
  name: '',
  slug: '',
  parent_id: null,
  sort: 0
})

const rules: FormRules<CategoryPayload> = {
  name: [{ required: true, message: '请输入分类名', trigger: 'blur' }],
  slug: [{ required: true, message: '请输入分类标识', trigger: 'blur' }]
}

const parentOptions = computed(() => {
  if (!isEdit.value) return list.value
  return list.value.filter((item) => item.id !== currentId.value)
})

async function loadCategories() {
  loading.value = true
  try {
    list.value = await fetchCategories()
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.name = ''
  form.slug = ''
  form.parent_id = null
  form.sort = 0
}

function openCreate() {
  isEdit.value = false
  currentId.value = null
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: Category) {
  isEdit.value = true
  currentId.value = row.id
  form.name = row.name
  form.slug = row.slug
  form.parent_id = row.parent_id ?? null
  form.sort = row.sort ?? 0
  dialogVisible.value = true
}

async function submitForm() {
  if (!formRef.value) return
  await formRef.value.validate()
  saving.value = true
  try {
    const payload: CategoryPayload = {
      name: form.name,
      slug: form.slug,
      parent_id: form.parent_id || null,
      sort: Number(form.sort || 0)
    }

    if (isEdit.value && currentId.value) {
      await updateCategory(currentId.value, payload)
      ElMessage.success('分类已更新')
    } else {
      await createCategory(payload)
      ElMessage.success('分类已创建')
    }

    dialogVisible.value = false
    await loadCategories()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: Category) {
  await ElMessageBox.confirm(`确认删除分类「${row.name}」吗？`, '删除确认', {
    type: 'warning'
  })
  await deleteCategory(row.id)
  ElMessage.success('分类已删除')
  await loadCategories()
}

onMounted(async () => {
  try {
    await loadCategories()
  } catch (error) {
    const message = error instanceof Error ? error.message : '加载分类失败'
    ElMessage.error(message)
  }
})
</script>

<template>
  <div>
    <div class="page-header">
      <div>
        <h2 class="page-title">分类管理</h2>
        <p class="page-subtitle">支持新增、编辑、删除分类，维护图书目录结构。</p>
      </div>
      <el-button type="primary" @click="openCreate">新增分类</el-button>
    </div>

    <el-card class="page-card">
      <el-table :data="list" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" label="分类名" min-width="180" />
        <el-table-column prop="slug" label="标识" min-width="160" />
        <el-table-column label="上级分类" min-width="120">
          <template #default="{ row }">{{ row.parent_id ?? '-' }}</template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="100" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="onDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑分类' : '新增分类'" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="分类标识" prop="slug">
          <el-input v-model="form.slug" placeholder="例如：fiction" />
        </el-form-item>
        <el-form-item label="上级分类">
          <el-select v-model="form.parent_id" clearable placeholder="不选则为顶级分类" style="width: 100%">
            <el-option v-for="item in parentOptions" :key="item.id" :label="item.name" :value="item.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序值">
          <el-input-number v-model="form.sort" :min="0" style="width: 100%" :controls="false" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitForm">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
