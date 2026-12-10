<template>
  <AppLayout contained suppress-intro class="kitty-image-layout">
    <div class="image-studio" data-image-studio>
      <div class="is-pagebar">
        <div><nav class="is-page-tabs" aria-label="AI 创作"><router-link to="/image" class="active" aria-current="page"><Icon name="photo" size="sm" />生图</router-link><router-link to="/video"><Icon name="videoCamera" size="sm" />视频生成</router-link></nav><p>把想法写下来，让灵感成为画面</p></div>
        <div class="is-page-actions"><button class="is-outline" @click="connectionOpen = true"><Icon name="key" size="sm" />API 密钥</button><button class="is-outline" @click="helpOpen = true"><Icon name="book" size="sm" />使用说明</button></div>
      </div>
      <section class="is-workspace" aria-label="图片创作工作区">
        <div class="is-archive-scroll">
          <div class="is-archive">
            <header class="is-archive-title"><span>Kitty 媒体</span><h1>图片创作</h1><span v-if="activeCount" class="is-running">{{ activeCount }} 项待完成</span><button class="is-local-label" :title="`图片默认服务端暂存 ${imageRetentionHours} 小时，刷新页面不丢失，过期自动清理；支持单张续期（+$${imageExtendPriceText}/天）。`" @click="helpOpen = true">暂存 {{ imageRetentionHours }}h<Icon name="questionCircle" size="xs" /></button></header>
            <div class="is-archive-tools">
              <button class="is-round is-favorite" :class="{ selected: favoritesOnly }" :aria-pressed="favoritesOnly" aria-label="只看收藏" title="只看收藏" @click="favoritesOnly = !favoritesOnly"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-3-5.6 3 1.1-6.2L3 9.6l6.2-.9Z" /></svg></button>
              <Select v-model="filter" :options="filters" aria-label="筛选任务" class="is-filter" />
              <label class="is-search"><Icon name="search" size="sm" /><input v-model="search" type="search" aria-label="搜索图片任务" placeholder="搜索提示词、参数…" /></label>
              <button class="is-round" aria-label="刷新任务状态" title="重新查询有服务器编号的任务，不会重新生成" @click="refreshArchive"><Icon name="refresh" size="sm" /></button>
            </div>
            <p v-if="storageWarning" class="is-notice" role="status">本机存储不可用，离开页面后可能丢失任务记录，请及时下载。</p>
            <div v-if="!visibleJobs.length" class="is-empty"><Icon name="photo" size="lg" /><h2>{{ jobs.length ? '没有符合条件的图片任务' : '暂无图片任务' }}</h2><p>{{ jobs.length ? '试试其他筛选条件，或搜索另一段提示词' : '在下方写下提示词，生成的图片会出现在这里' }}</p></div>
            <div v-else class="is-job-grid" aria-label="图片任务">
              <article v-for="job in visibleJobs" :key="job.id" class="is-job">
                <button v-if="job.outputs[0]" class="is-job-preview" aria-label="预览图片" @click="openPreview(job)"><img :src="safeMediaURL(job.outputs[0])" :alt="job.prompt" loading="lazy" referrerpolicy="no-referrer" /></button>
                <button v-else-if="job.outputText" class="is-job-description" @click="openPreview(job)"><Icon name="document" size="lg" /><p>{{ job.outputText }}</p><span>查看完整提示词 ↗</span></button>
                <div v-else class="is-job-placeholder"><Icon :name="isPolling(job) ? 'refresh' : 'photo'" size="lg" :class="{ 'is-spin': isPolling(job) }" /><span>{{ job.retentionExpired ? '临时保存已过期并自动清理' : job.status === 'completed' ? '图片文件未保存在暂存区' : statusLabel(job.status) }}</span></div>
                <div class="is-job-content"><div class="is-job-heading"><strong>{{ modelName(job.model) }}</strong><button class="is-small-star" :class="{ selected: job.favorite }" :aria-pressed="job.favorite" aria-label="收藏此任务" @click="toggleFavorite(job)">☆</button></div><div class="is-job-badges"><span class="is-status" :data-status="job.status">{{ statusLabel(job.status) }}</span><span v-if="retentionInfo(job)" class="is-retention-badge" :data-state="retentionState(retentionInfo(job)!)">{{ retentionInfo(job)!.label }}</span></div><p class="is-job-prompt">{{ job.prompt }}</p><p class="is-job-meta">{{ job.operation === 'describe' ? '图生文字' : `${job.params.size || job.params.aspect_ratio || '默认比例'} · ${String(job.params.output_format || 'png').toUpperCase()} · ${job.params.n || 1} 张` }}<br /><time>{{ formatDate(job.createdAt) }}</time></p><p v-if="job.error" class="is-job-error">{{ job.error }}</p><div class="is-job-actions"><button v-if="job.status === 'completed' && !job.retentionExpired && (job.outputs.length || job.outputText || job.serverId)" :disabled="previewLoading === job.id" @click="openPreview(job)">{{ previewLoading === job.id ? '读取中…' : '查看结果' }}</button><button v-if="canExtendJob(job)" class="is-extend-btn" :disabled="extendingAssetId === primaryAsset(job)?.id" @click="openExtendDialog(job, primaryAsset(job)!)">续期 +1天 (${{ assetPriceText(primaryAsset(job)!) }})</button><button v-if="job.serverId && !isPolling(job) && job.status !== 'failed'" @click="resumeJob(job)">查询状态</button><button v-if="isPolling(job)" @click="pauseJob(job)">{{ job.serverId ? '暂停查询' : '停止等待' }}</button><router-link v-if="job.status === 'uncertain'" to="/usage">核对用量</router-link><button v-if="job.outputs[0] && job.operation !== 'describe'" :disabled="referencing" @click="useOutputAsReference(job.outputs[0])">作为参考图</button><button v-if="(job.status === 'failed' || job.status === 'uncertain') && !isPolling(job)" class="is-retry-line-btn" @click="retryOnAnotherLine(job)">换线路重试</button><button @click="reuseJob(job)">复用提示词</button><button v-if="!isPolling(job)" aria-label="移除此本机记录" @click="forgetTarget = job"><Icon name="trash" size="xs" /></button></div></div>
              </article>
            </div>
          </div>
        </div>
        <div class="is-dock-wrap">
          <div class="is-dock" role="region" aria-label="图片创作面板" @keydown.ctrl.enter.prevent="requestConfirmation" @keydown.meta.enter.prevent="requestConfirmation">
            <header class="is-dock-head"><div class="is-modes" role="group" aria-label="创作工具"><button v-for="item in imageModes" :key="item.value" :class="{ active: mode === item.value }" :aria-pressed="mode === item.value" @click="setMode(item.value)">{{ item.label }}</button></div><button class="is-collapse" :aria-expanded="expanded" aria-controls="image-dock-body" :aria-label="expanded ? '收起创作面板' : '展开创作面板'" @click="expanded = !expanded; panel = ''"><Icon :name="expanded ? 'chevronDown' : 'chevronUp'" size="sm" /></button></header>
            <div v-show="expanded" id="image-dock-body" class="is-dock-body">
              <div v-if="mode === 'batch'" class="is-batch-list">
                <section v-for="(row, index) in batchRows" :key="row.id" class="is-batch-row"><div class="is-batch-head"><strong>任务 {{ index + 1 }}</strong><button :disabled="batchRows.length < 2" :aria-label="`删除任务 ${index + 1}`" @click="removeBatchRow(row.id)"><Icon name="trash" size="xs" /></button></div><textarea v-model="row.prompt" :aria-label="`任务 ${index + 1} 提示词`" placeholder="批量提示词" maxlength="64000" rows="1" /><div class="is-batch-controls"><label class="is-count"><span>数量</span><input v-model.number="row.n" :aria-label="`任务 ${index + 1} 数量`" type="number" min="1" :max="model?.maxCount || 1" /></label><button class="is-upload-row" @click="chooseUpload(row.id)"><Icon name="upload" size="xs" />参考图<span v-if="row.references.length">{{ row.references.length }}</span></button><div v-for="(item, refIndex) in row.references" :key="item.url" class="is-reference is-reference-small"><img :src="item.url" :alt="item.file.name" /><button :aria-label="`移除任务 ${index + 1} 参考图 ${refIndex + 1}`" @click="removeBatchReference(row.id, refIndex)">×</button></div></div></section>
                <button class="is-add-row" :disabled="batchRows.length >= 6" @click="addBatchRow"><Icon name="plus" size="xs" />添加一行</button>
              </div>
              <div v-else-if="mode === 'describe'" class="is-describe"><p>放一张图进来，让视觉模型看图说话，把画面写成一段描述，拿去当提示词正合适。一次读一张。</p><div class="is-describe-upload"><button class="is-outline" @click="chooseUpload()"><Icon name="upload" size="sm" />{{ references.length ? '换一张图' : '选一张图' }}</button><div v-for="(item, index) in references" :key="item.url" class="is-reference"><img :src="item.url" :alt="item.file.name" /><button :aria-label="`移除参考图 ${index + 1}`" @click="removeReference(index)">×</button></div><small>使用本站可用视觉模型，非 Midjourney 接口</small></div></div>
              <div v-else class="is-prompt-area"><textarea ref="promptInput" v-model="prompt" :aria-label="mode === 'edit' ? '编辑提示词' : '生成提示词'" :placeholder="mode === 'edit' ? '描述要修改成什么效果' : '描述要生成的图片内容'" maxlength="64000" rows="2" /><div v-if="references.length" class="is-references"><div v-for="(item, index) in references" :key="item.url" class="is-reference"><img :src="item.url" :alt="item.file.name" /><button :aria-label="`移除参考图 ${index + 1}`" @click="removeReference(index)">×</button></div></div></div>
              <p v-if="error" class="is-inline-error" role="alert">{{ error }}</p><p v-else-if="!keysLoading && !modelsLoading && (!availableModels.length || model?.disabledReason)" class="is-inline-hint">{{ mode === 'describe' ? '当前线路没有可用的视觉读图模型。' : currentLine?.allowImageGeneration === false ? '这个分组尚未开启图片生成权限。' : '当前线路没有可用的生图模型。' }}<button v-if="!studioMode" @click="connectionOpen = true">检查 API 密钥</button><template v-else>可点击下方「型号」切换其他分组线路。</template></p>
              <footer class="is-dock-footer"><div class="is-parameters"><button class="is-chip is-model-chip" aria-label="选择线路与模型" aria-haspopup="dialog" :aria-expanded="panel === 'model'" @click="openPanel('model', $event)"><span>型号</span><strong>{{ keysLoading || modelsLoading ? '读取线路中…' : model ? `${currentLineLabel} · ${modelName(model)}${model.operation !== 'describe' && form.resolution ? ` ${form.resolution.toUpperCase()}` : ''}` : '选择线路与模型' }}</strong><Icon name="chevronDown" size="xs" /></button><template v-if="mode !== 'describe'"><button class="is-chip" aria-label="选择图片尺寸" aria-haspopup="dialog" :aria-expanded="panel === 'size'" @click="openPanel('size', $event)"><span>尺寸</span><strong>{{ sizeChipLabel }}</strong><Icon name="chevronDown" size="xs" /></button><button class="is-chip" aria-label="选择导出格式" aria-haspopup="listbox" :aria-expanded="panel === 'format'" title="OpenAI 请求原生格式；其他线路下载时在本机转换，不额外调用模型" @click="openPanel('format', $event)"><span>格式</span><strong>{{ form.output_format.toUpperCase() }}</strong><Icon name="chevronDown" size="xs" /></button><button v-if="model?.family === 'openai-image'" class="is-chip" aria-label="选择背景类型" aria-haspopup="listbox" :aria-expanded="panel === 'background'" title="透明背景支持 PNG / WebP 输出" @click="openPanel('background', $event)"><span>背景</span><strong>{{ form.background === 'transparent' ? '透明' : '自动' }}</strong><Icon name="chevronDown" size="xs" /></button><label v-if="mode !== 'batch'" class="is-count"><span>数量</span><input v-model.number="form.n" aria-label="生成数量" type="number" min="1" :max="model?.maxCount || 1" /></label></template></div><div class="is-submit-tools"><div class="is-price" :title="priceHint"><span>{{ priceLabel }}</span><strong>{{ totalLabel }}</strong></div><button v-if="mode !== 'batch'" class="is-attachment" :aria-label="`上传参考图，最多 ${referenceLimit} 张`" :title="uploadHint" @click="chooseUpload()"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="m8 13 7-7a3 3 0 0 1 4 4L9 20a5 5 0 0 1-7-7L13 2a2 2 0 0 1 3 3L5 16a1 1 0 0 0 2 2l9-9" /></svg></button><button class="is-submit" :disabled="!canSubmit" :aria-label="mode === 'describe' ? '开始读图' : mode === 'batch' ? '提交批量任务' : '生成图片'" :title="mode === 'edit' && !references.length ? '请先添加参考图' : '提交前确认费用与参数 · Ctrl/⌘ + Enter'" @click="requestConfirmation"><Icon :name="submitting ? 'refresh' : 'arrowUp'" size="sm" :class="{ 'is-spin': submitting }" /></button></div></footer>
            </div>
          </div>
        </div>
      </section>
      <input ref="fileInput" class="is-hidden-input" type="file" accept="image/png,image/jpeg,image/webp" :multiple="referenceLimit > 1" @change="handleUpload" />
    </div>

    <ImageStudioPopover v-if="panel" :key="panel" :anchor="panelAnchor" :label="panel === 'model' ? '线路与型号' : panel === 'size' ? '图片尺寸与比例' : panel === 'background' ? '背景类型' : '导出格式'" :width="panel === 'model' ? 660 : panel === 'size' ? 430 : 160" :role="panel === 'format' || panel === 'background' ? 'listbox' : 'dialog'" @close="closePanel">
      <div v-if="panel === 'model'" class="is-model-picker"><div class="is-line-list" role="tablist" aria-label="Kitty 线路"><button v-for="line in lines" :key="line.id" role="tab" :aria-selected="line.id === browseLineInfo?.id" @click="browseLine(line.id)"><strong>{{ line.name }}</strong><small>{{ linePriceLabel(line.groupId) }}</small><span v-if="line.description" class="is-line-desc">{{ line.description }}</span><small v-if="line.automatic">多分组自动路由</small></button><button v-if="!studioMode && selectedKey === 'manual'" role="tab" aria-selected="true"><strong>手动密钥</strong><span>当前页面有效</span></button><button v-if="!studioMode" class="is-line-settings" @click="closePanel(); connectionOpen = true"><Icon name="key" size="xs" />管理调用密钥</button></div><div class="is-model-list" aria-label="可用型号"><div v-if="browseLoading" class="is-picker-empty">正在读取这条线路的模型…</div><div v-else-if="browseError" class="is-picker-empty">{{ browseError }}</div><div v-else-if="!browsableModels.length" class="is-picker-empty">这条线路没有{{ mode === 'describe' ? '视觉读图' : '已适配的生图' }}模型。<br />可切换左侧线路，或检查后台分组权限。</div><section v-for="item in browsableModels" :key="item.id" class="is-model-group"><h3>{{ modelName(item) }}</h3><span class="is-model-id">{{ item.id }}</span><div role="listbox" :aria-label="`${modelName(item)} 档位`"><button v-for="variant in modelVariants(item)" :key="variant.key" role="option" :aria-selected="variantSelected(item, variant)" @click="selectVariant(item, variant)"><div><strong>{{ variant.label }}</strong><span>{{ variantDescription(item, variant) }}</span></div><div class="is-variant-price"><span>{{ variantPriceLabel(item, variant) }}</span><Icon v-if="variantSelected(item, variant)" name="check" size="sm" /></div></button></div></section><div class="is-picker-note"><p>价格是每张图的实际扣费。超分适合快速出稿，原生适合要细节的成品。</p><p>每条线路单独出图，不会自动换线路；没成功的话，点作品上的「换线路重试」就行。</p></div></div></div>
      <div v-else-if="panel === 'size'" class="is-size-picker"><p>{{ sizePickerHint }}</p><h3>比例</h3><div class="is-ratio-grid" role="radiogroup" aria-label="画面比例"><button v-for="item in sizeChoices" :key="item.value" role="radio" :aria-checked="(model?.sizes.length ? form.size : form.aspect_ratio) === item.value" @click="selectSize(item.value)"><span class="is-ratio-visual"><i :style="ratioStyle(item.ratio)" /></span><strong>{{ item.ratio }}</strong><small v-if="item.pixels">{{ item.pixels }}</small></button></div><p v-if="!model" class="is-picker-note">请先选择一个可用模型。</p></div>
      <div v-else-if="panel === 'background'" class="is-background-picker"><button v-for="option in backgroundChoices" :key="option.value" role="option" :aria-selected="form.background === option.value" @click="selectBackground(option.value)"><span>{{ option.label }}</span><Icon v-if="form.background === option.value" name="check" size="xs" /></button></div>
      <div v-else class="is-format-picker"><button v-for="format in formats" :key="format" role="option" :aria-selected="form.output_format === format" @click="selectFormat(format)"><span>{{ format.toUpperCase() }}</span><Icon v-if="form.output_format === format" name="check" size="xs" /></button></div>
    </ImageStudioPopover>

    <BaseDialog :show="connectionOpen" title="API 密钥与调用线路" @close="connectionOpen = false"><div class="is-dialog-stack"><p>创作栏里直接选择线路与模型；这里仅用于指定调用密钥。只会调用你自己的 Kitty 后台。</p><label>已有 API 密钥<Select v-model="selectedKey" :options="keyOptions" :loading="keysLoading" aria-label="调用密钥" /></label><template v-if="selectedKey === 'manual'"><input v-model="manualSecret" class="is-secret-input" type="password" autocomplete="off" aria-label="手动输入 API 密钥" placeholder="粘贴已有密钥，仅留在本页内存" /><button class="is-outline" :disabled="!manualSecret.trim() || modelsLoading" @click="loadCatalog">读取模型</button></template><p v-if="error" class="is-inline-error" role="alert">{{ error }}</p><p>没有可用密钥时，可到 <router-link to="/keys">API 密钥管理</router-link>检查；本页不会自动创建密钥或更改分组权限。</p><p class="is-fineprint">模型目录来自真实授权。多分组密钥由服务器自动路由，不伪装成固定线路。</p></div><template #footer><button class="is-outline" :disabled="keysLoading || modelsLoading" @click="refreshCatalog">刷新密钥和模型</button><button class="is-solid" @click="connectionOpen = false">完成</button></template></BaseDialog>
    <BaseDialog :show="confirmOpen" :title="mode === 'describe' ? '确认图片转提示词' : '确认提交生图任务'" @close="confirmOpen = false"><div class="is-dialog-stack"><p>此操作会请求真实模型并按后台配置计费。</p><dl class="is-confirm-grid"><dt>调用线路</dt><dd>{{ currentLineLabel }} · {{ studioMode ? (currentLine?.name || '创作台分组') : (selectedKeyInfo?.name || '手动密钥') }}</dd><dt>模型</dt><dd>{{ model?.id }}</dd><dt>任务</dt><dd>{{ workloadLabel }}</dd><template v-if="mode !== 'describe'"><dt>规格</dt><dd>{{ model?.sizes.length ? form.size : `${form.resolution} · ${form.aspect_ratio}` }} · {{ form.output_format.toUpperCase() }}</dd></template><dt>费用</dt><dd>{{ totalLabel }}<small>{{ priceHint }}</small></dd></dl><ul v-if="mode === 'batch'" class="is-batch-summary"><li v-for="(row, index) in batchRows.filter(row => row.prompt.trim())" :key="row.id">任务 {{ index + 1 }} · {{ row.n }} 张 · {{ row.references.length }} 张参考图<p>{{ row.prompt }}</p></li></ul><p class="is-fineprint">参考图仅在你确认后发送。遇到网络中断或结果不明不会自动重发，请先核对使用记录。停止等待不等于取消或退款。</p></div><template #footer><button class="is-outline" @click="confirmOpen = false">返回修改</button><button class="is-solid" :disabled="submitting || !canSubmit" @click="submit">{{ mode === 'describe' ? '确认读图' : '确认生成' }}</button></template></BaseDialog>
    <BaseDialog :show="!!preview" :title="preview?.operation === 'describe' ? '图片转提示词' : '图片预览'" width="extra-wide" @close="preview = null"><div v-if="preview" class="is-preview"><template v-if="preview.outputText"><p class="is-output-text">{{ preview.outputText }}</p><button class="is-outline" @click="copyDescription(preview.outputText)"><Icon name="copy" size="sm" />复制提示词</button><button class="is-solid" @click="reuseJob(preview); preview = null">用这段提示词生图</button></template><div v-for="(output, index) in preview.outputs" v-else :key="output" class="is-preview-image"><div v-if="assetRetentionInfo(assetForIndex(preview, index))" class="is-preview-retention"><span class="is-retention-badge" :data-state="retentionState(assetRetentionInfo(assetForIndex(preview, index))!)">{{ assetRetentionInfo(assetForIndex(preview, index))!.label }}</span></div><img :src="safeMediaURL(output)" :alt="preview.prompt" referrerpolicy="no-referrer" /><button class="is-outline" :disabled="downloading" @click="downloadImage(output, index)"><Icon name="download" size="sm" />{{ downloading ? '处理中…' : `下载 ${String(preview.params.output_format || 'png').toUpperCase()}` }}</button><button v-if="canExtendAsset(assetForIndex(preview, index))" class="is-outline is-extend-outline" :disabled="extendingAssetId === assetForIndex(preview, index)?.id" @click="openExtendDialog(preview, assetForIndex(preview, index)!)">续期 +1天 (${{ assetPriceText(assetForIndex(preview, index)!) }})</button><button class="is-outline" :disabled="referencing" @click="useOutputAsReference(output)">{{ referencing ? '加载中…' : '作为参考图' }}</button><a :href="safeMediaURL(output)" target="_blank" rel="noopener noreferrer" referrerpolicy="no-referrer">打开原图 ↗</a></div><p v-if="downloadError" class="is-inline-error" role="alert">{{ downloadError }}</p></div></BaseDialog>
    <BaseDialog :show="!!extendTarget" title="续期保存图片 (+1天)" @close="closeExtendDialog"><div v-if="extendTarget" class="is-dialog-stack"><p>确认后将从账户余额扣除续期费用，并将该张图片的暂存有效期延长 24 小时。</p><dl class="is-confirm-grid"><dt>模型</dt><dd>{{ modelName(extendTarget.job.model) }}</dd><dt>提示词</dt><dd class="is-extend-prompt">{{ extendTarget.job.prompt || '（无提示词）' }}</dd><dt>当前到期</dt><dd>{{ formatDateTime(extendTarget.asset.expires_at) }}</dd><dt>续期后</dt><dd>{{ formatDateTime(addDaysIso(extendTarget.asset.expires_at, 1)) }}（+24小时）</dd><dt>续期费用</dt><dd>${{ assetPriceText(extendTarget.asset) }}</dd><dt>当前余额</dt><dd>${{ currentBalanceText }}</dd></dl><p v-if="extendError" class="is-inline-error" role="alert">{{ extendError }}</p></div><template #footer><button class="is-outline" :disabled="!!extendingAssetId" @click="closeExtendDialog">取消</button><button class="is-solid" :disabled="!!extendingAssetId" @click="confirmExtend">{{ extendingAssetId ? '处理中…' : '确认续期并扣费' }}</button></template></BaseDialog>
    <BaseDialog :show="!!forgetTarget" title="移除本机任务记录" @close="forgetTarget = null"><p>移除后将同时清理本浏览器记录及对应的服务端暂存图片，不取消进行中的上游任务，也不会退款。</p><template #footer><button class="is-outline" @click="forgetTarget = null">保留记录</button><button class="is-solid" @click="forgetJob(forgetTarget!); forgetTarget = null">移除记录</button></template></BaseDialog>
    <BaseDialog :show="helpOpen" title="图片创作说明" @close="helpOpen = false"><div class="is-dialog-stack"><h3>四种模式</h3><p>生成图像用文字生图；图像编辑至少需要一张参考图；批量生成的每一行独立设置提示词、数量和参考图，共用模型与规格；图生文字使用本站真实可用的视觉模型，不冒充 Midjourney。</p><h3>线路、规格与费用</h3><p>线路由你已有密钥的分组组成，模型来自该密钥的授权目录。生图受后台“允许图片生成”权限控制。关闭权限的型号会明确标注、禁止提交；没有接口适配的型号不列入，也不虚构运行统计。</p><p>明确的按张价格才汇总显示费用；Token 计费、动态分时价格或没有明确报价时显示“以实际用量结算”，不冒充固定价格。批量为前台逐项提交，不套用离线 Batch API 的折扣。</p><h3>暂存、刷新恢复与续期</h3><p>图片默认服务端暂存 {{ imageRetentionHours }} 小时，刷新页面不丢失，过期自动删除；支持单张续期保存（+${{ imageExtendPriceText }}/天，从账户余额扣除）。任务记录与收藏保存在当前浏览器，重要作品仍建议及时下载到本地。</p><h3>格式与参考图</h3><p>{{ uploadHint }}。OpenAI 请求使用所选输出格式；其他线路按返回原图展示，下载时在本机转换为所选 PNG、JPEG 或 WebP，不额外调用模型。</p></div></BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch, onScopeDispose } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import ImageStudioPopover from '@/features/media-workbench/ImageStudioPopover.vue'
