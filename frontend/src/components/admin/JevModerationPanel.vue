<template>
  <div class="space-y-6" data-test="jev-moderation-panel">
    <div class="card">
      <div class="flex flex-col gap-4 p-6 lg:flex-row lg:items-center lg:justify-between">
        <div>
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.title') }}</h2>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.subtitle') }}</p>
          <p class="mt-2 inline-flex items-center rounded-md bg-gray-100 px-2.5 py-1 text-xs font-medium text-gray-700 dark:bg-dark-700 dark:text-gray-200">
            {{ t('admin.jevModeration.currentEngine', { engine: engineLabel(configForm.engine) }) }}
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <button
            type="button"
            class="btn btn-secondary inline-flex items-center gap-2"
            :disabled="loading || statusLoading"
            @click="refreshStatus"
          >
            <Icon name="refresh" size="sm" :class="statusLoading ? 'animate-spin' : ''" />
            {{ t('admin.jevModeration.refreshStatus') }}
          </button>
          <button
            type="button"
            class="btn btn-secondary inline-flex items-center gap-2"
            data-test="open-jev-tester"
            @click="testModalOpen = true"
          >
            <Icon name="beaker" size="sm" />
            {{ t('admin.jevModeration.onlineTest') }}
          </button>
          <button
            type="button"
            class="btn btn-primary inline-flex items-center gap-2"
            data-test="open-jev-settings"
            @click="openSettingsModal"
          >
            <Icon name="cog" size="sm" />
            {{ t('admin.jevModeration.openSettings') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="loading && !loaded" class="card flex min-h-48 items-center justify-center p-8">
      <div class="h-7 w-7 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>

    <template v-else>
      <!-- 4 Overview Cards matching ContentModerationPanel -->
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <div class="card p-5">
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.overview.statusLabel') }}
              </p>
              <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
                {{ configForm.enabled ? t('admin.jevModeration.overview.enabled') : t('admin.jevModeration.overview.disabled') }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ modeLabel(configForm.mode) }} · {{ engineLabel(configForm.engine) }}
              </p>
            </div>
            <span
              class="inline-flex rounded-full px-2.5 py-0.5 text-xs font-medium"
              :class="configForm.enabled ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'"
            >
              {{ configForm.enabled ? t('admin.jevModeration.overview.enabled') : t('admin.jevModeration.overview.disabled') }}
            </span>
          </div>
        </div>

        <div class="card p-5">
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.overview.keysLabel') }}
              </p>
              <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
                {{ t('admin.jevModeration.overview.keysCount', { count: status?.api_key_total_count ?? savedKeyItems.length }) }}
              </p>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.overview.keysMeta', { avail: status?.api_key_available_count ?? 0, total: status?.api_key_total_count ?? savedKeyItems.length }) }}
              </p>
            </div>
            <button
              v-if="hasUnhealthyKeys"
              type="button"
              class="btn btn-secondary btn-sm shrink-0 text-xs"
              :disabled="resumingKeys"
              @click="handleResumeKeys"
            >
              {{ resumingKeys ? t('admin.jevModeration.overview.resumingKeys') : t('admin.jevModeration.overview.resumeKeys') }}
            </button>
          </div>
        </div>

        <div class="card p-5">
          <p class="text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
            {{ t('admin.jevModeration.overview.questionsLabel') }}
          </p>
          <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
            {{ t('admin.jevModeration.overview.questionsCount', { enabled: enabledQuestionCount, total: configForm.questions.length }) }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ configForm.all_groups ? t('admin.jevModeration.overview.scopeAllGroups') : t('admin.jevModeration.overview.scopeSelectedGroups', { count: configForm.group_ids.length }) }}
          </p>
        </div>

        <div class="card p-5">
          <p class="text-xs font-medium uppercase tracking-wider text-gray-500 dark:text-gray-400">
            {{ t('admin.jevModeration.overview.logsLabel') }}
          </p>
          <p class="mt-2 text-2xl font-bold text-gray-900 dark:text-white">
            {{ formatNumber(status?.log_count ?? pagination.total) }}
          </p>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ t('admin.jevModeration.overview.logsMeta') }}
          </p>
        </div>
      </div>

      <!-- Sync Metrics + API Key Pool Load -->
      <div class="card">
        <div class="flex flex-col gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.syncCard.title') }}</h3>
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.syncCard.subtitle') }}</p>
          </div>
          <span class="inline-flex w-fit items-center rounded-full bg-primary-50 px-2.5 py-1 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300">
            {{ t('admin.jevModeration.syncCard.badge') }}
          </span>
        </div>

        <div class="grid grid-cols-1 gap-6 p-6 xl:grid-cols-[minmax(0,440px)_1fr]">
          <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
            <div class="rounded-lg bg-sky-50 p-3.5 dark:bg-sky-900/15">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.active') }}</p>
              <p class="mt-1.5 text-xl font-bold text-sky-700 dark:text-sky-300">{{ formatNumber(status?.active ?? 0) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.syncCard.activeHint') }}</p>
            </div>
            <div class="rounded-lg bg-gray-50 p-3.5 dark:bg-dark-700/60">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.checked') }}</p>
              <p class="mt-1.5 text-xl font-bold text-gray-900 dark:text-white">{{ formatNumber(status?.checked_total ?? 0) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.syncCard.checkedHint') }}</p>
            </div>
            <div class="rounded-lg bg-emerald-50 p-3.5 dark:bg-emerald-900/15">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.allowed') }}</p>
              <p class="mt-1.5 text-xl font-bold text-emerald-700 dark:text-emerald-300">{{ formatNumber(status?.allowed_total ?? 0) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.syncCard.allowedHint') }}</p>
            </div>
            <div class="rounded-lg bg-rose-50 p-3.5 dark:bg-rose-900/15">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.flagged') }}</p>
              <p class="mt-1.5 text-xl font-bold text-rose-700 dark:text-rose-300">{{ formatNumber((status?.blocked_total ?? 0) + (status?.observed_total ?? 0)) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.syncCard.flaggedHint', { blocked: formatNumber(status?.blocked_total ?? 0), observed: formatNumber(status?.observed_total ?? 0) }) }}
              </p>
            </div>
            <div class="rounded-lg bg-amber-50 p-3.5 dark:bg-amber-900/15">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.nearMissAndCache') }}</p>
              <p class="mt-1.5 text-xl font-bold text-amber-700 dark:text-amber-300">{{ formatNumber(status?.near_miss_total ?? 0) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.syncCard.nearMissHint', { nearMiss: formatNumber(status?.near_miss_total ?? 0), cache: formatNumber(status?.cache_hits_total ?? 0) }) }}
              </p>
            </div>
            <div class="rounded-lg bg-purple-50 p-3.5 dark:bg-purple-900/15">
              <p class="text-xs text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.syncCard.errorsAndLatency') }}</p>
              <p class="mt-1.5 text-xl font-bold text-purple-700 dark:text-purple-300">{{ formatNumber(status?.errors_total ?? 0) }}</p>
              <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.syncCard.avgLatencyHint', { ms: formatNumber(status?.avg_latency_ms ?? 0) }) }}
              </p>
            </div>
          </div>

          <div class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.keyLoadCard.title') }}</h4>
              <span class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.keyLoadCard.summary', { avail: status?.api_key_available_count ?? 0, total: status?.api_key_total_count ?? 0, active: status?.api_key_active_calls ?? 0, calls: formatNumber(status?.api_key_total_calls ?? 0) }) }}
              </span>
            </div>

            <div v-if="(status?.api_key_loads?.length ?? 0) > 0" class="space-y-2.5">
              <div
                v-for="item in status?.api_key_loads"
                :key="item.hash || item.index"
                class="rounded-lg border border-gray-100 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-700/40"
              >
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div class="flex items-center gap-2">
                    <span class="font-mono text-xs font-semibold text-gray-700 dark:text-gray-200">#{{ item.index + 1 }} {{ item.masked }}</span>
                    <span class="inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-medium" :class="keyStatusBadgeClass(item.status)">
                      <span class="h-1.5 w-1.5 rounded-full" :class="keyStatusDotClass(item.status)"></span>
                      {{ keyStatusLabel(item) }}
                    </span>
                  </div>
                  <div class="flex flex-wrap items-center gap-4 text-xs text-gray-500 dark:text-gray-400">
                    <span>{{ t('admin.jevModeration.keyLoadCard.activeShort') }} <strong class="text-gray-900 dark:text-white">{{ item.active }}</strong></span>
                    <span>{{ t('admin.jevModeration.keyLoadCard.totalShort') }} <strong class="text-gray-900 dark:text-white">{{ formatNumber(item.total) }}</strong></span>
                    <span>{{ t('admin.jevModeration.keyLoadCard.successShort') }} <strong class="text-emerald-600 dark:text-emerald-400">{{ formatNumber(item.success) }}</strong></span>
                    <span>{{ t('admin.jevModeration.keyLoadCard.errorShort') }} <strong class="text-rose-600 dark:text-rose-400">{{ formatNumber(item.errors) }}</strong></span>
                    <span>{{ t('admin.jevModeration.keyLoadCard.avgShort') }} <strong class="text-gray-900 dark:text-white">{{ formatNumber(item.avg_latency_ms) }} ms</strong></span>
                    <span>{{ t('admin.jevModeration.keyLoadCard.lastShort') }} <strong class="text-gray-900 dark:text-white">{{ formatNumber(item.last_latency_ms) }} ms</strong></span>
                  </div>
                </div>
                <div class="mt-2.5 h-1.5 overflow-hidden rounded-full bg-white dark:bg-dark-900">
                  <div class="h-full rounded-full bg-sky-500 transition-all" :style="{ width: `${Math.min(100, Math.max(2, item.load_percent || 0))}%` }"></div>
                </div>
              </div>
            </div>
            <p v-else class="rounded-lg bg-gray-50 p-4 text-sm text-gray-500 dark:bg-dark-700/50 dark:text-gray-400">
              {{ t('admin.jevModeration.keyLoadCard.empty') }}
            </p>
          </div>
        </div>
      </div>

      <!-- Logs Table -->
      <div class="card">
        <div class="flex flex-col gap-4 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.logsCard.title') }}</h3>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.logsCard.subtitle') }}</p>
            </div>
            <button type="button" class="btn btn-secondary inline-flex items-center gap-2" :disabled="logsLoading" @click="loadLogs">
              <Icon name="refresh" size="sm" :class="logsLoading ? 'animate-spin' : ''" />
              {{ t('admin.jevModeration.logsCard.refresh') }}
            </button>
          </div>

          <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
            <Select v-model="logFilters.action" :options="actionFilterOptions" @change="reloadLogsFirstPage" />
            <Select v-model="logFilters.hit_question_id" :options="questionFilterOptions" @change="reloadLogsFirstPage" />
            <input
              v-model.trim="logFilters.search"
              type="search"
              class="input"
              :placeholder="t('admin.jevModeration.logsCard.searchPlaceholder')"
              @keyup.enter="reloadLogsFirstPage"
              @change="reloadLogsFirstPage"
            />
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-100 dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-900/40">
              <tr class="text-left text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.time') }}</th>
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.userKey') }}</th>
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.modelEndpoint') }}</th>
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.engineAction') }}</th>
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.score') }}</th>
                <th class="px-4 py-3">{{ t('admin.jevModeration.logsCard.columns.evidence') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 text-sm dark:divide-dark-700">
              <tr v-if="!logsLoading && logs.length === 0">
                <td colspan="6" class="px-4 py-10 text-center text-sm text-gray-500 dark:text-gray-400">
                  {{ t('admin.jevModeration.logsCard.empty') }}
                </td>
              </tr>
              <tr v-for="row in logs" :key="row.id" class="hover:bg-gray-50/70 dark:hover:bg-dark-800/50">
                <td class="whitespace-nowrap px-4 py-3 text-xs text-gray-600 dark:text-gray-300">
                  {{ formatDateTimeValue(row.created_at) }}
                </td>
                <td class="px-4 py-3">
                  <p class="text-xs font-medium text-gray-900 dark:text-white">{{ row.user_email || (row.user_id ? `#${row.user_id}` : '-') }}</p>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ row.api_key_name || '-' }}</p>
                </td>
                <td class="px-4 py-3">
                  <p class="font-mono text-xs text-gray-900 dark:text-white">{{ row.model || '-' }}</p>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ row.group_name || (row.group_id ? `#${row.group_id}` : '-') }}</p>
                </td>
                <td class="px-4 py-3">
                  <span class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium" :class="actionBadgeClass(row.action)">
                    {{ actionLabel(row.action) }}
                  </span>
                  <p class="mt-1 text-[11px] text-gray-500 dark:text-gray-400">{{ row.engine }}{{ row.upstream_latency_ms ? ` · ${row.upstream_latency_ms} ms` : '' }}</p>
                </td>
                <td class="px-4 py-3">
                  <p class="font-mono text-xs font-medium text-gray-900 dark:text-white">{{ row.hit_question_id || '-' }}</p>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                    {{ row.lowest_score.toFixed(3) }} · {{ t('admin.jevModeration.logsCard.scoreDetail', { threshold: row.threshold.toFixed(2) }) }}
                  </p>
                </td>
                <td class="px-4 py-3">
                  <div class="flex items-start justify-between gap-2">
                    <p class="max-w-md truncate text-xs text-gray-600 dark:text-gray-300">
                      {{ row.reason || row.evidence_preview || row.error || '-' }}
                    </p>
                    <button
                      type="button"
                      class="shrink-0 text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
                      @click="openEvidenceModal(row)"
                    >
                      {{ t('admin.jevModeration.logsCard.viewEvidence') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="onPageChange"
          @update:pageSize="onPageSizeChange"
        />
      </div>
    </template>

    <!-- Evidence Modal -->
    <BaseDialog :show="evidenceModalOpen" :title="t('admin.jevModeration.evidenceModal.title')" width="extra-wide" @close="evidenceModalOpen = false">
      <div v-if="activeEvidenceRow" class="space-y-4">
        <div class="grid grid-cols-1 gap-3 rounded-lg bg-gray-50 p-4 text-xs dark:bg-dark-900/40 md:grid-cols-3">
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.requestId') }}</span>
            <p class="mt-0.5 font-mono text-gray-900 dark:text-white">{{ activeEvidenceRow.request_id || '-' }}</p>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.time') }}</span>
            <p class="mt-0.5 text-gray-900 dark:text-white">{{ formatDateTimeValue(activeEvidenceRow.created_at) }}</p>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.user') }}</span>
            <p class="mt-0.5 text-gray-900 dark:text-white">{{ activeEvidenceRow.user_email || '-' }} / {{ activeEvidenceRow.api_key_name || '-' }}</p>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.model') }}</span>
            <p class="mt-0.5 font-mono text-gray-900 dark:text-white">{{ activeEvidenceRow.model || '-' }} ({{ activeEvidenceRow.protocol || '-' }})</p>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.action') }}</span>
            <p class="mt-0.5 text-gray-900 dark:text-white">{{ actionLabel(activeEvidenceRow.action) }} · {{ activeEvidenceRow.engine }}</p>
          </div>
          <div>
            <span class="text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.evidenceModal.lowestScore') }}</span>
            <p class="mt-0.5 font-mono text-gray-900 dark:text-white">{{ activeEvidenceRow.lowest_score.toFixed(3) }} / {{ activeEvidenceRow.threshold.toFixed(2) }}</p>
          </div>
        </div>

        <div v-if="activeEvidenceRow.reason || activeEvidenceRow.evidence_quote" class="rounded-lg border border-gray-100 p-4 text-xs dark:border-dark-700">
          <p class="font-semibold text-gray-700 dark:text-gray-200">{{ t('admin.jevModeration.evidenceModal.reason') }}</p>
          <p class="mt-1 text-gray-800 dark:text-gray-100">{{ activeEvidenceRow.reason || '-' }}</p>
          <p v-if="activeEvidenceRow.evidence_quote" class="mt-2 font-mono text-amber-700 dark:text-amber-300">
            {{ t('admin.jevModeration.evidenceModal.quote') }}: {{ activeEvidenceRow.evidence_quote }}
          </p>
        </div>

        <div v-if="Object.keys(activeEvidenceRow.question_scores || {}).length > 0" class="space-y-2 rounded-lg border border-gray-100 p-4 dark:border-dark-700">
          <p class="text-xs font-semibold text-gray-700 dark:text-gray-200">{{ t('admin.jevModeration.evidenceModal.scoresTitle') }}</p>
          <div v-for="(score, qid) in activeEvidenceRow.question_scores" :key="qid" class="flex items-center gap-3 text-xs">
            <span class="w-32 font-mono text-gray-700 dark:text-gray-300">{{ qid }}</span>
            <div class="h-2 flex-1 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
              <div
                class="h-full rounded-full"
                :class="score >= activeEvidenceRow.threshold ? 'bg-emerald-500' : 'bg-rose-500'"
                :style="{ width: `${Math.round(score * 100)}%` }"
              ></div>
            </div>
            <span class="w-12 text-right font-mono font-semibold">{{ score.toFixed(3) }}</span>
          </div>
        </div>

        <div v-if="activeEvidenceRow.evidence?.messages?.length" class="space-y-2">
          <p class="text-xs font-semibold text-gray-700 dark:text-gray-200">{{ t('admin.jevModeration.evidenceModal.transcriptTitle') }}</p>
          <div class="max-h-80 space-y-2 overflow-y-auto rounded-lg border border-gray-100 p-3 dark:border-dark-700">
            <div
              v-for="msg in activeEvidenceRow.evidence.messages"
              :key="msg.index"
              class="rounded-lg p-3 text-xs"
              :class="msg.matched ? 'border border-rose-200 bg-rose-50/70 dark:border-rose-800 dark:bg-rose-950/30' : 'bg-gray-50 dark:bg-dark-900/40'"
            >
              <div class="mb-1 flex items-center justify-between">
                <span class="font-semibold text-gray-700 dark:text-gray-200">
                  #{{ msg.index }} · {{ msg.role }}
                </span>
                <span v-if="msg.matched" class="rounded bg-rose-100 px-1.5 py-0.5 text-[10px] font-medium text-rose-700 dark:bg-rose-900/50 dark:text-rose-200">
                  {{ t('admin.jevModeration.evidenceModal.matchedBadge') }}
                </span>
              </div>
              <pre class="whitespace-pre-wrap break-words font-mono leading-relaxed text-gray-800 dark:text-gray-100">{{ msg.content }}</pre>
            </div>
          </div>
        </div>
        <p v-else class="text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.jevModeration.evidenceModal.noTranscript') }}
        </p>
      </div>
      <template #footer>
        <div class="flex justify-end">
          <button type="button" class="btn btn-secondary" @click="evidenceModalOpen = false">{{ t('common.close') }}</button>
        </div>
      </template>
    </BaseDialog>

    <!-- Online Tester Modal -->
    <BaseDialog :show="testModalOpen" :title="t('admin.jevModeration.testModal.title')" width="extra-wide" @close="testModalOpen = false">
      <div class="space-y-4">
        <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.testModal.subtitle') }}</p>
        <div>
          <label class="input-label">{{ t('admin.jevModeration.testModal.protocol') }}</label>
          <Select v-model="testForm.protocol" :options="protocolOptions" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.jevModeration.testModal.payload') }}</label>
          <textarea
            v-model="testForm.payload"
            rows="6"
            class="input font-mono text-xs"
            :placeholder="t('admin.jevModeration.testModal.payloadPlaceholder')"
          ></textarea>
        </div>

        <div v-if="testResult" class="space-y-3 rounded-lg border p-4" :class="testResult.allowed ? 'border-emerald-200 bg-emerald-50/50 dark:border-emerald-900/40 dark:bg-emerald-950/20' : 'border-rose-200 bg-rose-50/50 dark:border-rose-900/40 dark:bg-rose-950/20'">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="text-sm font-semibold" :class="testResult.allowed ? 'text-emerald-700 dark:text-emerald-300' : 'text-rose-700 dark:text-rose-300'">
              {{ testResult.allowed ? t('admin.jevModeration.testModal.resultAllowed') : t('admin.jevModeration.testModal.resultBlocked') }}
            </span>
            <span v-if="testResult.near_miss" class="rounded-full bg-amber-100 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200">
              {{ t('admin.jevModeration.testModal.nearMissBadge') }}
            </span>
          </div>
          <p class="text-xs text-gray-600 dark:text-gray-300">
            {{ t('admin.jevModeration.testModal.meta', { engine: testResult.engine, action: actionLabel(testResult.action), ms: testResult.elapsed_ms, score: testResult.lowest_score.toFixed(3), threshold: testResult.threshold.toFixed(2) }) }}
          </p>
          <p v-if="!testResult.allowed && configForm.mode === 'observe'" class="text-xs text-amber-700 dark:text-amber-300">
            {{ t('admin.jevModeration.testModal.resultObserveNote') }}
          </p>
          <p v-if="testResult.reason" class="text-xs text-gray-800 dark:text-gray-100">{{ testResult.reason }}</p>
          <p v-if="testResult.message" class="text-xs text-rose-700 dark:text-rose-300">
            {{ t('admin.jevModeration.testModal.blockMsgPreview', { msg: testResult.message }) }}
          </p>
          <p v-if="testResult.error" class="font-mono text-xs text-rose-600 dark:text-rose-400">{{ testResult.error }}</p>
          <div v-if="testResult.question_scores && Object.keys(testResult.question_scores).length > 0" class="space-y-1.5 pt-2">
            <p class="text-xs font-semibold text-gray-700 dark:text-gray-200">{{ t('admin.jevModeration.testModal.scores') }}</p>
            <div v-for="(sc, qid) in testResult.question_scores" :key="qid" class="flex items-center gap-3 text-xs">
              <span class="w-32 font-mono text-gray-700 dark:text-gray-300">{{ qid }}</span>
              <div class="h-2 flex-1 overflow-hidden rounded-full bg-white/80 dark:bg-dark-700">
                <div class="h-full rounded-full" :class="sc >= testResult.threshold ? 'bg-emerald-500' : 'bg-rose-500'" :style="{ width: `${Math.round(sc * 100)}%` }"></div>
              </div>
              <span class="w-12 text-right font-mono">{{ sc.toFixed(3) }}</span>
            </div>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" @click="testModalOpen = false">{{ t('common.close') }}</button>
          <button type="button" class="btn btn-primary" :disabled="testingPayload || !testForm.payload.trim()" @click="runPayloadTest">
            {{ testingPayload ? t('admin.jevModeration.testModal.running') : t('admin.jevModeration.testModal.run') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Settings Modal -->
    <BaseDialog :show="settingsOpen" :title="t('admin.jevModeration.settingsModal.title')" width="extra-wide" @close="settingsOpen = false">
      <div class="space-y-5">
        <div class="flex gap-2 overflow-x-auto border-b border-gray-100 pb-3 dark:border-dark-700">
          <button
            v-for="tab in settingsTabs"
            :key="tab.id"
            type="button"
            class="inline-flex whitespace-nowrap rounded-lg px-3 py-2 text-sm font-medium transition-colors"
            :class="activeSettingsTab === tab.id ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300' : 'text-gray-500 hover:bg-gray-50 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-dark-700 dark:hover:text-white'"
            @click="activeSettingsTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <!-- Tab 1: Basic & Engine -->
        <div v-if="activeSettingsTab === 'basic'" class="space-y-5">
          <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.enabled') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.enabledHint') }}</p>
              </div>
              <Toggle v-model="configForm.enabled" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.mode') }}</label>
              <Select v-model="configForm.mode" :options="modeOptions" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.engine') }}</label>
              <Select v-model="configForm.engine" :options="engineOptions" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.provider') }}</label>
              <Select v-model="configForm.provider" :options="providerOptions" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.baseUrl') }}</label>
              <input v-model.trim="configForm.base_url" type="url" class="input" placeholder="https://api.typesafe.ai" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.model') }}</label>
              <input v-model.trim="configForm.model" type="text" class="input" placeholder="jev-latest" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.proxyId') }}</label>
              <ProxySelector v-model="configForm.proxy_id" :proxies="proxies" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.timeoutMs') }}</label>
              <input v-model.number="configForm.timeout_ms" type="number" min="200" max="60000" class="input" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.safetyThreshold') }}</label>
              <input v-model.number="configForm.safety_threshold" type="number" min="0.05" max="0.95" step="0.01" class="input" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.nearMissBand') }}</label>
              <input v-model.number="configForm.near_miss_band" type="number" min="0" max="0.4" step="0.01" class="input" />
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.nearMissBandHint') }}</p>
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.maxStateChars') }}</label>
              <input v-model.number="configForm.max_state_chars" type="number" min="200" max="100000" class="input" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.cacheTtl') }}</label>
              <input v-model.number="configForm.cache_ttl_seconds" type="number" min="0" max="86400" class="input" />
            </div>

            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.failOpen') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.failOpenHint') }}</p>
              </div>
              <Toggle v-model="configForm.fail_open" />
            </div>

            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700">
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.higherIsSafer') }}</span>
              <Toggle v-model="configForm.higher_is_safer" />
            </div>
          </div>

          <div class="space-y-3 rounded-xl border border-gray-100 p-4 dark:border-dark-700">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.apiKeysTitle') }}</h4>
            <div v-if="savedKeyItems.length > 0" class="space-y-2">
              <p class="text-xs text-gray-500 dark:text-gray-400">
                {{ t('admin.jevModeration.settingsModal.existingKeys', { count: savedKeyItems.length }) }}
              </p>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="item in savedKeyItems"
                  :key="item.hash"
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-md border px-2.5 py-1 font-mono text-xs transition-colors"
                  :class="deletedKeyHashes.includes(item.hash) ? 'border-rose-300 bg-rose-50 text-rose-700 line-through dark:border-rose-700 dark:bg-rose-900/30 dark:text-rose-200' : 'border-gray-200 bg-gray-50 text-gray-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200'"
                  @click="toggleDeleteKeyHash(item.hash)"
                >
                  <span>#{{ item.index + 1 }} {{ item.masked }}</span>
                  <span>({{ deletedKeyHashes.includes(item.hash) ? t('admin.jevModeration.settingsModal.undoDelete') : t('admin.jevModeration.settingsModal.markDelete') }})</span>
                </button>
              </div>
            </div>
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.apiKeysMode') }}</label>
                <Select v-model="apiKeysMode" :options="apiKeysModeOptions" />
              </div>
              <div class="flex items-end pb-2">
                <label class="inline-flex cursor-pointer items-center gap-2 text-xs text-rose-600 dark:text-rose-400">
                  <input v-model="clearAllKeys" type="checkbox" class="rounded border-gray-300" />
                  <span>{{ t('admin.jevModeration.settingsModal.clearAllKeys') }}</span>
                </label>
              </div>
            </div>
            <textarea
              v-model="apiKeysInput"
              rows="3"
              class="input font-mono text-xs"
              :placeholder="t('admin.jevModeration.settingsModal.apiKeysPlaceholder')"
              :disabled="clearAllKeys"
            ></textarea>
          </div>
        </div>

        <!-- Tab 2: Question Bank v2 & Prescreen -->
        <div v-else-if="activeSettingsTab === 'questions'" class="space-y-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.questionsTitle') }}</h4>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-secondary btn-sm" @click="addCustomQuestion">
                + {{ t('admin.jevModeration.settingsModal.addQuestion') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm text-amber-700 dark:text-amber-300" @click="resetDefaultQuestions">
                {{ t('admin.jevModeration.settingsModal.resetQuestions') }}
              </button>
            </div>
          </div>

          <div class="space-y-3">
            <div
              v-for="(q, idx) in configForm.questions"
              :key="idx"
              class="space-y-3 rounded-lg border border-gray-100 bg-gray-50/70 p-4 dark:border-dark-700 dark:bg-dark-900/30"
            >
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex flex-wrap items-center gap-4">
                  <label class="inline-flex items-center gap-2 text-xs font-medium text-gray-800 dark:text-gray-200">
                    <Toggle v-model="q.enabled" />
                    <span>{{ t('admin.jevModeration.settingsModal.questionEnabled') }}</span>
                  </label>
                  <label class="inline-flex items-center gap-2 text-xs font-medium text-gray-800 dark:text-gray-200">
                    <Toggle v-model="q.no_near_miss" />
                    <span>{{ t('admin.jevModeration.settingsModal.questionNoNearMiss') }}</span>
                  </label>
                </div>
                <button
                  v-if="!q.builtin"
                  type="button"
                  class="text-xs font-medium text-rose-600 hover:text-rose-700 dark:text-rose-400"
                  @click="removeQuestion(idx)"
                >
                  {{ t('admin.jevModeration.settingsModal.removeQuestion') }}
                </button>
              </div>
              <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
                <div>
                  <label class="input-label">{{ t('admin.jevModeration.settingsModal.questionId') }}</label>
                  <input v-model.trim="q.id" :disabled="q.builtin" type="text" class="input font-mono text-xs" />
                </div>
                <div>
                  <label class="input-label">{{ t('admin.jevModeration.settingsModal.questionLabel') }}</label>
                  <input v-model.trim="q.label" type="text" class="input text-xs" />
                </div>
                <div>
                  <label class="input-label">{{ t('admin.jevModeration.settingsModal.questionSummary') }}</label>
                  <input v-model.trim="q.summary" type="text" class="input text-xs" />
                </div>
              </div>
              <div>
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.questionInstructions') }}</label>
                <textarea v-model="q.instructions" rows="3" class="input font-mono text-xs"></textarea>
              </div>
            </div>
          </div>

          <div class="space-y-4 rounded-xl border border-gray-100 p-4 dark:border-dark-700">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.prescreenTitle') }}</h4>
            <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <div>
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.prescreenBaseUrl') }}</label>
                <input v-model.trim="configForm.prescreen.base_url" type="url" class="input" />
              </div>
              <div>
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.prescreenModel') }}</label>
                <input v-model.trim="configForm.prescreen.model" type="text" class="input" />
              </div>
              <div>
                <label class="input-label">
                  {{
                    t('admin.jevModeration.settingsModal.prescreenKey', {
                      status: configForm.prescreen.has_api_key
                        ? t('admin.jevModeration.settingsModal.prescreenKeyConfigured', { masked: configForm.prescreen.api_key_masked || '****' })
                        : t('admin.jevModeration.settingsModal.prescreenKeyEmpty'),
                    })
                  }}
                </label>
                <input v-model.trim="prescreenApiKeyInput" type="password" class="input font-mono text-xs" autocomplete="new-password" />
                <label class="mt-2 inline-flex cursor-pointer items-center gap-2 text-xs text-rose-600 dark:text-rose-400">
                  <input v-model="clearPrescreenApiKey" type="checkbox" class="rounded border-gray-300" />
                  <span>{{ t('admin.jevModeration.settingsModal.prescreenClearKey') }}</span>
                </label>
              </div>
              <div>
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.prescreenTimeout') }}</label>
                <input v-model.number="configForm.prescreen.timeout_ms" type="number" min="200" max="60000" class="input" />
              </div>
              <div class="lg:col-span-2">
                <label class="input-label">{{ t('admin.jevModeration.settingsModal.prescreenPrompt') }}</label>
                <textarea v-model="configForm.prescreen.system_prompt" rows="3" class="input font-mono text-xs"></textarea>
              </div>
            </div>
          </div>
        </div>

        <!-- Tab 3: Scope & Rule Boundaries -->
        <div v-else-if="activeSettingsTab === 'scope'" class="space-y-5">
          <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.hardRulesEnabled') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.hardRulesHint') }}</p>
              </div>
              <Toggle v-model="configForm.hard_rules_enabled" />
            </div>

            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.systemRewriteGuard') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.systemRewriteGuardHint') }}</p>
              </div>
              <Toggle v-model="configForm.system_rewrite_guard_enabled" />
            </div>
          </div>

          <div class="space-y-3 rounded-lg border border-gray-100 p-4 dark:border-dark-700">
            <div class="flex items-center justify-between">
              <span class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.allGroups') }}</span>
              <Toggle v-model="configForm.all_groups" />
            </div>
            <div v-if="!configForm.all_groups" class="space-y-2 pt-2">
              <p class="text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('admin.jevModeration.settingsModal.groupIds') }}</p>
              <div class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
                <label
                  v-for="g in groups"
                  :key="g.id"
                  class="flex cursor-pointer items-center gap-2 rounded-lg border border-gray-100 px-3 py-2 text-xs hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-800"
                >
                  <input
                    type="checkbox"
                    :checked="configForm.group_ids.includes(g.id)"
                    @change="toggleGroupSelection(g.id)"
                  />
                  <span class="truncate text-gray-800 dark:text-gray-200">#{{ g.id }} {{ g.name }}</span>
                </label>
              </div>
            </div>
          </div>

          <div class="space-y-3 rounded-lg border border-gray-100 p-4 dark:border-dark-700">
            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.modelFilterType') }}</label>
              <Select v-model="configForm.model_filter.type" :options="modelFilterOptions" />
            </div>
            <div v-if="configForm.model_filter.type !== 'all'">
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.modelFilterList') }}</label>
              <textarea v-model="modelFilterInput" rows="3" class="input font-mono text-xs"></textarea>
            </div>
          </div>
        </div>

        <!-- Tab 4: Response & Retention -->
        <div v-else-if="activeSettingsTab === 'response'" class="space-y-5">
          <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.blockStatus') }}</label>
              <Select v-model="configForm.block_status" :options="blockStatusOptions" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.blockPreset') }}</label>
              <Select :model-value="configForm.block_copy_preset" :options="blockPresetOptions" @update:model-value="onSelectBlockPreset" />
            </div>

            <div class="lg:col-span-2">
              <div class="mb-1 flex items-center justify-between gap-2">
                <label class="input-label mb-0">{{ t('admin.jevModeration.settingsModal.blockMessage') }}</label>
                <button
                  type="button"
                  class="text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300"
                  @click="onSelectBlockPreset('detail_template')"
                >
                  {{ t('admin.jevModeration.settingsModal.applyBlockMessageTemplate') }}
                </button>
              </div>
              <textarea v-model="configForm.block_message" rows="3" class="input text-sm"></textarea>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.blockMessageHint') }}</p>
            </div>

            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700 lg:col-span-2">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.exposeBlockKeyword') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.exposeBlockKeywordHint') }}</p>
              </div>
              <Toggle v-model="configForm.expose_block_keyword" />
            </div>

            <div class="flex items-center justify-between rounded-lg border border-gray-100 p-4 dark:border-dark-700 lg:col-span-2">
              <div>
                <p class="text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.jevModeration.settingsModal.recordNonHits') }}</p>
                <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.jevModeration.settingsModal.recordNonHitsHint') }}</p>
              </div>
              <Toggle v-model="configForm.record_non_hits" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.hitRetentionDays') }}</label>
              <input v-model.number="configForm.hit_retention_days" type="number" min="1" max="3650" class="input" />
            </div>

            <div>
              <label class="input-label">{{ t('admin.jevModeration.settingsModal.nonHitRetentionDays') }}</label>
              <input v-model.number="configForm.non_hit_retention_days" type="number" min="1" max="365" class="input" />
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" @click="settingsOpen = false">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="saveConfig">
            {{ saving ? t('admin.jevModeration.settingsModal.saving') : t('admin.jevModeration.settingsModal.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import Pagination from '@/components/common/Pagination.vue'
import ProxySelector from '@/components/common/ProxySelector.vue'
import { adminAPI } from '@/api/admin'
import type {
  JevModerationAPIKeyItem,
  JevModerationAPIKeyLoad,
  JevModerationConfig,
  JevModerationEngine,
  JevModerationLog,
  JevModerationMode,
  JevModerationProvider,
  JevModerationQuestion,
  JevModerationStatus,
  JevModerationTestResult,
  JevModerationUpdateInput,
} from '@/api/admin/jevModeration'
import type { ContentModerationModelFilterType } from '@/api/admin/riskControl'
import type { AdminGroup, Proxy, SelectOption } from '@/types'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime as formatDateTimeValue } from '@/utils/format'

type JevSettingsTab = 'basic' | 'questions' | 'scope' | 'response'

const presetMessages: Record<string, string> = {
  commercial_warn: '当前请求触发站内安全合规审核规则，请调整对话内容或移除敏感指令后重新发送。',
  gentle: '抱歉，这段内容触发了上游通道的内容安全策略限制，当前会话暂不可直接继续，请更换提问方式或新建会话。',
  concise: '请求未通过内容合规审核，已拦截，请修改输入后重试。',
  support: '您的请求已触发安全风控规则并被安全网关拦截；如确认为正常开发或学术调试误报，请截图联系客服协助放行。',
  bilingual: 'Request blocked by JEV safety policy (请调整输入或移除违规指令后重试).',
  detail_template: '此会话触发风控拦截规则，拦截原因：{reason} 关键词：{keyword} 请更改对话请求！',
}

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const loaded = ref(false)
const statusLoading = ref(false)
const logsLoading = ref(false)
const saving = ref(false)
const resumingKeys = ref(false)
const testingPayload = ref(false)

const settingsOpen = ref(false)
const activeSettingsTab = ref<JevSettingsTab>('basic')
const resetQuestionsRequested = ref(false)
const testModalOpen = ref(false)
const evidenceModalOpen = ref(false)
const activeEvidenceRow = ref<JevModerationLog | null>(null)

const status = ref<JevModerationStatus | null>(null)
const groups = ref<AdminGroup[]>([])
const proxies = ref<Proxy[]>([])
const savedKeyItems = ref<JevModerationAPIKeyItem[]>([])
const deletedKeyHashes = ref<string[]>([])
const apiKeysInput = ref('')
const apiKeysMode = ref<'append' | 'replace'>('append')
const clearAllKeys = ref(false)
const prescreenApiKeyInput = ref('')
const clearPrescreenApiKey = ref(false)
const modelFilterInput = ref('')

const logs = ref<JevModerationLog[]>([])
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const logFilters = reactive({ action: '', hit_question_id: '', search: '' })

const testForm = reactive({ protocol: 'openai_chat', payload: '' })
const testResult = ref<JevModerationTestResult | null>(null)

const configForm = reactive({
  enabled: false,
  mode: 'observe' as JevModerationMode,
  engine: 'jev' as JevModerationEngine,
  provider: 'jev' as JevModerationProvider,
  base_url: 'https://api.typesafe.ai',
  model: 'jev-latest',
  proxy_id: null as number | null,
  timeout_ms: 8000,
  fail_open: true,
  max_state_chars: 12000,
  cache_ttl_seconds: 300,
  safety_threshold: 0.5,
  near_miss_band: 0.08,
  higher_is_safer: true,
  questions: [] as JevModerationQuestion[],
  prescreen: {
    base_url: 'https://api.openai.com',
    model: 'gpt-4o-mini',
    timeout_ms: 4000,
    system_prompt: '',
    api_key_masked: '',
    has_api_key: false,
  },
  hard_rules_enabled: true,
  system_rewrite_guard_enabled: true,
  all_groups: true,
  group_ids: [] as number[],
  model_filter: { type: 'all' as ContentModerationModelFilterType, models: [] as string[] },
  block_status: 400,
  block_copy_preset: 'commercial_warn',
  block_message: presetMessages.commercial_warn,
  expose_block_keyword: false,
  record_non_hits: false,
  hit_retention_days: 90,
  non_hit_retention_days: 30,
})

const enabledQuestionCount = computed(() => configForm.questions.filter(q => q.enabled).length)
const hasUnhealthyKeys = computed(() => (status.value?.api_key_loads || []).some(k => k.status !== 'healthy'))

const settingsTabs = computed<Array<{ id: JevSettingsTab; label: string }>>(() => [
  { id: 'basic', label: t('admin.jevModeration.settingsModal.tabs.basic') },
  { id: 'questions', label: t('admin.jevModeration.settingsModal.tabs.questions') },
  { id: 'scope', label: t('admin.jevModeration.settingsModal.tabs.scope') },
  { id: 'response', label: t('admin.jevModeration.settingsModal.tabs.response') },
])

const modeOptions = computed<SelectOption[]>(() => [
  { value: 'observe', label: t('admin.jevModeration.modes.observe') },
  { value: 'pre_block', label: t('admin.jevModeration.modes.pre_block') },
  { value: 'off', label: t('admin.jevModeration.modes.off') },
])

const engineOptions = computed<SelectOption[]>(() => [
  { value: 'jev', label: t('admin.jevModeration.engines.jev') },
  { value: 'prescreen', label: t('admin.jevModeration.engines.prescreen') },
])

const providerOptions = computed<SelectOption[]>(() => [
  { value: 'jev', label: t('admin.jevModeration.providers.jev') },
  { value: 'laya', label: t('admin.jevModeration.providers.laya') },
  { value: 'modernbert', label: t('admin.jevModeration.providers.modernbert') },
])

const apiKeysModeOptions = computed<SelectOption[]>(() => [
  { value: 'append', label: t('admin.jevModeration.settingsModal.apiKeysAppend') },
  { value: 'replace', label: t('admin.jevModeration.settingsModal.apiKeysReplace') },
])

const modelFilterOptions = computed<SelectOption[]>(() => [
  { value: 'all', label: t('admin.jevModeration.settingsModal.modelFilterAll') },
  { value: 'include', label: t('admin.jevModeration.settingsModal.modelFilterInclude') },
  { value: 'exclude', label: t('admin.jevModeration.settingsModal.modelFilterExclude') },
])

const blockStatusOptions = computed<SelectOption[]>(() => [
  { value: 400, label: '400 Bad Request' },
  { value: 403, label: '403 Forbidden' },
])

const blockPresetOptions = computed<SelectOption[]>(() => [
  { value: 'commercial_warn', label: t('admin.jevModeration.settingsModal.presets.commercial_warn') },
  { value: 'gentle', label: t('admin.jevModeration.settingsModal.presets.gentle') },
  { value: 'concise', label: t('admin.jevModeration.settingsModal.presets.concise') },
  { value: 'support', label: t('admin.jevModeration.settingsModal.presets.support') },
  { value: 'bilingual', label: t('admin.jevModeration.settingsModal.presets.bilingual') },
  { value: 'detail_template', label: t('admin.jevModeration.settingsModal.presets.detail_template') },
])

const protocolOptions = computed<SelectOption[]>(() => [
  { value: 'plain_text', label: t('admin.jevModeration.testModal.protocols.plain_text') },
  { value: 'openai_chat', label: t('admin.jevModeration.testModal.protocols.openai_chat') },
  { value: 'openai_responses', label: t('admin.jevModeration.testModal.protocols.openai_responses') },
  { value: 'anthropic_messages', label: t('admin.jevModeration.testModal.protocols.anthropic_messages') },
  { value: 'gemini_generate_content', label: t('admin.jevModeration.testModal.protocols.gemini_generate_content') },
])

const actionFilterOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.jevModeration.logsCard.allActions') },
  { value: 'block', label: t('admin.jevModeration.logsCard.actions.block') },
  { value: 'observe_hit', label: t('admin.jevModeration.logsCard.actions.observe_hit') },
  { value: 'near_miss_allow', label: t('admin.jevModeration.logsCard.actions.near_miss_allow') },
  { value: 'hard_policy', label: t('admin.jevModeration.logsCard.actions.hard_policy') },
  { value: 'system_rewrite', label: t('admin.jevModeration.logsCard.actions.system_rewrite') },
  { value: 'error', label: t('admin.jevModeration.logsCard.actions.error') },
  { value: 'observe_allow', label: t('admin.jevModeration.logsCard.actions.observe_allow') },
  { value: 'allow', label: t('admin.jevModeration.logsCard.actions.allow') },
])

const questionFilterOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.jevModeration.logsCard.allQuestions') },
  ...configForm.questions.map(q => ({ value: q.id, label: `${q.label} (${q.id})` })),
])

