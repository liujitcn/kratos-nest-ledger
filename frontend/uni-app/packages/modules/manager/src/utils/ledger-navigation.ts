import { navigateAppView, resolveStaticView } from '@liujitcn/kratos-uni-app-core'

/** 记账完成或取消时恢复原页及其筛选状态，直接打开记账页则回到账单。 */
export function returnFromEntry() {
  const home = () => navigateAppView('LEDGER_HOME')
  if (getCurrentPages().length <= 1) return home()
  uni.navigateBack({ fail: home })
}

/** 通过静态视图注册进入的账本管理子页。 */
export type LedgerSettingsView = 'LEDGER_CATEGORIES' | 'LEDGER_CHANNELS' | 'LEDGER_FIXED'

/** 保留管理页的导航栈，供我的和记账表单返回。 */
export function openLedgerSettings(view: LedgerSettingsView) {
  const route = resolveStaticView(view)
  if (!route) return
  const url = '/' + route
  uni.navigateTo({ url, fail: () => uni.redirectTo({ url }) })
}

/** 从账本管理子页返回，直接进入子页时退回我的页面。 */
export function goBackLedgerSettings() {
  // H5 直接打开子页时没有上一页，navigateBack 也不会触发 fail。
  if (getCurrentPages().length <= 1) return redirectToLedgerMine()
  uni.navigateBack({ fail: redirectToLedgerMine })
}

/** 没有可返回的页面时，替换当前页以免重复进入管理子页。 */
function redirectToLedgerMine() {
  const route = resolveStaticView('LEDGER_MINE')
  if (route) uni.redirectTo({ url: '/' + route })
}
