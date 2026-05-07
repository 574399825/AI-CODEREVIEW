<template>
  <div v-if="project">
    <div class="page-header">
      <el-button :icon="ArrowLeft" @click="$router.back()">返回</el-button>
      <h2>{{ project.name }}</h2>
      <el-tag :type="project.enabled ? 'success' : 'danger'">{{ project.enabled ? '已启用' : '已禁用' }}</el-tag>
    </div>

    <el-row :gutter="16">
      <el-col :span="14">
        <el-card shadow="never" header="项目信息">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="平台">
              <el-tag size="small">{{ project.platform }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="仓库地址" :span="2">
              <a :href="project.clone_url" target="_blank">{{ project.clone_url }}</a>
            </el-descriptions-item>
            <el-descriptions-item label="命名空间">{{ project.namespace }}</el-descriptions-item>
            <el-descriptions-item label="仓库名">{{ project.repo_name }}</el-descriptions-item>
            <el-descriptions-item label="AI 配置">{{ project.ai_config?.name ?? '—' }}</el-descriptions-item>
            <el-descriptions-item label="项目模板">{{ project.template?.name ?? '—' }}</el-descriptions-item>
          </el-descriptions>

          <div v-if="project.custom_prompt" style="margin-top: 16px">
            <div style="font-size: 13px; color: #606266; margin-bottom: 8px">自定义提示词</div>
            <el-input v-model="project.custom_prompt" type="textarea" :rows="6" readonly />
          </div>
        </el-card>
      </el-col>

      <el-col :span="10">
        <!-- Webhook info -->
        <el-card shadow="never" header="Webhook 配置">
          <el-form label-width="90px" size="small">
            <el-form-item label="Webhook URL">
              <el-input :value="webhookURL" readonly>
                <template #append>
                  <el-button :icon="CopyDocument" @click="copy(webhookURL)" />
                </template>
              </el-input>
            </el-form-item>
            <el-form-item label="密钥">
              <el-input :value="project.webhook_secret ? '已配置（加密存储）' : '未配置'" readonly type="password" show-password />
            </el-form-item>
          </el-form>
          <el-alert type="info" :closable="false" show-icon>
            在 {{ project.platform }} 仓库 Settings → Webhooks 中添加以上地址，选择 Push 和 Merge Request 事件。
          </el-alert>
        </el-card>

        <!-- IM configs -->
        <el-card shadow="never" header="IM 通知配置" style="margin-top: 16px">
          <div v-if="imConfigs.length === 0" class="empty-tip">暂无 IM 配置</div>
          <el-table v-else :data="imConfigs" size="small">
            <el-table-column prop="type" label="类型" width="90" />
            <el-table-column label="阈值" width="70">
              <template #default="{ row }">{{ row.score_threshold }}</template>
            </el-table-column>
            <el-table-column label="@提交者" width="80">
              <template #default="{ row }">
                <el-tag :type="row.at_submitter ? 'success' : 'info'" size="small">{{ row.at_submitter ? '是' : '否' }}</el-tag>
              </template>
            </el-table-column>
          </el-table>
          <el-button type="primary" size="small" :icon="Plus" style="margin-top: 12px" @click="imDialogVisible = true">
            添加 IM 配置
          </el-button>
        </el-card>
      </el-col>
    </el-row>

    <!-- Recent reviews -->
    <el-card shadow="never" header="最近审查记录" style="margin-top: 16px">
      <el-table :data="recentReviews" size="small" stripe>
        <el-table-column prop="commit_sha" label="Commit" width="90">
          <template #default="{ row }"><code>{{ row.commit_sha?.slice(0, 7) }}</code></template>
        </el-table-column>
        <el-table-column prop="branch" label="分支" min-width="120" />
        <el-table-column prop="author" label="提交者" min-width="100" />
        <el-table-column label="评分" width="70">
          <template #default="{ row }">
            <el-tag :type="scoreType(row.score)" size="small" v-if="row.status === 'completed'">{{ row.score }}</el-tag>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="150">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="70">
          <template #default="{ row }">
            <el-button link type="primary" size="small" @click="$router.push(`/reviews/${row.id}`)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Add IM config dialog -->
    <el-dialog v-model="imDialogVisible" title="添加 IM 通知配置" width="480px" destroy-on-close>
      <el-form ref="imFormRef" :model="imForm" :rules="imRules" label-width="100px">
        <el-form-item label="类型" prop="type">
          <el-select v-model="imForm.type" style="width: 100%">
            <el-option label="钉钉" value="dingtalk" />
            <el-option label="企业微信" value="wecom" />
            <el-option label="飞书" value="feishu" />
          </el-select>
        </el-form-item>
        <el-form-item label="Webhook URL" prop="webhook_url">
          <el-input v-model="imForm.webhook_url" />
        </el-form-item>
        <el-form-item label="签名密钥">
          <el-input v-model="imForm.secret" type="password" show-password />
        </el-form-item>
        <el-form-item label="评分阈值">
          <el-input-number v-model="imForm.score_threshold" :min="0" :max="100" style="width: 100%" />
          <div style="font-size: 12px; color: #909399">低于此分数时发送通知</div>
        </el-form-item>
        <el-form-item label="@提交者">
          <el-switch v-model="imForm.at_submitter" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="imDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingIM" @click="saveIM">保存</el-button>
      </template>
    </el-dialog>
  </div>

  <el-skeleton v-else :rows="8" animated />
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, Plus, CopyDocument } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { projectApi, reviewApi, imConfigApi } from '@/api'
import type { Project, ReviewRecord, IMConfig } from '@/types'
import dayjs from 'dayjs'

