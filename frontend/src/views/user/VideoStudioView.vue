<template>
  <AppLayout contained suppress-intro class="kitty-image-layout">
    <div class="image-studio" data-video-studio>
      <div class="is-pagebar">
        <div>
          <nav class="is-page-tabs" aria-label="AI 创作">
            <router-link to="/image"><Icon name="photo" size="sm" />生图</router-link>
            <router-link to="/video" class="active" aria-current="page"><Icon name="videoCamera" size="sm" />视频生成</router-link>
          </nav>
          <p>写下镜头与动作，让静态画面流动起来</p>
        </div>
        <div class="is-page-actions">
          <router-link class="is-outline" to="/keys"><Icon name="key" size="sm" />API 密钥</router-link>
          <button class="is-outline" @click="helpOpen = true"><Icon name="book" size="sm" />使用说明</button>
        </div>
      </div>

      <section class="is-workspace" aria-label="视频创作工作区">
        <div class="is-archive-scroll">
          <div class="is-archive">
            <header class="is-archive-title">
              <span>Kitty 视频</span>
              <h1>视频创作</h1>
              <span v-if="activeCount" class="is-running">{{ activeCount }} 项待完成</span>
              <button class="is-local-label" :title="`视频默认服务端暂存 ${videoRetentionHours} 小时，刷新页面不丢失，过期自动清理；支持单条续期（+$${videoExtendPriceText}/天）。`" @click="helpOpen = true">
                暂存 {{ videoRetentionHours }}h
                <Icon name="questionCircle" size="xs" />
              </button>
            </header>

            <div class="is-archive-tools">
              <button class="is-round is-favorite" :class="{ selected: favoritesOnly }" :aria-pressed="favoritesOnly" aria-label="只看收藏" title="只看收藏" @click="favoritesOnly = !favoritesOnly">
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-3-5.6 3 1.1-6.2L3 9.6l6.2-.9Z" /></svg>
              </button>
              <Select v-model="filter" :options="filters" aria-label="筛选视频任务" class="is-filter" />
              <label class="is-search">
                <Icon name="search" size="sm" />
                <input v-model="search" type="search" aria-label="搜索视频任务" placeholder="搜索提示词、模型…" />
              </label>
              <button class="is-round" aria-label="刷新任务状态与线路" title="重新查询有服务器编号的任务并刷新线路，不会重新生成" @click="refreshArchive">
                <Icon name="refresh" size="sm" />
              </button>
            </div>

            <p v-if="storageWarning" class="is-notice" role="status">本机存储不可用，离开页面后可能丢失任务记录，请及时下载。</p>

            <div v-if="!visibleJobs.length" class="is-empty">
              <Icon name="videoCamera" size="lg" />
              <h2>{{ jobs.some(item => item.kind === 'video') ? '没有符合条件的视频任务' : '还没有视频' }}</h2>
              <p>{{ jobs.some(item => item.kind === 'video') ? '试试其他筛选条件，或搜索另一段提示词' : '在下方写下想要的画面，开始第一条吧。' }}</p>
            </div>

            <div v-else class="is-job-grid" aria-label="视频任务">
              <article v-for="job in visibleJobs" :key="job.id" class="is-job">
                <div v-if="job.outputs[0]" class="is-video-frame">
                  <video :src="safeMediaURL(job.outputs[0])" controls playsinline preload="metadata" />
                </div>
                <div v-else class="is-job-placeholder">
                  <Icon :name="isPolling(job) ? 'refresh' : 'videoCamera'" size="lg" :class="{ 'is-spin': isPolling(job) }" />
                  <span>{{ job.retentionExpired ? '临时保存已过期并自动清理' : job.status === 'completed' ? '视频已生成，点击下方加载播放' : statusLabel(job.status) }}</span>
                </div>
                <div class="is-job-content">
                  <div class="is-job-heading">
                    <strong>{{ modelName(job.model) }}</strong>
                    <button class="is-small-star" :class="{ selected: job.favorite }" :aria-pressed="job.favorite" aria-label="收藏此任务" @click="toggleFavorite(job)">☆</button>
                  </div>
                  <div class="is-job-badges">
                    <span class="is-status" :data-status="job.status">
                      {{ statusLabel(job.status) }}
                      <template v-if="job.status === 'processing' && job.progress != null"> · {{ Math.round(job.progress) }}%</template>
                      <template v-if="job.status === 'processing' || job.status === 'submitting'"> · {{ elapsedSeconds(job.createdAt) }}s</template>
                    </span>
                    <span v-if="retentionInfo(job)" class="is-retention-badge" :data-state="retentionState(retentionInfo(job)!)">
                      {{ retentionInfo(job)!.label }}
                    </span>
                  </div>
                  <div v-if="job.status === 'processing' || job.status === 'submitting'" class="is-progress-track">
                    <div class="is-progress-fill" :style="{ width: `${job.progress != null ? Math.max(8, Math.min(99, job.progress)) : 35}%` }" />
                  </div>
                  <p class="is-job-prompt">{{ job.prompt }}</p>
                  <p class="is-job-meta">
                    {{ job.groupName || job.keyName }}
                    <template v-if="job.videoMode && job.videoMode !== 'generate'"> · {{ videoModeLabel(job.videoMode) }}</template>
                    <template v-if="job.params.resolution"> · {{ String(job.params.resolution).toUpperCase() }}</template>
                    <template v-if="job.params.aspect_ratio"> · {{ job.params.aspect_ratio }}</template>
                    <template v-if="job.params.duration"> · {{ job.params.duration }} 秒</template>
                    <br /><time>{{ formatDate(job.createdAt) }}</time>
                  </p>
                  <p v-if="job.error" class="is-job-error">{{ job.error }}</p>
                  <div class="is-job-actions">
                    <button v-if="job.status === 'completed' && !job.retentionExpired && (job.outputs.length || job.serverId)" :disabled="previewLoading === job.id" @click="openPreview(job)">
                      {{ previewLoading === job.id ? '读取中…' : job.outputs.length ? '全屏预览' : '加载播放' }}
                    </button>
                    <button v-if="canExtendJob(job)" class="is-extend-btn" :disabled="extendingAssetId === primaryAsset(job)?.id" @click="openExtendDialog(job, primaryAsset(job)!)">
                      续期 +1天 (${{ assetPriceText(primaryAsset(job)!) }})
                    </button>
                    <button v-if="job.outputs[0]" :disabled="downloading" @click="downloadVideo(job.outputs[0], job.id)">下载 MP4</button>
                    <button v-if="job.sourceVideoUrl && canEditOrExtendModel(job.model)" @click="startVideoFollowUp(job, 'edit')">继续编辑</button>
                    <button v-if="job.sourceVideoUrl && canEditOrExtendModel(job.model)" @click="startVideoFollowUp(job, 'extend')">续写延长</button>
                    <button v-if="job.serverId && !isPolling(job) && job.status !== 'failed' && job.status !== 'completed'" @click="resumeJob(job)">继续查询</button>
                    <button v-if="isPolling(job)" @click="pauseJob(job)">暂停查询</button>
                    <router-link v-if="job.status === 'uncertain'" to="/usage">核对用量</router-link>
                    <button v-if="(job.status === 'failed' || job.status === 'uncertain') && !isPolling(job)" class="is-retry-line-btn" @click="retryOnAnotherLine(job)">换线路重试</button>
                    <button @click="reuseJob(job)">复用提示词</button>
                    <button v-if="!isPolling(job)" aria-label="移除此本机记录" @click="forgetTarget = job"><Icon name="trash" size="xs" /></button>
                  </div>
                </div>
              </article>
            </div>
          </div>
        </div>

        <div class="is-dock-wrap">
          <div class="is-dock" role="region" aria-label="视频创作面板" @keydown.ctrl.enter.prevent="requestConfirmation" @keydown.meta.enter.prevent="requestConfirmation">
            <header class="is-dock-head">
              <div v-if="showModeTabs" class="is-modes" role="group" aria-label="视频创作模式">
                <button
                  v-for="tab in availableVideoModes"
                  :key="tab.value"
                  :class="{ active: videoMode === tab.value }"
                  :aria-pressed="videoMode === tab.value"
                  @click="setVideoMode(tab.value)"
                >
                  {{ tab.label }}
                </button>
              </div>
              <div v-else class="is-modes" role="group" aria-label="视频创作模式">
                <button class="active" aria-pressed="true">生成视频</button>
              </div>
              <button class="is-collapse" :aria-expanded="expanded" aria-controls="video-dock-body" :aria-label="expanded ? '收起创作面板' : '展开创作面板'" @click="expanded = !expanded; panel = ''">
                <Icon :name="expanded ? 'chevronDown' : 'chevronUp'" size="sm" />
              </button>
            </header>

            <div v-show="expanded" id="video-dock-body" class="is-dock-body">
              <div v-if="videoMode === 'edit' || videoMode === 'extend'" class="is-source-video-row">
                <label for="vs-source-video">源视频链接</label>
                <input
                  id="vs-source-video"
                  v-model="sourceVideoUrl"
                  type="url"
                  placeholder="粘贴 https:// 视频地址，或从上方已完成视频中点击「继续编辑 / 续写延长」"
                />
              </div>

              <div class="is-prompt-area">
                <textarea
                  ref="promptInput"
                  v-model="prompt"
                  :aria-label="videoMode === 'edit' ? '视频编辑提示词' : videoMode === 'extend' ? '视频续写提示词' : '视频生成提示词'"
                  :placeholder="promptPlaceholder"
                  maxlength="64000"
                  rows="2"
                />
                <div v-if="videoMode === 'generate' && references.length" class="is-references">
                  <div v-for="(item, index) in references" :key="item.url" class="is-reference">
                    <img :src="item.url" :alt="item.file.name" />
                    <button :aria-label="`移除参考图 ${index + 1}`" @click="removeReference(index)">×</button>
                  </div>
                </div>
              </div>

              <p v-if="error" class="is-inline-error" role="alert">{{ error }}</p>
              <p v-else-if="!keysLoading && !modelsLoading && !models.length" class="is-inline-hint">
                当前线路暂未接入已适配的视频模型（支持 Grok Imagine Video 与 Seedance）。可点击下方「模型」切换其他线路。
              </p>

              <footer class="is-dock-footer">
                <div class="is-parameters">
                  <button
                    class="is-chip is-model-chip"
                    aria-label="选择线路与视频模型"
                    aria-haspopup="dialog"
                    :aria-expanded="panel === 'model'"
                    @click="openPanel('model', $event)"
                  >
                    <span>模型</span>
                    <strong>{{ keysLoading || modelsLoading ? '读取线路中…' : modelPillLabel }}</strong>
                    <span v-if="perSecondPrice != null" class="is-price-tag">{{ mediaMoney(perSecondPrice) }}/秒</span>
                    <Icon name="chevronDown" size="xs" />
                  </button>

                  <label v-if="model && videoMode !== 'edit'" class="is-duration-pill">
                    <span>时长</span>
                    <input v-model.number="form.duration" type="range" :min="durationMin" :max="durationMax" step="1" aria-label="视频时长（秒）" />
                    <strong>{{ form.duration }} 秒</strong>
                  </label>

                  <button
                    v-if="model?.ratios.length && videoMode !== 'extend'"
                    class="is-chip"
                    aria-label="选择画面比例"
                    aria-haspopup="dialog"
                    :aria-expanded="panel === 'ratio'"
                    @click="openPanel('ratio', $event)"
                  >
                    <span>比例</span>
                    <strong>{{ ratioOrientationLabel(form.aspect_ratio) }}</strong>
                    <Icon name="chevronDown" size="xs" />
                  </button>
                </div>

                <div class="is-submit-tools">
                  <div class="is-price" :title="priceHint">
                    <span v-if="perSecondPrice != null && videoMode !== 'edit'">{{ mediaMoney(perSecondPrice) }} / 秒</span>
                    <strong>{{ totalEstimateLabel }}</strong>
                  </div>
                  <button
                    v-if="videoMode === 'generate'"
                    class="is-attachment"
                    aria-label="上传首帧参考图"
                    title="添加首帧参考图（图生视频），支持 PNG / JPG / WebP"
                    :disabled="!model"
                    @click="chooseUpload"
                  >
                    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m8 13 7-7a3 3 0 0 1 4 4L9 20a5 5 0 0 1-7-7L13 2a2 2 0 0 1 3 3L5 16a1 1 0 0 0 2 2l9-9" /></svg>
                  </button>
                  <button
                    class="is-submit"
                    :disabled="!canSubmit"
                    aria-label="生成视频"
                    title="提交前确认费用与参数 · Ctrl/⌘ + Enter"
                    @click="requestConfirmation"
                  >
                    <Icon :name="submitting ? 'refresh' : 'arrowUp'" size="sm" :class="{ 'is-spin': submitting }" />
                  </button>
                </div>
              </footer>
            </div>
          </div>
        </div>
      </section>

      <input ref="fileInput" class="is-hidden-input" type="file" accept="image/png,image/jpeg,image/webp" @change="handleUpload" />
    </div>

    <ImageStudioPopover
      v-if="panel"
      :key="panel"
      :anchor="panelAnchor"
      :label="panel === 'model' ? '线路与视频模型' : '画面比例'"
      :width="panel === 'model' ? 660 : 420"
      role="dialog"
      @close="closePanel"
    >
      <div v-if="panel === 'model'" class="is-model-picker">
        <div class="is-line-list" role="tablist" aria-label="Kitty 线路">
          <button
            v-for="line in lines"
            :key="line.id"
            role="tab"
            :aria-selected="line.id === browseLineInfo?.id"
            @click="browseLine(line.id)"
          >
            <strong>{{ line.name }}</strong>
            <small>{{ linePriceLabel(line) }}</small>
            <span v-if="line.description" class="is-line-desc">{{ line.description }}</span>
          </button>
        </div>
        <div class="is-model-list" aria-label="可用视频模型">
          <div v-if="browseLoading" class="is-picker-empty">正在读取这条线路的视频模型…</div>
          <div v-else-if="browseError" class="is-picker-empty">{{ browseError }}</div>
          <div v-else-if="!browseModels.length" class="is-picker-empty">这条线路没有已接入的视频模型。<br />可切换左侧线路，或在后台为分组配置 Grok 视频 / Seedance 账号。</div>
          <section v-for="item in browseModels" :key="item.id" class="is-model-group">
            <h3>{{ modelName(item) }}</h3>
            <span class="is-model-id">{{ item.id }}</span>
            <div role="listbox" :aria-label="`${modelName(item)} 分辨率`">
              <button
                v-for="variant in modelVariants(item)"
                :key="variant.key"
                role="option"
                :aria-selected="browseKey === selectedKey && modelId === item.id && form.resolution === variant.value"
                @click="selectVariant(item, variant)"
              >
                <div>
                  <strong>{{ variant.label }}</strong>
                  <span>{{ item.family === 'seedance-video' ? '火山方舟 Seedance 异步视频协议' : '支持文生视频、图生视频、视频编辑与续写' }}</span>
                </div>
                <div class="is-variant-price">
                  <span>{{ variantPriceLabel(item, variant) }}</span>
                  <Icon v-if="browseKey === selectedKey && modelId === item.id && form.resolution === variant.value" name="check" size="sm" />
                </div>
              </button>
            </div>
          </section>
          <div class="is-picker-note">
            <p>价格按所选线路与时长结算，实际扣费以服务器记录为准。</p>
            <p>每条线路单独出片，不会自动换线路；没成功的话，点作品上的「换线路重试」就行。</p>
          </div>
        </div>
      </div>

      <div v-else-if="panel === 'ratio' && model" class="is-size-picker">
        <p>按当前视频模型支持的原生画幅比例生成（{{ (form.resolution || '720p').toUpperCase() }}）。</p>
        <h3>比例</h3>
        <div class="is-ratio-grid" role="radiogroup" aria-label="画面比例">
          <button
            v-for="ratio in model.ratios"
            :key="ratio"
            role="radio"
            :aria-checked="form.aspect_ratio === ratio"
            @click="form.aspect_ratio = ratio; closePanel()"
          >
            <span class="is-ratio-visual"><i :style="ratioStyle(ratio)" /></span>
            <strong>{{ ratio }}</strong>
          </button>
        </div>
      </div>
    </ImageStudioPopover>

    <BaseDialog :show="confirmOpen" title="确认视频生成并计费" @close="confirmOpen = false">
      <div class="is-dialog-stack">
        <p>确认后将发起真实视频异步任务并按所选分组计费，不会自动重发重复请求。</p>
        <dl class="is-confirm-summary">
          <div><dt>线路</dt><dd>{{ currentLine?.name || '当前线路' }}</dd></div>
          <div><dt>模型</dt><dd>{{ model ? modelName(model) : '' }}<template v-if="form.resolution"> · {{ form.resolution.toUpperCase() }}</template></dd></div>
          <div><dt>模式</dt><dd>{{ videoModeLabel(videoMode) }}</dd></div>
          <div v-if="videoMode !== 'edit'"><dt>时长</dt><dd>{{ form.duration }} 秒</dd></div>
          <div v-if="videoMode !== 'extend'"><dt>画面比例</dt><dd>{{ ratioOrientationLabel(form.aspect_ratio) }}</dd></div>
          <div v-if="videoMode === 'generate' && references.length"><dt>首帧参考图</dt><dd>1 张</dd></div>
          <div v-if="videoMode !== 'generate'"><dt>源视频</dt><dd>{{ sourceVideoUrl }}</dd></div>
          <div><dt>费用估算</dt><dd>{{ totalEstimateLabel }}</dd></div>
        </dl>
      </div>
      <template #footer>
        <button class="is-outline" @click="confirmOpen = false">取消</button>
        <button class="is-solid" @click="submit">确认生成</button>
      </template>
    </BaseDialog>

    <BaseDialog :show="!!preview" title="视频预览" width="extra-wide" @close="preview = null">
      <div v-if="preview" class="is-preview">
        <div v-if="retentionInfo(preview)" class="is-preview-retention">
          <span class="is-retention-badge" :data-state="retentionState(retentionInfo(preview)!)">{{ retentionInfo(preview)!.label }}</span>
        </div>
        <div v-if="preview.outputs[0]" class="is-video-frame" style="max-width:100%;">
          <video :src="safeMediaURL(preview.outputs[0])" controls autoplay playsinline />
        </div>
        <div class="is-preview-image" style="margin-top:12px;">
          <button v-if="preview.outputs[0]" class="is-outline" :disabled="downloading" @click="downloadVideo(preview.outputs[0], preview.id)">
            <Icon name="download" size="sm" />{{ downloading ? '下载中…' : '下载 MP4' }}
          </button>
          <button v-if="canExtendJob(preview)" class="is-outline is-extend-outline" :disabled="extendingAssetId === primaryAsset(preview)?.id" @click="openExtendDialog(preview, primaryAsset(preview)!)">
            续期 +1天 (${{ assetPriceText(primaryAsset(preview)!) }})
          </button>
          <button v-if="preview.sourceVideoUrl && canEditOrExtendModel(preview.model)" class="is-outline" @click="startVideoFollowUp(preview, 'edit'); preview = null">继续编辑</button>
          <button v-if="preview.sourceVideoUrl && canEditOrExtendModel(preview.model)" class="is-outline" @click="startVideoFollowUp(preview, 'extend'); preview = null">续写延长</button>
          <button class="is-solid" @click="reuseJob(preview); preview = null">复用提示词</button>
        </div>
        <p v-if="downloadError" class="is-inline-error" role="alert">{{ downloadError }}</p>
      </div>
    </BaseDialog>

    <BaseDialog :show="!!extendTarget" title="续期保存视频 (+1天)" @close="closeExtendDialog">
      <div v-if="extendTarget" class="is-dialog-stack">
        <p>确认后将从账户余额扣除续期费用，并将该条视频的暂存有效期延长 24 小时。</p>
        <dl class="is-confirm-grid">
          <dt>模型</dt>
          <dd>{{ modelName(extendTarget.job.model) }}</dd>
          <dt>提示词</dt>
          <dd class="is-extend-prompt">{{ extendTarget.job.prompt || '（无提示词）' }}</dd>
          <dt>当前到期</dt>
          <dd>{{ formatDateTime(extendTarget.asset.expires_at) }}</dd>
          <dt>续期后</dt>
          <dd>{{ formatDateTime(addDaysIso(extendTarget.asset.expires_at, 1)) }}（+24小时）</dd>
          <dt>续期费用</dt>
          <dd>${{ assetPriceText(extendTarget.asset) }}</dd>
          <dt>当前余额</dt>
          <dd>${{ currentBalanceText }}</dd>
        </dl>
        <p v-if="extendError" class="is-inline-error" role="alert">{{ extendError }}</p>
      </div>
      <template #footer>
        <button class="is-outline" :disabled="!!extendingAssetId" @click="closeExtendDialog">取消</button>
        <button class="is-solid" :disabled="!!extendingAssetId" @click="confirmExtend">{{ extendingAssetId ? '处理中…' : '确认续期并扣费' }}</button>
      </template>
    </BaseDialog>

    <BaseDialog :show="!!forgetTarget" title="移除本机任务记录" @close="forgetTarget = null">
      <p>移除后将同时清理本浏览器记录及对应的服务端暂存视频，不取消进行中的上游任务，也不会退款。</p>
      <template #footer>
        <button class="is-outline" @click="forgetTarget = null">保留记录</button>
        <button class="is-solid" @click="forgetJob(forgetTarget!); forgetTarget = null">移除记录</button>
      </template>
    </BaseDialog>

    <BaseDialog :show="helpOpen" title="视频创作说明" @close="helpOpen = false">
      <div class="is-dialog-stack">
        <h3>免密钥直选线路与模型</h3>
        <p>创作台直接使用当前账号登录态加载你可访问的分组线路、视频模型和每秒报价，无需提前手动创建 API 密钥；计费与用量记录全部走标准分组规则，可在「使用记录」中核对。</p>
        <h3>暂存、刷新恢复与续期</h3>
        <p>视频默认服务端暂存 {{ videoRetentionHours }} 小时，刷新页面不丢失，过期自动删除；支持单条续期保存（+${{ videoExtendPriceText }}/天，从账户余额扣除）。重要作品建议及时下载 MP4 保存到本地。</p>
        <h3>支持的视频协议</h3>
        <p>Grok Imagine Video 系列支持文生视频、首帧图生视频、视频编辑与视频续写；Seedance 系列支持火山方舟异步文/图生视频。未在后台接入的模型不会虚构列出。</p>
      </div>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, onScopeDispose, ref, watch } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import ImageStudioPopover from '@/features/media-workbench/ImageStudioPopover.vue'