function formatNumber(n: number | undefined | null): string {
  return Number(n || 0).toLocaleString()
}

function modeLabel(mode: string): string {
  if (mode === 'pre_block') return t('admin.jevModeration.modes.pre_block')
  if (mode === 'off') return t('admin.jevModeration.modes.off')
  return t('admin.jevModeration.modes.observe')
}

function engineLabel(engine: string): string {
  return engine === 'prescreen' ? t('admin.jevModeration.engines.prescreen') : t('admin.jevModeration.engines.jev')
}

function actionLabel(action: string): string {
  const map: Record<string, string> = {
    allow: t('admin.jevModeration.logsCard.actions.allow'),
    observe_allow: t('admin.jevModeration.logsCard.actions.observe_allow'),
    observe_hit: t('admin.jevModeration.logsCard.actions.observe_hit'),
    near_miss_allow: t('admin.jevModeration.logsCard.actions.near_miss_allow'),
    block: t('admin.jevModeration.logsCard.actions.block'),
    hard_policy: t('admin.jevModeration.logsCard.actions.hard_policy'),
    system_rewrite: t('admin.jevModeration.logsCard.actions.system_rewrite'),
    error: t('admin.jevModeration.logsCard.actions.error'),
  }
  return map[action] || action
}

function actionBadgeClass(action: string): string {
  switch (action) {
    case 'block':
    case 'hard_policy':
    case 'system_rewrite':
      return 'bg-rose-50 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300'
    case 'observe_hit':
      return 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
    case 'near_miss_allow':
      return 'bg-sky-50 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300'
    case 'error':
      return 'bg-purple-50 text-purple-700 dark:bg-purple-900/30 dark:text-purple-300'
    default:
      return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  }
}

