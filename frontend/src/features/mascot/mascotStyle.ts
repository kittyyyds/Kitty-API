import { ref } from 'vue'
import type { KittyMascotVariant } from '@/components/common/KittyMascotSvg.vue'

export type KittyMascotStyle = 'editorial' | 'plush3d' | 'risograph' | 'pixel' | 'cute'

export type CanonicalMascotVariant =
  | 'coffee'
  | 'sleepy'
  | 'geek'
  | 'key'
  | 'owl'
  | 'radar'
  | 'voucher'
  | 'wallet'
  | 'crown'
  | 'portrait'
  | 'chat'

export interface MascotStyleMeta {
  id: KittyMascotStyle
  name: string
  enName: string
  tag: string
  description: string
  swatches: [string, string, string]
}

export const MASCOT_STYLE_OPTIONS: readonly MascotStyleMeta[] = [
  {
    id: 'editorial',
    name: '纸墨钢笔风',
    enName: 'Editorial Ink',
    tag: '推荐 · 杂志感',
    description: '纽约客 / Notion 风格单色钢笔素描 + 陶土红点睛，原生适配亮暗纸墨主题',
    swatches: ['#1f1e1a', '#c85420', '#f6f4ec'],
  },
  {
    id: 'plush3d',
    name: '3D 软陶盲盒风',
    enName: 'Soft Clay 3D',
    tag: '立体 · 萌系',
    description: '无黑边多层柔光径向渐变、环境遮蔽与镜面高光，呈现潮玩软陶立体质感',
    swatches: ['#f6dfc4', '#e08b53', '#80a884'],
  },
  {
    id: 'risograph',
    name: '孔版几何插画风',
    enName: 'Risograph',
    tag: '设计感 · 现代',
    description: '包豪斯几何剪影 + 复古孔版错位叠印与网点肌理，辨识度极高的现代设计风',
    swatches: ['#1e262e', '#d9532f', '#ebb038'],
  },
  {
    id: 'pixel',
    name: '16-bit 像素宠物风',
    enName: 'Cozy Pixel',
    tag: '极客 · 复古',
    description: '24×24 精致像素矩阵与三阶明暗着色，自带开发者中转站的复古掌机趣味',
    swatches: ['#332722', '#e89652', '#638c73'],
  },
  {
    id: 'cute',
    name: '圆润贴纸风（上版）',
    enName: 'Cute Sticker',
    tag: '对照参考',
    description: '上一版统一重绘的粗线圆润小猫贴纸风，保留用于同屏横向对比',
    swatches: ['#2b2520', '#f2c394', '#cfe0ce'],
  },
] as const

export const CANONICAL_MASCOT_SCENES: readonly { id: CanonicalMascotVariant; label: string; usage: string }[] = [
  { id: 'coffee', label: '咖啡馆长', usage: '首页 / 欢迎卡 / 登录' },
  { id: 'sleepy', label: '蜷睡小猫', usage: '侧边栏底部 / 空状态' },
  { id: 'key', label: '密钥守卫', usage: 'API Keys 管理' },
  { id: 'owl', label: '数据学者', usage: '用量统计 / 报表' },
  { id: 'radar', label: '运维雷达', usage: '拨测 / 状态监控' },
  { id: 'voucher', label: '礼券探头', usage: '兑换码 / 福利' },
  { id: 'wallet', label: '金币钱包', usage: '充值 / 订单 / 余额' },
  { id: 'crown', label: '皇冠会员', usage: '套餐 / 订阅 / VIP' },
  { id: 'portrait', label: '画框艺术', usage: '创作台 / 个人资料' },
  { id: 'chat', label: '气泡客服', usage: '工单 / 社群 / 公告' },
  { id: 'geek', label: '极客编码', usage: '教程 / 模型广场 / 开发' },
] as const

const STORAGE_KEY = 'kitty.mascot.style.v1'
const VALID_STYLES = new Set<string>(MASCOT_STYLE_OPTIONS.map(s => s.id))

export function normalizeMascotVariant(variant?: KittyMascotVariant): CanonicalMascotVariant {
  if (variant === 'analytics') return 'owl'
  if (variant === 'ops') return 'radar'
  if (
    variant === 'coffee' ||
    variant === 'sleepy' ||
    variant === 'geek' ||
    variant === 'key' ||
    variant === 'owl' ||
    variant === 'radar' ||
    variant === 'voucher' ||
    variant === 'wallet' ||
    variant === 'crown' ||
    variant === 'portrait' ||
    variant === 'chat'
  ) {
    return variant
  }
  return 'coffee'
}

function readInitialStyle(): KittyMascotStyle {
  if (typeof window === 'undefined') return 'editorial'
  try {
    const params = new URLSearchParams(window.location.search)
    const fromQuery = params.get('mascot_style') || params.get('mascot')
    if (fromQuery && VALID_STYLES.has(fromQuery)) {
      window.localStorage.setItem(STORAGE_KEY, fromQuery)
      return fromQuery as KittyMascotStyle
    }
    const stored = window.localStorage.getItem(STORAGE_KEY)
    if (stored && VALID_STYLES.has(stored)) {
      return stored as KittyMascotStyle
    }
  } catch {
    // Ignore storage restriction errors in sandboxed frames
  }
  return 'editorial'
}

export const activeMascotStyle = ref<KittyMascotStyle>(readInitialStyle())

export function setMascotStyle(style: KittyMascotStyle) {
  if (!VALID_STYLES.has(style)) return
  activeMascotStyle.value = style
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(STORAGE_KEY, style)
  } catch {
    // Ignore storage errors
  }
}

export function isMascotPreviewHost(): boolean {
  if (typeof window === 'undefined') return false
  const host = window.location.hostname.toLowerCase()
  if (host === 'test.kittyapi.xyz' || host === 'localhost' || host === '127.0.0.1') {
    return true
  }
  try {
    const params = new URLSearchParams(window.location.search)
    return params.get('mascot_picker') === '1'
  } catch {
    return false
  }
}
