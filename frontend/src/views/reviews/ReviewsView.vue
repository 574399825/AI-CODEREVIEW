<template>
  <div>
    <div class="page-header">
      <h2>审查记录</h2>
      <el-button type="primary" :icon="Plus" @click="triggerDialogVisible = true">发起审查</el-button>
    </div>

    <el-card shadow="never">
      <el-row :gutter="12" class="search-row">
        <el-col :span="5">
          <el-select v-model="filters.project_id" clearable placeholder="选择项目" @change="load">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-select v-model="filters.event_type" clearable placeholder="事件类型" @change="load">
            <el-option label="Push" value="push" />
            <el-option label="Merge Request" value="merge_request" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-select v-model="filters.status" clearable placeholder="状态" @change="load">
            <el-option label="待审查" value="pending" />
            <el-option label="审查中" value="processing" />
            <el-option label="已完成" value="completed" />
            <el-option label="失败" value="failed" />
          </el-select>
        </el-col>
        <el-col :span="5">
          <el-input v-model="filters.author" placeholder="提交者" clearable @change="load" />
        </el-col>
        <el-col :span="4">
          <el-button type="primary" :icon="Search" @click="load">搜索</el-button>
        </el-col>
      </el-row>

      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column label="项目" min-width="120">
          <template #default="{ row }">{{ row.project?.name ?? row.project_id }}</template>
        </el-table-column>
        <el-table-column label="类型" width="110">
          <template #default="{ row }">
            <el-tag :type="row.event_type === 'push' ? undefined : 'warning'" size="small">{{ row.event_type }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="分支" prop="branch" min-width="120" />
        <el-table-column label="提交" width="90">
          <template #default="{ row }">
            <el-tag size="small" type="info">{{ row.commit_sha?.slice(0, 7) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="author" label="提交者" min-width="100" />
        <el-table-column label="评分" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.status === 'completed'" :type="scoreType(row.score)" size="small">
              {{ row.score }}
            </el-tag>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="审查类型" width="90">
          <template #default="{ row }">
            <el-tag :type="row.review_type === 'deep' ? 'danger' : 'info'" size="small">
              {{ row.review_type === 'deep' ? '深度' : '普通' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="170">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/reviews/${row.id}`)">详情</el-button>
            <el-button link type="warning" @click="triggerDeep(row)" :loading="deepLoading === row.id">
              深度审查
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        class="pagination"
        @change="load"
      />
    </el-card>

    <!-- 手动发起审查 -->
    <el-dialog v-model="triggerDialogVisible" title="发起审查" width="480px" destroy-on-close>
      <el-form ref="triggerFormRef" :model="triggerForm" :rules="triggerRules" label-width="100px">
        <el-form-item label="选择项目" prop="project_id">
          <el-select v-model="triggerForm.project_id" placeholder="请选择项目" style="width: 100%">
            <el-option v-for="p in projects" :key="p.id" :label="p.name" :value="p.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="Commit SHA" prop="commit_sha">
          <el-input v-model="triggerForm.commit_sha" placeholder="完整或短 SHA，如 abc1234" />
        </el-form-item>
        <el-form-item label="分支" prop="branch">
          <el-input v-model="triggerForm.branch" placeholder="如 main / develop" />
        </el-form-item>
        <el-form-item label="提交者">
          <el-input v-model="triggerForm.author" placeholder="可选" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="triggerForm.author_email" placeholder="可选" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="triggerDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="triggering" @click="submitTrigger">发起审查</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { reviewApi, projectApi } from '@/api'
import type { ReviewRecord, Project, ElTagType } from '@/types'
import dayjs from 'dayjs'

const list = ref<ReviewRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const deepLoading = ref<number | null>(null)
const projects = ref<Project[]>([])

// 手动触发审查
const triggerDialogVisible = ref(false)
const triggering = ref(false)
const triggerFormRef = ref<FormInstance>()
const triggerForm = reactive({
  project_id: null as number | null,
  commit_sha: '',
  branch: '',
  author: '',
  author_email: '',
})
const triggerRules: FormRules = {
  project_id: [{ required: true, message: '请选择项目', trigger: 'change' }],
  commit_sha: [{ required: true, message: '请输入 Commit SHA', trigger: 'blur' }],
  branch: [{ required: true, message: '请输入分支名', trigger: 'blur' }],
}

async function submitTrigger() {
  await triggerFormRef.value?.validate(async (valid) => {
    if (!valid || !triggerForm.project_id) return
    triggering.value = true
    try {
      await reviewApi.triggerManual(triggerForm.project_id, {
        commit_sha: triggerForm.commit_sha,
        branch: triggerForm.branch,
        author: triggerForm.author || undefined,
        author_email: triggerForm.author_email || undefined,
      })
      ElMessage.success('审查已触发，请稍后刷新查看结果')
      triggerDialogVisible.value = false
      setTimeout(load, 1500)
    } finally {
      triggering.value = false
    }
  })
}

const filters = reactive({
  project_id: null as number | null,
  event_type: '',
  status: '',
  author: '',
})

function scoreType(score: number): ElTagType {
  if (score >= 80) return 'success'
  if (score >= 60) return 'warning'
  return 'danger'
}

function statusType(status: string): ElTagType {
  const map: Record<string, ElTagType> = {
    pending: 'info',
    processing: 'warning',
    completed: 'success',
    failed: 'danger',
  }
  return map[status] ?? 'info'
}

function statusText(status: string) {
  const map: Record<string, string> = {
    pending: '待审查',
    processing: '审查中',
    completed: '已完成',
    failed: '失败',
  }
  return map[status] ?? status
}

function formatDate(d: string) {
  return dayjs(d).format('YYYY-MM-DD HH:mm')
}

async function load() {
  loading.value = true
  try {
    const params: Record<string, unknown> = { page: page.value, page_size: pageSize.value }
    if (filters.project_id) params.project_id = filters.project_id
    if (filters.event_type) params.event_type = filters.event_type
    if (filters.status) params.status = filters.status
    if (filters.author) params.author = filters.author
    const res = await reviewApi.list(params)
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function triggerDeep(row: ReviewRecord) {
  deepLoading.value = row.id
  try {
    await reviewApi.triggerDeep(row.id)
    ElMessage.success('深度审查已触发，请稍后刷新查看')
  } finally {
    deepLoading.value = null
  }
}

onMounted(async () => {
  load()
  const res = await projectApi.list({ page: 1, page_size: 200 })
  projects.value = res.list
})
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 { font-size: 18px; color: #1a1d23; }
.search-row { margin-bottom: 16px; }
.pagination { margin-top: 16px; justify-content: flex-end; }
</style>
