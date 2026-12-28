import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import { compileFunction } from 'node:vm'
import ts from 'typescript'

/** 按移动端单测约定加载实际 TypeScript 文件，注入需要的模块。 */
function loadModule(path, require) {
  const source = readFileSync(new URL(`../src/${path}.ts`, import.meta.url), 'utf8')
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  })
  const exports = {}
  compileFunction(outputText, ['exports', 'require'])(exports, require)
  return exports
}

const common = loadModule('rpc/manager/common/v1/common')
const ledger = loadModule('utils/ledger', () => common)
const { changeRate, periodRange, periods, trendPoints } = loadModule(
  'views/pages/ledger/statistics/period',
  () => ledger,
)

test('统计周期只提供月和年', () => {
  assert.deepEqual(periods, ['month', 'year'])
})

test('一月初跨年比较到上年十二月同日，趋势从当月一日开始', () => {
  const range = periodRange('month', '2026-01-01', '2026-01-01')
  assert.deepEqual(range, {
    start: '2026-01-01',
    end: '2026-01-01',
    fullEnd: '2026-01-31',
    previous: '2025-12-01',
    previousEnd: '2025-12-01',
    next: '2026-02-01',
  })
  const points = trendPoints('month', range, [{ date: '2026-01-01', expense: 3125, income: 0 }])
  assert.deepEqual(points, [{ key: '2026-01-01', label: '1', expense: 3125, income: 0 }])
})

test('当前月份比较到上月同日，历史月份使用完整自然月并兼容闰年', () => {
  const current = periodRange('month', '2026-12-01', '2026-12-26')
  assert.equal(current.end, '2026-12-26')
  assert.equal(current.previousEnd, '2026-11-26')
  assert.equal(trendPoints('month', current, []).at(-1).key, '2026-12-26')
  assert.equal(periodRange('month', '2024-03-30', '2024-03-30').previousEnd, '2024-02-29')
  const february = periodRange('month', '2024-02-10', '2026-12-26')
  assert.equal(february.previousEnd, '2024-01-31')
  assert.equal(february.end, '2024-02-29')
  assert.equal(trendPoints('month', february, []).length, 29)
})

test('单日只返回一侧收支时，另一侧按零计入每日和年度趋势', () => {
  const daily = [
    { date: '2026-12-01', expense: 10000 },
    { date: '2026-12-02', income: 20000 },
  ]
  const today = '2026-12-26'
  const days = trendPoints('month', periodRange('month', today, today), daily)
  assert.deepEqual(days[0], { key: '2026-12-01', label: '1', expense: 10000, income: 0 })
  assert.deepEqual(days[1], { key: '2026-12-02', label: '2', expense: 0, income: 20000 })
  const months = trendPoints('year', periodRange('year', today, today), daily)
  assert.deepEqual(months[11], { key: '2026-12', label: '12', expense: 10000, income: 20000 })
})

test('年度趋势按月累计，闰年同期月底不溢出到三月', () => {
  const range = periodRange('year', '2024-02-29', '2024-02-29')
  assert.equal(range.previousEnd, '2023-02-28')
  const points = trendPoints('year', range, [
    { date: '2024-02-01', expense: 11, income: 31 },
    { date: '2024-02-29', expense: 25, income: 9 },
  ])
  assert.equal(points.length, 2)
  assert.deepEqual(points[1], { key: '2024-02', label: '2', expense: 36, income: 40 })
  assert.equal(changeRate(11, 0), '—')
  assert.equal(changeRate(-50, -100), '+50.0%')
  assert.equal(changeRate(0, 100), '-100.0%')
})

test('统计不展示未来日期，同月内晚于今天的流水也不计入年度趋势', () => {
  const today = '2026-03-02'
  const month = periodRange('month', '2026-04-01', today)
  assert.equal(month.start, '2026-03-01')
  assert.equal(month.end, today)
  assert.equal(trendPoints('month', month, []).length, 2)
  const year = periodRange('year', '2027-01-01', today)
  assert.equal(year.start, '2026-01-01')
  assert.equal(year.end, today)
  const points = trendPoints('year', year, [
    { date: today, expense: 100 },
    { date: '2026-03-03', expense: 200 },
    { date: '2026-04-01', expense: 300 },
  ])
  assert.equal(points.length, 3)
  assert.equal(points.at(-1).expense, 100)
  assert.equal(trendPoints('month', periodRange('month', '2026-02-28', today), []).length, 28)
  assert.equal(trendPoints('year', periodRange('year', '2025-06-01', today), []).length, 12)
})

test('账单整月流水按游标获取，不丢失第 101 笔', async () => {
  const calls = []
  const transactions = loadModule('rpc/manager/app/v1/ledger_transaction')
  const service = {
    async ListTransactions(request) {
      calls.push(request.page_token)
      assert.equal(request.month, '2026-12')
      if (request.page_token === '100') return { items: [{ id: 101 }] }
      return {
        items: Array.from({ length: 100 }, (_, id) => ({ id: id + 1 })),
        next_page_token: '100',
      }
    },
  }
  const { listMonthlyTransactions } = loadModule('utils/ledger-data', (path) =>
    path.includes('/api/') ? { defLedgerTransactionService: service } : transactions,
  )
  const items = await listMonthlyTransactions('2026-12')
  assert.deepEqual(calls, ['', '100'])
  assert.equal(items.length, 101)
  assert.equal(items[100].id, 101)
})

