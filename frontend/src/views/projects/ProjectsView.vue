<template>
  <div>
    <div class="page-header">
      <h2>项目管理</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建项目</el-button>
    </div>

    <el-card shadow="never">
      <el-row :gutter="12" class="search-row">
        <el-col :span="8">
          <el-input v-model="keyword" placeholder="搜索项目名称/地址" clearable :prefix-icon="Search" @change="load" />
        </el-col>
        <el-col :span="4">
          <el-button type="primary" :icon="Search" @click="load">搜索</el-button>
        </el-col>
      </el-row>

      <el-table :data="list" v-loading="loading" stripe row-class-name="table-row">
        <el-table-column prop="name" label="项目名称" min-width="160" />
        <el-table-column label="平台" width="100">
          <template #default="{ row }">
            <el-tag :type="platformTag(row.platform)" size="small">{{ row.platform }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="namespace" label="命名空间" min-width="120" />
        <el-table-column prop="repo_name" label="仓库名" min-width="120" />
        <el-table-column label="AI配置" min-width="120">
          <template #default="{ row }">
            {{ row.ai_config?.name ?? '—' }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-switch v-model="row.enabled" @change="toggleEnabled(row)" />
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="170" prop="created_at">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/projects/${row.id}`)">详情</el-button>
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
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

    <!-- Dialog -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑项目' : '新建项目'" width="600px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="项目名称" prop="name">
          <el-input v-model="form.name" placeholder="e.g. my-backend" />
        </el-form-item>
        <el-form-item label="平台" prop="platform">
          <el-select v-model="form.platform" style="width: 100%">
            <el-option v-for="p in platforms" :key="p" :label="p" :value="p" />
          </el-select>
        </el-form-item>
        <el-form-item label="仓库地址" prop="clone_url">
          <el-input v-model="form.clone_url" placeholder="https://gitlab.com/ns/repo.git" />
        </el-form-item>
        <el-form-item label="命名空间" prop="namespace">
          <el-input v-model="form.namespace" placeholder="owner / group" />
        </el-form-item>
        <el-form-item label="仓库名" prop="repo_name">
          <el-input v-model="form.repo_name" placeholder="repo-name" />
        </el-form-item>
        <el-form-item label="访问 Token">
          <el-input v-model="form.token" type="password" show-password placeholder="Git 平台 PAT" />
        </el-form-item>
        <el-form-item label="Webhook密钥">
          <el-input v-model="form.webhook_secret" type="password" show-password />
        </el-form-item>
        <el-form-item label="AI 配置">
          <el-select v-model="form.ai_config_id" clearable placeholder="选择 AI 配置" style="width: 100%">
            <el-option v-for="c in aiConfigs" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="项目模板">
          <el-select v-model="form.template_id" clearable placeholder="选择模板" style="width: 100%">
            <el-option v-for="t in templates" :key="t.id" :label="t.name" :value="t.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="自定义提示词">
          <el-input v-model="form.custom_prompt" type="textarea" :rows="4" placeholder="覆盖模板提示词（可选）" />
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
import { Plus, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { projectApi, aiConfigApi, templateApi } from '@/api'
import type { Project, AIConfig, ProjectTemplate, ElTagType } from '@/types'
import dayjs from 'dayjs'

const list = ref<Project[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const loading = ref(false)
const saving = ref(false)

const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const aiConfigs = ref<AIConfig[]>([])
const templates = ref<ProjectTemplate[]>([])
const platforms = ['gitlab', 'github', 'gitee', 'gitea'] as const
type Platform = typeof platforms[number]

const form = reactive({
  name: '',
  platform: 'gitlab' as Platform,
  clone_url: '',
  namespace: '',
  repo_name: '',
  token: '',
  webhook_secret: '',
  ai_config_id: null as number | null,
  template_id: null as number | null,
  custom_prompt: '',
})

const rules: FormRules = {
  name: [{ required: true, message: '请输入项目名称', trigger: 'blur' }],
  platform: [{ required: true, message: '请选择平台', trigger: 'change' }],
  clone_url: [{ required: true, message: '请输入仓库地址', trigger: 'blur' }],
  namespace: [{ required: true, message: '请输入命名空间', trigger: 'blur' }],
  repo_name: [{ required: true, message: '请输入仓库名', trigger: 'blur' }],
}

function platformTag(platform: string): ElTagType {
  const map: Record<string, ElTagType> = {
    gitlab: 'warning',
    github: undefined,
    gitee: 'danger',
    gitea: 'success',
  }
  return map[platform] ?? 'info'
}

function formatDate(d: string) {
  return dayjs(d).format('YYYY-MM-DD HH:mm')
}

async function load() {
  loading.value = true
  try {
    const res = await projectApi.list({ page: page.value, page_size: pageSize.value, keyword: keyword.value })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function openDialog(row?: Project) {
  editingId.value = row?.id ?? null
  if (row) {
    Object.assign(form, {
      name: row.name,
      platform: row.platform as Platform,
      clone_url: row.clone_url,
      namespace: row.namespace,
      repo_name: row.repo_name,
      token: '',
      webhook_secret: '',
      ai_config_id: row.ai_config_id,
      template_id: row.template_id,
      custom_prompt: row.custom_prompt,
    })
  } else {
    Object.assign(form, { name: '', platform: 'gitlab', clone_url: '', namespace: '', repo_name: '', token: '', webhook_secret: '', ai_config_id: null, template_id: null, custom_prompt: '' })
  }
  dialogVisible.value = true
}

async function save() {
  if (!formRef.value) return
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      if (editingId.value) {
        await projectApi.update(editingId.value, form)
      } else {
        await projectApi.create(form)
      }
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally {
      saving.value = false
    }
  })
}

async function remove(id: number) {
  await projectApi.remove(id)
  ElMessage.success('删除成功')
  load()
}

async function toggleEnabled(row: Project) {
  await projectApi.update(row.id, { enabled: row.enabled })
}

onMounted(async () => {
  load()
  const [ac, tpl] = await Promise.allSettled([aiConfigApi.list(), templateApi.list()])
  if (ac.status === 'fulfilled') aiConfigs.value = ac.value as AIConfig[]
  if (tpl.status === 'fulfilled') templates.value = (tpl.value as any).list ?? []
})
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.page-header h2 {
  font-size: 18px;
  color: #1a1d23;
}
.search-row {
  margin-bottom: 16px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
