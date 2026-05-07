<template>
  <div v-if="record">
    <div class="page-header">
      <el-button :icon="ArrowLeft" @click="$router.back()">返回</el-button>
      <h2>审查详情 #{{ record.id }}</h2>
    </div>

    <el-row :gutter="16">
      <!-- Summary card -->
      <el-col :span="16">
        <el-card shadow="never" header="审查摘要">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="项目">{{ record.project?.name }}</el-descriptions-item>
            <el-descriptions-item label="评分">
              <el-tag :type="scoreType(record.score)" size="large">{{ record.score }} / 100</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="事件类型">{{ record.event_type }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="statusType(record.status)">{{ record.status }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="分支">{{ record.branch }}</el-descriptions-item>
            <el-descriptions-item label="Commit">
              <code>{{ record.commit_sha }}</code>
            </el-descriptions-item>
            <el-descriptions-item label="提交者">{{ record.author }}</el-descriptions-item>
            <el-descriptions-item label="邮箱">{{ record.author_email }}</el-descriptions-item>
            <el-descriptions-item label="AI 模型">{{ record.ai_provider }} / {{ record.ai_model }}</el-descriptions-item>
            <el-descriptions-item label="Token 用量">{{ record.tokens_used }}</el-descriptions-item>
            <el-descriptions-item label="耗时">{{ record.duration_ms }} ms</el-descriptions-item>
            <el-descriptions-item label="审查类型">
              <el-tag :type="record.review_type === 'deep' ? 'danger' : 'info'">
                {{ record.review_type === 'deep' ? '深度审查' : '普通审查' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>

          <div class="summary-text" v-if="record.summary">
            <h4>总结</h4>
            <p>{{ record.summary }}</p>
          </div>

          <div v-if="record.error_msg" class="error-msg">
            <el-alert type="error" :title="record.error_msg" show-icon :closable="false" />
          </div>
        </el-card>
      </el-col>

      <!-- Stats -->
      <el-col :span="8">
        <el-card shadow="never" header="问题统计">
          <div v-for="severity in severities" :key="severity.key" class="severity-row">
            <el-tag :type="severity.type" size="small">{{ severity.label }}</el-tag>
            <el-progress
              :percentage="severityPercent(severity.key)"
              :color="severity.color"
              :show-text="false"
              style="flex: 1; margin: 0 12px"
            />
            <span class="severity-count">{{ severityCount(severity.key) }}</span>
          </div>

          <el-divider />
          <div class="total-issues">
            共发现 <strong>{{ record.comments?.length ?? 0 }}</strong> 个问题
          </div>
        </el-card>

        <el-card shadow="never" header="操作" style="margin-top: 16px">
          <el-button
            type="warning"
            :icon="Refresh"
            style="width: 100%"
            @click="triggerDeep"
            :loading="deepLoading"
          >
            触发深度审查
          </el-button>
        </el-card>
      </el-col>
    </el-row>

    <!-- Comments -->
    <el-card shadow="never" header="详细问题列表" style="margin-top: 16px">
      <el-table :data="record.comments ?? []" stripe size="small">
        <el-table-column label="严重程度" width="100">
          <template #default="{ row }">
            <el-tag :type="severityTagType(row.severity)" size="small">{{ row.severity }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="category" label="分类" width="120" />
        <el-table-column label="文件" min-width="180">
          <template #default="{ row }">
            <code>{{ row.file_path }}{{ row.line_number ? ':' + row.line_number : '' }}</code>
          </template>
        </el-table-column>
        <el-table-column prop="content" label="内容" min-width="300">
          <template #default="{ row }">
            <div v-html="renderMarkdown(row.content)" class="comment-content" />
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>

  <el-skeleton v-else :rows="8" animated />
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { reviewApi } from '@/api'
import type { ReviewRecord, ElTagType } from '@/types'

const route = useRoute()
const record = ref<ReviewRecord | null>(null)
const deepLoading = ref(false)

const severities: { key: string; label: string; type: ElTagType; color: string }[] = [
  { key: 'critical', label: 'Critical', type: 'danger', color: '#f56c6c' },
  { key: 'major', label: 'Major', type: 'warning', color: '#e6a23c' },
  { key: 'minor', label: 'Minor', type: undefined, color: '#409eff' },
  { key: 'info', label: 'Info', type: 'info', color: '#909399' },
]

function severityCount(key: string) {
  return record.value?.comments?.filter((c) => c.severity === key).length ?? 0
}

function severityPercent(key: string) {
  const total = record.value?.comments?.length ?? 0
  if (!total) return 0
  return Math.round((severityCount(key) / total) * 100)
}

function scoreType(score: number): ElTagType {
  if (score >= 80) return 'success'
  if (score >= 60) return 'warning'
  return 'danger'
}

function statusType(status: string): ElTagType {
  const map: Record<string, ElTagType> = { pending: 'info', processing: 'warning', completed: 'success', failed: 'danger' }
  return map[status] ?? 'info'
}

function severityTagType(s: string): ElTagType {
  const map: Record<string, ElTagType> = { critical: 'danger', major: 'warning', minor: undefined, info: 'info' }
  return map[s] ?? 'info'
}

function renderMarkdown(text: string) {
  return text
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
    .replace(/\n/g, '<br/>')
}

async function triggerDeep() {
  if (!record.value) return
  deepLoading.value = true
  try {
    await reviewApi.triggerDeep(record.value.id)
    ElMessage.success('深度审查已触发')
  } finally {
    deepLoading.value = false
  }
}

onMounted(async () => {
  const id = Number(route.params.id)
  record.value = await reviewApi.get(id)
})
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}
.page-header h2 { font-size: 18px; }
.summary-text { margin-top: 16px; }
.summary-text h4 { margin-bottom: 8px; color: #606266; }
.summary-text p { color: #303133; line-height: 1.8; }
.error-msg { margin-top: 12px; }
.severity-row { display: flex; align-items: center; margin-bottom: 12px; }
.severity-count { font-weight: 600; min-width: 24px; text-align: right; }
.total-issues { text-align: center; color: #606266; }
.comment-content { font-size: 13px; line-height: 1.6; }
</style>