import { useMediaWorkbench } from '@/features/media-workbench/useMediaWorkbench'
import { useAuthStore } from '@/stores/auth'
import type { StudioMediaAsset } from '@/api/studioMedia'
import { formatRetentionRemaining, normalizeModels, readableError, safeMediaURL, statusLabel, type MediaJob, type MediaModel, type RetentionDisplay } from '@/features/media-workbench/workbench'
import { aspectForSize, imagePriceEntries, mediaMoney, modelName, modelVariants, pixelDimensionsForRatio, plazaResponseFromCatalog, ratioStyle, resolveStudioUnitPrice, studioLines, studioLinesFromCatalog, unitPrice, type StudioVariant } from '@/features/media-workbench/imageStudio'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import '@/features/media-workbench/image-studio.css'
const authStore = useAuthStore()
const vm = useMediaWorkbench(ref('image'))
const { ownerId, studioMode, catalogGroups, userBalance, mediaConfig, extendingAssetId, keys, selectedKey, selectedKeyInfo, manualSecret, models, modelId, model, keysLoading, modelsLoading, error, storageWarning, expanded, submitting, confirmOpen, mode, prompt, form, references, batchRows, addBatchRow, removeBatchRow, addBatchReferences, removeBatchReference, jobs, search, filter, favoritesOnly, visibleJobs, activeCount, canSubmit, preview, previewLoading, loadKeys, loadCatalog, syncServerMedia, extendRetention, inspectLine, chooseLineModel, addReferences, removeReference, requestConfirmation, submit, resumeJob, pauseJob, openPreview, reuseJob, forgetJob, isPolling, toggleFavorite } = vm
const imageModes = [{ value: 'generate', label: '生成图像' }, { value: 'edit', label: '图像编辑' }, { value: 'batch', label: '批量生成' }, { value: 'describe', label: '图生文字' }] as const
const formats = ['png', 'jpeg', 'webp']
const backgroundChoices = [{ value: 'auto', label: '自动背景' }, { value: 'transparent', label: '透明背景' }] as const
const filters = [{ value: 'all', label: '全部' }, { value: 'active', label: '进行中 / 待核对' }, { value: 'completed', label: '已完成' }, { value: 'failed', label: '未成功' }]
const lines = computed(() => studioMode.value ? studioLinesFromCatalog(catalogGroups.value, 'image', mode.value === 'describe') : studioLines(keys.value))
const currentLine = computed(() => lines.value.find(line => line.id === selectedKey.value || (line.groupId && line.groupId === selectedKeyInfo.value?.group_id)))
const currentLineLabel = computed(() => currentLine.value ? (currentLine.value.name || `线路${lines.value.indexOf(currentLine.value) + 1}`) : selectedKey.value === 'manual' ? '手动密钥' : '未配置线路')
const availableModels = computed(() => models.value.filter(item => mode.value === 'describe' ? item.operation === 'describe' : item.operation !== 'describe'))
const keyOptions = computed(() => [...keys.value.map(key => ({ value: String(key.id), label: `${key.name}${key.group?.name ? ` · ${key.group.name}` : ''}` })), { value: 'manual', label: '手动输入已有密钥（仅当前页面）' }])
const sizeChoices = computed(() => model.value?.sizes.length
  ? model.value.sizes.map(value => ({ value, ratio: aspectForSize(value), pixels: value }))
  : (model.value?.ratios || []).map(value => ({ value, ratio: value, pixels: pixelDimensionsForRatio(value, form.resolution || '1K', model.value?.family) })))
