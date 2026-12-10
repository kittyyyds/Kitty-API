<template>
  <section class="space-y-6" data-test="risk-distill-panel" aria-labelledby="risk-distill-heading">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 id="risk-distill-heading" class="text-lg font-semibold text-gray-900 dark:text-white">
            {{ t('admin.riskDistill.title') }}
          </h2>
          <span
            class="inline-flex items-center rounded-full bg-emerald-50 px-2.5 py-0.5 text-xs font-medium text-emerald-700 ring-1 ring-inset ring-emerald-600/20 dark:bg-emerald-950/50 dark:text-emerald-300 dark:ring-emerald-400/20"
          >
            {{ t('admin.riskDistill.independentBadge') }}
          </span>
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ t('admin.riskDistill.description') }}
        </p>
      </div>
      <div class="flex shrink-0 flex-wrap items-center gap-2">
        <button
          type="button"
          class="btn btn-secondary inline-flex items-center gap-1.5"
          :disabled="loading"
          @click="loadAll"
        >
          {{ t('admin.riskDistill.refresh') }}
        </button>
        <button
          type="button"
          class="btn btn-primary inline-flex items-center gap-1.5"
          :disabled="saving || !loaded"
          data-test="save-risk-distill"
          @click="save"
        >
          {{ saving ? t('common.saving') : t('admin.riskDistill.save') }}
        </button>
      </div>
    </div>

    <div v-if="loading && !loaded" class="flex min-h-32 items-center justify-center">
      <div class="h-6 w-6 animate-spin rounded-full border-b-2 border-primary-600"></div>
    </div>

    <template v-else-if="loaded">
      <!-- Live status & builtin rule summary -->
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6" data-test="risk-distill-metrics">
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.evaluated') }}</p>
          <p class="mt-1 text-lg font-semibold text-gray-900 dark:text-white">{{ status?.evaluated_total ?? 0 }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.matched') }}</p>
          <p class="mt-1 text-lg font-semibold text-amber-600 dark:text-amber-400">{{ status?.matched_total ?? 0 }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.blocked') }}</p>
          <p class="mt-1 text-lg font-semibold text-red-600 dark:text-red-400">{{ status?.blocked_total ?? 0 }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.observed') }}</p>
          <p class="mt-1 text-lg font-semibold text-sky-600 dark:text-sky-400">{{ status?.observed_total ?? 0 }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.strikes') }}</p>
          <p class="mt-1 text-lg font-semibold text-orange-600 dark:text-orange-400">{{ status?.strike_total ?? 0 }}</p>
        </div>
        <div class="rounded-lg border border-gray-100 bg-white px-3.5 py-3 shadow-sm dark:border-dark-700 dark:bg-dark-800">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.statusOverview.disposed') }}</p>
          <p class="mt-1 text-lg font-semibold text-rose-600 dark:text-rose-400">{{ status?.auto_disposed_total ?? 0 }}</p>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-gray-200/80 bg-gray-50/70 px-4 py-2.5 text-xs text-gray-600 dark:border-dark-700 dark:bg-dark-800/60 dark:text-gray-300">
        <span>
          {{
            t('admin.riskDistill.statusOverview.builtinSummary', {
              distill: 6,
              policy: status?.builtin_summary?.hard_policy_total ?? 25,
            })
          }}
        </span>
        <span>
          {{
            status?.last_layer
              ? t('admin.riskDistill.statusOverview.lastHit', { layer: formatLayerName(status.last_layer) })
              : t('admin.riskDistill.statusOverview.noHitYet')
          }}
        </span>
      </div>

      <!-- Core switches -->
      <div class="card space-y-5 p-5">
        <div class="flex items-center justify-between gap-4">
          <div>
            <label class="text-sm font-medium text-gray-900 dark:text-white">
              {{ t('admin.riskDistill.fields.enabled') }}
            </label>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.riskDistill.fields.enabledHint') }}
            </p>
          </div>
          <Toggle v-model="form.enabled" data-test="risk-distill-enabled" />
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div>
            <label class="input-label">{{ t('admin.riskDistill.fields.mode') }}</label>
            <select v-model="form.mode" class="input" data-test="risk-distill-mode">
              <option value="enforce">{{ t('admin.riskDistill.fields.modeEnforce') }}</option>
              <option value="observe">{{ t('admin.riskDistill.fields.modeObserve') }}</option>
              <option value="off">{{ t('admin.riskDistill.fields.modeOff') }}</option>
            </select>
          </div>
          <div>
            <label class="input-label">{{ t('admin.riskDistill.fields.blockStatus') }}</label>
            <input v-model.number="form.block_status" type="number" min="400" max="451" class="input" />
          </div>
          <div class="md:col-span-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <label class="input-label mb-0">{{ t('admin.riskDistill.fields.blockMessage') }}</label>
              <button
                type="button"
                class="text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300"
                @click="form.block_message = RISK_DISTILL_BLOCK_MESSAGE_TEMPLATE"
              >
                {{ t('admin.riskDistill.fields.applyBlockMessageTemplate') }}
              </button>
            </div>
            <input v-model="form.block_message" type="text" maxlength="512" class="input" data-test="risk-distill-block-message" />
            <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.blockMessageHint') }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-4 border-t border-gray-100 pt-4 dark:border-dark-700 md:grid-cols-2">
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.distillEnabled') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.distillEnabledHint') }}</p>
            </div>
            <Toggle v-model="form.distill_enabled" />
          </div>

          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.hardPolicyEnabled') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.hardPolicyEnabledHint') }}</p>
            </div>
            <Toggle v-model="form.hard_policy_enabled" />
          </div>

          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.includeSystem') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.includeSystemHint') }}</p>
            </div>
            <Toggle v-model="form.include_system" />
          </div>

          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.recordLogs') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.recordLogsHint') }}</p>
            </div>
            <Toggle v-model="form.record_logs" />
          </div>

          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.captureEvidence') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.captureEvidenceHint') }}</p>
            </div>
            <Toggle v-model="form.capture_evidence" data-test="risk-distill-capture-evidence" />
          </div>

          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-medium text-gray-800 dark:text-gray-200">{{ t('admin.riskDistill.fields.exposeBlockKeyword') }}</p>
              <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.fields.exposeBlockKeywordHint') }}</p>
            </div>
            <Toggle v-model="form.expose_block_keyword" data-test="risk-distill-expose-block-keyword" />
          </div>
        </div>
      </div>

      <!-- Strike policy -->
      <div class="card space-y-4 p-5">
        <div>
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.riskDistill.strike.title') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.strike.hint') }}</p>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <label class="input-label">{{ t('admin.riskDistill.strike.mode') }}</label>
            <select v-model="form.strike_policy.mode" class="input" data-test="risk-distill-strike-mode">
              <option value="count_only">{{ t('admin.riskDistill.strike.modes.count_only') }}</option>
              <option value="temp_ban_user">{{ t('admin.riskDistill.strike.modes.temp_ban_user') }}</option>
              <option value="disable_api_key">{{ t('admin.riskDistill.strike.modes.disable_api_key') }}</option>
              <option value="permanent_ban_user">{{ t('admin.riskDistill.strike.modes.permanent_ban_user') }}</option>
            </select>
          </div>
          <div>
            <label class="input-label">{{ t('admin.riskDistill.strike.windowSeconds') }}</label>
            <input v-model.number="form.strike_policy.window_seconds" type="number" min="60" max="2592000" class="input" />
          </div>
          <div>
            <label class="input-label">{{ t('admin.riskDistill.strike.threshold') }}</label>
            <input v-model.number="form.strike_policy.threshold" type="number" min="1" max="100" class="input" />
          </div>
          <div v-if="form.strike_policy.mode === 'temp_ban_user'">
            <label class="input-label">{{ t('admin.riskDistill.strike.tempBanMinutes') }}</label>
            <input v-model.number="form.strike_policy.temp_ban_minutes" type="number" min="1" max="43200" class="input" />
          </div>
        </div>

        <div class="flex flex-wrap items-end gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
          <div class="w-48">
            <label class="input-label">{{ t('admin.riskDistill.strike.resetTitle') }}</label>
            <input
              v-model="resetUserIdInput"
              type="number"
              min="1"
              class="input"
              :placeholder="t('admin.riskDistill.strike.resetPlaceholder')"
            />
          </div>
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="resettingStrikes || !parsedResetUserId"
            @click="handleResetStrikes"
          >
            {{ t('admin.riskDistill.strike.resetBtn') }}
          </button>
        </div>
      </div>

      <!-- Custom needles, regexes & exemptions -->
      <div class="card grid grid-cols-1 gap-5 p-5 lg:grid-cols-2">
        <div>
          <label class="input-label">{{ t('admin.riskDistill.fields.customHardNeedles') }}</label>
          <textarea
            v-model="customNeedlesText"
            rows="4"
            class="input font-mono text-xs"
            :placeholder="t('admin.riskDistill.fields.customHardNeedlesPlaceholder')"
          />
        </div>
        <div>
          <label class="input-label">{{ t('admin.riskDistill.fields.customRegexes') }}</label>
          <textarea
            v-model="customRegexesText"
            rows="4"
            class="input font-mono text-xs"
            :placeholder="t('admin.riskDistill.fields.customRegexesPlaceholder')"
          />
        </div>
        <div>
          <label class="input-label">{{ t('admin.riskDistill.fields.exemptUserIds') }}</label>
          <textarea
            v-model="exemptUsersText"
            rows="3"
            class="input font-mono text-xs"
            placeholder="1001, 1002"
          />
        </div>
        <div class="space-y-2">
          <label class="input-label">{{ t('admin.riskDistill.fields.groupScopeMode') }}</label>
          <select
            v-model="form.group_scope_mode"
            class="input"
            data-test="risk-distill-group-scope-mode"
          >
            <option value="all_except_exempt">
              {{ t('admin.riskDistill.fields.groupScopeAllExceptExempt') }}
            </option>
            <option value="include_only">
              {{ t('admin.riskDistill.fields.groupScopeIncludeOnly') }}
            </option>
          </select>
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {{
              isIncludeOnlyGroupScope
                ? t('admin.riskDistill.fields.groupScopeIncludeOnlyHint')
                : t('admin.riskDistill.fields.groupScopeAllExceptExemptHint')
            }}
          </p>
        </div>
        <div class="space-y-2 lg:col-span-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <label class="input-label !mb-0">
              {{
                isIncludeOnlyGroupScope
                  ? t('admin.riskDistill.fields.targetGroupIds')
                  : t('admin.riskDistill.fields.exemptGroupIds')
              }}
            </label>
            <span class="text-xs text-gray-500 dark:text-gray-400" data-test="risk-distill-selected-group-count">
              {{ t('admin.riskDistill.fields.selectedGroupCount', { count: activeGroupIds.length }) }}
            </span>
          </div>
          <div
            v-if="displayedGroups.length > 0"
            class="flex max-h-40 flex-wrap gap-2 overflow-y-auto rounded-lg border border-gray-200 p-2.5 dark:border-dark-600"
            data-test="risk-distill-group-list"
          >
            <label
              v-for="g in displayedGroups"
              :key="g.id"
              class="inline-flex cursor-pointer items-center gap-1.5 rounded-md border px-2 py-1 text-xs"
              :class="
                g.unavailable || g.inactive
                  ? 'border-dashed border-amber-300 bg-amber-50/70 text-amber-800 dark:border-amber-700/70 dark:bg-amber-950/30 dark:text-amber-300'
                  : 'border-gray-200 text-gray-700 dark:border-dark-600 dark:text-gray-200'
              "
            >
              <input
                type="checkbox"
                class="rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :data-test="`risk-distill-group-${g.id}`"
                :checked="activeGroupIds.includes(g.id)"
                @change="toggleScopeGroup(g.id)"
              />
              <span>{{ g.unavailable ? `#${g.id}` : `${g.name} (#${g.id})` }}</span>
              <span
                v-if="g.unavailable"
                class="rounded bg-amber-100 px-1 py-0.5 text-[10px] font-medium text-amber-800 dark:bg-amber-900/50 dark:text-amber-200"
              >
                {{ t('admin.riskDistill.fields.groupUnavailableTag') }}
              </span>
              <span
                v-else-if="g.inactive"
                class="rounded bg-amber-100 px-1 py-0.5 text-[10px] font-medium text-amber-800 dark:bg-amber-900/50 dark:text-amber-200"
              >
                {{ t('admin.riskDistill.fields.groupInactiveTag') }}
              </span>
            </label>
          </div>
          <p v-else class="text-xs text-gray-400">{{ t('admin.riskDistill.fields.noGroups') }}</p>
          <p
            v-if="showTargetGroupsEmptyWarning"
            class="text-xs text-amber-600 dark:text-amber-400"
            data-test="risk-distill-target-groups-empty-warning"
          >
            {{ t('admin.riskDistill.fields.targetGroupsEmptyWarning') }}
          </p>
        </div>
      </div>

      <!-- Per-layer action overrides -->
      <div class="card space-y-3 p-5">
        <div>
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.riskDistill.layers.title') }}</h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.layers.hint') }}</p>
        </div>
        <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-3">
          <div
            v-for="layer in knownLayers"
            :key="layer"
            class="flex items-center justify-between gap-2 rounded-lg border border-gray-100 px-3 py-2 dark:border-dark-700"
          >
            <span class="truncate text-xs font-medium text-gray-700 dark:text-gray-200" :title="layer">{{ formatLayerName(layer) }}</span>
            <select
              :value="form.layer_actions[layer] || ''"
              class="rounded-md border border-gray-300 bg-white px-2 py-1 text-xs text-gray-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-200"
              @change="setLayerAction(layer, ($event.target as HTMLSelectElement).value)"
            >
              <option value="">{{ t('admin.riskDistill.layers.inherit') }}</option>
              <option value="enforce">{{ t('admin.riskDistill.layers.enforce') }}</option>
              <option value="observe">{{ t('admin.riskDistill.layers.observe') }}</option>
              <option value="off">{{ t('admin.riskDistill.layers.off') }}</option>
            </select>
          </div>
        </div>
      </div>

      <!-- Dry-run tester -->
      <div class="card space-y-4 p-5" data-test="risk-distill-tester">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('admin.riskDistill.tester.title') }}</h3>
          <div class="flex items-center gap-2">
            <select v-model="testProtocol" class="input !w-auto py-1 text-xs">
              <option value="anthropic_messages">{{ t('admin.riskDistill.tester.protocols.anthropic_messages') }}</option>
              <option value="openai_chat_completions">{{ t('admin.riskDistill.tester.protocols.openai_chat_completions') }}</option>
              <option value="openai_responses">{{ t('admin.riskDistill.tester.protocols.openai_responses') }}</option>
              <option value="gemini_generate_content">{{ t('admin.riskDistill.tester.protocols.gemini_generate_content') }}</option>
              <option value="plain_text">{{ t('admin.riskDistill.tester.protocols.plain_text') }}</option>
            </select>
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="testing || !testPayloadText.trim()"
              data-test="run-risk-distill-test"
              @click="runDryTest"
            >
              {{ testing ? t('admin.riskDistill.tester.running') : t('admin.riskDistill.tester.run') }}
            </button>
          </div>
        </div>
        <textarea
          v-model="testPayloadText"
          rows="4"
          class="input font-mono text-xs"
          :placeholder="t('admin.riskDistill.tester.payloadPlaceholder')"
        />
        <div
          v-if="testResult"
          class="rounded-lg border px-4 py-3 text-xs"
          :class="
            !testResult.parsed
              ? 'border-gray-200 bg-gray-50 text-gray-700 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
              : !testResult.matched
                ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-900/60 dark:bg-emerald-950/30 dark:text-emerald-200'
                : testResult.would_block
                  ? 'border-red-200 bg-red-50 text-red-800 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-200'
                  : 'border-amber-200 bg-amber-50 text-amber-800 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-200'
          "
          data-test="risk-distill-test-result"
        >
          <p v-if="!testResult.parsed" class="font-medium">{{ t('admin.riskDistill.tester.notParsed') }}</p>
          <p v-else-if="!testResult.matched" class="font-medium">{{ t('admin.riskDistill.tester.passed') }} ({{ testResult.elapsed_us }} μs)</p>
          <template v-else-if="testResult.match">
            <p class="font-semibold">
              {{ testResult.would_block ? t('admin.riskDistill.tester.wouldBlock') : t('admin.riskDistill.tester.wouldObserve') }}
            </p>
            <p class="mt-1">
              {{
                t('admin.riskDistill.tester.meta', {
                  layer: formatLayerName(testResult.match.layer),
                  category: formatCategoryName(testResult.match.category),
                  strike: String(testResult.match.strike),
                  coding: String(testResult.coding_agent),
                  b64: String(testResult.base64_expanded),
                  us: testResult.elapsed_us,
                })
              }}
            </p>
            <p class="mt-1 break-all font-mono">
              {{ t('admin.riskDistill.tester.detail', { detail: testResult.match.detail }) }}
            </p>
            <p v-if="testResult.block_message" class="mt-1 break-all font-medium">
              {{ t('admin.riskDistill.tester.blockMessagePreview', { msg: testResult.block_message }) }}
            </p>
          </template>
        </div>
      </div>

      <!-- Dedicated hit logs -->
      <div class="card space-y-4 p-5" data-test="risk-distill-logs">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('admin.riskDistill.logs.title') }}
            </h3>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('admin.riskDistill.logs.subtitle', { total: logsTotal }) }}
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <select
              v-model="logActionFilter"
              class="input !w-auto py-1 text-xs"
              data-test="risk-distill-logs-action"
              @change="loadLogs(1)"
            >
              <option value="all">{{ t('admin.riskDistill.logs.actions.all') }}</option>
              <option value="blocked">{{ t('admin.riskDistill.logs.actions.blocked') }}</option>
              <option value="observed">{{ t('admin.riskDistill.logs.actions.observed') }}</option>
              <option value="distill_block">{{ t('admin.riskDistill.logs.actions.distill_block') }}</option>
              <option value="hard_policy_block">{{ t('admin.riskDistill.logs.actions.hard_policy_block') }}</option>
              <option value="risk_distill_observe">{{ t('admin.riskDistill.logs.actions.risk_distill_observe') }}</option>
            </select>
            <input
              v-model="logSearch"
              type="text"
              class="input !w-56 py-1 text-xs"
              :placeholder="t('admin.riskDistill.logs.searchPlaceholder')"
              data-test="risk-distill-logs-search"
              @keyup.enter="loadLogs(1)"
            />
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="logsLoading"
              data-test="refresh-risk-distill-logs"
              @click="loadLogs(logsPage)"
            >
              {{ t('admin.riskDistill.logs.refresh') }}
            </button>
          </div>
        </div>

        <div v-if="logsLoading && logs.length === 0" class="py-8 text-center text-xs text-gray-500 dark:text-gray-400">
          {{ t('admin.riskDistill.logs.loading') }}
        </div>
        <div v-else-if="logs.length === 0" class="rounded-lg border border-dashed border-gray-200 py-8 text-center text-xs text-gray-500 dark:border-dark-700 dark:text-gray-400">
          {{ t('admin.riskDistill.logs.empty') }}
        </div>
        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-xs dark:divide-dark-700">
            <thead class="bg-gray-50/80 dark:bg-dark-800/70">
              <tr>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.time') }}</th>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.user') }}</th>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.request') }}</th>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.rule') }}</th>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.detail') }}</th>
                <th class="px-3 py-2 text-left font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.strike') }}</th>
                <th class="px-3 py-2 text-right font-medium text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.columns.evidence') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
              <tr v-for="item in logs" :key="item.id" class="hover:bg-gray-50/60 dark:hover:bg-dark-800/40">
                <td class="whitespace-nowrap px-3 py-2 text-gray-600 dark:text-gray-300">
                  {{ formatLogTime(item.created_at) }}
                </td>
                <td class="px-3 py-2">
                  <div class="font-medium text-gray-900 dark:text-white">{{ item.user_email || (item.user_id ? `#${item.user_id}` : '-') }}</div>
                  <div class="text-[11px] text-gray-500 dark:text-gray-400">{{ item.api_key_name || (item.api_key_id ? `Key #${item.api_key_id}` : '-') }}</div>
                </td>
                <td class="px-3 py-2">
                  <div class="text-gray-800 dark:text-gray-200">{{ item.group_name || (item.group_id ? `Group #${item.group_id}` : '-') }}</div>
                  <div class="font-mono text-[11px] text-gray-500 dark:text-gray-400">{{ item.model || '-' }}</div>
                </td>
                <td class="px-3 py-2">
                  <span
                    class="inline-flex rounded px-1.5 py-0.5 text-[11px] font-medium"
                    :class="
                      item.action === 'risk_distill_observe'
                        ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/30 dark:text-amber-300'
                        : 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300'
                    "
                  >
                    {{ formatLogAction(item.action) }}
                  </span>
                  <div class="mt-0.5 text-[11px] font-medium text-gray-600 dark:text-gray-300" :title="item.layer || item.category">{{ formatRuleName(item.layer, item.category) }}</div>
                </td>
                <td class="max-w-xs px-3 py-2 text-[11px] text-gray-700 dark:text-gray-300">
                  <div class="break-all font-mono font-medium text-gray-900 dark:text-gray-100">
                    {{ item.detail || item.input_excerpt || '-' }}
                  </div>
                  <p
                    v-if="item.evidence_preview"
                    class="mt-0.5 line-clamp-2 break-words text-[11px] text-gray-500 dark:text-gray-400"
                    data-test="risk-distill-log-preview"
                  >
                    {{ item.evidence_preview }}
                  </p>
                </td>
                <td class="whitespace-nowrap px-3 py-2" data-test="risk-distill-log-strike">
                  <span class="text-gray-700 dark:text-gray-300">{{ item.strike && item.strike_count > 0 ? `#${item.strike_count}` : '-' }}</span>
                  <span
                    v-if="item.auto_disposed"
                    class="ml-1.5 inline-flex rounded bg-rose-100 px-1.5 py-0.5 text-[10px] font-medium text-rose-700 dark:bg-rose-900/40 dark:text-rose-300"
                  >
                    {{ t('admin.riskDistill.logs.disposedBadge') }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-3 py-2 text-right">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded-md px-2.5 py-1 text-[11px] font-medium transition-colors"
                    :class="
                      item.has_evidence
                        ? 'border border-indigo-200 bg-indigo-50 text-indigo-700 hover:bg-indigo-100 dark:border-indigo-800 dark:bg-indigo-950/40 dark:text-indigo-300 dark:hover:bg-indigo-900/50'
                        : 'border border-gray-200 bg-white text-gray-600 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
                    "
                    data-test="view-risk-distill-evidence"
                    @click="openEvidenceModal(item)"
                  >
                    {{ item.has_evidence ? t('admin.riskDistill.logs.viewEvidence') : t('admin.riskDistill.logs.viewDetail') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="logsPages > 1" class="flex items-center justify-between pt-2 text-xs text-gray-500 dark:text-gray-400">
          <span>{{ t('admin.riskDistill.logs.pageInfo', { page: logsPage, pages: logsPages }) }}</span>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="logsLoading || logsPage <= 1"
              @click="loadLogs(logsPage - 1)"
            >
              {{ t('admin.riskDistill.logs.prevPage') }}
            </button>
            <button
              type="button"
              class="btn btn-secondary"
              :disabled="logsLoading || logsPage >= logsPages"
              @click="loadLogs(logsPage + 1)"
            >
              {{ t('admin.riskDistill.logs.nextPage') }}
            </button>
          </div>
        </div>
      </div>
    </template>

    <div
      v-else
      class="card flex flex-col items-center justify-center gap-3 p-6 text-center"
      data-test="risk-distill-load-error"
    >
      <p class="text-sm text-red-600 dark:text-red-400">
        {{ loadError || t('admin.riskDistill.loadFailed') }}
      </p>
      <button
        type="button"
        class="btn btn-secondary"
        :disabled="loading"
        data-test="retry-load-risk-distill"
        @click="loadAll"
      >
        {{ t('admin.riskDistill.retry') }}
      </button>
    </div>

    <!-- Hit Conversation Evidence Modal (Screenshot-Ready) -->
    <BaseDialog
      :show="evidenceModalOpen"
      :title="t('admin.riskDistill.logs.evidenceModal.title')"
      width="wide"
      close-on-click-outside
      @close="closeEvidenceModal"
    >
      <div v-if="evidenceLoading" class="py-10 text-center text-xs text-gray-500 dark:text-gray-400">
        {{ t('admin.riskDistill.logs.evidenceModal.loading') }}
      </div>
      <div v-else-if="evidenceError" class="rounded-lg border border-red-200 bg-red-50 p-4 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/30 dark:text-red-300">
        {{ evidenceError }}
      </div>
      <div v-else-if="selectedLog" class="space-y-4">
        <!-- Toolbar (outside screenshot card) -->
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <label class="inline-flex cursor-pointer items-center gap-2 text-gray-600 dark:text-gray-300">
            <input
              v-model="maskEvidencePrivacy"
              type="checkbox"
              class="rounded border-gray-300 text-indigo-600 focus:ring-indigo-500 dark:border-dark-600 dark:bg-dark-800"
              data-test="evidence-mask-privacy"
            />
            <span>{{ t('admin.riskDistill.logs.evidenceModal.maskSensitive') }}</span>
          </label>
          <button
            type="button"
            class="btn btn-secondary py-1 text-xs"
            data-test="copy-evidence-text"
            @click="copyEvidenceText"
          >
            {{ t('admin.riskDistill.logs.evidenceModal.copyText') }}
          </button>
        </div>

        <!-- Screenshot-Ready Evidence Card -->
        <div
          class="space-y-4 rounded-xl border border-gray-200 bg-white p-4 shadow-sm dark:border-dark-700 dark:bg-dark-900"
          data-test="risk-distill-evidence-card"
        >
          <!-- Header Strip -->
          <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 pb-3 dark:border-dark-700">
            <div class="flex flex-wrap items-center gap-2">
              <span
                class="inline-flex rounded-md px-2 py-0.5 text-xs font-semibold"
                :class="
                  selectedLog.action === 'risk_distill_observe'
                    ? 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-300'
                    : 'bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300'
                "
              >
                {{ formatLogAction(selectedLog.action) }}
              </span>
              <span class="rounded bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-700 dark:bg-dark-800 dark:text-gray-200" :title="selectedLog.layer || selectedLog.category">
                {{ formatRuleName(selectedLog.layer, selectedLog.category) }}
              </span>
              <span
                v-if="selectedLog.strike && selectedLog.strike_count > 0"
                class="rounded bg-rose-100 px-2 py-0.5 text-xs font-medium text-rose-700 dark:bg-rose-900/40 dark:text-rose-300"
              >
                Strike #{{ selectedLog.strike_count }}
              </span>
              <span
                v-if="selectedLog.auto_disposed"
                class="rounded bg-rose-600 px-2 py-0.5 text-xs font-medium text-white"
              >
                {{ t('admin.riskDistill.logs.disposedBadge') }}
              </span>
            </div>
            <div class="text-right font-mono text-[11px] text-gray-500 dark:text-gray-400">
              <div>{{ formatLogTime(selectedLog.created_at) }}</div>
              <div v-if="selectedLog.request_id">Req: {{ selectedLog.request_id }}</div>
            </div>
          </div>

          <!-- Metadata Grid -->
          <div class="grid grid-cols-1 gap-2 rounded-lg bg-gray-50/90 p-3 text-xs dark:bg-dark-800/70 sm:grid-cols-2">
            <div>
              <span class="text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.evidenceModal.user') }}: </span>
              <span class="font-medium text-gray-900 dark:text-white" data-test="evidence-user-display">{{ displayEvidenceUser(selectedLog) }}</span>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.evidenceModal.apiKey') }}: </span>
              <span class="font-mono text-gray-800 dark:text-gray-200" data-test="evidence-key-display">{{ displayEvidenceKey(selectedLog) }}</span>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.evidenceModal.group') }}: </span>
              <span class="text-gray-800 dark:text-gray-200">{{ selectedLog.group_name || (selectedLog.group_id ? `#${selectedLog.group_id}` : '-') }}</span>
            </div>
            <div>
              <span class="text-gray-500 dark:text-gray-400">{{ t('admin.riskDistill.logs.evidenceModal.modelEndpoint') }}: </span>
              <span class="font-mono text-gray-800 dark:text-gray-200">
                {{ selectedLog.model || '-' }}
                <template v-if="selectedLog.protocol"> · {{ selectedLog.protocol }}</template>
                <template v-if="selectedLog.endpoint"> · {{ selectedLog.endpoint }}</template>
              </span>
            </div>
          </div>

          <!-- Matched Keyword & Flags Banner -->
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-red-200/80 bg-red-50/70 px-3 py-2 text-xs dark:border-red-900/50 dark:bg-red-950/30">
            <div class="min-w-0">
              <span class="font-medium text-red-800 dark:text-red-300">{{ t('admin.riskDistill.logs.evidenceModal.matchedDetail') }}: </span>
              <span class="break-all font-mono font-semibold text-red-900 dark:text-red-100">{{ selectedLog.detail || '-' }}</span>
            </div>
            <div v-if="selectedLog.base64_expanded || selectedLog.coding_agent" class="flex flex-wrap items-center gap-1.5">
              <span
                v-if="selectedLog.base64_expanded"
                class="rounded bg-amber-100 px-1.5 py-0.5 text-[10px] font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200"
              >
                {{ t('admin.riskDistill.logs.evidenceModal.flagB64') }}
              </span>
              <span
                v-if="selectedLog.coding_agent"
                class="rounded bg-slate-200 px-1.5 py-0.5 text-[10px] font-medium text-slate-700 dark:bg-dark-700 dark:text-slate-200"
              >
                {{ t('admin.riskDistill.logs.evidenceModal.flagCodingAgent') }}
              </span>
            </div>
          </div>

          <!-- Captured Conversation Turns -->
          <div v-if="selectedLog.has_evidence && selectedLog.evidence" class="space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h4 class="text-xs font-semibold text-gray-800 dark:text-gray-200">
                {{ t('admin.riskDistill.logs.evidenceModal.transcriptTitle') }}
              </h4>
              <span class="text-[11px] text-gray-500 dark:text-gray-400">
                {{ t('admin.riskDistill.logs.evidenceModal.totalMessages', { total: selectedLog.evidence.total_messages || selectedLog.evidence.messages.length }) }}
              </span>
            </div>

            <div
              v-if="selectedLog.evidence.omitted_messages && selectedLog.evidence.omitted_messages > 0"
              class="rounded-md border border-dashed border-gray-300 bg-gray-50 px-3 py-1.5 text-center text-[11px] text-gray-500 dark:border-dark-600 dark:bg-dark-800/60 dark:text-gray-400"
            >
              {{ t('admin.riskDistill.logs.evidenceModal.omittedNotice', { count: selectedLog.evidence.omitted_messages }) }}
            </div>

            <div class="space-y-2.5">
              <template v-for="(msg, idx) in selectedLog.evidence.messages" :key="`${msg.role}-${msg.index}-${idx}`">
                <div
                  v-if="msg.role === 'system' && !msg.matched && !showUnmatchedSystem"
                  class="flex items-center justify-between rounded-lg border border-gray-200 bg-gray-50/70 px-3 py-2 text-xs dark:border-dark-700 dark:bg-dark-800/50"
                >
                  <span class="text-gray-600 dark:text-gray-300">{{ t('admin.riskDistill.logs.evidenceModal.roleSystem') }}</span>
                  <button
                    type="button"
                    class="text-indigo-600 hover:underline dark:text-indigo-400"
                    data-test="toggle-unmatched-system"
                    @click="showUnmatchedSystem = true"
                  >
                    {{ t('admin.riskDistill.logs.evidenceModal.expandSystem') }}
                  </button>
                </div>
                <div
                  v-else
                  class="rounded-lg border p-3 text-xs"
                  :class="
                    msg.matched
                      ? 'border-red-300 bg-red-50/40 dark:border-red-800 dark:bg-red-950/20'
                      : 'border-gray-200 bg-gray-50/50 dark:border-dark-700 dark:bg-dark-800/40'
                  "
                  :data-test="msg.matched ? 'evidence-matched-message' : 'evidence-message'"
                >
                  <div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <span
                        class="inline-flex rounded px-1.5 py-0.5 text-[11px] font-semibold"
                        :class="evidenceRoleBadgeClass(msg.role)"
                      >
                        {{ formatEvidenceRole(msg.role) }}
                      </span>
                      <span v-if="msg.index > 0" class="font-mono text-[11px] text-gray-500 dark:text-gray-400">
                        {{ t('admin.riskDistill.logs.evidenceModal.turnIndex', { index: msg.index }) }}
                      </span>
                      <span
                        v-if="msg.matched"
                        class="inline-flex rounded bg-red-600 px-1.5 py-0.5 text-[10px] font-semibold text-white"
                      >
                        {{ t('admin.riskDistill.logs.evidenceModal.matchedTurnBadge') }}
                      </span>
                      <span
                        v-if="msg.truncated"
                        class="text-[10px] text-gray-400 dark:text-gray-500"
                      >
                        {{ t('admin.riskDistill.logs.evidenceModal.truncatedBadge') }}
                      </span>
                    </div>
                    <button
                      v-if="msg.role === 'system' && !msg.matched && showUnmatchedSystem"
                      type="button"
                      class="text-[11px] text-gray-500 hover:underline dark:text-gray-400"
                      @click="showUnmatchedSystem = false"
                    >
                      {{ t('admin.riskDistill.logs.evidenceModal.collapseSystem') }}
                    </button>
                  </div>
                  <div class="whitespace-pre-wrap break-words font-mono text-[12px] leading-relaxed text-gray-800 dark:text-gray-100">
                    <template v-for="(seg, sIdx) in splitHighlightSegments(msg.content, msg.matched ? selectedLog.detail : '')" :key="sIdx">
                      <mark
                        v-if="seg.highlight"
                        class="rounded bg-red-200 px-0.5 font-semibold text-red-950 dark:bg-red-500/40 dark:text-red-100"
                        data-test="evidence-highlight"
                      >{{ seg.text }}</mark>
                      <template v-else>{{ seg.text }}</template>
                    </template>
                  </div>
                </div>
              </template>
            </div>

            <!-- Decoded / Deobfuscated Match Context -->
            <div
              v-if="selectedLog.evidence.decoded_excerpt"
              class="space-y-1.5 rounded-lg border border-amber-300 bg-amber-50/60 p-3 text-xs dark:border-amber-800 dark:bg-amber-950/25"
              data-test="evidence-decoded-excerpt"
            >
              <div class="font-semibold text-amber-900 dark:text-amber-200">
                {{ t('admin.riskDistill.logs.evidenceModal.decodedTitle') }}
              </div>
              <p class="text-[11px] text-amber-800/90 dark:text-amber-300/90">
                {{ t('admin.riskDistill.logs.evidenceModal.decodedHint') }}
              </p>
              <div class="whitespace-pre-wrap break-words rounded bg-white/80 p-2 font-mono text-[12px] leading-relaxed text-gray-900 dark:bg-dark-900/70 dark:text-gray-100">
                <template v-for="(seg, sIdx) in splitHighlightSegments(selectedLog.evidence.decoded_excerpt, selectedLog.detail)" :key="sIdx">
                  <mark
                    v-if="seg.highlight"
                    class="rounded bg-amber-300 px-0.5 font-semibold text-amber-950 dark:bg-amber-500/40 dark:text-amber-100"
                    data-test="evidence-decoded-highlight"
                  >{{ seg.text }}</mark>
                  <template v-else>{{ seg.text }}</template>
                </template>
              </div>
            </div>
          </div>

          <!-- Legacy Record Fallback (no saved transcript) -->
          <div
            v-else
            class="space-y-2 rounded-lg border border-dashed border-gray-300 bg-gray-50/70 p-4 text-xs dark:border-dark-600 dark:bg-dark-800/50"
            data-test="evidence-legacy-fallback"
          >
            <div class="font-semibold text-gray-700 dark:text-gray-200">
              {{ t('admin.riskDistill.logs.evidenceModal.noTranscriptTitle') }}
            </div>
            <p class="text-gray-500 dark:text-gray-400">
              {{ t('admin.riskDistill.logs.evidenceModal.noTranscriptDesc') }}
            </p>
            <div v-if="selectedLog.input_excerpt" class="pt-1">
              <div class="text-[11px] font-medium text-gray-500 dark:text-gray-400">
                {{ t('admin.riskDistill.logs.evidenceModal.rawSummary') }}
              </div>
              <pre class="mt-1 whitespace-pre-wrap break-all rounded bg-white p-2 font-mono text-[11px] text-gray-700 dark:bg-dark-900 dark:text-gray-300">{{ selectedLog.input_excerpt }}</pre>
            </div>
          </div>

          <p class="text-[11px] text-gray-400 dark:text-gray-500">
            {{ t('admin.riskDistill.logs.evidenceModal.screenshotTip') }}
          </p>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end">
          <button type="button" class="btn btn-secondary" @click="closeEvidenceModal">
            {{ t('admin.riskDistill.logs.evidenceModal.close') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onActivated, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import groupsAPI from '@/api/admin/groups'
import riskDistillAPI, {
  type RiskDistillConfig,
  type RiskDistillLog,
  type RiskDistillStatus,
  type RiskDistillTestResult,
} from '@/api/admin/riskDistill'

const DEFAULT_LAYERS = [
  'distill:hard_needle',
  'distill:custom_needle',
  'distill:cot_extract',
  'distill:fingerprint',
  'distill:cot_tag',
  'distill:structure',
  'policy:jailbreak',
  'policy:crack',
  'policy:nsfw',
  'policy:upstream_waf',
  'policy:custom',
]

interface ScopeGroupOption {
  id: number
  name: string
  status?: string
}

const props = defineProps<{
  groups?: ScopeGroupOption[]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const loaded = ref(false)
const loadError = ref('')
const saving = ref(false)
const status = ref<RiskDistillStatus | null>(null)
const fetchedGroups = ref<ScopeGroupOption[]>([])

const RISK_DISTILL_BLOCK_MESSAGE_TEMPLATE = '此会话触发风控拦截规则，拦截原因：{reason} 关键词：{keyword} 请更改对话请求！'

const form = reactive<RiskDistillConfig & { expose_block_keyword: boolean }>({
  enabled: false,
  mode: 'enforce',
  distill_enabled: true,
  hard_policy_enabled: true,
  include_system: true,
  custom_hard_needles: [],
  custom_regexes: [],
  layer_actions: {},
  exempt_user_ids: [],
  group_scope_mode: 'all_except_exempt',
  exempt_group_ids: [],
  target_group_ids: [],
  block_status: 403,
  block_message: '请求触发防蒸馏/安全策略规则，已拦截',
  expose_block_keyword: false,
  record_logs: true,
  capture_evidence: true,
  strike_policy: {
    mode: 'count_only',
    window_seconds: 3600,
    threshold: 3,
    temp_ban_minutes: 30,
  },
})

const customNeedlesText = ref('')
const customRegexesText = ref('')
const exemptUsersText = ref('')

const resetUserIdInput = ref('')
const resettingStrikes = ref(false)

const testProtocol = ref('anthropic_messages')
const testPayloadText = ref('')
const testing = ref(false)
const testResult = ref<RiskDistillTestResult | null>(null)

const logs = ref<RiskDistillLog[]>([])
const logsTotal = ref(0)
const logsPage = ref(1)
const logsPages = ref(0)
const logsLoading = ref(false)
const logActionFilter = ref('all')
const logSearch = ref('')

const evidenceModalOpen = ref(false)
const evidenceLoading = ref(false)
const evidenceError = ref('')
const selectedLog = ref<RiskDistillLog | null>(null)
const maskEvidencePrivacy = ref(false)
const showUnmatchedSystem = ref(false)
let evidenceRequestSeq = 0

const availableGroups = computed(() => (props.groups && props.groups.length > 0 ? props.groups : fetchedGroups.value))
const isIncludeOnlyGroupScope = computed(() => form.group_scope_mode === 'include_only')
const activeGroupIds = computed(() => (isIncludeOnlyGroupScope.value ? form.target_group_ids : form.exempt_group_ids))
const displayedGroups = computed(() => {
  const byId = new Map<number, ScopeGroupOption>()
  for (const g of availableGroups.value) {
    byId.set(g.id, g)
  }
  const selectedSet = new Set(activeGroupIds.value)
  const out: Array<{ id: number; name: string; inactive: boolean; unavailable: boolean }> = []
  for (const g of availableGroups.value) {
    const inactive = Boolean(g.status && g.status !== 'active')
    if (!inactive || selectedSet.has(g.id)) {
      out.push({ id: g.id, name: g.name, inactive, unavailable: false })
    }
  }
  for (const id of activeGroupIds.value) {
    if (!byId.has(id)) {
      out.push({ id, name: `#${id}`, inactive: true, unavailable: true })
    }
  }
  return out
})
const activeTargetGroupCount = computed(() => {
  if (availableGroups.value.length === 0) {
    return form.target_group_ids.length
  }
  const activeIds = new Set(
    availableGroups.value
      .filter((g) => !g.status || g.status === 'active')
      .map((g) => g.id)
  )
  return form.target_group_ids.filter((id) => activeIds.has(id)).length
})
const showTargetGroupsEmptyWarning = computed(
  () => isIncludeOnlyGroupScope.value && (form.target_group_ids.length === 0 || activeTargetGroupCount.value === 0)
)
const knownLayers = computed(() =>
  status.value?.builtin_summary?.layers?.length ? status.value.builtin_summary.layers : DEFAULT_LAYERS
)
const parsedResetUserId = computed(() => {
  const n = Number(resetUserIdInput.value)
  return Number.isInteger(n) && n > 0 ? n : 0
})

function parseLines(raw: string): string[] {
  return raw
    .split(/\r?\n/)
    .map((s) => s.trim())
    .filter(Boolean)
}

function parseUserIds(raw: string): number[] {
  const out: number[] = []
  for (const token of raw.split(/[\s,]+/)) {
    const n = Number(token.trim())
    if (Number.isInteger(n) && n > 0 && !out.includes(n)) {
      out.push(n)
    }
  }
  return out
}

function applyConfig(cfg: RiskDistillConfig) {
  form.enabled = Boolean(cfg.enabled)
  form.mode = cfg.mode || 'enforce'
  form.distill_enabled = cfg.distill_enabled ?? true
  form.hard_policy_enabled = cfg.hard_policy_enabled ?? true
  form.include_system = cfg.include_system ?? true
  form.custom_hard_needles = [...(cfg.custom_hard_needles || [])]
  form.custom_regexes = [...(cfg.custom_regexes || [])]
  form.layer_actions = { ...(cfg.layer_actions || {}) }
  form.exempt_user_ids = [...(cfg.exempt_user_ids || [])]
  form.group_scope_mode = cfg.group_scope_mode === 'include_only' ? 'include_only' : 'all_except_exempt'
  form.exempt_group_ids = [...(cfg.exempt_group_ids || [])]
  form.target_group_ids = [...(cfg.target_group_ids || [])]
  form.block_status = cfg.block_status || 403
  form.block_message = cfg.block_message || '请求触发防蒸馏/安全策略规则，已拦截'
  form.expose_block_keyword = cfg.expose_block_keyword ?? false
  form.record_logs = cfg.record_logs ?? true
  form.capture_evidence = cfg.capture_evidence ?? true
  form.strike_policy = {
    mode: cfg.strike_policy?.mode || 'count_only',
    window_seconds: cfg.strike_policy?.window_seconds || 3600,
    threshold: cfg.strike_policy?.threshold || 3,
    temp_ban_minutes: cfg.strike_policy?.temp_ban_minutes || 30,
  }
  customNeedlesText.value = form.custom_hard_needles.join('\n')
  customRegexesText.value = form.custom_regexes.join('\n')
  exemptUsersText.value = form.exempt_user_ids.join(', ')
}

function buildDraftPayload(): RiskDistillConfig {
  const layerActions: Record<string, string> = {}
  for (const [k, v] of Object.entries(form.layer_actions)) {
    if (v) layerActions[k] = v
  }
  return {
    enabled: form.enabled,
    mode: form.mode,
    distill_enabled: form.distill_enabled,
    hard_policy_enabled: form.hard_policy_enabled,
    include_system: form.include_system,
    custom_hard_needles: parseLines(customNeedlesText.value),
    custom_regexes: parseLines(customRegexesText.value),
    layer_actions: layerActions,
    exempt_user_ids: parseUserIds(exemptUsersText.value),
    group_scope_mode: form.group_scope_mode,
    exempt_group_ids: [...form.exempt_group_ids],
    target_group_ids: [...form.target_group_ids],
    block_status: Number(form.block_status) || 403,
    block_message: form.block_message.trim(),
    expose_block_keyword: Boolean(form.expose_block_keyword),
    record_logs: form.record_logs,
    capture_evidence: form.capture_evidence,
    strike_policy: {
      mode: form.strike_policy.mode,
      window_seconds: Number(form.strike_policy.window_seconds) || 3600,
      threshold: Number(form.strike_policy.threshold) || 3,
      temp_ban_minutes: Number(form.strike_policy.temp_ban_minutes) || 30,
    },
  }
}

function toggleScopeGroup(groupId: number) {
  const list = isIncludeOnlyGroupScope.value ? form.target_group_ids : form.exempt_group_ids
  const idx = list.indexOf(groupId)
  if (idx >= 0) {
    list.splice(idx, 1)
  } else {
    list.push(groupId)
  }
}

function setLayerAction(layer: string, value: string) {
  if (!value) {
    delete form.layer_actions[layer]
  } else {
    form.layer_actions[layer] = value
  }
}

async function loadLogs(targetPage = 1) {
  logsLoading.value = true
  try {
    const res = await riskDistillAPI.listLogs({
      page: targetPage,
      page_size: 20,
      action: logActionFilter.value === 'all' ? undefined : logActionFilter.value,
      search: logSearch.value.trim() || undefined,
    })
    logs.value = res?.items || []
    logsTotal.value = res?.total || 0
    logsPage.value = res?.page || targetPage
    logsPages.value = res?.pages || 0
  } catch (err) {
    if (loaded.value) {
      appStore.showError(extractApiErrorMessage(err, t('admin.riskDistill.logs.loadFailed')))
    }
  } finally {
    logsLoading.value = false
  }
}

function formatLogTime(raw: string): string {
  if (!raw) return '-'
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  return d.toLocaleString()
}

function formatLogAction(action: string): string {
  const key = `admin.riskDistill.logs.actions.${action}`
  const translated = t(key)
  return translated === key ? action : translated
}

function translateRuleLabel(i18nKey: string, fallback: string): string {
  const translated = t(i18nKey)
  return translated === i18nKey ? fallback : translated
}

function formatLayerName(layer?: string | null): string {
  const key = (layer || '').trim()
  if (!key) return '-'
  switch (key) {
    case 'distill:hard_needle':
      return translateRuleLabel('admin.riskDistill.layers.names.distillHardNeedle', key)
    case 'distill:custom_needle':
      return translateRuleLabel('admin.riskDistill.layers.names.distillCustomNeedle', key)
    case 'distill:cot_extract':
      return translateRuleLabel('admin.riskDistill.layers.names.distillCotExtract', key)
    case 'distill:fingerprint':
      return translateRuleLabel('admin.riskDistill.layers.names.distillFingerprint', key)
    case 'distill:cot_tag':
      return translateRuleLabel('admin.riskDistill.layers.names.distillCotTag', key)
    case 'distill:structure':
      return translateRuleLabel('admin.riskDistill.layers.names.distillStructure', key)
    case 'policy:jailbreak':
      return translateRuleLabel('admin.riskDistill.layers.names.policyJailbreak', key)
    case 'policy:crack':
      return translateRuleLabel('admin.riskDistill.layers.names.policyCrack', key)
    case 'policy:nsfw':
      return translateRuleLabel('admin.riskDistill.layers.names.policyNsfw', key)
    case 'policy:upstream_waf':
      return translateRuleLabel('admin.riskDistill.layers.names.policyUpstreamWaf', key)
    case 'policy:custom':
      return translateRuleLabel('admin.riskDistill.layers.names.policyCustom', key)
    default:
      return key
  }
}

function formatCategoryName(category?: string | null): string {
  const key = (category || '').trim()
  if (!key) return '-'
  switch (key) {
    case 'distill':
      return translateRuleLabel('admin.riskDistill.layers.categories.distill', key)
    case 'jailbreak':
      return translateRuleLabel('admin.riskDistill.layers.categories.jailbreak', key)
    case 'crack':
      return translateRuleLabel('admin.riskDistill.layers.categories.crack', key)
    case 'nsfw':
      return translateRuleLabel('admin.riskDistill.layers.categories.nsfw', key)
    case 'upstream_waf':
      return translateRuleLabel('admin.riskDistill.layers.categories.upstreamWaf', key)
    case 'custom':
      return translateRuleLabel('admin.riskDistill.layers.categories.custom', key)
    default:
      return key
  }
}

function formatRuleName(layer?: string | null, category?: string | null): string {
  if ((layer || '').trim()) return formatLayerName(layer)
  if ((category || '').trim()) return formatCategoryName(category)
  return '-'
}

function formatEvidenceRole(role: string): string {
  const r = (role || '').toLowerCase()
  if (r === 'system') return t('admin.riskDistill.logs.evidenceModal.roleSystem')
  if (r === 'assistant') return t('admin.riskDistill.logs.evidenceModal.roleAssistant')
  return t('admin.riskDistill.logs.evidenceModal.roleUser')
}

function evidenceRoleBadgeClass(role: string): string {
  const r = (role || '').toLowerCase()
  if (r === 'system') return 'bg-slate-200 text-slate-800 dark:bg-dark-700 dark:text-slate-200'
  if (r === 'assistant') return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/40 dark:text-emerald-300'
  return 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900/40 dark:text-indigo-300'
}

function maskEmailValue(email: string): string {
  const trimmed = (email || '').trim()
  const at = trimmed.indexOf('@')
  if (at <= 0) return trimmed ? `${trimmed.slice(0, 1)}***` : '-'
  const local = trimmed.slice(0, at)
  const domain = trimmed.slice(at)
  const visible = local.length <= 2 ? local.slice(0, 1) : local.slice(0, 2)
  return `${visible}***${domain}`
}

function maskNameValue(name: string): string {
  const trimmed = (name || '').trim()
  if (!trimmed) return '-'
  if (trimmed.length <= 3) return `${trimmed.slice(0, 1)}***`
  return `${trimmed.slice(0, 2)}***${trimmed.slice(-1)}`
}

function displayEvidenceUser(log: RiskDistillLog): string {
  const email = log.user_email ? (maskEvidencePrivacy.value ? maskEmailValue(log.user_email) : log.user_email) : ''
  const idPart = log.user_id ? `#${log.user_id}` : ''
  if (email && idPart) return `${email} (${idPart})`
  return email || idPart || '-'
}

function displayEvidenceKey(log: RiskDistillLog): string {
  const name = log.api_key_name ? (maskEvidencePrivacy.value ? maskNameValue(log.api_key_name) : log.api_key_name) : ''
  const idPart = log.api_key_id ? `#${log.api_key_id}` : ''
  if (name && idPart) return `${name} (${idPart})`
  return name || idPart || '-'
}

function escapeRegExp(raw: string): string {
  return raw.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function splitHighlightSegments(text: string, detail?: string): Array<{ text: string; highlight: boolean }> {
  if (!text) return []
  const rawDetail = (detail || '').trim()
  if (!rawDetail || rawDetail === 'single_turn_high_thinking_contest') {
    return [{ text, highlight: false }]
  }
  const tokens = Array.from(
    new Set(
      [rawDetail, ...(rawDetail.includes(',') ? rawDetail.split(',').map((s) => s.trim()) : [])]
        .filter((tok) => tok.length >= 2)
    )
  ).sort((a, b) => b.length - a.length)
  if (tokens.length === 0) {
    return [{ text, highlight: false }]
  }
  const re = new RegExp(`(${tokens.map(escapeRegExp).join('|')})`, 'gi')
  const lowerSet = new Set(tokens.map((tok) => tok.toLowerCase()))
  const parts = text.split(re).filter((p) => p.length > 0)
  return parts.map((part) => ({
    text: part,
    highlight: lowerSet.has(part.toLowerCase()),
  }))
}

async function openEvidenceModal(item: RiskDistillLog) {
  evidenceModalOpen.value = true
  evidenceError.value = ''
  showUnmatchedSystem.value = false
  selectedLog.value = item
  if (!riskDistillAPI.getLog) {
    return
  }
  const seq = ++evidenceRequestSeq
  evidenceLoading.value = true
  try {
    const full = await riskDistillAPI.getLog(item.id)
    if (seq !== evidenceRequestSeq) return
    selectedLog.value = full || item
  } catch (err) {
    if (seq !== evidenceRequestSeq) return
    const msg = extractApiErrorMessage(err, t('admin.riskDistill.logs.evidenceModal.loadFailed'))
    evidenceError.value = msg
    appStore.showError(msg)
  } finally {
    if (seq === evidenceRequestSeq) {
      evidenceLoading.value = false
    }
  }
}

function closeEvidenceModal() {
  evidenceModalOpen.value = false
  evidenceRequestSeq += 1
}

async function copyEvidenceText() {
  const log = selectedLog.value
  if (!log) return
  const lines = [
    `[${formatLogAction(log.action)}] ${formatRuleName(log.layer, log.category)}`,
    `${t('admin.riskDistill.logs.evidenceModal.hitTime')}: ${formatLogTime(log.created_at)}`,
    `${t('admin.riskDistill.logs.evidenceModal.requestId')}: ${log.request_id || '-'}`,
    `${t('admin.riskDistill.logs.evidenceModal.user')}: ${displayEvidenceUser(log)}`,
    `${t('admin.riskDistill.logs.evidenceModal.apiKey')}: ${displayEvidenceKey(log)}`,
    `${t('admin.riskDistill.logs.evidenceModal.group')}: ${log.group_name || (log.group_id ? `#${log.group_id}` : '-')}`,
    `${t('admin.riskDistill.logs.evidenceModal.modelEndpoint')}: ${log.model || '-'} / ${log.protocol || '-'} / ${log.endpoint || '-'}`,
    `${t('admin.riskDistill.logs.evidenceModal.matchedDetail')}: ${log.detail || '-'}`,
  ]
  if (log.has_evidence && log.evidence?.messages?.length) {
    lines.push('', `--- ${t('admin.riskDistill.logs.evidenceModal.transcriptTitle')} ---`)
    for (const msg of log.evidence.messages) {
      if (msg.role === 'system' && !msg.matched && !showUnmatchedSystem.value) continue
      const tag = msg.matched ? ` [${t('admin.riskDistill.logs.evidenceModal.matchedTurnBadge')}]` : ''
      const idxLabel = msg.index > 0 ? ` #${msg.index}` : ''
      lines.push(`[${msg.role}${idxLabel}]${tag}`, msg.content, '')
    }
    if (log.evidence.decoded_excerpt) {
      lines.push(`--- ${t('admin.riskDistill.logs.evidenceModal.decodedTitle')} ---`, log.evidence.decoded_excerpt)
    }
  } else if (log.input_excerpt) {
    lines.push('', log.input_excerpt)
  }
  const text = lines.join('\n').trim()
  try {
    await navigator.clipboard.writeText(text)
    appStore.showSuccess(t('admin.riskDistill.logs.evidenceModal.copied'))
  } catch {
    appStore.showError(t('admin.riskDistill.logs.evidenceModal.copyFailed'))
  }
}

async function loadGroups() {
  if (props.groups && props.groups.length > 0) return
  try {
    const list = groupsAPI.getAllIncludingInactive
      ? await groupsAPI.getAllIncludingInactive()
      : await groupsAPI.getAll()
    fetchedGroups.value = (list || []).map((g) => ({
      id: g.id,
      name: g.name,
      status: g.status,
    }))
  } catch {
    // Optional helper list; keep previous list if refresh fails.
  }
}

async function loadAll() {
  if (loading.value) return
  loading.value = true
  loadError.value = ''
  try {
    const [cfgRes, statusRes] = await Promise.all([
      riskDistillAPI.getConfig(),
      riskDistillAPI.getStatus().catch(() => null),
    ])
    applyConfig(cfgRes)
    status.value = statusRes
    loaded.value = true
    void loadLogs(logsPage.value)
    await loadGroups()
  } catch (err) {
    const message = extractApiErrorMessage(err, t('admin.riskDistill.loadFailed'))
    if (!loaded.value) {
      loadError.value = message
    }
    appStore.showError(message)
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const saved = await riskDistillAPI.updateConfig(buildDraftPayload())
    applyConfig(saved)
    status.value = await riskDistillAPI.getStatus().catch(() => status.value)
    appStore.showSuccess(t('admin.riskDistill.saved'))
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('admin.riskDistill.saveFailed')))
  } finally {
    saving.value = false
  }
}

async function handleResetStrikes() {
  const uid = parsedResetUserId.value
  if (!uid) return
  resettingStrikes.value = true
  try {
    await riskDistillAPI.resetUserStrikes(uid)
    appStore.showSuccess(t('admin.riskDistill.strike.resetSuccess', { id: uid }))
    resetUserIdInput.value = ''
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('admin.riskDistill.strike.resetFailed')))
  } finally {
    resettingStrikes.value = false
  }
}

async function runDryTest() {
  if (!testPayloadText.value.trim()) return
  testing.value = true
  try {
    testResult.value = await riskDistillAPI.testPayload({
      protocol: testProtocol.value,
      payload: testPayloadText.value,
      config: buildDraftPayload(),
    })
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('admin.riskDistill.tester.failed')))
  } finally {
    testing.value = false
  }
}

onMounted(() => {
  void loadAll()
})

onActivated(() => {
  if (loaded.value) {
    void loadGroups()
  }
})
</script>
