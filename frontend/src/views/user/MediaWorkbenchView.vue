<template>
  <AppLayout>
    <div class="media-workbench" data-media-workbench>
      <div class="mw-topline">
        <nav class="mw-tabs" aria-label="AI 创作">
          <router-link to="/image" :aria-current="kind === 'image' ? 'page' : undefined" :class="{ active: kind === 'image' }"><Icon name="photo" size="sm" />生图</router-link>
          <router-link to="/video" :aria-current="kind === 'video' ? 'page' : undefined" :class="{ active: kind === 'video' }"><Icon name="videoCamera" size="sm" />视频生成</router-link>
        </nav>
        <button class="mw-text-button" @click="helpOpen = true"><Icon name="book" size="sm" />调用与计费说明</button>
      </div>

      <section class="mw-composer" :aria-label="kind === 'image' ? '生图参数' : '视频生成参数'">
        <header class="mw-composer-head">
          <div class="mw-composer-heading"><span class="mw-step">01</span><h2>{{ kind === 'image' ? '从一个想法开始' : '让画面，动起来' }}</h2><span class="mw-live-label">连接真实模型</span></div>
          <button class="mw-text-button" :aria-expanded="expanded" aria-controls="media-composer-body" @click="expanded = !expanded"><span>{{ expanded ? '收起' : '展开创作面板' }}</span><Icon name="chevronDown" size="sm" :class="{ 'mw-rotated': expanded }" /></button>
        </header>
        <div id="media-composer-body" class="mw-collapse" :class="{ 'mw-collapse-open': expanded }" :inert="!expanded || undefined">
          <div class="mw-collapse-inner">
            <div class="mw-connection-row">
              <label class="mw-field"><span>调用密钥 / 所属线路</span><Select v-model="selectedKey" :options="keyOptions" :loading="keysLoading" :disabled="keysLoading" placeholder="选择已有 API 密钥" aria-label="调用密钥" searchable /></label>
              <label class="mw-field mw-model-field"><span>模型 <small>仅展示当前密钥可调用的已适配模型</small></span><Select v-model="modelId" :options="modelOptions" :loading="modelsLoading" :disabled="!models.length || modelsLoading" :placeholder="modelsLoading ? '正在读取模型…' : '请选择可用模型'" aria-label="生成模型" searchable /></label>
              <button class="mw-icon-button" aria-label="刷新密钥和模型" title="刷新密钥和模型" :disabled="keysLoading || modelsLoading" @click="refreshCatalog"><Icon name="refresh" size="sm" /></button>
            </div>
            <div v-if="selectedKey === 'manual'" class="mw-manual-key">
              <input v-model="manualSecret" type="password" autocomplete="off" spellcheck="false" aria-label="手动输入 API 密钥" placeholder="粘贴已保存的 API 密钥，仅用于当前页面" />
              <button class="mw-button mw-secondary" :disabled="!manualSecret.trim() || modelsLoading" @click="loadCatalog">读取模型</button>
              <p>不会写入本机历史、网址或日志。离开页面后需重新输入。</p>
            </div>
            <div v-if="!keysLoading && !keys.length && selectedKey !== 'manual'" class="mw-notice">还没有可选的密钥。<router-link to="/keys">前往 API 密钥管理</router-link>，或在上方选择“手动输入密钥”。</div>
            <div v-if="selectedKey && !modelsLoading && !models.length && !error" class="mw-notice">{{ kind === 'image' ? '这条线路没有可用的已适配生图模型，请选择开通生图的 OpenAI / Grok 密钥。' : '这条线路没有可用的已适配视频模型，请选择具有 Grok 视频权限的密钥。' }} 模型未配置时不会提交生成请求。</div>

            <div class="mw-compose-grid">
              <div class="mw-prompt-column">
                <div v-if="kind === 'image'" class="mw-mode-switch" role="group" aria-label="生图方式">
                  <button v-for="item in imageModes" :key="item.value" :class="{ active: mode === item.value }" :aria-pressed="mode === item.value" @click="mode = item.value">{{ item.label }}</button>
                </div>
                <label class="mw-field mw-prompt-label"><span>{{ mode === 'batch' && kind === 'image' ? '批量提示词' : '描述你的想法' }}<small>{{ kind === 'video' ? '中文或英文均可' : mode === 'batch' ? '每行一个任务，最多 6 行' : '越具体，越接近想象' }}</small></span>
                  <textarea v-model="prompt" :maxlength="kind === 'video' ? 4000 : mode === 'batch' ? 12000 : 64000" :placeholder="promptPlaceholder" aria-label="提示词" rows="5" />
                </label>
                <div class="mw-prompt-footer"><span>{{ prompt.length.toLocaleString() }} 字</span><button class="mw-text-button" :disabled="!prompt" @click="prompt = ''">清空提示词</button></div>
                <div v-if="kind === 'video' || mode === 'edit'" class="mw-reference-panel">
                  <div class="mw-reference-head"><span>{{ kind === 'video' ? '参考图片 · 可选' : '参考图片 · 必填' }}</span><small>PNG / JPG / WebP · 每张 ≤ 20 MB</small></div>
                  <div class="mw-references">
                    <div v-for="(reference, index) in references" :key="reference.url" class="mw-reference"><img :src="reference.url" :alt="`参考图 ${index + 1}`" /><button :aria-label="`移除参考图 ${index + 1}`" @click="removeReference(index)"><Icon name="x" size="sm" /></button></div>
                    <label v-if="references.length < (model?.maxReferences || (kind === 'video' ? 1 : 5))" class="mw-upload" :class="{ disabled: !model }"><Icon name="plus" size="md" /><span>添加参考图</span><input type="file" :multiple="kind === 'image'" accept="image/png,image/jpeg,image/webp" aria-label="添加参考图" :disabled="!model" @change="handleUpload" /></label>
                  </div>
                  <small>{{ kind === 'video' ? '添加参考图后使用图生视频；不添加时使用文生视频。' : '参考图只用于本次请求，不保存到本机任务历史。' }}</small>
                </div>
              </div>

              <aside class="mw-parameters" aria-label="生成设置">
                <div class="mw-parameters-title"><Icon name="cog" size="sm" /><h3>生成设置</h3></div>
                <template v-if="kind === 'image' && model?.family !== 'grok-image'">
                  <label class="mw-field"><span>画面尺寸</span><Select v-model="form.size" :options="sizeOptions" :disabled="!model" aria-label="画面尺寸" /></label>
                  <div class="mw-param-pair"><label class="mw-field"><span>画质</span><Select v-model="form.quality" :options="qualityOptions" :disabled="!model" aria-label="画质" /></label><label class="mw-field"><span>生成数量</span><Select v-model="form.n" :options="countOptions" :disabled="!model" aria-label="生成数量" /></label></div>
                  <label class="mw-field"><span>背景</span><Select v-model="form.background" :options="backgroundOptions" :disabled="!model" aria-label="背景" /></label>
                </template>
                <template v-else>
                  <label class="mw-field"><span>画面比例</span><Select v-model="form.aspect_ratio" :options="ratioOptions" :disabled="!model" aria-label="画面比例" /></label>
                  <div class="mw-param-pair"><label class="mw-field"><span>清晰度</span><Select v-model="form.resolution" :options="resolutionOptions" :disabled="!model" aria-label="清晰度" /></label><label v-if="kind === 'image'" class="mw-field"><span>生成数量</span><Select v-model="form.n" :options="countOptions" :disabled="!model" aria-label="生成数量" /></label><label v-else class="mw-field"><span>时长</span><Select v-model="form.duration" :options="durationOptions" :disabled="!model" aria-label="视频时长" /></label></div>
                </template>
                <div class="mw-cost"><span>本次调用</span><strong>{{ basePrice || '按所选分组计费' }}</strong><p>实际费用由模型、参数与分组倍率决定，以使用记录为准。</p></div>
                <button class="mw-button mw-primary mw-generate" :disabled="!canSubmit" @click="requestConfirmation"><Icon name="sparkles" size="sm" />{{ submitting ? '正在提交…' : kind === 'video' ? '生成视频' : mode === 'batch' ? '提交批量生图' : mode === 'edit' ? '生成编辑结果' : '生成图片' }}<span aria-hidden="true">↗</span></button>
              </aside>
            </div>
          </div>
        </div>
      </section>

      <div v-if="error" class="mw-message" role="alert"><Icon name="infoCircle" size="sm" /><span>{{ error }}</span><button class="mw-icon-button" aria-label="关闭提示" @click="error = ''"><Icon name="x" size="sm" /></button></div>
      <div v-if="storageWarning" class="mw-notice" role="status">浏览器存储暂不可用，本次任务仍可运行，但历史可能无法保存。请保留任务编号。</div>

      <section class="mw-gallery" aria-label="创作记录">
        <header class="mw-gallery-head"><div><span class="mw-eyebrow">YOUR CREATIVE ARCHIVE</span><h2>我的作品 <span>{{ jobs.filter(job => job.kind === kind).length }}</span></h2></div><span v-if="activeCount" class="mw-active-count"><i />{{ activeCount }} 项待完成 / 待核对</span></header>
        <div class="mw-gallery-toolbar"><div class="mw-filter-pills" role="group" aria-label="任务状态"><button v-for="item in filters" :key="item.value" :class="{ active: filter === item.value }" :aria-pressed="filter === item.value" @click="filter = item.value">{{ item.label }}</button></div><div class="mw-gallery-search"><button class="mw-favorite-filter" :class="{ active: favoritesOnly }" :aria-pressed="favoritesOnly" @click="favoritesOnly = !favoritesOnly"><span aria-hidden="true">{{ favoritesOnly ? '★' : '☆' }}</span>收藏</button><label class="mw-search"><Icon name="search" size="sm" /><input v-model="search" type="search" aria-label="搜索作品" placeholder="搜索提示词或模型" /></label></div></div>
        <p class="mw-history-note"><Icon name="infoCircle" size="sm" />历史与收藏仅保存在当前浏览器，并按登录账号隔离；有任务编号的结果可从服务器恢复，保留期以服务端为准；同步结果请及时下载。刷新不会重新提交。</p>
        <div v-if="!visibleJobs.length" class="mw-empty">
          <div class="mw-empty-drawing" aria-hidden="true"><svg viewBox="0 0 144 112" fill="none"><rect x="24" y="24" width="91" height="65" rx="8" /><path d="m24 74 25-25 24 25 13-15 29 28M90 34v16m-8-8h16M14 33l-5-7m121 35 8-3M52 101h48" /><circle cx="46" cy="39" r="5" /></svg><span>MAKE SOMETHING GOOD.</span></div>
          <h3>{{ search || favoritesOnly || filter !== 'all' ? '这里暂时没有匹配的作品' : '你的下一个作品，从这里开始。' }}</h3><p>{{ search || favoritesOnly || filter !== 'all' ? '试试其他关键词或筛选条件。' : '选一条线路、写下想法，让模型把它变成现实。这里不会放入模拟作品。' }}</p><button class="mw-button mw-secondary" @click="focusComposer">{{ search || favoritesOnly || filter !== 'all' ? '清除筛选' : '开始创作' }}<span aria-hidden="true">↗</span></button>
        </div>
        <div v-else class="mw-job-grid">
          <article v-for="job in visibleJobs" :key="job.id" class="mw-job" :data-status="job.status">
            <div class="mw-job-visual">
              <button v-if="job.kind === 'image' && job.outputs[0]" class="mw-thumbnail" aria-label="预览图片" @click="openPreview(job)"><img :src="job.outputs[0]" alt="生成图片" loading="lazy" referrerpolicy="no-referrer" /><span v-if="job.outputs.length > 1">{{ job.outputs.length }} 张</span></button>
              <button v-else-if="job.status === 'completed'" class="mw-result-placeholder" :disabled="!job.outputs.length && !job.serverId" :aria-label="job.kind === 'video' ? '播放视频' : '载入图片作品'" @click="openPreview(job)"><Icon :name="job.kind === 'video' ? 'play' : 'photo'" size="lg" /><strong>{{ !job.outputs.length && !job.serverId ? '已完成 · 预览未保留' : previewLoading === job.id ? '正在读取作品…' : job.kind === 'video' ? '视频已就绪' : '图片已生成' }}</strong><span>{{ !job.outputs.length && !job.serverId ? '请使用生成后已下载的文件' : job.kind === 'video' ? '点击加载播放器' : '点击从服务器载入' }}</span></button>
              <div v-else class="mw-task-placeholder"><Icon :name="job.kind === 'video' ? 'videoCamera' : 'photo'" size="lg" /><strong>{{ statusLabel(job.status) }}</strong><span>{{ job.status === 'processing' ? '以服务器实际状态为准' : job.status === 'paused' ? '服务器任务不会因此取消' : '请保留任务编号并核对记录' }}</span><div v-if="job.status === 'processing'" class="mw-progress" aria-label="任务正在生成"><i /></div></div>
              <button class="mw-card-favorite" :aria-pressed="job.favorite" :aria-label="job.favorite ? '取消收藏' : '收藏作品'" @click="toggleFavorite(job)">{{ job.favorite ? '★' : '☆' }}</button>
            </div>
            <div class="mw-job-body"><div class="mw-job-meta"><span class="mw-job-model"><PlatformIcon :platform="job.model.startsWith('grok') ? 'grok' : 'openai'" size="xs" />{{ job.model }}</span><span class="mw-status" :data-status="job.status">{{ statusLabel(job.status) }}</span></div><p class="mw-job-prompt">{{ job.prompt }}</p><div class="mw-job-details"><time :datetime="new Date(job.createdAt).toISOString()">{{ formatDate(job.createdAt) }}</time><span>{{ job.keyName }}</span></div><p v-if="job.error" class="mw-job-error">{{ job.error }}</p><details v-if="job.serverId" class="mw-task-id"><summary>任务编号 / 本机记录</summary><code>{{ job.serverId }}</code><button class="mw-text-button" :disabled="isPolling(job) || previewLoading === job.id" @click="forgetTarget = job">移除本机记录</button></details><button v-else-if="!isPolling(job)" class="mw-text-button mw-forget" @click="forgetTarget = job">移除本机记录</button><div class="mw-job-actions"><button v-if="job.status === 'completed' && (job.outputs.length || job.serverId)" class="mw-text-button" :disabled="previewLoading === job.id" @click="openPreview(job)">{{ previewLoading === job.id ? '正在读取…' : job.kind === 'video' ? '播放 / 下载' : '预览 / 下载' }}</button><button v-else-if="job.serverId && !isPolling(job)" class="mw-text-button" @click="resumeJob(job)">继续查询</button><button v-else-if="isPolling(job)" class="mw-text-button" @click="pauseJob(job)">{{ job.serverId ? '暂停查询' : '停止等待' }}</button><router-link v-else-if="job.status === 'uncertain'" class="mw-text-button" to="/usage">核对使用记录</router-link><button class="mw-text-button" @click="reuseJob(job)">复用提示词<Icon name="externalLink" size="sm" /></button></div></div>
          </article>
        </div>
      </section>

      <BaseDialog :show="confirmOpen" :title="kind === 'image' ? '确认提交生图任务' : '确认提交视频任务'" width="normal" @close="confirmOpen = false"><div class="mw-dialog-copy"><p>将使用 <strong>{{ selectedKeyInfo?.name || '手动输入的密钥' }}</strong> 调用 <strong>{{ modelId }}</strong>。</p><p v-if="mode === 'batch' && kind === 'image'">本次包含 {{ prompt.split(/\r?\n/).filter(line => line.trim()).length }} 条提示词，每条创建独立任务并按实际用量计费。</p><dl><dt>请求规模</dt><dd>{{ confirmationWorkload }}</dd><dt>生成参数</dt><dd>{{ kind === 'video' ? `${form.duration} 秒 · ${form.resolution.toUpperCase()} · ${form.aspect_ratio}` : model?.family === 'grok-image' ? `${form.resolution.toUpperCase()} · ${form.aspect_ratio}` : `${form.size.replace('x', ' × ')} · ${qualityOptions.find(option => option.value === form.quality)?.label}画质` }}</dd><dt>参考图片</dt><dd>{{ references.length ? `${references.length} 张（只用于本次请求）` : '未添加' }}</dd></dl><p>这是实际模型调用，会消耗所选分组的额度。{{ basePrice || '此处不承诺固定价格，请以分组定价和使用记录为准。' }}</p><p>提交后离开页面或暂停查询，不等于取消服务器任务。请勿反复提交相同任务。</p></div><template #footer><button class="mw-button mw-secondary" @click="confirmOpen = false">再想一下</button><button class="mw-button mw-primary" :disabled="submitting || !canSubmit" @click="submit">确认生成</button></template></BaseDialog>
      <BaseDialog :show="!!preview" :title="preview?.kind === 'video' ? '视频作品' : '图片作品'" width="extra-wide" @close="preview = null"><div v-if="preview" class="mw-preview"><p>{{ preview.prompt }}</p><div v-for="(url, index) in preview.outputs" :key="url" class="mw-preview-item"><video v-if="preview.kind === 'video'" :src="url" controls playsinline preload="metadata" /><img v-else :src="url" :alt="`生成图片 ${index + 1}`" referrerpolicy="no-referrer" /><div><button class="mw-button mw-secondary" @click="downloadOutput(url, index)"><Icon name="download" size="sm" />下载{{ preview.kind === 'video' ? '视频' : '图片' }}</button><a v-if="url.startsWith('https:')" :href="url" target="_blank" rel="noopener noreferrer" referrerpolicy="no-referrer" class="mw-text-button">新窗口打开 ↗</a></div></div><p v-if="downloadError" role="alert" class="mw-job-error">{{ downloadError }}</p></div></BaseDialog>
      <BaseDialog :show="!!forgetTarget" title="移除本机记录？" width="normal" @close="forgetTarget = null"><div class="mw-dialog-copy"><p>只会从当前浏览器移除这项记录和收藏，不会取消服务器任务，也不会撤销费用。进行中或提交待核对的任务，请先保留编号并核对使用记录。</p></div><template #footer><button class="mw-button mw-secondary" @click="forgetTarget = null">保留记录</button><button class="mw-button mw-primary" @click="confirmForget">仅移除本机记录</button></template></BaseDialog>
      <BaseDialog :show="helpOpen" title="创作台使用说明" width="normal" @close="helpOpen = false"><div class="mw-dialog-copy"><h4>用你已有的 Kitty 密钥</h4><p>选择具有媒体权限的分组密钥。模型从该密钥实际可用的目录读取，不借用其他网站的登录、密钥或生成服务。</p><h4>当前适配范围</h4><p>生图接入本站现有的 OpenAI / Grok 图片生成与异步编辑接口；视频接入 Grok 文生视频和单图参考视频。未接通的模型、音频参考、专用抠图和剪辑功能不会伪装成可用。</p><h4>历史、结果与费用</h4><p>任务元数据和收藏只保存在当前浏览器，并按账号隔离；不保存 API 密钥、参考图或生成文件。有任务编号的异步结果可使用原密钥从服务器恢复。若本站未启用异步存储，明确拒绝创建任务后会改走同步生图；同步结果仅保存在本页内存，必须及时下载，刷新或离开后无法恢复。清理浏览器存储会丢失本机目录，服务器结果仍受其保留期限限制。</p><p>生成失败不代表一定未扣费，请通过使用记录核对。提交结果不明确时不自动重试，避免重复计费。</p><router-link class="mw-button mw-secondary" to="/usage" @click="helpOpen = false">查看使用记录 ↗</router-link></div></BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { useMediaWorkbench } from '@/features/media-workbench/useMediaWorkbench'
