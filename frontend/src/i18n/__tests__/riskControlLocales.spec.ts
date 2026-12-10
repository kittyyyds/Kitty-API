import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import zh from '../locales/zh'

describe('risk control locale copy', () => {
  it('describes worker runtime as audit and pre-block record processing', () => {
    expect(zh.admin.riskControl.workerStatusHint).toContain('前置拦截记录任务')
    expect(zh.admin.riskControl.workerStatusHint).not.toContain('异步观察任务')
    expect(en.admin.riskControl.workerStatusHint).toContain('pre-block record tasks')
    expect(en.admin.riskControl.workerStatusHint).not.toContain('observation tasks')
  })

  it('keeps pre-block audit key summary aware of async worker load', () => {
    expect(zh.admin.riskControl.preBlockAPIKeyLoadSummary).toContain('worker：{workerActive} / {workerTotal}')
    expect(en.admin.riskControl.preBlockAPIKeyLoadSummary).toContain('worker: {workerActive} / {workerTotal}')
  })

  it('does not describe pre-block audit key polling as bypassing the worker pool', () => {
    expect(zh.admin.riskControl.preBlockAPIKeyLoadHint).toBe('同步前置拦截直接轮询可用审核 Key。')
    expect(zh.admin.riskControl.preBlockAPIKeyLoadHint).not.toContain('Worker 池')
    expect(en.admin.riskControl.preBlockAPIKeyLoadHint).not.toContain('worker pool')
  })
})

describe('risk control conversation evidence and global disabled banner locales', () => {
  it('provides complete zh/en copy for conversation evidence modal and global disabled banner', () => {
    expect(zh.admin.riskControl.evidence.modalTitle).toContain('证据')
    expect(en.admin.riskControl.evidence.modalTitle).toContain('Evidence')
    expect(zh.admin.riskControl.evidence.maskSensitive).toContain('脱敏')
    expect(en.admin.riskControl.evidence.maskSensitive).toContain('Mask')
    expect(zh.admin.riskControl.globalDisabledBanner.goSettings).toBeTruthy()
    expect(en.admin.riskControl.globalDisabledBanner.goSettings).toBeTruthy()
    expect(zh.admin.riskControl.action.imageSafety).toBeTruthy()
    expect(en.admin.riskControl.action.imageSafety).toBeTruthy()
    expect(zh.admin.riskDistill.center.tabs.moderation).toBe('内容审计')
    expect(en.admin.riskDistill.center.tabs.moderation).toBe('Content Moderation')
  })
})

describe('risk control and risk distill localized rule names', () => {
  it('provides localized Chinese rule names for all content moderation categories and risk distill layers', () => {
    const zhCategories = Object.values(zh.admin.riskControl.categories)
    const enCategories = Object.values(en.admin.riskControl.categories)
    expect(zhCategories).toHaveLength(17)
    expect(enCategories).toHaveLength(17)
    for (const label of zhCategories) {
      expect(label).toMatch(/[\u4e00-\u9fff]/)
    }
    expect(zh.admin.riskControl.categories.harassmentThreatening).toBe('威胁性骚扰')
    expect(zh.admin.riskControl.categories.sexualMinors).toBe('未成年人色情')
    expect(zh.admin.riskControl.categories.violence).toBe('暴力内容')
    expect(zh.admin.riskControl.categories.cyberPolicy).toBe('网络安全策略')
    expect(zh.admin.riskControl.action.hashBlock).toBe('哈希拦截')
    expect(zh.admin.riskControl.cyberPolicyExcludeBan).not.toContain('cyber_policy')

    const zhLayers = Object.values(zh.admin.riskDistill.layers.names)
    const enLayers = Object.values(en.admin.riskDistill.layers.names)
    expect(zhLayers).toHaveLength(11)
    expect(enLayers).toHaveLength(11)
    for (const label of zhLayers) {
      expect(label).toMatch(/[\u4e00-\u9fff]/)
      expect(label).not.toMatch(/^(distill|policy):/)
    }
    expect(zh.admin.riskDistill.layers.names.distillHardNeedle).toBe('防蒸馏 · 强特征短语')
    expect(zh.admin.riskDistill.layers.names.policyJailbreak).toBe('硬策略 · 越狱绕过')

    const zhRdCategories = Object.values(zh.admin.riskDistill.layers.categories)
    const enRdCategories = Object.values(en.admin.riskDistill.layers.categories)
    expect(zhRdCategories).toHaveLength(6)
    expect(enRdCategories).toHaveLength(6)
    for (const label of zhRdCategories) {
      expect(label).toMatch(/[\u4e00-\u9fff]/)
    }
  })
})