const route = useRoute()
const project = ref<Project | null>(null)
const recentReviews = ref<ReviewRecord[]>([])
const imConfigs = ref<IMConfig[]>([])
const imDialogVisible = ref(false)
const savingIM = ref(false)
const imFormRef = ref<FormInstance>()

const imForm = reactive({ type: 'dingtalk' as 'dingtalk' | 'wecom' | 'feishu', webhook_url: '', secret: '', score_threshold: 60, at_submitter: false })
const imRules: FormRules = {
  type: [{ required: true, trigger: 'change' }],
  webhook_url: [{ required: true, message: '必填', trigger: 'blur' }],
}

const webhookURL = computed(() => {
  if (!project.value) return ''
  return `${window.location.origin}/webhook/${project.value.platform}`
})

function scoreType(score: number) {
  if (score >= 80) return 'success'
  if (score >= 60) return 'warning'
  return 'danger'
}

function formatDate(d: string) { return dayjs(d).format('YYYY-MM-DD HH:mm') }

function copy(text: string) {
  navigator.clipboard.writeText(text)
  ElMessage.success('已复制')
}

async function saveIM() {
  await imFormRef.value?.validate(async (valid) => {
    if (!valid || !project.value) return
    savingIM.value = true
    try {
      await imConfigApi.create({ ...imForm, project_id: project.value.id })
      ElMessage.success('保存成功')
      imDialogVisible.value = false
      imConfigs.value = await projectApi.listIMConfigs(project.value.id)
    } finally { savingIM.value = false }
  })
}

onMounted(async () => {
  const id = Number(route.params.id)
  project.value = await projectApi.get(id)
  const [reviews, ims] = await Promise.allSettled([
    reviewApi.list({ project_id: id, page: 1, page_size: 10 }),
    projectApi.listIMConfigs(id),
  ])
  if (reviews.status === 'fulfilled') recentReviews.value = reviews.value.list
  if (ims.status === 'fulfilled') imConfigs.value = ims.value
})
</script>

<style scoped>
.page-header { display: flex; align-items: center; gap: 12px; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
.empty-tip { color: #c0c4cc; font-size: 13px; text-align: center; padding: 12px 0; }
</style>
