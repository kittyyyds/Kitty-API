import { apiClient } from '../client'

export type RiskDistillMode = 'off' | 'observe' | 'enforce'
export type RiskDistillLayerAction = '' | 'off' | 'observe' | 'enforce'
export type RiskDistillGroupScopeMode = 'all_except_exempt' | 'include_only'
export type RiskDistillStrikeMode =
  | 'count_only'
  | 'temp_ban_user'
  | 'disable_api_key'
  | 'permanent_ban_user'

export interface RiskDistillStrikePolicy {
  mode: RiskDistillStrikeMode
  window_seconds: number
  threshold: number
  temp_ban_minutes: number
}

export interface RiskDistillConfig {
  enabled: boolean
  mode: RiskDistillMode
  distill_enabled: boolean
  hard_policy_enabled: boolean
  include_system: boolean
  custom_hard_needles: string[]
  custom_regexes: string[]
  layer_actions: Record<string, string>
  exempt_user_ids: number[]
  group_scope_mode: RiskDistillGroupScopeMode
  exempt_group_ids: number[]
  target_group_ids: number[]
  block_status: number
  block_message: string
  expose_block_keyword?: boolean
  record_logs: boolean
  capture_evidence: boolean
  strike_policy: RiskDistillStrikePolicy
}

export type UpdateRiskDistillConfig = Partial<RiskDistillConfig>

export interface RiskDistillBuiltinRuleSummary {
  distill_hard_needles: number
  distill_needles: number
  distill_fingerprints: number
  distill_extract_rules: number
  distill_structure_rules: number
  hard_policy_by_category: Record<string, number>
  hard_policy_total: number
  layers: string[]
}

export interface RiskDistillStatus {
  enabled: boolean
  mode: RiskDistillMode
  distill_enabled: boolean
  hard_policy_enabled: boolean
  custom_needle_count: number
  custom_regex_count: number
  evaluated_total: number
  matched_total: number
  blocked_total: number
  observed_total: number
  strike_total: number
  auto_disposed_total: number
  last_hit_at?: string
  last_layer?: string
  last_category?: string
  builtin_summary: RiskDistillBuiltinRuleSummary
}

export interface RiskDistillRuleMatch {
  layer: string
  category: string
  detail: string
  strike: boolean
}

export interface RiskDistillTestRequest {
  protocol: string
  payload: string
  config?: RiskDistillConfig
}

export interface RiskDistillTestResult {
  parsed: boolean
  matched: boolean
  would_block: boolean
  effective_action: string
  coding_agent: boolean
  base64_expanded: boolean
  elapsed_us: number
  match?: RiskDistillRuleMatch
  block_message?: string
}

export interface RiskDistillEvidenceMessage {
  index: number
  role: string
  content: string
  matched?: boolean
  truncated?: boolean
}

export interface RiskDistillConversationEvidence {
  version: number
  total_messages: number
  omitted_messages?: number
  preview?: string
  decoded_excerpt?: string
  system_truncated?: boolean
  messages: RiskDistillEvidenceMessage[]
}

export interface RiskDistillLog {
  id: number
  request_id: string
  user_id?: number
  user_email: string
  api_key_id?: number
  api_key_name: string
  group_id?: number
  group_name: string
  endpoint: string
  provider: string
  protocol: string
  model: string
  mode: string
  action: string
  layer: string
  category: string
  detail: string
  strike: boolean
  strike_count: number
  auto_disposed: boolean
  coding_agent: boolean
  base64_expanded: boolean
  request_stage: string
  input_excerpt: string
  has_evidence?: boolean
  evidence_preview?: string
  evidence?: RiskDistillConversationEvidence
  created_at: string
}

export interface ListRiskDistillLogsParams {
  page?: number
  page_size?: number
  action?: string
  layer?: string
  category?: string
  user_id?: number
  search?: string
}

export interface RiskDistillLogListResult {
  items: RiskDistillLog[]
  total: number
  page: number
  page_size: number
  pages: number
}

export async function getConfig(): Promise<RiskDistillConfig> {
  const { data } = await apiClient.get<RiskDistillConfig>('/admin/risk-control/distill/config')
  return data
}

export async function updateConfig(payload: UpdateRiskDistillConfig): Promise<RiskDistillConfig> {
  const { data } = await apiClient.put<RiskDistillConfig>('/admin/risk-control/distill/config', payload)
  return data
}

export async function getStatus(): Promise<RiskDistillStatus> {
  const { data } = await apiClient.get<RiskDistillStatus>('/admin/risk-control/distill/status')
  return data
}

export async function testPayload(payload: RiskDistillTestRequest): Promise<RiskDistillTestResult> {
  const { data } = await apiClient.post<RiskDistillTestResult>('/admin/risk-control/distill/test', payload)
  return data
}

export async function resetUserStrikes(userId: number): Promise<{ reset: boolean; user_id: number }> {
  const { data } = await apiClient.delete<{ reset: boolean; user_id: number }>(
    `/admin/risk-control/distill/strikes/${userId}`
  )
  return data
}

export async function listLogs(params?: ListRiskDistillLogsParams): Promise<RiskDistillLogListResult> {
  const { data } = await apiClient.get<RiskDistillLogListResult>('/admin/risk-control/distill/logs', { params })
  return data
}

export async function getLog(id: number): Promise<RiskDistillLog> {
  const { data } = await apiClient.get<RiskDistillLog>(`/admin/risk-control/distill/logs/${id}`)
  return data
}

export const riskDistillAPI = {
  getConfig,
  updateConfig,
  getStatus,
  testPayload,
  resetUserStrikes,
  listLogs,
  getLog,
}

export default riskDistillAPI
