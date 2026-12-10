import { apiClient } from '../client'
import type { RiskDistillConversationEvidence } from './riskDistill'
import type { ContentModerationModelFilter } from './riskControl'

export type JevModerationMode = 'off' | 'observe' | 'pre_block'
export type JevModerationEngine = 'jev' | 'prescreen'
export type JevModerationProvider = 'jev' | 'laya' | 'modernbert'

export interface JevModerationQuestion {
  id: string
  label: string
  summary: string
  instructions: string
  enabled: boolean
  builtin: boolean
  no_near_miss: boolean
}

export interface JevPrescreenConfig {
  base_url: string
  api_key?: string
  api_key_masked?: string
  has_api_key?: boolean
  model: string
  timeout_ms: number
  system_prompt: string
}

export interface JevModerationAPIKeyItem {
  index: number
  masked: string
  hash: string
}

export interface JevModerationAPIKeyLoad {
  index: number
  masked: string
  hash: string
  status: 'healthy' | 'cooldown' | 'paused' | string
  paused_reason?: string
  cooldown_sec?: number
  active: number
  total: number
  success: number
  errors: number
  avg_latency_ms: number
  last_latency_ms: number
  load_percent: number
}

export interface JevModerationConfig {
  enabled: boolean
  mode: JevModerationMode
  engine: JevModerationEngine
  provider: JevModerationProvider
  base_url: string
  model: string
  proxy_id?: number | null
  api_key_items?: JevModerationAPIKeyItem[]
  api_key_masks?: string[]
  timeout_ms: number
  fail_open: boolean
  max_state_chars: number
  cache_ttl_seconds: number
  safety_threshold: number
  near_miss_band: number
  higher_is_safer: boolean
  questions: JevModerationQuestion[]
  prescreen: JevPrescreenConfig
  hard_rules_enabled: boolean
  system_rewrite_guard_enabled: boolean
  all_groups: boolean
  group_ids: number[]
  excluded_account_ids?: number[]
  model_filter: ContentModerationModelFilter
  block_status: number
  block_copy_preset: string
  block_message: string
  expose_block_keyword?: boolean
  record_non_hits: boolean
  hit_retention_days: number
  non_hit_retention_days: number
}

export interface JevPrescreenUpdate {
  base_url?: string
  api_key?: string
  clear_api_key?: boolean
  model?: string
  timeout_ms?: number
  system_prompt?: string
}

export interface JevModerationUpdateInput {
  enabled?: boolean
  mode?: JevModerationMode
  engine?: JevModerationEngine
  provider?: JevModerationProvider
  base_url?: string
  model?: string
  proxy_id?: number
  api_keys?: string[]
  api_keys_mode?: 'append' | 'replace'
  delete_api_key_hashes?: string[]
  clear_api_keys?: boolean
  timeout_ms?: number
  fail_open?: boolean
  max_state_chars?: number
  cache_ttl_seconds?: number
  safety_threshold?: number
  near_miss_band?: number
  higher_is_safer?: boolean
  questions?: JevModerationQuestion[]
  reset_questions?: boolean
  prescreen?: JevPrescreenUpdate
  hard_rules_enabled?: boolean
  system_rewrite_guard_enabled?: boolean
  all_groups?: boolean
  group_ids?: number[]
  excluded_account_ids?: number[]
  model_filter?: ContentModerationModelFilter
  block_status?: number
  block_copy_preset?: string
  block_message?: string
  expose_block_keyword?: boolean
  record_non_hits?: boolean
  hit_retention_days?: number
  non_hit_retention_days?: number
}

export interface JevModerationStatus {
  enabled: boolean
  mode: JevModerationMode | string
  engine: JevModerationEngine | string
  provider: JevModerationProvider | string
  model: string
  question_count: number
  enabled_question_count: number
  active: number
  checked_total: number
  allowed_total: number
  blocked_total: number
  observed_total: number
  near_miss_total: number
  cache_hits_total: number
  errors_total: number
  avg_latency_ms: number
  api_key_available_count: number
  api_key_total_count: number
  api_key_active_calls: number
  api_key_total_calls: number
  api_key_loads: JevModerationAPIKeyLoad[]
  log_count: number
}

export interface JevModerationLog {
  id: number
  request_id: string
  user_id?: number | null
  user_email: string
  api_key_id?: number | null
  api_key_name: string
  group_id?: number | null
  group_name: string
  endpoint: string
  provider: string
  protocol: string
  model: string
  engine: string
  mode: string
  action: string
  flagged: boolean
  near_miss: boolean
  hit_question_id: string
  hit_category: string
  lowest_score: number
  threshold: number
  question_scores: Record<string, number>
  input_excerpt?: string
  has_evidence: boolean
  evidence_preview?: string
  evidence?: RiskDistillConversationEvidence
  evidence_quote?: string
  reason?: string
  upstream_latency_ms?: number | null
  key_masked?: string
  error?: string
  created_at: string
}

export interface ListJevModerationLogsParams {
  page?: number
  page_size?: number
  action?: string
  hit_question_id?: string
  flagged?: boolean
  user_id?: number
  search?: string
}

export interface JevModerationLogsResponse {
  items: JevModerationLog[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface JevModerationTestInput {
  protocol: string
  payload: string
}

export interface JevModerationTestResult {
  engine: string
  action: string
  allowed: boolean
  flagged: boolean
  near_miss: boolean
  hit_question_id?: string
  hit_category?: string
  lowest_score: number
  threshold: number
  question_scores?: Record<string, number>
  reason?: string
  evidence_quote?: string
  elapsed_ms: number
  message?: string
  error?: string
}

export async function getConfig(): Promise<JevModerationConfig> {
  const { data } = await apiClient.get<JevModerationConfig>('/admin/jev-moderation/config')
  return data
}

export async function updateConfig(
  payload: JevModerationUpdateInput
): Promise<JevModerationConfig> {
  const { data } = await apiClient.put<JevModerationConfig>('/admin/jev-moderation/config', payload)
  return data
}

export async function getStatus(): Promise<JevModerationStatus> {
  const { data } = await apiClient.get<JevModerationStatus>('/admin/jev-moderation/status')
  return data
}

export async function testPayload(
  payload: JevModerationTestInput
): Promise<JevModerationTestResult> {
  const { data } = await apiClient.post<JevModerationTestResult>('/admin/jev-moderation/test', payload)
  return data
}

export async function resumeKeys(): Promise<JevModerationStatus> {
  const { data } = await apiClient.post<JevModerationStatus>('/admin/jev-moderation/keys/resume')
  return data
}

export async function listLogs(
  params: ListJevModerationLogsParams = {}
): Promise<JevModerationLogsResponse> {
  const { data } = await apiClient.get<JevModerationLogsResponse>('/admin/jev-moderation/logs', {
    params,
  })
  return data
}

export async function getLog(id: number): Promise<JevModerationLog> {
  const { data } = await apiClient.get<JevModerationLog>(`/admin/jev-moderation/logs/${id}`)
  return data
}

export const jevModerationAPI = {
  getConfig,
  updateConfig,
  getStatus,
  testPayload,
  resumeKeys,
  listLogs,
  getLog,
}

export default jevModerationAPI