import { useMediaWorkbench } from '@/features/media-workbench/useMediaWorkbench'
import { useAuthStore } from '@/stores/auth'
import { DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY, DEFAULT_VIDEO_RETENTION_HOURS, type StudioMediaAsset } from '@/api/studioMedia'
import { formatRetentionRemaining, normalizeModels, readableError, safeMediaURL, statusLabel, type MediaJob, type MediaModel, type RetentionDisplay, type VideoMode } from '@/features/media-workbench/workbench'
import {
  mediaMoney,
  modelName,
  modelVariants,
  plazaResponseFromCatalog,
  ratioOrientationLabel,
  ratioStyle,
  resolveStudioUnitPrice,
  studioLines,
  studioLinesFromCatalog,
  videoPriceEntries,
  type StudioLine,
  type StudioVariant,
} from '@/features/media-workbench/imageStudio'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import '@/features/media-workbench/image-studio.css'

const authStore = useAuthStore()
const vm = useMediaWorkbench(ref('video'))
const {
  ownerId, studioMode, catalogGroups, keys, selectedKey, selectedKeyInfo, models, modelId, model,
  keysLoading, modelsLoading, error, storageWarning, expanded, submitting, confirmOpen,
  videoMode, sourceVideoUrl, prompt, form, references, jobs, search, filter, favoritesOnly,
  visibleJobs, activeCount, canSubmit, preview, previewLoading,
  loadKeys, inspectLine, chooseLineModel, addReferences, removeReference,
  requestConfirmation, submit, resumeJob, pauseJob, openPreview, reuseJob,
  startVideoFollowUp, forgetJob, isPolling, toggleFavorite,
} = vm
const userBalance = vm.userBalance ?? ref(0)
const extendingAssetId = vm.extendingAssetId ?? ref('')
const mediaConfig = vm.mediaConfig ?? {
  videoRetentionHours: DEFAULT_VIDEO_RETENTION_HOURS,
  videoExtendPricePerDay: DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY,
}
const syncServerMedia = vm.syncServerMedia ?? (async () => {})
const extendRetention = vm.extendRetention ?? (async () => { throw new Error('续期服务未就绪。') })

