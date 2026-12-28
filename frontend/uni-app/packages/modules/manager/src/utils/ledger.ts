import { IconType } from '../rpc/manager/common/v1/common'

/** 原型与账本页面共用图标路径。 */
export const LEDGER_ICON_PATHS: Record<string, string> = {
  home: '<path d="m3 10 9-7 9 7v10h-6v-7H9v7H3Z"/>',
  list: '<rect x="4" y="3" width="16" height="18" rx="3"/><path d="M8 8h8M8 12h8M8 16h5"/>',
  chart: '<path d="M4 20V10M10 20V4M16 20v-7M21 20H3"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21a8 7 0 0 1 16 0"/>',
  calendar: '<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M7 3v4m10-4v4M3 10h18"/>',
  repeat:
    '<path d="m17 2 4 4-4 4"/><path d="M3 11V9a3 3 0 0 1 3-3h15"/><path d="m7 22-4-4 4-4"/><path d="M21 13v2a3 3 0 0 1-3 3H3"/>',
  receipt: '<path d="M5 3h14v18l-3-2-4 2-4-2-3 2Z"/><path d="M8 8h8M8 12h8M8 16h5"/>',
  lock: '<rect x="4" y="10" width="16" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/>',
  users:
    '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>',
  paperclip:
    '<path d="m21.4 11.6-8.9 8.9a6 6 0 0 1-8.5-8.5l9.2-9.2a4 4 0 0 1 5.7 5.7l-9.3 9.2a2 2 0 0 1-2.8-2.8l8.5-8.5"/>',
  left: '<path d="m15 5-7 7 7 7"/>',
  right: '<path d="m9 5 7 7-7 7"/>',
  settings:
    '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.6 1.6 0 0 0 .3 1.8 2 2 0 1 1-2.8 2.8 1.6 1.6 0 0 0-2.7 1.1 2 2 0 1 1-4 0 1.6 1.6 0 0 0-2.6-1.1 2 2 0 1 1-2.8-2.8A1.6 1.6 0 0 0 3 13.9a2 2 0 1 1 0-4 1.6 1.6 0 0 0 1.5-2.7 2 2 0 1 1 2.8-2.8A1.6 1.6 0 0 0 10 4.6a2 2 0 1 1 4 0 1.6 1.6 0 0 0 2.7.6 2 2 0 1 1 2.8 2.8 1.6 1.6 0 0 0-.1 2.6a2.2 2.2 0 1 1 0 4.4Z"/>',
  food: '<path d="M4 3v6c0 3 7 3 7 0V3M7.5 3v18M19 3c-3 1-4 5-4 11h4m0-11v18"/>',
  bus: '<rect x="5" y="3" width="14" height="16" rx="4"/><path d="M5 12h14M8 19l-2 2m10-2 2 2M9 7h6"/>',
  bag: '<path d="M5 8h14l2 13H3ZM9 10V6a3 3 0 1 1 6 0v4"/>',
  homecat: '<path d="m3 10 9-7 9 7v10h-6v-7H9v7H3Z"/>',
  fun: '<path d="M8 4v13m0-11 11-3v12"/><ellipse cx="5" cy="18" rx="3" ry="2.5"/><ellipse cx="16" cy="16" rx="3" ry="2.5"/>',
  gift: '<rect x="3" y="8" width="18" height="4" rx="1"/><path d="M5 12v9h14v-9M12 8v13m0-13C5 8 4 3 7 3c3 0 5 5 5 5Zm0 0c7 0 8-5 5-5-3 0-5 5-5 5Z"/>',
  other:
    '<circle cx="12" cy="12" r="9"/><path d="M7.5 12h.2m4.2 0h.2m4.2 0h.2" stroke-width="2.6"/>',
  chevron: '<path d="m9 5 7 7-7 7"/>',
  close: '<path d="m6 6 12 12M18 6 6 18"/>',
  check: '<path d="m5 12 4 4L19 6"/>',
  chat: '<path d="M21 11c0 4.4-4 8-9 8a10 10 0 0 1-4-.8L3 21l1.3-5.8A7.4 7.4 0 0 1 3 11c0-4.4 4-8 9-8s9 3.6 9 8Z"/><path d="M9 11h.1m5.8 0h.1" stroke-width="2.6"/>',
  wallet: '<rect x="3" y="6" width="18" height="14" rx="3"/><path d="M3 10h18M16 15h2"/>',
  cash: '<rect x="2" y="5" width="20" height="14" rx="2"/><circle cx="12" cy="12" r="3"/><path d="M5 12h.5m13 0h.5"/>',
  card: '<rect x="2" y="5" width="20" height="14" rx="3"/><path d="M6 10h3m5 0a4 4 0 0 1 0 4m3-6a8 8 0 0 1 0 8"/>',
  bonus: '<circle cx="12" cy="12" r="8"/><path d="M12 8v8M8.5 12h7"/>',
  work: '<rect x="4" y="7" width="16" height="12" rx="2"/><path d="M9 7V5h6v2M4 12h16"/>',
}