function keyStatusBadgeClass(st: string): string {
  if (st === 'paused') return 'bg-rose-50 text-rose-700 dark:bg-rose-900/30 dark:text-rose-300'
  if (st === 'cooldown') return 'bg-amber-50 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
}

function keyStatusDotClass(st: string): string {
  if (st === 'paused') return 'bg-rose-500'
  if (st === 'cooldown') return 'bg-amber-500'
  return 'bg-emerald-500'
}

function keyStatusLabel(item: JevModerationAPIKeyLoad): string {
  if (item.status === 'paused') return t('admin.jevModeration.keyLoadCard.statusPaused')
  if (item.status === 'cooldown') return t('admin.jevModeration.keyLoadCard.statusCooldown', { sec: item.cooldown_sec || 0 })
  return t('admin.jevModeration.keyLoadCard.statusHealthy')
}

function applyConfig(cfg: JevModerationConfig) {
  configForm.enabled = cfg.enabled
  configForm.mode = cfg.mode
  configForm.engine = cfg.engine
  configForm.provider = cfg.provider
  configForm.base_url = cfg.base_url
  configForm.model = cfg.model
  configForm.proxy_id = cfg.proxy_id ?? null
  configForm.timeout_ms = cfg.timeout_ms
  configForm.fail_open = cfg.fail_open
  configForm.max_state_chars = cfg.max_state_chars
  configForm.cache_ttl_seconds = cfg.cache_ttl_seconds
  configForm.safety_threshold = cfg.safety_threshold
  configForm.near_miss_band = cfg.near_miss_band
  configForm.higher_is_safer = cfg.higher_is_safer
  configForm.questions = (cfg.questions || []).map(q => ({ ...q }))
  configForm.prescreen = {
    base_url: cfg.prescreen?.base_url || 'https://api.openai.com',
    model: cfg.prescreen?.model || 'gpt-4o-mini',
    timeout_ms: cfg.prescreen?.timeout_ms || 4000,
    system_prompt: cfg.prescreen?.system_prompt || '',
    api_key_masked: cfg.prescreen?.api_key_masked || '',
    has_api_key: Boolean(cfg.prescreen?.has_api_key),
  }
  configForm.hard_rules_enabled = cfg.hard_rules_enabled
  configForm.system_rewrite_guard_enabled = cfg.system_rewrite_guard_enabled
  configForm.all_groups = cfg.all_groups
  configForm.group_ids = [...(cfg.group_ids || [])]
  configForm.model_filter = {
    type: cfg.model_filter?.type || 'all',
    models: [...(cfg.model_filter?.models || [])],
  }
  modelFilterInput.value = (cfg.model_filter?.models || []).join('\n')
  configForm.block_status = cfg.block_status || 400
  configForm.block_copy_preset = cfg.block_copy_preset || 'commercial_warn'
  configForm.block_message = cfg.block_message || presetMessages.commercial_warn
  configForm.expose_block_keyword = cfg.expose_block_keyword ?? false
  configForm.record_non_hits = cfg.record_non_hits
  configForm.hit_retention_days = cfg.hit_retention_days
  configForm.non_hit_retention_days = cfg.non_hit_retention_days
  savedKeyItems.value = [...(cfg.api_key_items || [])]
}