const filters = [
  { value: 'all', label: '全部' },
  { value: 'active', label: '进行中 / 待核对' },
  { value: 'completed', label: '已完成' },
  { value: 'failed', label: '未成功' },
]

const helpOpen = ref(false)
const forgetTarget = ref<MediaJob | null>(null)
const extendTarget = ref<{ job: MediaJob; asset: StudioMediaAsset } | null>(null)
const extendError = ref('')
const videoRetentionHours = computed(() => mediaConfig.videoRetentionHours || DEFAULT_VIDEO_RETENTION_HOURS)
const videoExtendPriceText = computed(() => (mediaConfig.videoExtendPricePerDay || DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY).toFixed(2))
const currentBalanceText = computed(() => {
  const raw = studioMode.value ? userBalance.value : ((authStore.user as { balance?: number } | null)?.balance ?? userBalance.value)
  return Number.isFinite(raw) ? raw.toFixed(2) : '0.00'
})
const panel = ref<'' | 'model' | 'ratio'>('')
const panelAnchor = ref<HTMLElement | null>(null)
const promptInput = ref<HTMLTextAreaElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const browseKey = ref('')
const browseModels = ref<MediaModel[]>([])
const browseLoading = ref(false)
const browseError = ref('')
let browseVersion = 0
const downloadError = ref('')
const downloading = ref(false)
const nowTick = ref(Date.now())
let tickTimer: ReturnType<typeof setInterval> | undefined

