<template>
  <div>
    <div class="page-header">
      <h2>项目模板</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建模板</el-button>
    </div>

    <el-card shadow="never">
      <el-table :data="list" v-loading="loading" stripe>
        <el-table-column prop="name" label="模板名称" min-width="160" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column label="文件类型" min-width="200">
          <template #default="{ row }">
            <el-tag v-for="ext in (row.file_extensions ?? []).slice(0, 5)" :key="ext" size="small" style="margin: 2px">{{ ext }}</el-tag>
            <span v-if="(row.file_extensions ?? []).length > 5" class="more">+{{ row.file_extensions.length - 5 }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="review_style" label="审查风格" width="110" />
        <el-table-column label="审查规则" width="90">
          <template #default="{ row }">
            <el-tag type="info" size="small">{{ row.review_rules?.length ?? 0 }} 条</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openRulesDialog(row)">审查规则</el-button>
            <el-button link type="primary" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference>
                <el-button link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" layout="total, prev, pager, next" class="pagination" @change="load" />
    </el-card>

    <!-- Template dialog -->
    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑模板' : '新建模板'" width="680px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="templateFormRules" label-width="100px">
        <el-form-item label="模板名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="文件类型">
          <el-select v-model="form.file_extensions" multiple filterable allow-create default-first-option placeholder="输入扩展名按 Enter 添加" style="width: 100%">
            <el-option v-for="ext in commonExts" :key="ext" :label="ext" :value="ext" />
          </el-select>
        </el-form-item>
        <el-form-item label="审查风格">
          <el-select v-model="form.review_style" style="width: 100%">
            <el-option label="专业" value="professional" />
            <el-option label="幽默" value="humorous" />
            <el-option label="绅士" value="gentleman" />
            <el-option label="讽刺" value="sarcastic" />
            <el-option label="自定义" value="custom" />
          </el-select>
        </el-form-item>
        <el-form-item label="基础提示词">
          <el-input v-model="form.base_prompt" type="textarea" :rows="8" placeholder="输入 AI 审查基础提示词..." />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <!-- Rules dialog -->
    <el-dialog v-model="rulesDialogVisible" :title="`审查规则 — ${currentTemplate?.name}`" width="800px" destroy-on-close>
      <div class="rules-header">
        <el-button type="primary" :icon="Plus" size="small" @click="openRuleForm()">添加规则</el-button>
      </div>
      <el-table :data="rules" stripe size="small">
        <el-table-column prop="name" label="规则名称" min-width="120" />
        <el-table-column prop="path_pattern" label="路径模式" min-width="140" show-overflow-tooltip />
        <el-table-column prop="file_extension" label="文件扩展名" width="110" />
        <el-table-column prop="priority" label="优先级" width="80" sortable />
        <el-table-column label="注入提示词" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">{{ row.inject_prompt }}</template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button link type="primary" @click="openRuleForm(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="deleteRule(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- Rule form dialog -->
    <el-dialog v-model="ruleFormVisible" :title="editingRuleId ? '编辑规则' : '新建规则'" width="520px" destroy-on-close>
      <el-form ref="ruleFormRef" :model="ruleForm" :rules="ruleRules" label-width="110px">
        <el-form-item label="规则名称" prop="name">
          <el-input v-model="ruleForm.name" />
        </el-form-item>
        <el-form-item label="路径模式">
          <el-input v-model="ruleForm.path_pattern" placeholder="e.g. src/security/**" />
        </el-form-item>
        <el-form-item label="文件扩展名">
          <el-input v-model="ruleForm.file_extension" placeholder="e.g. .go" />
        </el-form-item>
        <el-form-item label="优先级">
          <el-input-number v-model="ruleForm.priority" :min="0" :max="100" />
        </el-form-item>
        <el-form-item label="注入提示词" prop="inject_prompt">
          <el-input v-model="ruleForm.inject_prompt" type="textarea" :rows="4" placeholder="匹配文件时追加的审查提示词" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ruleFormVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingRule" @click="saveRule">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { templateApi } from '@/api'
import type { ProjectTemplate, ReviewRule } from '@/types'
import dayjs from 'dayjs'

const list = ref<ProjectTemplate[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const saving = ref(false)
const savingRule = ref(false)

const dialogVisible = ref(false)
const rulesDialogVisible = ref(false)
const ruleFormVisible = ref(false)
const editingId = ref<number | null>(null)
const editingRuleId = ref<number | null>(null)
const currentTemplate = ref<ProjectTemplate | null>(null)
const rules = ref<ReviewRule[]>([])

const formRef = ref<FormInstance>()
const ruleFormRef = ref<FormInstance>()

const commonExts = ['.go', '.java', '.py', '.ts', '.tsx', '.js', '.jsx', '.vue', '.cs', '.cpp', '.c', '.rb', '.php', '.rs', '.kt', '.swift']

const form = reactive({
  name: '',
  description: '',
  file_extensions: [] as string[],
  base_prompt: '',
  review_style: 'professional',
})

const ruleForm = reactive({
  name: '',
  path_pattern: '',
  file_extension: '',
  inject_prompt: '',
  priority: 0,
})

const templateFormRules: FormRules = { name: [{ required: true, message: '必填', trigger: 'blur' }] }
const ruleRules: FormRules = {
  name: [{ required: true, message: '必填', trigger: 'blur' }],
  inject_prompt: [{ required: true, message: '必填', trigger: 'blur' }],
}

function formatDate(d: string) { return dayjs(d).format('YYYY-MM-DD HH:mm') }

async function load() {
  loading.value = true
  try {
    const res = await templateApi.list({ page: page.value, page_size: pageSize.value })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function openDialog(row?: ProjectTemplate) {
  editingId.value = row?.id ?? null
  if (row) {
    Object.assign(form, { name: row.name, description: row.description, file_extensions: [...(row.file_extensions ?? [])], base_prompt: row.base_prompt, review_style: row.review_style })
  } else {
    Object.assign(form, { name: '', description: '', file_extensions: [], base_prompt: '', review_style: 'professional' })
  }
  dialogVisible.value = true
}

async function save() {
  await formRef.value?.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      editingId.value ? await templateApi.update(editingId.value, form) : await templateApi.create(form)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally { saving.value = false }
  })
}

async function remove(id: number) {
  await templateApi.remove(id)
  ElMessage.success('删除成功')
  load()
}

async function openRulesDialog(template: ProjectTemplate) {
  currentTemplate.value = template
  rules.value = await templateApi.listRules(template.id)
  rulesDialogVisible.value = true
}

function openRuleForm(rule?: ReviewRule) {
  editingRuleId.value = rule?.id ?? null
  if (rule) {
    Object.assign(ruleForm, { name: rule.name, path_pattern: rule.path_pattern, file_extension: rule.file_extension, inject_prompt: rule.inject_prompt, priority: rule.priority })
  } else {
    Object.assign(ruleForm, { name: '', path_pattern: '', file_extension: '', inject_prompt: '', priority: 0 })
  }
  ruleFormVisible.value = true
}

async function saveRule() {
  await ruleFormRef.value?.validate(async (valid) => {
    if (!valid || !currentTemplate.value) return
    savingRule.value = true
    try {
      if (editingRuleId.value) {
        await templateApi.updateRule(currentTemplate.value.id, editingRuleId.value, ruleForm)
      } else {
        await templateApi.createRule(currentTemplate.value.id, ruleForm)
      }
      ElMessage.success('保存成功')
      ruleFormVisible.value = false
      rules.value = await templateApi.listRules(currentTemplate.value.id)
    } finally { savingRule.value = false }
  })
}

async function deleteRule(ruleId: number) {
  if (!currentTemplate.value) return
  await templateApi.deleteRule(currentTemplate.value.id, ruleId)
  ElMessage.success('删除成功')
  rules.value = await templateApi.listRules(currentTemplate.value.id)
}

onMounted(load)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
.pagination { margin-top: 16px; justify-content: flex-end; }
.rules-header { margin-bottom: 12px; }
.more { font-size: 12px; color: #909399; margin-left: 4px; }
</style>
