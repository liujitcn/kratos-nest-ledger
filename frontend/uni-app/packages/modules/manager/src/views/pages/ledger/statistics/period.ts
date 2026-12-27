import type { LedgerStatisticsDaily } from '../../../../rpc/manager/app/v1/ledger_statistics'
import { localDateKey } from '../../../../utils/ledger'

/** 统计页按月、年顺序展示可选周期。 */
export const periods = ['month', 'year'] as const

/** 统计查询和趋势图共用的周期类型。 */
export type Period = (typeof periods)[number]

/** 按本地日历确定周期边界，当前周期只统计到今天。 */
export function periodRange(period: Period, anchor: string, today: string) {
  const [year, month] = (anchor > today ? today : anchor).split('-').map(Number)
  const boundary = (step: number) =>
    period === 'month' ? new Date(year, month - 1 + step, 1) : new Date(year + step, 0, 1)
  const start = boundary(0)
  const next = boundary(1)
  const last = new Date(next)
  last.setDate(last.getDate() - 1)
  const fullEnd = localDateKey(last)
  const end = fullEnd < today ? fullEnd : today
  const prevLast = new Date(start)
  prevLast.setDate(prevLast.getDate() - 1)
  // 当前周期比较到上月同日或上年同期，短月与闰日限至当月末。
  if (end < fullEnd) {
    const [y, m, d] = end.split('-').map(Number)
    if (period === 'year') prevLast.setFullYear(y - 1, m, 0)
    prevLast.setDate(Math.min(d, prevLast.getDate()))
  }
  return {
    start: localDateKey(start),
    end,
    fullEnd,
    previous: localDateKey(boundary(-1)),
    previousEnd: localDateKey(prevLast),
    next: localDateKey(next),
  }
}

/** 跨零结余按上期绝对值计算；基数为零时不虚构百分比。 */
export function changeRate(amount: number, previous: number) {
  if (previous === 0) return amount === 0 ? '0%' : '—'
  const rate = ((amount - previous) / Math.abs(previous)) * 100
  return `${rate > 0 ? '+' : ''}${rate.toFixed(1)}%`
}

/** 只补齐统计截止日以内的空白日期，年度趋势按自然月累计。 */
export function trendPoints(
  period: Period,
  range: ReturnType<typeof periodRange>,
  daily: LedgerStatisticsDaily[],
) {
  const [year, month, day] = range.end.split('-')
  const prefix = period === 'year' ? year : `${year}-${month}`
  const count = Number(period === 'year' ? month : day)
  const points = Array.from({ length: count }, (_, index) => {
    const label = String(index + 1)
    const key = `${prefix}-${label.padStart(2, '0')}`
    return { key, label, income: 0, expense: 0 }
  })
  const lookup = new Map(points.map((point) => [point.key, point]))
  for (const item of daily) {
    if (item.date > range.end) continue
    const point = lookup.get(period === 'year' ? item.date.slice(0, 7) : item.date)
    if (!point) continue
    // 单向流水的另一侧为零，接口序列化时可能省略该字段。
    point.income += item.income ?? 0
    point.expense += item.expense ?? 0
  }
  return points
}