onMounted(() => { tickTimer = setInterval(() => { nowTick.value = Date.now() }, 1000) })
onBeforeUnmount(() => { if (tickTimer) clearInterval(tickTimer) })

const catalog = ref<ModelPlazaResponse | null>(null)
let priceController: AbortController | undefined
watch(ownerId, async owner => {
  browseVersion++; panel.value = ''; browseModels.value = []; browseKey.value = ''
  priceController?.abort(); catalog.value = null
  if (!owner) return
  const controller = new AbortController(); priceController = controller
  try {
    const value = await getModelPlaza({ signal: controller.signal })
    if (!controller.signal.aborted && owner === ownerId.value) catalog.value = value
  } catch { /* Optional plaza fallback */ }
}, { immediate: true })
onScopeDispose(() => { priceController?.abort(); if (tickTimer) clearInterval(tickTimer) })
watch([helpOpen, confirmOpen, preview, extendTarget], values => { if (values.some(Boolean)) panel.value = '' })

const lines = computed<StudioLine[]>(() => studioMode.value ? studioLinesFromCatalog(catalogGroups.value, 'video') : studioLines(keys.value))
const currentLine = computed(() => lines.value.find(line => line.id === selectedKey.value || (line.groupId && line.groupId === selectedKeyInfo.value?.group_id)))
const currentLineLabel = computed(() => currentLine.value ? (currentLine.value.name || `线路${lines.value.indexOf(currentLine.value) + 1}`) : '未配置线路')
const browseLineInfo = computed(() => lines.value.find(line => line.id === browseKey.value))
const catalogPlaza = computed(() => studioMode.value ? plazaResponseFromCatalog(catalogGroups.value) : null)
const entries = computed(() => {
  const fromCatalog = videoPriceEntries(catalogPlaza.value)
  return fromCatalog.length ? fromCatalog : videoPriceEntries(catalog.value)
})

