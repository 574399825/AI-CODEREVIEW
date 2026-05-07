// ─── Element Plus helpers ─────────────────────────────────────────────────────
export type ElTagType = 'success' | 'info' | 'warning' | 'danger' | 'primary' | undefined

// ─── API Response ─────────────────────────────────────────────────────────────
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

export interface PageData<T = unknown> {
  total: number
  page: number
  page_size: number
  list: T[]
}

// ─── Auth ─────────────────────────────────────────────────────────────────────
export interface LoginForm {
  username: string
  password: string
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_at: number
}

export interface UserInfo {
  id: number
  username: string
  email: string
  role: Role | null
}

// ─── Role ─────────────────────────────────────────────────────────────────────
export interface Role {
  id: number
  name: string
  description: string
  menu_permissions: string[]
  api_permissions: { path: string; method: string }[]
  created_at: string
}

// ─── User ─────────────────────────────────────────────────────────────────────
export interface User {
  id: number
  username: string
  email: string
  role_id: number | null
  role: Role | null
  is_active: boolean
  last_login_at: string | null
  created_at: string
}

// ─── AIConfig ─────────────────────────────────────────────────────────────────
export interface AIConfig {
  id: number
  name: string
  provider: string
  model: string
  api_key?: string
  base_url: string
  temperature: number
  max_tokens: number
  is_default: boolean
  created_at: string
}

// ─── ProjectTemplate ──────────────────────────────────────────────────────────
export interface ReviewRule {
  id: number
  template_id: number
  name: string
  path_pattern: string
  file_extension: string
  inject_prompt: string
  priority: number
}

export interface ProjectTemplate {
  id: number
  name: string
  description: string
  file_extensions: string[]
  base_prompt: string
  review_style: string
  review_rules?: ReviewRule[]
  created_at: string
}

// ─── IMConfig ─────────────────────────────────────────────────────────────────
export interface IMConfig {
  id: number
  project_id: number
  type: 'dingtalk' | 'wecom' | 'feishu'
  webhook_url: string
  secret?: string
  score_threshold: number
  at_submitter: boolean
  enabled: boolean
  created_at: string
}

// ─── Project ──────────────────────────────────────────────────────────────────
export interface Project {
  id: number
  name: string
  platform: 'gitlab' | 'github' | 'gitee' | 'gitea'
  clone_url: string
  namespace: string
  repo_name: string
  token?: string
  webhook_secret?: string
  template_id: number | null
  ai_config_id: number | null
  custom_prompt: string
  enabled: boolean
  template?: ProjectTemplate
  ai_config?: AIConfig
  im_configs?: IMConfig[]
  created_at: string
}

// ─── ReviewRecord ─────────────────────────────────────────────────────────────
export interface ReviewComment {
  id: number
  record_id: number
  file_path: string
  line_number: number
  content: string
  severity: 'critical' | 'major' | 'minor' | 'info'
  category: string
  created_at: string
}

export interface ReviewRecord {
  id: number
  project_id: number
  event_type: 'push' | 'merge_request'
  commit_sha: string
  mr_id: string
  branch: string
  author: string
  author_email: string
  score: number
  summary: string
  status: 'pending' | 'processing' | 'completed' | 'failed'
  review_type: 'normal' | 'deep'
  ai_provider: string
  ai_model: string
  tokens_used: number
  duration_ms: number
  error_msg: string
  project?: Project
  comments?: ReviewComment[]
  created_at: string
}

// ─── Log ──────────────────────────────────────────────────────────────────────
export interface LogEntry {
  id: number
  level: string
  module: string
  message: string
  context: Record<string, unknown> | null
  created_at: string
}

// ─── Dashboard ────────────────────────────────────────────────────────────────
export interface DashboardOverview {
  total: number
  today_total: number
  avg_score: number
  failed_count: number
  total_projects: number
  severity_distribution: { severity: string; count: number }[]
}

export interface TrendItem {
  day: string
  total: number
  avg_score: number
}

export interface MemberStat {
  author: string
  author_email: string
  total: number
  avg_score: number
}

// ─── Report & Sentinel ────────────────────────────────────────────────────────
export interface ReportConfig {
  id: number
  project_id: number | null
  name: string
  report_type: 'daily' | 'weekly' | 'monthly' | 'custom'
  cron_expr: string
  recipients: string[]
  is_active: boolean
  last_run_at: string | null
  created_at: string
}

export interface Sentinel {
  id: number
  project_id: number
  name: string
  description: string
  metric: string
  operator: string
  threshold: number
  time_window: number
  frequency_cron: string
  im_config_ids: number[]
  is_active: boolean
  last_triggered: string | null
  last_checked: string | null
  project?: Project
  created_at: string
}

// ─── ChangeEvent ──────────────────────────────────────────────────────────────
export interface ChangeEvent {
  id: number
  project_id: number
  platform: string
  event_type: string
  commit_sha: string
  branch: string
  mr_id: string
  mr_title: string
  author: string
  author_email: string
  /** pending | reviewed | ignored */
  status: 'pending' | 'reviewed' | 'ignored'
  project?: Project
  created_at: string
  updated_at: string
}