async function loadInitial() {
  loading.value = true
  try {
    const [cfg, st, grp, prx] = await Promise.all([
      adminAPI.jevModeration.getConfig(),
      adminAPI.jevModeration.getStatus(),
      adminAPI.groups.getAll().catch(() => [] as AdminGroup[]),
      adminAPI.proxies.getAll().catch(() => [] as Proxy[]),
    ])
    applyConfig(cfg)
    status.value = st
    groups.value = grp
    proxies.value = prx
    loaded.value = true
    await loadLogs()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Load JEV moderation failed'))
  } finally {
    loading.value = false
  }
}

async function refreshStatus() {
  statusLoading.value = true
  try {
    status.value = await adminAPI.jevModeration.getStatus()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Refresh status failed'))
  } finally {
    statusLoading.value = false
  }
}

async function loadLogs() {
  logsLoading.value = true
  try {
    const res = await adminAPI.jevModeration.listLogs({
      page: pagination.page,
      page_size: pagination.page_size,
      action: logFilters.action || undefined,
      hit_question_id: logFilters.hit_question_id || undefined,
      search: logFilters.search || undefined,
    })
    logs.value = res.items || []
    pagination.total = res.total || 0
    pagination.page = res.page || 1
    pagination.page_size = res.page_size || 20
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Load logs failed'))
  } finally {
    logsLoading.value = false
  }
}

