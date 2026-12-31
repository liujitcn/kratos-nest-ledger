import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import { compileFunction } from 'node:vm'
import { compileScript, parse } from '@vue/compiler-sfc'
import ts from 'typescript'

const requireHost = createRequire(new URL('../../../../apps/uni-app/package.json', import.meta.url))
const vue = requireHost('vue')
const core = '@liujitcn/kratos-uni-app-core'
const auth = core + '/utils/auth'
const navigation = core + '/utils/navigation'
const app = '@dcloudio/uni-app'

/** 在 Node 中执行账本页面和状态逻辑，替换平台和网络依赖。 */
function loadSource(path, modules, uni = {}, inlineTemplate = false) {
  const filename = new URL(path, import.meta.url).pathname
  const source = readFileSync(filename, 'utf8')
  const script = path.endsWith('.uvue')
    ? compileScript(parse(source, { filename }).descriptor, { id: path, inlineTemplate }).content
    : source
  const { outputText } = ts.transpileModule(script, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2022,
    },
  })
  const exports = {}
  compileFunction(outputText, ['exports', 'require', 'uni'])(
    exports,
    (name) => (name === 'vue' ? vue : modules[name]),
    uni,
  )
  return exports
}

/** 执行真实页面的 setup 并暴露供断言使用的状态。 */
function loadPage(path, modules, uni, props = {}) {
  return loadSource(path, modules, uni).default.setup(props, { expose() {} })
}

test('游客两种收支方向的类目和支付渠道与两套数据库的默认编号、名称和排序一致', () => {
  const messages = JSON.parse(readFileSync(new URL('../src/locales/zh-CN.json', import.meta.url)))
  const { createGuestCategories, createGuestChannels } = loadSource('../src/utils/ledger-guest.ts', {
    [core]: { t: (key) => messages[key] },
    '../rpc/manager/app/v1/ledger_category': {
      LedgerCategoryDirection: {
        LEDGER_CATEGORY_DIRECTION_EXPENSE: 1,
        LEDGER_CATEGORY_DIRECTION_INCOME: 2,
      },
    },
    '../rpc/manager/common/v1/common': {
      IconType: { ICON_TYPE_ICON: 1 },
      OwnerType: { OWNER_TYPE_SYSTEM: 1 },
      Status: { STATUS_ACTIVE: 1 },
    },
  })
  const categories = createGuestCategories().map(({ id, direction, name, sort_order }) => [
    id, direction, name, sort_order,
  ])
  const channels = createGuestChannels().map(({ id, name, sort_order }) => [id, name, sort_order])
  assert.equal(categories.length, 18)
  assert.equal(channels.length, 7)
  for (const database of ['mysql', 'postgres']) {
    const seed = readFileSync(
      new URL(`../../../../../../backend/migration/assets/v0.0.1/${database}/default_data.up.sql`, import.meta.url),
      'utf8',
    )
    const seededCategories = Array.from(
      seed.matchAll(/VALUES \((200\d\d), 1, 1, ([12]), '([^']+)', 1, '', (\d+), 1,/g),
      ([, id, direction, name, order]) => [Number(id), Number(direction), name, Number(order)],
    )
    const seededChannels = Array.from(
      seed.matchAll(/VALUES \((210\d\d), 1, 1, '([^']+)', 1, '[^']+', (\d+), 1,/g),
      ([, id, name, order]) => [Number(id), name, Number(order)],
    )
    assert.deepEqual(categories, seededCategories, database)
    assert.deepEqual(channels, seededChannels, database)
  }
})

test('微信游客打开首页直达空账单，显式路由和已登录首页仍走原守卫', () => {
  const urls = []
  let onLoad
  let signedIn = false
  const setup = loadSource(
    '../../../../apps/uni-app/pages/bootstrap/index.uvue',
    {
      [app]: { onLoad: (callback) => (onLoad = callback) },
      [core]: { resolveStaticView: () => 'pages/status/index' },
      [auth]: { hasValidToken: () => signedIn },
      [navigation]: { homeTabPage: '/pages/index/index' },
    },
    { reLaunch: ({ url }) => urls.push(url) },
  ).default.setup
  setup({}, { expose() {} })
  onLoad()
  onLoad({ route: 'app%2Fledger%2Ffamily' })
  signedIn = true
  onLoad()
  assert.deepEqual(urls, [
    '/pages/index/index',
    '/pages/status/index?state=BOOTSTRAP_LOADING&bootstrap=1&route=app%2Fledger%2Ffamily',
    '/pages/status/index?state=BOOTSTRAP_LOADING&bootstrap=1&route=app%2Fledger',
  ])
})

