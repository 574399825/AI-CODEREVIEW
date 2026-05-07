<template>
  <div>
    <div class="page-header">
      <h2>报告配置</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建报告</el-button>
    </div>

    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="报告名称" min-width="160" />
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag size="small">{{ typeLabel(row.report_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="cron_expr" label="Cron 表达式" width="160" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-switch v-model="row.is_active" @change="toggleActive(row)" />
          </template>
        </el-table-column>
        <el-table-column label="上次执行" width="170">
          <template #default="{ row }">{{ row.last_run_at ? formatDate(row.last_run_at) : '—' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" class="pagination" @change="load" />
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑报告' : '新建报告'" width="520px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="报告名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="报告类型" prop="report_type">
          <el-select v-model="form.report_type" style="width: 100%" @change="onTypeChange">
            <el-option label="日报" value="daily" />
            <el-option label="周报" value="weekly" />
            <el-option label="月报" value="monthly" />
            <el-option label="自定义" value="custom" />
          </el-select>
        </el-form-item>
        <el-form-item label="Cron 表达式" prop="cron_expr">
          <el-input v-model="form.cron_expr" placeholder="0 9 * * *（每天9点）" />
          <div class="cron-hint">{{ cronHint }}</div>
        </el-form-item>
        <el-form-item label="通知渠道">
          <el-input v-model="form.recipients_str" type="textarea" :rows="2" placeholder="IM配置ID，多个用逗号分隔" />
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
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { reportApi } from '@/api'
import type { ReportConfig } from '@/types'
import dayjs from 'dayjs'

const list = ref<ReportConfig[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const form = reactive({ name: '', report_type: 'daily' as 'daily' | 'weekly' | 'monthly' | 'custom', cron_expr: '0 9 * * *', recipients_str: '' })
const rules: FormRules = {
  name: [{ required: true, message: '必填', trigger: 'blur' }],
  report_type: [{ required: true, message: '必填', trigger: 'change' }],
  cron_expr: [{ required: true, message: '必填', trigger: 'blur' }],
}

const cronPresets: Record<string, string> = {
  daily: '0 9 * * *',
  weekly: '0 9 * * 1',
  monthly: '0 9 1 * *',
  custom: '',
}

const cronHint = computed(() => {
  const hints: Record<string, string> = {
    '0 9 * * *': '每天早 9 点',
    '0 9 * * 1': '每周一早 9 点',
    '0 9 1 * *': '每月 1 号早 9 点',
  }
  return hints[form.cron_expr] ?? ''
})

function typeLabel(t: string) {
  const map: Record<string, string> = { daily: '日报', weekly: '周报', monthly: '月报', custom: '自定义' }
  return map[t] ?? t
}

function formatDate(d: string) { return dayjs(d).format('YYYY-MM-DD HH:mm') }
function onTypeChange(t: string) { form.report_type = t as typeof form.report_type; form.cron_expr = cronPresets[t] ?? '' }

async function load() {
  loading.value = true
  try {
    const res = await reportApi.list({ page: page.value, page_size: pageSize.value })
    list.value = res.list
    total.value = res.total
  } finally { loading.value = false }
}

function openDialog(row?: ReportConfig) {
  editingId.value = row?.id ?? null
  if (row) {
    Object.assign(form, { name: row.name, report_type: row.report_type, cron_expr: row.cron_expr, recipients_str: (row.recipients ?? []).join(',') })
  } else {
    Object.assign(form, { name: '', report_type: 'daily', cron_expr: '0 9 * * *', recipients_str: '' })
  }
  dialogVisible.value = true
}

async function save() {
  await formRef.value?.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      const data = { name: form.name, report_type: form.report_type, cron_expr: form.cron_expr, recipients: form.recipients_str ? form.recipients_str.split(',').map((s) => s.trim()) : [] }
      editingId.value ? await reportApi.update(editingId.value, data) : await reportApi.create(data)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally { saving.value = false }
  })
}

async function remove(id: number) {
  await reportApi.remove(id)
  ElMessage.success('删除成功')
  load()
}

async function toggleActive(row: ReportConfig) {
  await reportApi.update(row.id, { is_active: row.is_active })
}

onMounted(load)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
.pagination { margin-top: 16px; justify-content: flex-end; }
.cron-hint { font-size: 12px; color: #909399; margin-top: 4px; }
</style>