const durationMin = computed(() => model.value?.minDuration ?? 1)
const durationMax = computed(() => model.value?.maxDuration ?? 15)
const showModeTabs = computed(() => !!(model.value?.supportsEdit || model.value?.supportsExtend))
const availableVideoModes = computed(() => {
  const tabs: Array<{ value: VideoMode; label: string }> = [{ value: 'generate', label: '生成视频' }]
  if (model.value?.supportsEdit) tabs.push({ value: 'edit', label: '视频编辑' })
  if (model.value?.supportsExtend) tabs.push({ value: 'extend', label: '视频续写' })
  return tabs
})
const promptPlaceholder = computed(() => {
  if (videoMode.value === 'edit') return '描述要如何修改这段视频的画面、光影、风格或主体动作'
  if (videoMode.value === 'extend') return '描述视频接下来要延续的镜头运动与故事发展'
  return '描述镜头、主体和动作；可加参考图让画面更贴近你的想法'
})
const modelPillLabel = computed(() => {
  if (!model.value) return currentLine.value ? `${currentLineLabel.value} · 选择模型` : '选择线路与视频模型'
  const res = form.resolution ? ` ${form.resolution.toUpperCase()}` : ''
  return `${currentLineLabel.value} · ${modelName(model.value)}${res}`
})