test('账单游客切换月份时金额始终为零，登录后才加载账单', async () => {
  let signedIn = false
  const requests = []
  const { usePersonalLedger } = loadSource('../src/composables/usePersonalLedger.ts', {
    [core]: { t: (key) => key },
    [auth]: { hasValidToken: () => signedIn },
    '../utils/ledger': { localDateKey: () => '2026-12-01' },
    '../rpc/manager/app/v1/ledger_overview': {
      LedgerOverviewScope: { LEDGER_OVERVIEW_SCOPE_PERSONAL: 1 },
    },
    '../api/manager/app/v1/ledger_overview': {
      defLedgerOverviewService: {
        GetOverview: ({ month }) => (requests.push(month), { expense: 1850 }),
      },
    },
    '../utils/ledger-data': {
      listMonthlyTransactions: () => [{ id: 1 }],
    },
  })
  const ledger = usePersonalLedger()
  await ledger.refresh()
  ledger.changeMonth('2026-11')
  const { month, expense, income, balance, budget, entries } = ledger.overview.value
  assert.deepEqual(
    { month, expense, income, balance, budget, entries },
    {
      month: '2026-11',
      expense: 0,
      income: 0,
      balance: 0,
      budget: 0,
      entries: [],
    },
  )
  assert.deepEqual(ledger.transactions.value, [])
  assert.deepEqual(requests, [])

  signedIn = true
  await ledger.refresh()
  assert.deepEqual(requests, ['2026-11'])
  assert.equal(ledger.overview.value.expense, 1850)

  signedIn = false
  await ledger.refresh()
  assert.equal(ledger.overview.value.expense, 0)
  assert.deepEqual(ledger.transactions.value, [])
})

test('游客可以直接打开家庭标签，底栏名称与试填登录流程保持不变', () => {
  const routes = {
    LEDGER_HOME: 'pages/index/index',
    LEDGER_STATISTICS: 'pages/ledger/statistics/index',
    LEDGER_ENTRY: 'pages/ledger/entry/index',
    LEDGER_FAMILY: 'pages/ledger/family/index',
    LEDGER_MINE: 'pages/ledger/mine/index',
  }
  const modals = []
  const logins = []
  const urls = []
  const messages = JSON.parse(readFileSync(new URL('../src/locales/zh-CN.json', import.meta.url)))
  const handoff = {}
  let onShow
  let signedIn = false
  const page = loadPage(
    '../src/views/pages/ledger/components/LedgerTabBar.uvue',
    {
      [app]: { onShow: (callback) => (onShow = callback) },
      [core]: {
        t: (key) => messages[key] ?? key,
        resolveStaticView: (view) => routes[view],
        resolveModuleIcon: String,
        useAppNavigation: () => ({
          tabBar: vue.ref([]),
          navigate: () => assert.fail('游客标签不走登录菜单守卫'),
        }),
      },
      [auth]: { hasValidToken: () => signedIn },
      [navigation]: { navigateToLogin: (url) => logins.push(url) },
      '../../../../utils/ledger-guest': { guestEntryHandoff: handoff },
    },
    {
      showModal: (options) => modals.push(options),
      redirectTo: ({ url }) => urls.push(url),
    },
    { viewKey: 'LEDGER_HOME' },
  )
  const open = (viewKey) => page.openTab(page.tabs.value.find((tab) => tab.viewKey === viewKey))
  const title = (viewKey) => page.tabs.value.find((tab) => tab.viewKey === viewKey).title
  assert.equal(title('LEDGER_STATISTICS'), '统计')
  assert.equal(title('LEDGER_FAMILY'), '家庭')
  open('LEDGER_HOME')
  open('LEDGER_MINE')
  open('LEDGER_STATISTICS')
  open('LEDGER_FAMILY')
  assert.deepEqual(urls, [
    '/pages/ledger/mine/index',
    '/pages/ledger/statistics/index',
    '/pages/ledger/family/index',
  ])
  open('LEDGER_ENTRY')
  assert.equal(page.entryVisible.value, true)
  assert.deepEqual(modals, [])

  const draft = {
    amount: 100,
    categoryId: 20001,
    paymentChannelId: 21002,
    date: '2026-11-30',
    direction: 1,
  }
  page.confirmEntryLogin(draft, 'save')
  assert.equal(modals[0].content, '登录后即可继续保存这笔账。')
  modals.shift().success({ confirm: false })
  assert.equal(handoff.draft, undefined)
  assert.deepEqual(logins, [])
  page.confirmEntryLogin(draft, 'attachment')
  assert.equal(modals[0].content, '登录后即可添加凭据。')
  modals.shift().success({ confirm: true })
  assert.deepEqual(logins, [routes.LEDGER_HOME])
  signedIn = true
  onShow()
  assert.deepEqual(page.entryDraft.value, draft)
  assert.equal(handoff.draft, undefined)
})

