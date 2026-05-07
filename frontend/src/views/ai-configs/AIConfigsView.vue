<template>
  <div>
    <div class="page-header">
      <h2>AI 模型配置</h2>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新建配置</el-button>
    </div>

    <el-row :gutter="16">
      <el-col :span="8" v-for="cfg in list" :key="cfg.id">
        <el-card shadow="hover" class="config-card" :class="{ 'is-default': cfg.is_default }">
          <template #header>
            <div class="card-header">
              <div>
                <el-tag type="primary" size="small">{{ cfg.provider }}</el-tag>
                <span class="config-name">{{ cfg.name }}</span>
              </div>
              <el-tag v-if="cfg.is_default" type="success" size="small">默认</el-tag>
            </div>
          </template>
          <div class="config-detail">
            <div class="detail-row"><span>模型</span><code>{{ cfg.model }}</code></div>
            <div class="detail-row"><span>API 地址</span><span class="url">{{ cfg.base_url || '默认' }}</span></div>
            <div class="detail-row"><span>温度</span><span>{{ cfg.temperature }}</span></div>
            <div class="detail-row"><span>最大 Token</span><span>{{ cfg.max_tokens }}</span></div>
          </div>
          <div class="card-actions">
            <el-button link type="primary" @click="openDialog(cfg)">编辑</el-button>
            <el-button link type="success" @click="setDefault(cfg)" :disabled="cfg.is_default">设为默认</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(cfg.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑 AI 配置' : '新建 AI 配置'" width="520px" destroy-on-close>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-form-item label="配置名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="Provider" prop="provider">
          <el-select v-model="form.provider" style="width: 100%" @change="onProviderChange">
            <el-option label="DeepSeek" value="deepseek" />
            <el-option label="OpenAI" value="openai" />
            <el-option label="OpenRouter" value="openrouter" />
            <el-option label="ZhipuAI (智谱)" value="zhipuai" />
            <el-option label="Ollama (本地)" value="ollama" />
            <el-option label="vLLM (本地)" value="vllm" />
            <el-option label="阿里云百炼" value="bailian" />
          </el-select>
        </el-form-item>
        <el-form-item label="模型" prop="model">
          <el-input v-model="form.model" :placeholder="modelPlaceholder" />
        </el-form-item>
        <el-form-item label="API Key">
          <el-input v-model="form.api_key" type="password" show-password placeholder="留空则使用已有密钥" />
        </el-form-item>
        <el-form-item label="API 地址">
          <el-input v-model="form.base_url" :placeholder="baseURLPlaceholder" />
        </el-form-item>
        <el-form-item label="温度">
          <el-slider v-model="form.temperature" :min="0" :max="2" :step="0.1" show-input input-size="small" />
        </el-form-item>
        <el-form-item label="最大 Token">
          <el-input-number v-model="form.max_tokens" :min="512" :max="32768" :step="512" style="width: 100%" />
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
import { aiConfigApi } from '@/api'
import type { AIConfig } from '@/types'

const list = ref<AIConfig[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const formRef = ref<FormInstance>()

const form = reactive({
  name: '',
  provider: 'deepseek',
  model: 'deepseek-chat',
  api_key: '',
  base_url: '',
  temperature: 0.7,
  max_tokens: 4096,
})

const rules: FormRules = {
  name: [{ required: true, message: '必填', trigger: 'blur' }],
  provider: [{ required: true, message: '必填', trigger: 'change' }],
  model: [{ required: true, message: '必填', trigger: 'blur' }],
}

const providerDefaults: Record<string, { model: string; base_url: string }> = {
  deepseek: { model: 'deepseek-chat', base_url: 'https://api.deepseek.com' },
  openai: { model: 'gpt-4o', base_url: 'https://api.openai.com' },
  openrouter: { model: 'openai/gpt-4o', base_url: 'https://openrouter.ai/api' },
  zhipuai: { model: 'glm-4', base_url: 'https://open.bigmodel.cn/api/paas' },
  ollama: { model: 'llama3', base_url: 'http://localhost:11434' },
  vllm: { model: 'mistral-7b', base_url: 'http://localhost:8000' },
  bailian: { model: 'qwen-max', base_url: 'https://dashscope.aliyuncs.com/compatible-mode' },
}

const modelPlaceholder = computed(() => providerDefaults[form.provider]?.model ?? '')
const baseURLPlaceholder = computed(() => providerDefaults[form.provider]?.base_url ?? '')

function onProviderChange(p: string) {
  const defaults = providerDefaults[p]
  if (defaults) {
    form.model = defaults.model
    form.base_url = defaults.base_url
  }
}

async function load() {
  loading.value = true
  try {
    list.value = await aiConfigApi.list()
  } finally { loading.value = false }
}

function openDialog(cfg?: AIConfig) {
  editingId.value = cfg?.id ?? null
  if (cfg) {
    Object.assign(form, { name: cfg.name, provider: cfg.provider, model: cfg.model, api_key: '', base_url: cfg.base_url, temperature: cfg.temperature, max_tokens: cfg.max_tokens })
  } else {
    Object.assign(form, { name: '', provider: 'deepseek', model: 'deepseek-chat', api_key: '', base_url: '', temperature: 0.7, max_tokens: 4096 })
  }
  dialogVisible.value = true
}

async function save() {
  await formRef.value?.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      editingId.value ? await aiConfigApi.update(editingId.value, form) : await aiConfigApi.create(form)
      ElMessage.success('保存成功')
      dialogVisible.value = false
      load()
    } finally { saving.value = false }
  })
}

async function remove(id: number) {
  await aiConfigApi.remove(id)
  ElMessage.success('删除成功')
  load()
}

async function setDefault(cfg: AIConfig) {
  await aiConfigApi.setDefault(cfg.id)
  ElMessage.success(`已将 ${cfg.name} 设为默认`)
  load()
}

onMounted(load)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.page-header h2 { font-size: 18px; }
.config-card { margin-bottom: 16px; transition: all 0.2s; }
.config-card.is-default { border: 1px solid #67c23a; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.config-name { margin-left: 8px; font-weight: 600; color: #1a1d23; }
.config-detail { display: flex; flex-direction: column; gap: 8px; margin-bottom: 12px; }
.detail-row { display: flex; justify-content: space-between; font-size: 13px; color: #606266; }
.url { max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.card-actions { border-top: 1px solid #f0f2f5; padding-top: 12px; }
</style>