const perSecondPrice = computed<number | null>(() => {
  if (!model.value) return null
  return resolveStudioUnitPrice(entries.value, currentLine.value?.group, 'video', model.value.id, form.resolution || '720p')
})
const totalEstimateLabel = computed(() => {
  if (perSecondPrice.value == null) return '以实际用量结算'
  if (videoMode.value === 'edit') return `约 ${mediaMoney(perSecondPrice.value)} / 秒起`
  const secs = Math.max(1, Number(form.duration) || 1)
  return `本条约 ${mediaMoney(perSecondPrice.value * secs)}`
})
const priceHint = computed(() => perSecondPrice.value == null
  ? '当前模型按实际用量或 Token 结算，请以使用记录为准。'
  : '按所选线路分辨率单价 × 时长估算，实际扣费以服务器记录为准。')

function videoModeLabel(value: VideoMode) {
  return value === 'edit' ? '视频编辑' : value === 'extend' ? '视频续写' : '生成视频'
}
function canEditOrExtendModel(id: string) { return /^grok-imagine-video/i.test(id) }
function elapsedSeconds(createdAt: number) { return Math.max(0, Math.floor((nowTick.value - createdAt) / 1000)) }
function formatDate(value: number) {
  return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(value)
}

function linePriceLabel(line: StudioLine) {
  const groupModels = line.group
    ? normalizeModels(line.group.models || [], 'video')
    : line.id === selectedKey.value ? models.value : []
  const prices: number[] = []
  for (const m of groupModels) {
    for (const r of (m.resolutions.length ? m.resolutions : ['720p'])) {
      const p = resolveStudioUnitPrice(entries.value, line.group, 'video', m.id, r)
      if (p != null) prices.push(p)
    }
  }
  if (prices.length) return `${mediaMoney(Math.min(...prices))} / 秒起`
  if (line.group && !groupModels.length) return '暂未配置视频模型'
  return '按模型实际用量结算'
}