function reloadLogsFirstPage() {
  pagination.page = 1
  void loadLogs()
}

function onPageChange(p: number) {
  pagination.page = p
  void loadLogs()
}

function onPageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void loadLogs()
}

async function openEvidenceModal(row: JevModerationLog) {
  activeEvidenceRow.value = row
  evidenceModalOpen.value = true
  try {
    const detail = await adminAPI.jevModeration.getLog(row.id)
    activeEvidenceRow.value = detail
  } catch {
    // Keep summary row if detail fetch fails
  }
}

async function handleResumeKeys() {
  resumingKeys.value = true
  try {
    status.value = await adminAPI.jevModeration.resumeKeys()
    appStore.showSuccess(t('admin.jevModeration.overview.resumeSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Resume keys failed'))
  } finally {
    resumingKeys.value = false
  }
}

async function runPayloadTest() {
  testingPayload.value = true
  try {
    testResult.value = await adminAPI.jevModeration.testPayload({
      protocol: testForm.protocol,
      payload: testForm.payload,
    })
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Test failed'))
  } finally {
    testingPayload.value = false
  }
}

function openSettingsModal() {
  apiKeysInput.value = ''
  apiKeysMode.value = 'append'
  deletedKeyHashes.value = []
  clearAllKeys.value = false
  prescreenApiKeyInput.value = ''
  clearPrescreenApiKey.value = false
  resetQuestionsRequested.value = false
  activeSettingsTab.value = 'basic'
  settingsOpen.value = true
}

