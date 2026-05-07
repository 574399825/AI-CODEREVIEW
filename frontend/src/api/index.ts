import { get, post, put, del } from './request'
import type {
  LoginForm, TokenPair, UserInfo, User, Role, AIConfig,
  ProjectTemplate, ReviewRule, Project, IMConfig,
  ReviewRecord, LogEntry, DashboardOverview, TrendItem,
  MemberStat, ReportConfig, Sentinel, PageData, ChangeEvent,
} from '@/types'

// ─── Auth ─────────────────────────────────────────────────────────────────────
export const authApi = {
  login: (data: LoginForm) =>
    post<{ tokens: TokenPair; user: UserInfo }>('/auth/login', data),
  refresh: (refresh_token: string) =>
    post<TokenPair>('/auth/refresh', { refresh_token }),
  logout: () => post('/auth/logout'),
}

// ─── Users ────────────────────────────────────────────────────────────────────
export const userApi = {
  list: (params?: Record<string, unknown>) => get<PageData<User>>('/users', params),
  create: (data: Partial<User> & { password: string }) => post<User>('/users', data),
  update: (id: number, data: Partial<User> & { password?: string }) => put<User>(`/users/${id}`, data),
  remove: (id: number) => del(`/users/${id}`),
}

// ─── Roles ────────────────────────────────────────────────────────────────────
export const roleApi = {
  list: () => get<Role[]>('/roles'),
  create: (data: Partial<Role>) => post<Role>('/roles', data),
  update: (id: number, data: Partial<Role>) => put<Role>(`/roles/${id}`, data),
}

// ─── AI Configs ───────────────────────────────────────────────────────────────
export const aiConfigApi = {
  list: () => get<AIConfig[]>('/ai-configs'),
  create: (data: Partial<AIConfig>) => post<AIConfig>('/ai-configs', data),
  update: (id: number, data: Partial<AIConfig>) => put<AIConfig>(`/ai-configs/${id}`, data),
  remove: (id: number) => del(`/ai-configs/${id}`),
  setDefault: (id: number) => post(`/ai-configs/${id}/set-default`),
}

// ─── Templates ────────────────────────────────────────────────────────────────
export const templateApi = {
  list: (params?: Record<string, unknown>) => get<PageData<ProjectTemplate>>('/templates', params),
  get: (id: number) => get<ProjectTemplate>(`/templates/${id}`),
  create: (data: Partial<ProjectTemplate>) => post<ProjectTemplate>('/templates', data),
  update: (id: number, data: Partial<ProjectTemplate>) => put<ProjectTemplate>(`/templates/${id}`, data),
  remove: (id: number) => del(`/templates/${id}`),
  listRules: (templateId: number) => get<ReviewRule[]>(`/templates/${templateId}/rules`),
  createRule: (templateId: number, data: Partial<ReviewRule>) =>
    post<ReviewRule>(`/templates/${templateId}/rules`, data),
  updateRule: (templateId: number, ruleId: number, data: Partial<ReviewRule>) =>
    put<ReviewRule>(`/templates/${templateId}/rules/${ruleId}`, data),
  deleteRule: (templateId: number, ruleId: number) =>
    del(`/templates/${templateId}/rules/${ruleId}`),
}

// ─── Projects ─────────────────────────────────────────────────────────────────
export const projectApi = {
  list: (params?: Record<string, unknown>) => get<PageData<Project>>('/projects', params),
  get: (id: number) => get<Project>(`/projects/${id}`),
  create: (data: Partial<Project>) => post<Project>('/projects', data),
  update: (id: number, data: Partial<Project>) => put<Project>(`/projects/${id}`, data),
  remove: (id: number) => del(`/projects/${id}`),
  listIMConfigs: (id: number) => get<IMConfig[]>(`/projects/${id}/im-configs`),
}

// ─── IM Configs ───────────────────────────────────────────────────────────────
export const imConfigApi = {
  create: (data: Partial<IMConfig>) => post<IMConfig>('/im-configs', data),
  update: (id: number, data: Partial<IMConfig>) => put<IMConfig>(`/im-configs/${id}`, data),
  remove: (id: number) => del(`/im-configs/${id}`),
}

// ─── Reviews ──────────────────────────────────────────────────────────────────
export const reviewApi = {
  list: (params?: Record<string, unknown>) => get<PageData<ReviewRecord>>('/reviews', params),
  get: (id: number) => get<ReviewRecord>(`/reviews/${id}`),
  triggerDeep: (id: number) => post(`/reviews/${id}/deep`),
  triggerManual: (
    projectId: number,
    data: { commit_sha: string; branch: string; author?: string; author_email?: string; event_type?: string },
  ) => post(`/projects/${projectId}/trigger-review`, data),
}

// ─── Dashboard ────────────────────────────────────────────────────────────────
export const dashboardApi = {
  overview: () => get<DashboardOverview>('/dashboard/overview'),
  trend: (params?: Record<string, unknown>) => get<TrendItem[]>('/dashboard/trend', params),
  members: (params?: Record<string, unknown>) => get<MemberStat[]>('/dashboard/members', params),
}

// ─── Logs ─────────────────────────────────────────────────────────────────────
export const logApi = {
  list: (params?: Record<string, unknown>) => get<PageData<LogEntry>>('/logs', params),
}

// ─── Reports ──────────────────────────────────────────────────────────────────
export const reportApi = {
  list: (params?: Record<string, unknown>) => get<PageData<ReportConfig>>('/reports', params),
  create: (data: Partial<ReportConfig>) => post<ReportConfig>('/reports', data),
  update: (id: number, data: Partial<ReportConfig>) => put<ReportConfig>(`/reports/${id}`, data),
  remove: (id: number) => del(`/reports/${id}`),
}

// ─── Sentinels ────────────────────────────────────────────────────────────────
export const sentinelApi = {
  list: (params?: Record<string, unknown>) => get<PageData<Sentinel>>('/sentinels', params),
  create: (data: Partial<Sentinel>) => post<Sentinel>('/sentinels', data),
  update: (id: number, data: Partial<Sentinel>) => put<Sentinel>(`/sentinels/${id}`, data),
  remove: (id: number) => del(`/sentinels/${id}`),
}

// ─── Change Events ────────────────────────────────────────────────────────────
export const changeEventApi = {
  list: (params?: Record<string, unknown>) => get<PageData<ChangeEvent>>('/change-events', params),
  triggerReview: (id: number) => post(`/change-events/${id}/trigger-review`),
  ignore: (id: number) => post(`/change-events/${id}/ignore`),
}