test('家庭流水首批不可见时继续翻页，迁移查询仅请求指定个人类目', async () => {
  const { LedgerTransactionScope: scope } = loadModule('rpc/manager/app/v1/ledger_transaction')
  const requests = []
  const service = {
    async ListTransactions(request) {
      requests.push([request.scope, request.category_id, request.page_token])
      return request.page_token ? { items: [{ id: 101 }] } : { items: [], next_page_token: '100' }
    },
  }
  const { listMonthlyTransactions } = loadModule('utils/ledger-data', (path) =>
    path.includes('/api/')
      ? { defLedgerTransactionService: service }
      : loadModule('rpc/manager/app/v1/ledger_transaction'),
  )
  const family = scope.LEDGER_TRANSACTION_SCOPE_FAMILY
  const personal = scope.LEDGER_TRANSACTION_SCOPE_PERSONAL
  assert.deepEqual(await listMonthlyTransactions('2026-12', family), [{ id: 101 }])
  assert.deepEqual(await listMonthlyTransactions('2026-12', personal, 17), [{ id: 101 }])
  assert.deepEqual(requests, [
    [family, 0, ''],
    [family, 0, '100'],
    [personal, 17, ''],
    [personal, 17, '100'],
  ])
})

/** 使用宿主的 Vue 和可控的概览请求，模拟首次进入、刷新及切月。 */
function createLedger(today = '2026-12-26') {
  const requireHost = createRequire(
    new URL('../../../../apps/uni-app/package.json', import.meta.url),
  )
  const requests = []
  const { usePersonalLedger } = loadModule('composables/usePersonalLedger', (path) => {
    if (path === 'vue') return requireHost('vue')
    if (path.endsWith('/utils/auth')) return { hasValidToken: () => true }
    if (path === '../utils/ledger') return { localDateKey: () => today }
    if (path === '../utils/ledger-data') return { listMonthlyTransactions: async () => [] }
    if (path.includes('/rpc/')) return loadModule('rpc/manager/app/v1/ledger_overview')
    if (path.includes('/api/')) {
      return {
        defLedgerOverviewService: {
          GetOverview: () => new Promise((resolve, reject) => requests.push({ resolve, reject })),
        },
      }
    }
    return { t: (key) => key }
  })
  return { ...usePersonalLedger(), requests }
}

test('首帧显示骨架，已加载的空账本在同月刷新和刷新失败时保持可见', async () => {
  const page = createLedger()
  assert.equal(page.showSkeleton.value, true)
  const first = page.refresh()
  page.requests[0].resolve({ month: '2026-12', expense: 0 })
  await first
  assert.equal(page.showSkeleton.value, false)
  const refresh = page.refresh()
  assert.equal(page.showSkeleton.value, false)
  page.requests[1].reject(new Error('网络异常'))
  await refresh
  assert.equal(page.showSkeleton.value, false)
  assert.equal(page.overview.value.month, '2026-12')
  assert.equal(page.errorMessage.value, '网络异常')
})

test('账单拒绝同年和跨年的未来月份，仍能从历史月份返回当月', async () => {
  const page = createLedger('2026-03-01')
  const first = page.refresh()
  page.requests[0].resolve({ month: '2026-03', expense: 1234 })
  await first
  page.changeMonth('2026-04')
  page.changeMonth('2027-01')
  assert.equal(page.month.value, '2026-03')
  assert.equal(page.overview.value.expense, 1234)
  assert.equal(page.requests.length, 1)
  page.changeMonth('2026-02')
  page.changeMonth('2026-05')
  assert.equal(page.month.value, '2026-02')
  page.changeMonth('2026-03')
  assert.equal(page.month.value, '2026-03')
  assert.equal(page.requests.length, 3)
  page.requests[1].resolve({ month: '2026-02' })
  page.requests[2].resolve({ month: '2026-03' })
})

test('切月立即隐藏旧金额，过期请求不结束加载，失败后可重试', async () => {
  const page = createLedger()
  const first = page.refresh()
  page.requests[0].resolve({ month: '2026-12', expense: 1234 })
  await first
  const stale = page.refresh()
  page.changeMonth('2026-11')
  assert.equal(page.overview.value, undefined)
  page.requests[1].resolve({ month: '2026-12', expense: 3456 })
  await stale
  assert.equal(page.showSkeleton.value, true)
  assert.equal(page.overview.value, undefined)
  page.requests[2].reject(new Error('加载失败'))
  await new Promise((resolve) => setImmediate(resolve))
  assert.equal(page.showSkeleton.value, false)
  assert.equal(page.errorMessage.value, '加载失败')
  const retry = page.refresh()
  assert.equal(page.showSkeleton.value, true)
  page.requests[3].resolve({ month: '2026-11', expense: 100 })
  await retry
  assert.equal(page.showSkeleton.value, false)
  assert.equal(page.errorMessage.value, '')
  assert.equal(page.overview.value.month, '2026-11')
})
