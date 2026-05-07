<template>
  <div>
    <div class="page-header">
      <h2>项目哨兵</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建哨兵</el-button>
    </div>

    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column label="项目" min-width="120">
          <template #default="{ row }">{{ row.project?.name ?? row.project_id }}</template>
        </el-table-column>
        <el-table-column label="监控指标" width="140">
          <template #default="{ row }">
            <code>{{ row.metric }} {{ row.operator }} {{ row.threshold }}</code>
          </template>
        </el-table-column>
        <el-table-column label="时间窗口" width="100">
          <template #default="{ row }">{{ row.time_window }}h</template>
        </el-table-column>
        <el-table-column prop="frequency_cron" label="检查频率" width="130" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-switch v-model="row.is_active" @change="toggleActive(row)" />
          </template>
        </el-table-column>
        <el-table-column label="上次触发" width="170">
          <template #default="{ row }">{{ row.last_triggered ? formatDate(row.last_triggered) : '—' }}</template>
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

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑哨兵' : '新建哨兵'" width="560px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="所属项目" prop="project_id">
          <el-select v-model="form.project_id" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="监控指标" prop="metric">
          <el-select v-model="form.metric" style="width: 100%">
            <el-option label="平均评分 (avg_score)" value="avg_score" />
            <el-option label="提交次数 (commit_count)" value="commit_count" />
            <el-option label="失败次数 (failed_count)" value="failed_count" />
          </el-select>
        </el-form-item>
        <el-form-item label="比较条件" prop="operator">
          <el-row :gutter="8">
            <el-col :span="10">
              <el-select v-model="form.operator" style="width: 100%">
                <el-option label="小于 (<)" value="lt" />
                <el-option label="小于等于 (≤)" value="lte" />
                <el-option label="大于 (>)" value="gt" />
                <el-option label="大于等于 (≥)" value="gte" />
                <el-option label="等于 (=)" value="eq" />
              </el-select>
            </el-col>
            <el-col :span="14">
              <el-input-number v-model="form.threshold" :precision="2" style="width: 100%" />
            </el-col>
          </el-row>
        </el-form-item>
        <el-form-item label="时间窗口(h)" prop="time_window">
          <el-input-number v-model="form.time_window" :min="1" :max="720" style="width: 100%" />
        </el-form-item>
        <el-form-item label="检查频率" prop="frequency_cron">
          <el-input v-model="form.frequency_cron" placeholder="0 */1 * * *（每小时）" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" />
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
import { ref, reactive, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { sentinelApi, projectApi } from '@/api'
import type { Sentinel, Project } from '@/types'
import dayjs from 'dayjs'

const list = ref<Sentinel[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const projects = ref<Project[]>([])
const formRef = ref<FormInstance>()

const form = reactive({
  project_id: undefined as number | undefined,
  name: '',
  description: '',
  metric: 'avg_score',
  operator: 'lt',
  threshold: 60,
  time_window: 24,
  frequency_cron: '0 */1 * * *',
})

const rules: FormRules = {
  name: [{ required: true, message: '必填', trigger: 'blur' }],
  project_id: [{ required: true, message: '请选择项目', trigger: 'change' }],
  metric: [{ required: true, message: '必填', trigger: 'change' }],
  operator: [{ required: true, message: '必填', trigger: 'change' }],
  frequency_cron: [{ required: true, message: '必填', trigger: 'blur' }],
  time_window: [{ required: true, message: '必填', trigger: 'blur' }],
}

function formatDate(d: string) { return dayjs(d).format('YYYY-MM-DD HH:mm') }

async function load() {
  loading.value = true
  try {
    const res = await sentinelApi.list({ page: page.value, page_size: pageSize.value })
    list.value = res.list
    total.value = res.total
  } finally { loading.value = false }
}

function openDialog(row?: Sentinel) {
  editingId.value = row?.id ?? null
  if (row) {
    Object.assign(form, { project_id: row.project_id, name: row.name, description: row.description, metric: row.metric, operator: row.operator, threshold: row.threshold, time_window: row.time_window, frequency_cron: row.frequency_cron })
  } else {
    Object.assign(form, { project_id: undefined, name: '', description: '', metric: 'avg_score', operator: 'lt', threshold: 60, time_window: 24, frequency_cron: '0 */1 * * *' })
  }
  dialogVisible.value = true
}

async function save() {
  await formRef.value?.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      editingId.value ? await sentinelApi.update(editingId.value, form) : await sentinelApi.create(form)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally { saving.value = false }
  })
}

async function remove(id: number) {
  await sentinelApi.remove(id)
  ElMessage.success('删除成功')
  load()
}

async function toggleActive(row: Sentinel) {
  await sentinelApi.update(row.id, { is_active: row.is_active })
}

onMounted(async () => {
  load()
  const res = await projectApi.list({ page: 1, page_size: 200 })
  projects.value = res.list
})
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
.pagination { margin-top: 16px; justify-content: flex-end; }
</style>