function variantPriceLabel(item: MediaModel, variant: StudioVariant) {
  const value = resolveStudioUnitPrice(entries.value, browseLineInfo.value?.group, 'video', item.id, variant.value || '720p')
  return value == null ? '以实际用量结算' : `${mediaMoney(value)} / 秒`
}

function openPanel(value: 'model' | 'ratio', event: Event) {
  if (panel.value === value) { closePanel(); return }
  browseVersion++
  panelAnchor.value = event.currentTarget as HTMLElement
  panel.value = value
  if (value === 'model') {
    const startId = selectedKey.value || lines.value[0]?.id || ''
    browseKey.value = startId
    if (startId === selectedKey.value && !modelsLoading.value) {
      browseModels.value = models.value; browseLoading.value = false; browseError.value = ''
    } else {
      void browseLine(startId)
    }
  }
}
function closePanel() { browseVersion++; panel.value = ''; panelAnchor.value?.focus() }

async function browseLine(selection: string) {
  const version = ++browseVersion
  browseKey.value = selection; browseModels.value = []; browseError.value = ''; browseLoading.value = true
  try {
    const result = selection === selectedKey.value && !modelsLoading.value ? models.value : await inspectLine(selection)
    if (version === browseVersion) browseModels.value = result
  } catch (cause) {
    if (version === browseVersion) browseError.value = readableError(cause)
  } finally {
    if (version === browseVersion) browseLoading.value = false
  }
}