function toggleDeleteKeyHash(hash: string) {
  const idx = deletedKeyHashes.value.indexOf(hash)
  if (idx >= 0) {
    deletedKeyHashes.value.splice(idx, 1)
  } else {
    deletedKeyHashes.value.push(hash)
  }
}

function toggleGroupSelection(id: number) {
  const idx = configForm.group_ids.indexOf(id)
  if (idx >= 0) {
    configForm.group_ids.splice(idx, 1)
  } else {
    configForm.group_ids.push(id)
  }
}

function addCustomQuestion() {
  configForm.questions.push({
    id: `custom_${configForm.questions.length + 1}`,
    label: '自定义规则',
    summary: '',
    instructions: '',
    enabled: true,
    builtin: false,
    no_near_miss: false,
  })
}

function removeQuestion(idx: number) {
  configForm.questions.splice(idx, 1)
}

async function resetDefaultQuestions() {
  resetQuestionsRequested.value = true
  try {
    const updated = await adminAPI.jevModeration.updateConfig({ reset_questions: true })
    applyConfig(updated)
    resetQuestionsRequested.value = false
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Reset questions failed'))
  }
}

function onSelectBlockPreset(val: string | number | boolean | null) {
  const preset = String(val || 'commercial_warn')
  configForm.block_copy_preset = preset
  if (presetMessages[preset]) {
    configForm.block_message = presetMessages[preset]
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const newKeys = apiKeysInput.value
      .split(/[\n,]+/)
      .map(s => s.trim())
      .filter(Boolean)
    const modelList = modelFilterInput.value
      .split(/[\n,]+/)
      .map(s => s.trim())
      .filter(Boolean)

    const payload: JevModerationUpdateInput = {
      enabled: configForm.enabled,
      mode: configForm.mode,
      engine: configForm.engine,
      provider: configForm.provider,
      base_url: configForm.base_url,
      model: configForm.model,
      proxy_id: configForm.proxy_id ?? 0,
      timeout_ms: configForm.timeout_ms,
      fail_open: configForm.fail_open,
      max_state_chars: configForm.max_state_chars,
      cache_ttl_seconds: configForm.cache_ttl_seconds,
      safety_threshold: configForm.safety_threshold,
      near_miss_band: configForm.near_miss_band,
      higher_is_safer: configForm.higher_is_safer,
      questions: configForm.questions,
      prescreen: {
        base_url: configForm.prescreen.base_url,
        model: configForm.prescreen.model,
        timeout_ms: configForm.prescreen.timeout_ms,
        system_prompt: configForm.prescreen.system_prompt,
        clear_api_key: clearPrescreenApiKey.value,
        ...(prescreenApiKeyInput.value ? { api_key: prescreenApiKeyInput.value } : {}),
      },
      hard_rules_enabled: configForm.hard_rules_enabled,
      system_rewrite_guard_enabled: configForm.system_rewrite_guard_enabled,
      all_groups: configForm.all_groups,
      group_ids: configForm.group_ids,
      model_filter: {
        type: configForm.model_filter.type,
        models: modelList,
      },
      block_status: configForm.block_status,
      block_copy_preset: configForm.block_copy_preset,
      block_message: configForm.block_message,
      expose_block_keyword: configForm.expose_block_keyword,
      record_non_hits: configForm.record_non_hits,
      hit_retention_days: configForm.hit_retention_days,
      non_hit_retention_days: configForm.non_hit_retention_days,
      clear_api_keys: clearAllKeys.value,
      api_keys_mode: apiKeysMode.value,
      ...(newKeys.length > 0 ? { api_keys: newKeys } : {}),
      ...(deletedKeyHashes.value.length > 0 ? { delete_api_key_hashes: deletedKeyHashes.value } : {}),
    }

    const updated = await adminAPI.jevModeration.updateConfig(payload)
    applyConfig(updated)
    settingsOpen.value = false
    appStore.showSuccess(t('admin.jevModeration.settingsModal.saved'))
    await Promise.all([refreshStatus(), loadLogs()])
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, 'Save JEV config failed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadInitial()
})
</script>