const sizeChipLabel = computed(() => {
  if (!model.value) return form.size
  if (model.value.sizes.length) return form.size
  const px = pixelDimensionsForRatio(form.aspect_ratio, form.resolution || '1K', model.value.family)
  return px || form.aspect_ratio
})
const sizePickerHint = computed(() => {
  if (model.value?.sizes.length) return '选择这个模型支持的图片尺寸。'
  const res = (form.resolution || '1K').toUpperCase()
  const px = pixelDimensionsForRatio(form.aspect_ratio, res, model.value?.family)
  return px ? `这个模型按 ${res} 出图（${px}），只需要选比例。` : `这个模型按 ${res} 出图，只需要选择比例；实际像素由上游返回。`
})
const connectionOpen = ref(false), helpOpen = ref(false), forgetTarget = ref<MediaJob | null>(null)
const extendTarget = ref<{ job: MediaJob; asset: StudioMediaAsset } | null>(null), extendError = ref('')
const nowMs = ref(Date.now())
const retentionTimer = setInterval(() => { nowMs.value = Date.now() }, 30_000)
const imageRetentionHours = computed(() => mediaConfig.imageRetentionHours || 2)
const imageExtendPriceText = computed(() => (mediaConfig.imageExtendPricePerDay || 0.01).toFixed(2))
const currentBalanceText = computed(() => {
  const raw = studioMode.value ? userBalance.value : ((authStore.user as { balance?: number } | null)?.balance ?? userBalance.value)
  return Number.isFinite(raw) ? raw.toFixed(2) : '0.00'
})
const panel = ref<'' | 'model' | 'size' | 'format' | 'background'>(''), panelAnchor = ref<HTMLElement | null>(null)
const browseKey = ref(''), browseModels = ref<MediaModel[]>([]), browseLoading = ref(false), browseError = ref('')
let browseVersion = 0
const browsableModels = computed(() => browseModels.value.filter(item => mode.value === 'describe' ? item.operation === 'describe' : item.operation !== 'describe'))
const browseLineInfo = computed(() => lines.value.find(line => line.id === browseKey.value || (line.groupId && line.groupId === keys.value.find(key => String(key.id) === browseKey.value)?.group_id)))
watch(ownerId, () => { browseVersion++; panel.value = ''; browseModels.value = []; browseKey.value = ''; connectionOpen.value = false })
const fileInput = ref<HTMLInputElement | null>(null), promptInput = ref<HTMLTextAreaElement | null>(null)
const uploadTarget = ref(''), downloadError = ref(''), downloading = ref(false), referencing = ref(false)
const catalog = ref<ModelPlazaResponse | null>(null)
const catalogPlaza = computed(() => studioMode.value ? plazaResponseFromCatalog(catalogGroups.value) : null)
const entries = computed(() => {
  const fromCatalog = imagePriceEntries(catalogPlaza.value)
  return fromCatalog.length ? fromCatalog : imagePriceEntries(catalog.value)
})
let priceController: AbortController | undefined
watch(ownerId, async owner => {
  priceController?.abort(); catalog.value = null
  if (!owner) return
  const controller = new AbortController(); priceController = controller
  try { const value = await getModelPlaza({ signal: controller.signal }); if (!controller.signal.aborted && owner === ownerId.value) catalog.value = value } catch { /* Missing public pricing is not a free generation quote. */ }
}, { immediate: true })
onScopeDispose(() => { priceController?.abort(); clearInterval(retentionTimer) })
watch([ownerId, selectedKey, modelId], () => { confirmOpen.value = false })
watch([lines, mode], () => {
  if (!studioMode.value || !lines.value.length) return
  if (!lines.value.some(line => line.id === selectedKey.value)) {
    selectedKey.value = lines.value[0]!.id
  }
})
watch([connectionOpen, helpOpen, confirmOpen, preview, extendTarget], values => { if (values.some(Boolean)) panel.value = '' })
const chosenUnitPrice = computed(() => mode.value === 'describe' || model.value?.disabledReason ? null : resolveStudioUnitPrice(entries.value, currentLine.value?.group, 'image', modelId.value, form.resolution || '1K'))
const imageQuantity = computed(() => mode.value === 'batch' ? batchRows.value.filter(row => row.prompt.trim()).reduce((total, row) => total + (Number.isInteger(row.n) && row.n > 0 ? row.n : 0), 0) : mode.value === 'describe' ? 1 : form.n)
const validQuantity = computed(() => Number.isInteger(imageQuantity.value) && imageQuantity.value > 0 && imageQuantity.value <= 48)
const priceLabel = computed(() => model.value?.disabledReason ? '分组尚未启用生图' : mode.value === 'describe' ? '视觉模型 · 按用量计费' : chosenUnitPrice.value == null ? '按后台配置计费' : `${mediaMoney(chosenUnitPrice.value)} / 张`)
const totalLabel = computed(() => model.value?.disabledReason ? '暂不可提交' : chosenUnitPrice.value != null && validQuantity.value ? `本次约 ${mediaMoney(chosenUnitPrice.value * imageQuantity.value)}` : '以实际用量结算')
const priceHint = computed(() => chosenUnitPrice.value == null ? '没有明确的固定单价或存在动态/Token计费；请以后台使用记录的实际扣费为准。' : '按当前模型广场的标准时段按张单价估算，实际扣费以服务器记录为准。')
const workloadLabel = computed(() => mode.value === 'describe' ? '1 张图片 → 1 份描述' : mode.value === 'batch' ? `${batchRows.value.filter(row => row.prompt.trim()).length} 个独立任务 · 共 ${imageQuantity.value} 张` : `1 个任务 · ${form.n} 张${references.value.length ? ` · ${references.value.length} 张参考图` : ''}`)
const referenceLimit = computed(() => mode.value === 'describe' ? 1 : model.value?.maxReferences || 5)
const uploadHint = computed(() => `支持 PNG / JPG / WebP；单张不超过 20 MB，总计不超过 50 MB；当前模式最多 ${referenceLimit.value} 张。参考图在确认提交前仅留在本机`)
function linePriceLabel(groupId: number | null) {
  if (!groupId || mode.value === 'describe') return '按模型实际用量结算'
  const line = lines.value.find(item => item.groupId === groupId)
  if (line?.allowImageGeneration === false) return '分组未启用生图'
  const groupEntries = entries.value.filter(item => item.group.id === groupId && !item.variableTimePrice && !item.pricingConflict && item.status === 'priced')
  const allowedModels = line?.group
    ? normalizeModels(line.group.models || [], 'image').filter(item => item.operation !== 'describe')
    : currentLine.value?.groupId === groupId
      ? availableModels.value.filter(item => !item.disabledReason && item.operation !== 'describe')
      : normalizeModels(groupEntries.map(item => ({ id: item.id })), 'image').filter(item => item.operation !== 'describe')
  const prices: number[] = []
  for (const m of allowedModels) {
    const tiers = m.resolutions.length ? m.resolutions : ['1K']
    for (const tier of tiers) {
      const p = unitPrice(entries.value, groupId, m.id, tier) ?? resolveStudioUnitPrice(entries.value, line?.group, 'image', m.id, tier)
      if (p != null) prices.push(p)
    }
  }
  return prices.length ? `${mediaMoney(Math.min(...prices))} / 张起` : '按模型实际用量结算'
}
function selectFormat(format: string) {
  form.output_format = format
  if (format === 'jpeg' && form.background === 'transparent') form.background = 'auto'
  closePanel()
}
function selectBackground(value: 'auto' | 'transparent') {
  form.background = value
  if (value === 'transparent' && form.output_format === 'jpeg') form.output_format = 'png'
  closePanel()
}
function variantSelected(item: MediaModel, variant: StudioVariant) { return browseKey.value === selectedKey.value && modelId.value === item.id && (item.operation === 'describe' || form[variant.field] === variant.value) }
function variantDescription(item: MediaModel, variant: StudioVariant) { return item.disabledReason ? item.disabledReason : item.operation === 'describe' ? '识别画面并生成可复用的图片提示词' : variant.field === 'resolution' ? `原生 ${variant.value.toUpperCase()} · 选择画面比例后提交` : '使用模型原生尺寸与画质参数，不进行额外超分' }
function variantPriceLabel(item: MediaModel, variant: StudioVariant) { return item.disabledReason ? '分组未启用' : item.operation === 'describe' ? '按用量计费' : (() => { const value = resolveStudioUnitPrice(entries.value, browseLineInfo.value?.group, 'image', item.id, variant.field === 'resolution' ? variant.value : '1K'); return value == null ? '以实际用量结算' : `${mediaMoney(value)} / 张` })() }
function selectVariant(item: MediaModel, variant: StudioVariant) { chooseLineModel(browseKey.value, item.id); if (item.operation !== 'describe') form[variant.field] = variant.value; closePanel() }
function selectSize(value: string) { if (model.value?.sizes.length) form.size = value; else form.aspect_ratio = value; closePanel() }
function openPanel(value: typeof panel.value, event: Event) { if (panel.value === value) { closePanel(); return }; browseVersion++; panelAnchor.value = event.currentTarget as HTMLElement; panel.value = value; if (value === 'model') { browseKey.value = selectedKey.value; browseModels.value = models.value; browseLoading.value = modelsLoading.value; browseError.value = ''; if (modelsLoading.value) void browseLine(selectedKey.value) } }
function closePanel() { browseVersion++; panel.value = ''; panelAnchor.value?.focus() }
async function browseLine(selection: string) {
  const requested = lines.value.find(line => line.id === selection)
  if (requested?.groupId && requested.groupId === selectedKeyInfo.value?.group_id && currentLine.value?.id === requested.id) selection = selectedKey.value
  const version = ++browseVersion
  browseKey.value = selection; browseModels.value = []; browseError.value = ''; browseLoading.value = true
  try { const result = selection === selectedKey.value && !modelsLoading.value ? models.value : await inspectLine(selection); if (version === browseVersion) browseModels.value = result }
  catch (cause) { if (version === browseVersion) browseError.value = readableError(cause) }
  finally { if (version === browseVersion) browseLoading.value = false }
}
async function setMode(value: typeof mode.value) { panel.value = ''; mode.value = value; expanded.value = true; if (value === 'batch' && !batchRows.value.length) addBatchRow(); await nextTick(); if (value === 'generate' || value === 'edit') promptInput.value?.focus() }
function chooseUpload(rowId = '') { uploadTarget.value = rowId; fileInput.value?.click() }
async function handleUpload(event: Event) {
  const input = event.target as HTMLInputElement; const files = Array.from(input.files || []); input.value = ''
  if (!files.length) return
  if (uploadTarget.value) addBatchReferences(uploadTarget.value, files)
  else if (mode.value === 'describe') { if (files.length !== 1) { error.value = '图生文字一次只读取一张图片。'; return }; references.value.forEach(item => URL.revokeObjectURL(item.url)); references.value = []; addReferences(files) }
  else addReferences(files)
}
async function refreshCatalog() { const before = selectedKey.value; await loadKeys(); if (before && before === selectedKey.value) await loadCatalog() }
function refreshArchive() {
  for (const job of jobs.value) {
    if (job.serverId && !isPolling(job) && job.status !== 'failed') void resumeJob(job)
  }
  void syncServerMedia()
  error.value = ''
}
function primaryAsset(job: MediaJob): StudioMediaAsset | null { return job.mediaAssets?.[0] || null }
function assetForIndex(job: MediaJob, index: number): StudioMediaAsset | null {
  const assets = job.mediaAssets || []
  if (!assets.length) return null
  const out = job.outputs[index] ? safeMediaURL(job.outputs[index]!) : ''
  if (out) {
    const matched = assets.find(a => safeMediaURL(a.url) === out)
    if (matched) return matched
  }
  return assets.length === job.outputs.length ? (assets[index] || null) : null
}
function assetPriceText(asset: StudioMediaAsset): string {
  const price = Number(asset.extend_price_per_day) > 0 ? Number(asset.extend_price_per_day) : (mediaConfig.imageExtendPricePerDay || 0.01)
  return price.toFixed(2)
}
function assetRetentionInfo(asset: StudioMediaAsset | null): RetentionDisplay | null {
  if (!asset?.expires_at) return null
  return formatRetentionRemaining(asset.expires_at, nowMs.value, asset.extended_days || 0)
}
function retentionInfo(job: MediaJob): RetentionDisplay | null {
  if (job.retentionExpired) return { expired: true, urgent: false, extended: false, label: '已过期自动清理' }
  if (!job.expiresAt) return null
  return formatRetentionRemaining(job.expiresAt, nowMs.value, job.extendedDays || 0)
}
function retentionState(info: RetentionDisplay): 'expired' | 'urgent' | 'extended' | 'normal' {
  if (info.expired) return 'expired'
  if (info.urgent) return 'urgent'
  if (info.extended) return 'extended'
  return 'normal'
}
function canExtendAsset(asset: StudioMediaAsset | null): boolean {
  if (!asset) return false
  const info = assetRetentionInfo(asset)
  return !info || !info.expired
}
function canExtendJob(job: MediaJob): boolean {
  if (job.status !== 'completed' || job.retentionExpired) return false
  const asset = primaryAsset(job)
  return canExtendAsset(asset)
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
function formatDate(value: number) { return new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }).format(value) }
async function copyDescription(text: string) { try { await navigator.clipboard.writeText(text) } catch { downloadError.value = '无法访问剪贴板，请选中文本手动复制。' } }
async function retryOnAnotherLine(job: MediaJob) {
  reuseJob(job)
  expanded.value = true
  const usable = lines.value.filter(line => line.allowImageGeneration !== false)
  const currentIdx = usable.findIndex(line => line.id === selectedKey.value)
  const alternate = usable.length > 1 ? usable[(currentIdx + 1) % usable.length] : null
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
async function useOutputAsReference(value: string) {
  if (referencing.value) return
  downloadError.value = ''; error.value = ''; referencing.value = true
  try {
    const source = safeMediaURL(value); if (!source) throw new Error('不支持的图片地址。')
    const response = await fetch(source, { credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error' })
    if (!response.ok) throw new Error('无法读取结果图片，可先下载后再手动上传。')
    const blob = await response.blob()
    const mime = blob.type.split(';', 1)[0]?.trim().toLowerCase() || ''
    const ext = mime === 'image/jpeg' ? 'jpg' : mime === 'image/webp' ? 'webp' : mime === 'image/png' ? 'png' : ''
    if (!ext) throw new Error('参考图仅支持 PNG、JPG、WebP，可先下载后再上传。')
    const file = new File([blob], `reference.${ext}`, { type: mime })
    preview.value = null; mode.value = 'edit'; expanded.value = true
    addReferences([file])
    await nextTick(); promptInput.value?.focus()
  } catch (cause) {
    const msg = readableError(cause)
    if (preview.value) downloadError.value = msg
    else error.value = msg
  } finally { referencing.value = false }
}
async function downloadImage(value: string, index: number) {
  if (downloading.value) return
  downloadError.value = ''; downloading.value = true
  let objectURL = ''
  try {
    const source = safeMediaURL(value); if (!source) throw new Error('不支持的图片地址。')
    const response = await fetch(source, { credentials: 'omit', referrerPolicy: 'no-referrer', redirect: 'error' })
    if (!response.ok) throw new Error('下载失败；可尝试打开原图后另存。')
    const blob = await response.blob(); if (!/^image\/(png|jpeg|webp|avif|gif)(?:;|$)/i.test(blob.type)) throw new Error('返回内容不是支持的图片文件。')
    objectURL = URL.createObjectURL(blob)
    const image = new Image(); image.src = objectURL; await image.decode()
    if (!image.naturalWidth || !image.naturalHeight || image.naturalWidth * image.naturalHeight > 80_000_000) throw new Error('图片尺寸过大，请打开原图后直接保存。')
    const canvas = document.createElement('canvas'); canvas.width = image.naturalWidth; canvas.height = image.naturalHeight
    const context = canvas.getContext('2d'); if (!context) throw new Error('当前浏览器无法转换图片格式。')
    const format = String(preview.value?.params.output_format || 'png'); if (!formats.includes(format)) throw new Error('不支持的导出格式。')
    if (format === 'jpeg') { context.fillStyle = '#fff'; context.fillRect(0, 0, canvas.width, canvas.height) }
    context.drawImage(image, 0, 0)
    const output = await new Promise<Blob>((resolve, reject) => canvas.toBlob(result => result ? resolve(result) : reject(new Error('图片格式转换失败。')), `image/${format}`, .95))
    if (output.type !== `image/${format}`) throw new Error('当前浏览器不支持所选导出格式，请改用 PNG。')
    const url = URL.createObjectURL(output), link = document.createElement('a'); link.href = url; link.download = `kitty-${index + 1}.${format === 'jpeg' ? 'jpg' : format}`; link.click(); setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (cause) { downloadError.value = readableError(cause) } finally { if (objectURL) URL.revokeObjectURL(objectURL); downloading.value = false }
}
</script>