test('家庭创建和加入入口文案不随登录状态变化，游客需登录才能继续', async () => {
  const { renderToString } = requireHost('vue/server-renderer')
  const messages = JSON.parse(readFileSync(new URL('../src/locales/zh-CN.json', import.meta.url)))
  const path = '../src/views/pages/ledger/family/index.uvue'
  const modals = []
  let requests = 0
  let logins = 0
  let signedIn = false
  let onShow
  const modules = {
    [app]: {
      onShow: (callback) => {
        onShow = callback
        if (vue.getCurrentInstance()) vue.onServerPrefetch(async () => callback())
      },
      onHide: () => {},
    },
    [core]: { t: (key) => messages[key] ?? key },
    [core + '/stores']: { useThemeStore: () => ({}) },
    [auth]: { hasValidToken: () => signedIn },
    [navigation]: { navigateToLogin: () => logins++ },
    '../../../../utils/ledger': { localDateKey: () => '2026-12-01' },
    '../../../../rpc/manager/common/v1/common': {
      LedgerFamilyMemberRole: {},
    },
    '../../../../api/manager/app/v1/ledger_family': {
      defLedgerFamilyService: {
        GetFamily: () => {
          requests++
          return { family_id: 0 }
        },
      },
    },
    '../../../../components/LedgerIcon.uvue': { default: () => null },
    '../../../../components/LedgerPageFrame.uvue': {
      default: (_props, { slots }) => vue.h('main', slots.default?.()),
    },
  }
  const uni = {
    showModal: (options) => modals.push(options),
    scanCode: () => assert.fail('游客不得打开扫码相机'),
  }
  const component = loadSource(path, modules, uni, true).default
  const renderFamily = () => renderToString(
    vue.createSSRApp(component).component('uni-icons', () => null).component('picker', () => null),
  )
  const html = await renderFamily()
  assert.match(html, />创建家庭<\/button>/)
  assert.match(html, />加入家庭<\/button>/)
  assert.doesNotMatch(html, /<button[^>]*disabled/)

  const page = loadPage(path, modules, uni)
  onShow()
  assert.equal(page.loading.value, false)
  assert.deepEqual(modals, [])
  page.openCreateFamily()
  modals.shift().success({ confirm: false })
  page.scanFamily()
  assert.equal(modals[0].content, '登录后即可创建或加入家庭。')
  assert.equal(modals[0].confirmText, 'common.action.login')
  assert.equal(logins, 0)
  modals.shift().success({ confirm: true })
  assert.equal(logins, 1)
  assert.equal(page.sheet.value, '')
  assert.equal(requests, 0)

  signedIn = true
  await page.loadFamily()
  assert.equal(requests, 1)
  page.openCreateFamily()
  assert.equal(page.sheet.value, 'create')
  assert.deepEqual(modals, [])

  signedIn = false
  await page.loadFamily()
  assert.equal(page.sheet.value, '')
  assert.equal(page.family.value, undefined)
  assert.equal(requests, 1)

  signedIn = true
  const signedInHtml = await renderFamily()
  assert.match(signedInHtml, />创建家庭<\/button>/)
  assert.match(signedInHtml, />加入家庭<\/button>/)
})

