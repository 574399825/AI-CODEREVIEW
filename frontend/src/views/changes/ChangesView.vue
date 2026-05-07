<template>
  <div class="changes-view">
    <div class="page-header">
      <h2>变更通知</h2>
      <span class="sub-title">Webhook 推送的代码变更事件，由管理员决定是否触发审查</span>
    </div>

    <!-- 过滤栏 -->
    <el-card class="filter-card" shadow="never">
      <el-form inline>
        <el-form-item label="项目">
          <el-select v-model="filter.project_id" placeholder="全部项目" clearable style="width:200px">
            <el-option
              v-for="p in projects"
              :key="p.id"
              :label="p.name"
              :value="p.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filter.status" placeholder="全部状态" clearable style="width:140px">
            <el-option label="待处理" value="pending" />
            <el-option label="已审查" value="reviewed" />
            <el-option label="已忽略" value="ignored" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadData">查询</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 事件表格 -->
    <el-card shadow="never" style="margin-top:16px">
      <el-table :data="list" v-loading="loading" border stripe>
        <el-table-column label="ID" prop="id" width="70" />
        <el-table-column label="项目" min-width="120">
          <template #default="{ row }">
            {{ row.project?.name ?? `#${row.project_id}` }}
          </template>
        </el-table-column>
        <el-table-column label="平台" width="90">
          <template #default="{ row }">
            <el-tag :type="platformTag(row.platform)" size="small">{{ row.platform }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="事件类型" width="120" prop="event_type" />
        <el-table-column label="Commit" min-width="110">
          <template #default="{ row }">
            <el-tooltip :content="row.commit_sha" placement="top">
              <span class="mono">{{ row.commit_sha.slice(0, 8) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column label="分支 / MR" min-width="130">
          <template #default="{ row }">
            <template v-if="row.mr_title">
              <el-tag size="small" type="info">MR</el-tag>
              <span style="margin-left:4px">{{ row.mr_title }}</span>
            </template>
            <template v-else>
              {{ row.branch }}
            </template>
          </template>
        </el-table-column>
        <el-table-column label="提交者" min-width="120" prop="author" />
        <el-table-column label="状态" width="95">
          <template #default="{ row }">
            <el-tag :type="statusTag(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="170">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'pending'"
              type="primary"
              size="small"
              :loading="row._triggering"
              @click="triggerReview(row)"
            >发起审查</el-button>
            <el-button
              v-if="row.status === 'pending'"
              size="small"
              @click="ignoreEvent(row)"
            >忽略</el-button>
            <span v-if="row.status !== 'pending'" class="muted">已处理</span>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        layout="total, sizes, prev, pager, next"
        :page-sizes="[10, 20, 50]"
        style="margin-top:16px;justify-content:flex-end"
        @change="loadData"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import dayjs from 'dayjs'
import { changeEventApi, projectApi } from '@/api'
import type { ChangeEvent, Project, ElTagType } from '@/types'

// ── state ─────────────────────────────────────────────────────────────────────
const loading = ref(false)
const list = ref<(ChangeEvent & { _triggering?: boolean })[]>([])
const projects = ref<Project[]>([])

const filter = reactive({
  project_id: undefined as number | undefined,
  status: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

// ── data ──────────────────────────────────────────────────────────────────────
async function loadData() {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page: pagination.page,
      page_size: pagination.pageSize,
    }
    if (filter.project_id) params.project_id = filter.project_id
    if (filter.status) params.status = filter.status

    const res = await changeEventApi.list(params)
    list.value = (res.list ?? []).map(e => ({ ...e, _triggering: false }))
    pagination.total = res.total
  } finally {
    loading.value = false
  }
}

async function loadProjects() {
  const res = await projectApi.list({ page: 1, page_size: 200 })
  projects.value = res.list ?? []
}

onMounted(() => {
  loadProjects()
  loadData()
})

// ── actions ───────────────────────────────────────────────────────────────────
async function triggerReview(row: ChangeEvent & { _triggering?: boolean }) {
  try {
    await ElMessageBox.confirm(
      `确定对提交 ${row.commit_sha.slice(0, 8)} 发起 AI 代码审查？`,
      '发起审查',
      { type: 'warning' },
    )
  } catch {
    return
  }

  row._triggering = true
  try {
    await changeEventApi.triggerReview(row.id)
    ElMessage.success('审查任务已提交')
    row.status = 'reviewed'
  } catch {
    ElMessage.error('发起失败，请重试')
  } finally {
    row._triggering = false
  }
}

async function ignoreEvent(row: ChangeEvent) {
  try {
    await ElMessageBox.confirm('确定忽略此变更事件？', '忽略', { type: 'warning' })
  } catch {
    return
  }
  await changeEventApi.ignore(row.id)
  ElMessage.success('已忽略')
  row.status = 'ignored'
}

// ── helpers ───────────────────────────────────────────────────────────────────
function platformTag(p: string): ElTagType {
  const map: Record<string, ElTagType> = {
    gitlab: 'warning',
    github: 'primary',
    gitee: 'danger',
    gitea: 'success',
  }
  return map[p] ?? 'info'
}

function statusTag(s: string): ElTagType {
  if (s === 'pending') return 'warning'
  if (s === 'reviewed') return 'success'
  if (s === 'ignored') return 'info'
  return undefined
}

function statusLabel(s: string) {
  if (s === 'pending') return '待处理'
  if (s === 'reviewed') return '已审查'
  if (s === 'ignored') return '已忽略'
  return s
}

function formatTime(t: string) {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '-'
}
</script>

<style scoped>
.changes-view {
  padding: 0;
}
.page-header {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 16px;
}
.page-header h2 {
  margin: 0;
}
.sub-title {
  font-size: 13px;
  color: #909399;
}
.filter-card {
  background: #fff;
}
.mono {
  font-family: monospace;
  font-size: 13px;
}
.muted {
  color: #c0c4cc;
  font-size: 13px;
}
</style>