import { readableError, safeMediaURL, statusLabel, type MediaKind, type MediaJob } from '@/features/media-workbench/workbench'
import '@/features/media-workbench/media-workbench.css'

const route = useRoute()
const kind = computed<MediaKind>(() => route.meta.mediaKind === 'video' ? 'video' : 'image')
const workbench = useMediaWorkbench(kind)
const { keys, selectedKey, selectedKeyInfo, manualSecret, models, modelId, model, keysLoading, modelsLoading,
  error, storageWarning, expanded, submitting, confirmOpen, mode, prompt, form, references, jobs, search, filter,
  favoritesOnly, visibleJobs, activeCount, canSubmit, basePrice, preview, previewLoading,
  loadKeys, loadCatalog, addReferences, removeReference, requestConfirmation, submit, resumeJob, pauseJob,
  openPreview, reuseJob, forgetJob, isPolling, toggleFavorite } = workbench
const helpOpen = ref(false)
const forgetTarget = ref<MediaJob | null>(null)
function confirmForget() { if (forgetTarget.value) forgetJob(forgetTarget.value); forgetTarget.value = null }
const downloadError = ref('')
const keyOptions = computed(() => [...keys.value.map(key => ({ value: String(key.id), label: key.group?.name && key.group.name !== key.name ? `${key.name} · ${key.group.name}` : key.name })), { value: 'manual', label: '手动输入密钥（仅本次页面）' }])
const modelOptions = computed(() => models.value.map(item => ({ value: item.id, label: item.id })))
const sizeOptions = computed(() => (model.value?.sizes || ['1024x1024', '1536x1024', '1024x1536']).map(value => ({ value, label: `${value.replace('x', ' × ')} · ${value === '1024x1024' ? '方形' : value.startsWith('1536') ? '横向' : '竖向'}` })))
const ratioOptions = computed(() => (model.value?.ratios || []).map(value => ({ value, label: value })))
const resolutionOptions = computed(() => (model.value?.resolutions || []).map(value => ({ value, label: value.toUpperCase() })))
const countOptions = computed(() => Array.from({ length: model.value?.maxCount || 1 }, (_, index) => ({ value: index + 1, label: `${index + 1} 张` })))
const qualityOptions = [{ value: 'auto', label: '自动' }, { value: 'low', label: '低' }, { value: 'medium', label: '标准' }, { value: 'high', label: '高' }]
const backgroundOptions = [{ value: 'auto', label: '自动背景' }, { value: 'transparent', label: '透明背景' }]
const durationOptions = Array.from({ length: 15 }, (_, index) => ({ value: index + 1, label: `${index + 1} 秒` }))
const imageModes = [{ value: 'generate', label: '文生图' }, { value: 'edit', label: '图像编辑' }, { value: 'batch', label: '批量创作' }] as const
const filters = [{ value: 'all', label: '全部' }, { value: 'active', label: '进行中 / 待核对' }, { value: 'completed', label: '已完成' }, { value: 'failed', label: '未成功' }]
const confirmationWorkload = computed(() => { const tasks = kind.value === 'image' && mode.value === 'batch' ? prompt.value.split(/\r?\n/).filter(line => line.trim()).length : 1; return kind.value === 'video' ? '1 个视频任务' : `${tasks} 个任务 × 每项 ${form.n} 张（请求 ${tasks * form.n} 张）` })
const promptPlaceholder = computed(() => kind.value === 'video' ? '例如：清晨的海边，一只小纸船随波漂流，镜头缓慢向前推进，温暖的电影质感…' : mode.value === 'edit' ? '描述你希望如何修改参考图，例如：保留主体，将背景换成温暖的午后咖啡馆…' : mode.value === 'batch' ? '一只戴围巾的小猫，水彩插画\n月光下的森林小屋，温暖灯光\n一杯漂浮在云端的拿铁，极简摄影' : '例如：一间藏在森林里的小咖啡馆，窗边有一只打盹的猫，午后阳光透过树叶，手绘水彩质感…')
function handleUpload(event: Event) { const input = event.target as HTMLInputElement; addReferences(Array.from(input.files || [])); input.value = '' }
async function refreshCatalog() { const before = selectedKey.value; await loadKeys(); if (before && selectedKey.value === before) await loadCatalog() }
function formatDate(value: number) { return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(value) }
async function focusComposer() { search.value = ''; filter.value = 'all'; favoritesOnly.value = false; expanded.value = true; await nextTick(); document.querySelector<HTMLTextAreaElement>('[data-media-workbench] textarea')?.focus() }
async function downloadOutput(value: string, index: number) {
  downloadError.value = ''
  const source = safeMediaURL(value)
  if (!source) { downloadError.value = '不支持的下载地址。'; return }
  try {
    // Never attach a gateway credential to external asset downloads.
    const response = await fetch(source, { credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error' })
    if (!response.ok) throw new Error('下载失败。可尝试新窗口打开后另存。')
    const blob = await response.blob()
    const extensions: Record<string, string> = { 'image/png': 'png', 'image/jpeg': 'jpg', 'image/webp': 'webp', 'image/gif': 'gif', 'image/avif': 'avif', 'video/mp4': 'mp4', 'video/webm': 'webm' }
    const extension = extensions[blob.type.split(';')[0]]
    if (!extension) throw new Error('服务器返回的内容不是支持的图片或视频文件。')
    const url = URL.createObjectURL(blob); const link = document.createElement('a')
    link.href = url; link.download = `kitty-${preview.value?.serverId || 'artwork'}-${index + 1}.${extension}`
    link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (cause) { downloadError.value = readableError(cause) }
}
</script>