test('统计游客切换周期和日期也不会请求个人统计', () => {
  let onShow
  const page = loadPage('../src/views/pages/ledger/statistics/index.uvue', {
    [app]: { onShow: (callback) => (onShow = callback) },
    [core]: { t: (key) => key },
    [auth]: { hasValidToken: () => false },
    '../../../../utils/ledger': { localDateKey: () => '2026-12-01' },
    './period': {
      periodRange: (_period, start) => ({ start, fullEnd: start }),
      trendPoints: () => [],
    },
    '../../../../api/manager/app/v1/ledger_statistics': {
      defLedgerStatisticsService: {
        GetStatistics: () => assert.fail('游客不得查询个人统计'),
      },
    },
  })
  onShow()
  page.changePeriod('year', '2026-11-01')
  assert.equal(page.guest.value, true)
  assert.equal(page.loading.value, false)
  assert.equal(page.stats.value, undefined)
  assert.equal(page.previous.value, undefined)
  assert.deepEqual(page.categories.value, [])
  assert.equal(page.maxValue.value, 0)
})

test('游客统计页面渲染零金额和空状态，跳过需要个人明细的区块', async () => {
  const { renderToString } = requireHost('vue/server-renderer')
  const ledger = loadSource('../src/utils/ledger.ts', {})
  const period = loadSource('../src/views/pages/ledger/statistics/period.ts', {
    '../../../../utils/ledger': ledger,
  })
  const shell = (_props, { slots }) => vue.h('main', slots.default?.())
  const stub = () => null
  const component = loadSource(
    '../src/views/pages/ledger/statistics/index.uvue',
    {
      [app]: { onShow: (callback) => callback() },
      [core]: { t: (key) => key },
      [auth]: { hasValidToken: () => false },
      '../../../../utils/ledger': ledger,
      '../../../../components/LedgerDatePicker.uvue': { default: stub },
      '../../../../components/LedgerIcon.uvue': { default: stub },
      '../../../../components/LedgerPageFrame.uvue': { default: shell },
      './period': period,
    },
    {},
    true,
  ).default
  const html = await renderToString(vue.createSSRApp(component))
  assert.equal(html.match(/>0\.00</g)?.length, 3)
  assert.match(html, /module\.ledger\.stats\.empty/)
  assert.doesNotMatch(html, /module\.ledger\.stats\.(?:channels|top)/)
})

test('游客的我的摘要展示内置数量和个人零值，点击摘要无请求', async () => {
  let onShow
  let signedIn = false
  let requests = 0
  let navigations = 0
  const ledger = loadSource('../src/utils/ledger.ts', {})
  const page = loadPage('../src/views/pages/ledger/mine/index.uvue', {
    [app]: { onShow: (callback) => (onShow = callback) },
    [core]: {
      useI18n: () => ({ t: (key, args) => (args ? { key, ...args } : key) }),
    },
    [core + '/stores']: {
      useThemeStore: () => ({}),
      useUserStore: () => ({ isAuthenticated: () => signedIn }),
    },
    '../../../../utils/ledger': ledger,
    '../../../../utils/ledger-navigation': {
      openLedgerSettings: () => navigations++,
    },
    '../../../../utils/ledger-data': {
      listLedgerCategories: () => (requests++, [{ owner_type: 1 }, { owner_type: 2 }]),
      listLedgerChannels: () => (requests++, []),
      getPersonalBudget: () => (requests++, { amount: 5100, daily_available: 150 }),
      listFixedRules: () => (requests++, [{ enabled: true }]),
    },
  })
  onShow()
  assert.deepEqual(
    page.entries.value.map(({ summary }) => summary),
    [
      { key: 'module.ledger.mine.categories_summary', system: 18, custom: 0 },
      { key: 'module.ledger.mine.channels_summary', system: 7, custom: 0 },
      {
        key: 'module.ledger.mine.budget_summary',
        total: '¥ 0.00',
        daily: '¥ 0.00',
      },
      { key: 'module.ledger.mine.fixed_summary', count: 0 },
    ],
  )
  page.entries.value.forEach(({ open }) => page.openSummary(open))
  assert.equal(requests, 0)
  assert.equal(navigations, 0)
  signedIn = true
  onShow()
  await new Promise(setImmediate)
  assert.equal(requests, 4)
  assert.equal(page.entries.value[2].summary.total, '¥ 51.00')
  signedIn = false
  onShow()
  assert.equal(page.entries.value[2].summary.total, '¥ 0.00')
})
