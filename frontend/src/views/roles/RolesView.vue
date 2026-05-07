<template>
  <div>
    <div class="page-header">
      <h2>角色管理</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建角色</el-button>
    </div>

    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="角色名称" min-width="120" />
        <el-table-column prop="description" label="描述" min-width="180" />
        <el-table-column label="菜单权限" min-width="280">
          <template #default="{ row }">
            <el-tag v-for="m in (row.menu_permissions ?? [])" :key="m" size="small" style="margin: 2px">{{ m }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑角色' : '新建角色'" width="600px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="菜单权限">
          <el-checkbox-group v-model="form.menu_permissions">
            <el-checkbox v-for="menu in allMenus" :key="menu.value" :value="menu.value" border style="margin: 4px">
              {{ menu.label }}
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="API 权限">
          <el-radio-group v-model="apiPermLevel">
            <el-radio-button label="全部" value="all" />
            <el-radio-button label="只读" value="readonly" />
            <el-radio-button label="自定义" value="custom" />
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { roleApi } from '@/api'
import type { Role } from '@/types'
import dayjs from 'dayjs'

const list = ref<Role[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()
const apiPermLevel = ref<'all' | 'readonly' | 'custom'>('all')

const allMenus = [
  { label: 'Dashboard', value: 'dashboard' },
  { label: '项目管理', value: 'projects' },
  { label: '审查记录', value: 'reviews' },
  { label: '项目模板', value: 'templates' },
  { label: 'AI 配置', value: 'ai-configs' },
  { label: '项目哨兵', value: 'sentinels' },
  { label: '报告配置', value: 'reports' },
  { label: '用户管理', value: 'users' },
  { label: '角色管理', value: 'roles' },
  { label: '系统日志', value: 'logs' },
]

const form = reactive({ name: '', description: '', menu_permissions: [] as string[], api_permissions: [] as { path: string; method: string }[] })
const rules: FormRules = { name: [{ required: true, message: '必填', trigger: 'blur' }] }

const permPresets = {
  all: [{ path: '/api/v1/*', method: '*' }],
  readonly: [{ path: '/api/v1/*', method: 'GET' }],
  custom: [],
}

watch(apiPermLevel, (v) => { form.api_permissions = permPresets[v] })
function formatDate(d: string) { return dayjs(d).format('YYYY-MM-DD HH:mm') }

async function load() {
  loading.value = true
  try { list.value = await roleApi.list() } finally { loading.value = false }
}

function openDialog(row?: Role) {
  editingId.value = row?.id ?? null
  if (row) {
    form.name = row.name
    form.description = row.description
    form.menu_permissions = [...(row.menu_permissions ?? [])]
    form.api_permissions = [...(row.api_permissions ?? [])]
    const perm = form.api_permissions[0]
    if (perm?.method === '*') apiPermLevel.value = 'all'
    else if (perm?.method === 'GET') apiPermLevel.value = 'readonly'
    else apiPermLevel.value = 'custom'
  } else {
    Object.assign(form, { name: '', description: '', menu_permissions: allMenus.map(m => m.value), api_permissions: permPresets.all })
    apiPermLevel.value = 'all'
  }
  dialogVisible.value = true
}

async function save() {
  await formRef.value?.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      editingId.value ? await roleApi.update(editingId.value, form) : await roleApi.create(form)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally { saving.value = false }
  })
}

onMounted(load)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
</style>