function selectVariant(item: MediaModel, variant: StudioVariant) {
  chooseLineModel(browseKey.value, item.id, variant.field === 'resolution' ? { resolution: variant.value } : undefined)
  closePanel()
}

async function setVideoMode(next: VideoMode) {
  panel.value = ''; videoMode.value = next; expanded.value = true
  await nextTick(); promptInput.value?.focus()
}

function chooseUpload() { if (fileInput.value) { fileInput.value.value = ''; fileInput.value.click() } }
function handleUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (files.length) addReferences(files)
}

async function retryOnAnotherLine(job: MediaJob) {
  reuseJob(job)
  expanded.value = true
  const currentIdx = lines.value.findIndex(line => line.id === selectedKey.value)
  const alternate = lines.value.length > 1 ? lines.value[(currentIdx + 1) % lines.value.length] : null
  if (alternate) {
    selectedKey.value = alternate.id
    await nextTick()
    const anchor = document.querySelector<HTMLElement>('.is-model-chip')
    if (anchor) { panelAnchor.value = anchor; panel.value = 'model'; void browseLine(alternate.id) }
    return
  }
  await nextTick()
  const anchor = document.querySelector<HTMLElement>('.is-model-chip')
  if (anchor) { panelAnchor.value = anchor; panel.value = 'model'; void browseLine(selectedKey.value) }
}

function primaryAsset(job: MediaJob): StudioMediaAsset | null { return job.mediaAssets?.[0] || null }
function assetPriceText(asset: StudioMediaAsset): string {
  const price = Number(asset.extend_price_per_day) > 0 ? Number(asset.extend_price_per_day) : (mediaConfig.videoExtendPricePerDay || DEFAULT_VIDEO_EXTEND_PRICE_PER_DAY)
  return price.toFixed(2)
}
function retentionInfo(job: MediaJob): RetentionDisplay | null {
  if (job.retentionExpired) return { expired: true, urgent: false, extended: false, label: '已过期自动清理' }
  if (!job.expiresAt) return null
  return formatRetentionRemaining(job.expiresAt, nowTick.value, job.extendedDays || 0)
}
function retentionState(info: RetentionDisplay): 'expired' | 'urgent' | 'extended' | 'normal' {
  if (info.expired) return 'expired'
  if (info.urgent) return 'urgent'
  if (info.extended) return 'extended'
  return 'normal'
}
function canExtendJob(job: MediaJob): boolean {
  if (job.status !== 'completed' || job.retentionExpired) return false
  const asset = primaryAsset(job)
  if (!asset) return false
  const info = retentionInfo(job)
  return !info || !info.expired
}
function openExtendDialog(job: MediaJob, asset: StudioMediaAsset) {
  extendError.value = ''
  extendTarget.value = { job, asset }
}
function closeExtendDialog() {
  if (extendingAssetId.value) return
  extendTarget.value = null
  extendError.value = ''
}
async function confirmExtend() {
  if (!extendTarget.value || extendingAssetId.value) return
  extendError.value = ''
  try {
    await extendRetention(extendTarget.value.job, extendTarget.value.asset.id, 1)
    extendTarget.value = null
  } catch (cause) {
    extendError.value = readableError(cause)
  }
}
function addDaysIso(iso: string, days: number): string {
  const base = Date.parse(iso)
  const start = Number.isFinite(base) ? Math.max(base, Date.now()) : Date.now()
  return new Date(start + days * 24 * 60 * 60 * 1000).toISOString()
}
function formatDateTime(iso: string) {
  const ms = Date.parse(iso)
  if (!Number.isFinite(ms)) return '--'
  return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(ms)
}

function refreshArchive() {
  let count = 0
  for (const job of jobs.value) {
    if (job.kind === 'video' && job.serverId && !isPolling(job) && job.status !== 'failed' && job.status !== 'completed') {
      count++
      void resumeJob(job)
    }
  }
  if (ownerId.value) void loadKeys()
  else void syncServerMedia()
  if (!count) error.value = ''
}

async function downloadVideo(value: string, id: string) {
  if (downloading.value) return
  downloadError.value = ''; downloading.value = true
  let objectURL = ''
  try {
    const source = safeMediaURL(value)
    if (!source) throw new Error('不支持的视频地址。')
    const response = await fetch(source, { credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error' })
    if (!response.ok) throw new Error('下载失败，视频链接可能已过期。')
    objectURL = URL.createObjectURL(await response.blob())
    const link = document.createElement('a')
    link.href = objectURL
    link.download = `kitty-video-${id}.mp4`
    link.click()
  } catch (cause) {
    downloadError.value = readableError(cause)
  } finally {
    if (objectURL) URL.revokeObjectURL(objectURL)
    downloading.value = false
  }
}
</script>