/** 管理端旧版 Element Plus 图标名与两端共用的账本图标键。 */
const LEDGER_ICON_KEYS = new Map([
  ['Food', 'food'],
  ['Van', 'bus'],
  ['ShoppingBag', 'bag'],
  ['House', 'homecat'],
  ['Headset', 'fun'],
  ['Present', 'gift'],
  ['Calendar', 'calendar'],
  ['Tickets', 'receipt'],
  ['Wallet', 'wallet'],
  ['Coin', 'bonus'],
  ['Suitcase', 'work'],
  ['MoreFilled', 'other'],
  ['ChatDotRound', 'chat'],
  ['Money', 'cash'],
  ['CreditCard', 'card'],
])

/** 类目与支付渠道共用的内置图标候选。 */
export const LEDGER_CATEGORY_ICON_OPTIONS = Array.from(LEDGER_ICON_KEYS.values(), (key) => ({
  key,
  label: `module.ledger.icons.${key}`,
}))

/** 系统种子数据的固定编号：居住类目与现金渠道，用作新账目和固定支出的默认选项；名称可被管理员修改，不能用名称匹配。 */
export const LEDGER_SYSTEM_CATEGORY_HOUSING_ID = 20004
export const LEDGER_SYSTEM_CHANNEL_CASH_ID = 21003

/** 类目、渠道和流水摘要中的图标展示信息；系统种子数据按编号识别图标。 */
export interface LedgerIconItem {
  id?: number
  name?: string
  direction?: number
  icon_type?: number
  icon?: string
}

/** 系统种子类目、渠道与内置图标的对应关系，与初始化脚本的固定编号保持一致。 */
const CATEGORY_ICON_BY_ID: Record<number, string> = {
  20001: 'food',
  20002: 'bus',
  20003: 'bag',
  20004: 'homecat',
  20005: 'receipt',
  20006: 'receipt',
  20007: 'receipt',
  20008: 'receipt',
  20009: 'fun',
  20010: 'homecat',
  20011: 'gift',
  20012: 'other',
  20013: 'wallet',
  20014: 'bonus',
  20015: 'wallet',
  20016: 'work',
  20017: 'receipt',
  20018: 'other',
}

const CHANNEL_ICON_BY_ID: Record<number, string> = {
  21001: 'chat',
  21002: 'wallet',
  21003: 'cash',
  21004: 'fun',
  21005: 'bag',
  21006: 'food',
  21007: 'card',
}

/** 游客无需联网即可展示的系统初始化数量。 */
export const LEDGER_SYSTEM_CATEGORY_COUNT = Object.keys(CATEGORY_ICON_BY_ID).length
export const LEDGER_SYSTEM_CHANNEL_COUNT = Object.keys(CHANNEL_ICON_BY_ID).length

const CATEGORY_ICON_BY_NAME: Record<string, string> = {
  餐饮: 'food',
  交通: 'bus',
  购物: 'bag',
  居住: 'homecat',
  居家: 'homecat',
  水电燃气: 'receipt',
  通讯: 'receipt',
  医疗: 'receipt',
  教育: 'receipt',
  学习: 'receipt',
  娱乐: 'fun',
  旅行: 'homecat',
  人情: 'gift',
  送礼: 'gift',
  其他支出: 'other',
  工资: 'wallet',
  奖金: 'bonus',
  投资收益: 'wallet',
  兼职收入: 'work',
  报销: 'receipt',
  其他收入: 'other',
  其他: 'other',
}

const CHANNEL_ICON_BY_NAME: Record<string, string> = {
  微信: 'chat',
  支付宝: 'wallet',
  现金: 'cash',
  抖音: 'fun',
  京东: 'bag',
  美团: 'food',
  云闪付: 'card',
}

