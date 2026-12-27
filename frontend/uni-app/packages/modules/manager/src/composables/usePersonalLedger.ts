import { t } from '@liujitcn/kratos-uni-app-core'
import { computed, ref } from 'vue'
import { defLedgerOverviewService } from '../api/manager/app/v1/ledger_overview'
import {
  LedgerOverviewScope,
  type GetLedgerOverviewResponse,
} from '../rpc/manager/app/v1/ledger_overview'
import type { LedgerTransactionListItem } from '../rpc/manager/app/v1/ledger_transaction'
import { localDateKey } from '../utils/ledger'
import { listMonthlyTransactions } from '../utils/ledger-data'

/** 账单页的月度概览、完整流水及编辑弹窗状态。 */
export function usePersonalLedger() {
  const today = ref(localDateKey())
  const month = ref(today.value.slice(0, 7))
  const overview = ref<GetLedgerOverviewResponse>()
  const transactions = ref<LedgerTransactionListItem[]>([])
  const errorMessage = ref('')
  const sheet = ref<'' | 'entry' | 'budget'>('')
  const selectedTransaction = ref<LedgerTransactionListItem>()
  const loading = ref(true)
  // 已成功读取的空账本也属于就绪状态，同月刷新不撤下已有内容。
  const showSkeleton = computed(() => loading.value && !overview.value)
  let requestSeq = 0

  /** 仅允许最近一次刷新写入月份数据和加载状态。 */
  async function refresh() {
    const seq = ++requestSeq
    loading.value = true
    today.value = localDateKey()
    errorMessage.value = ''
    try {
      const currentMonth = month.value
      const [summary, records] = await Promise.all([
        defLedgerOverviewService.GetOverview({
          scope: LedgerOverviewScope.LEDGER_OVERVIEW_SCOPE_PERSONAL,
          month: currentMonth,
        }),
        listMonthlyTransactions(currentMonth),
      ])
      if (seq !== requestSeq) return false
      overview.value = summary
      transactions.value = records
      return true
    } catch (error) {
      if (seq !== requestSeq) return false
      errorMessage.value =
        error instanceof Error ? error.message : t('module.ledger.bills.load_failed')
      return false
    } finally {
      if (seq === requestSeq) loading.value = false
    }
  }

  /** 切换个人账本月份，拒绝选择器或切月按钮传入的未来月份。 */
  function changeMonth(value: string) {
    if (value === month.value || value > localDateKey().slice(0, 7)) return
    month.value = value
    overview.value = undefined
    transactions.value = []
    void refresh()
  }

  /** 从账单流水打开编辑表单或只读详情。 */
  function openTransaction(item: LedgerTransactionListItem) {
    selectedTransaction.value = item
    sheet.value = 'entry'
  }

  /** 打开当前月份预算弹窗。 */
  function openBudget() {
    sheet.value = 'budget'
  }

  /** 关闭当前弹窗。 */
  function closeSheet() {
    sheet.value = ''
    selectedTransaction.value = undefined
  }

  /** 写入成功后关闭弹窗并刷新账本。 */
  function refreshAfterSave() {
    closeSheet()
    void refresh()
  }

  return {
    month,
    today,
    overview,
    transactions,
    showSkeleton,
    errorMessage,
    sheet,
    selectedTransaction,
    changeMonth,
    refresh,
    openTransaction,
    openBudget,
    closeSheet,
    refreshAfterSave,
  }
}