/** 构建内联 SVG 图标地址。 */
export function ledgerIconSrc(name: string, color: string, strokeWidth = 1.8): string {
  const body = LEDGER_ICON_PATHS[name] || LEDGER_ICON_PATHS.other
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="${color}" stroke-width="${strokeWidth}" stroke-linecap="round" stroke-linejoin="round">${body}</svg>`
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}

/** 兼容管理端旧图标名及移动端已有的 SVG 键。 */
export function resolveLedgerIconKey(icon = ''): string {
  if (Object.prototype.hasOwnProperty.call(LEDGER_ICON_PATHS, icon)) return icon
  return LEDGER_ICON_KEYS.get(icon.replace(/^el-icon-/, '')) || ''
}

/** 流水与统计只返回图标值，缺少类型时仅识别上传路径或完整图片地址。 */
export function resolveLedgerImage({ icon_type, icon = '' }: LedgerIconItem): string {
  if (icon_type && icon_type !== IconType.ICON_TYPE_IMAGE) return ''
  if (/^https?:\/\//i.test(icon) || /^\/?data\//.test(icon)) return icon
  return icon_type === IconType.ICON_TYPE_IMAGE && /^\/?[\w-]+\//.test(icon) ? icon : ''
}

/** 内置图标缺失或自定义图片加载失败时，系统数据先按固定编号、再按名称和收支方向兜底。 */
export function resolveLedgerFallback(item: LedgerIconItem, channel: boolean): string {
  const key = resolveLedgerIconKey(item.icon)
  if (key && item.icon_type !== IconType.ICON_TYPE_IMAGE) return key
  if (item.id !== undefined) {
    const byId = channel ? CHANNEL_ICON_BY_ID[item.id] : CATEGORY_ICON_BY_ID[item.id]
    if (byId) return byId
  }
  const name = item.name || ''
  if (channel) return CHANNEL_ICON_BY_NAME[name] || 'wallet'
  if (CATEGORY_ICON_BY_NAME[name]) return CATEGORY_ICON_BY_NAME[name]
  for (const [keyword, icon] of Object.entries(CATEGORY_ICON_BY_NAME)) {
    if (name.includes(keyword)) return icon
  }
  return item.direction === 2 ? 'wallet' : 'other'
}

/** 编辑时回填旧数据缺少的类型或图标，保留已存的图标键和原始图片路径。 */
export function ledgerIconFormValue(item?: LedgerIconItem, channel = false) {
  const image = item && resolveLedgerImage(item)
  if (image || item?.icon_type === IconType.ICON_TYPE_IMAGE) {
    return { icon_type: IconType.ICON_TYPE_IMAGE, icon: image || '' }
  }
  return {
    icon_type: IconType.ICON_TYPE_ICON,
    icon: item?.icon || resolveLedgerFallback(item ?? {}, channel),
  }
}

/** 按元格式化分金额，保留千分位和两位小数。 */
export function formatFen(fen: number): string {
  const value = Number.isFinite(fen) ? Math.trunc(fen) : 0
  const sign = value < 0 ? '-' : ''
  const abs = Math.abs(value)
  const yuan = String(Math.floor(abs / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  const cents = String(abs % 100).padStart(2, '0')
  return `${sign}${yuan}.${cents}`
}

/** 截取接口日期为本地日期键。 */
export function dateKey(value: string): string {
  return (value || '').slice(0, 10)
}

/** 格式化本地日期键为 YYYY-MM-DD。 */
export function localDateKey(date = new Date()): string {
  const year = String(date.getFullYear())
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

/** 将金额字符串解析为整数分。 */
export function parseYuanToFen(value: string): number {
  const amount = Number(value)
  if (!Number.isFinite(amount) || amount <= 0) return 0
  return Math.round(amount * 100)
}

/** 构建统计环形图 SVG 地址。 */
export function buildRingImage(segments: Array<{ color: string; ratio: number }>): string {
  const radius = 42
  const circumference = 2 * Math.PI * radius
  let circles = `<circle cx="56" cy="56" r="${radius}" fill="none" stroke="#e8eef5" stroke-width="28"/>`
  let offset = 0
  for (const segment of segments) {
    if (segment.ratio <= 0) continue
    const length = Math.min(circumference - offset, circumference * segment.ratio)
    if (length <= 0) break
    circles += `<circle cx="56" cy="56" r="${radius}" fill="none" stroke="${segment.color}" stroke-width="28" stroke-dasharray="${length} ${Math.max(0, circumference - length)}" stroke-dashoffset="${-offset}" transform="rotate(-90 56 56)"/>`
    offset += length
    if (offset >= circumference) break
  }
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 112 112">${circles}</svg>`
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
}

/** uni-app 日期或列表选择器返回的选项。 */
export interface PickerChangeEvent {
  detail: {
    value: string | number
  }
}

/** 格式化带货币符号的账本金额。 */
export function money(fen: number): string {
  return `¥ ${formatFen(fen)}`
}

/** 按偏移切换年月，返回 YYYY-MM。 */
export function offsetLedgerMonth(month: string, offset: number): string {
  const current = new Date(`${month}-01T00:00:00`)
  current.setMonth(current.getMonth() + offset)
  return localDateKey(current).slice(0, 7)
}
