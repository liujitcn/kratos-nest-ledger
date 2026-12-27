import { defLedgerBudgetService } from '../api/manager/app/v1/ledger_budget'
import { defLedgerCategoryService } from '../api/manager/app/v1/ledger_category'
import { defLedgerFixedRuleService } from '../api/manager/app/v1/ledger_fixed_rule'
import { defLedgerPaymentChannelService } from '../api/manager/app/v1/ledger_payment_channel'
import { defLedgerTransactionService } from '../api/manager/app/v1/ledger_transaction'
import { LedgerBudgetScope } from '../rpc/manager/app/v1/ledger_budget'
import { LedgerCategoryDirection } from '../rpc/manager/app/v1/ledger_category'
import {
  LedgerTransactionDirection,
  LedgerTransactionScope,
  type LedgerTransactionListItem,
} from '../rpc/manager/app/v1/ledger_transaction'

/** 查询可用的记账类目。 */
export async function listLedgerCategories() {
  const result = await defLedgerCategoryService.ListCategories({
    direction: LedgerCategoryDirection.LEDGER_CATEGORY_DIRECTION_UNSPECIFIED,
  })
  return result.items ?? []
}

/** 查询可用的支付渠道。 */
export async function listLedgerChannels() {
  const result = await defLedgerPaymentChannelService.ListPaymentChannels({})
  return result.items ?? []
}

/** 按游标遍历整月流水。家庭可见范围按页过滤，空页也可能有下一页。 */
async function forEachTransactionPage(
  month: string,
  scope: LedgerTransactionScope,
  categoryId: number,
  consume: (items: LedgerTransactionListItem[]) => void,
) {
  let token = ''
  do {
    const page = await defLedgerTransactionService.ListTransactions({
      scope,
      month,
      start_date: '',
      end_date: '',
      direction: LedgerTransactionDirection.LEDGER_TRANSACTION_DIRECTION_UNSPECIFIED,
      category_id: categoryId,
      page_size: 100,
      page_token: token,
    })
    consume(page.items ?? [])
    token = page.next_page_token
  } while (token)
}

/** 读取指定账本的整月流水，可限定类目。 */
export async function listMonthlyTransactions(
  month: string,
  scope = LedgerTransactionScope.LEDGER_TRANSACTION_SCOPE_PERSONAL,
  categoryId = 0,
) {
  const records: LedgerTransactionListItem[] = []
  await forEachTransactionPage(month, scope, categoryId, (items) => records.push(...items))
  return records
}

/** 累计个人类目的月度笔数，不在列表页保留流水明细。 */
export async function countPersonalTransactionsByCategory(month: string) {
  const counts = new Map<number, number>()
  await forEachTransactionPage(
    month,
    LedgerTransactionScope.LEDGER_TRANSACTION_SCOPE_PERSONAL,
    0,
    (items) => {
      for (const item of items) {
        counts.set(item.category_id, (counts.get(item.category_id) ?? 0) + 1)
      }
    },
  )
  return counts
}

/** 查询指定月份的个人预算。 */
export function getPersonalBudget(month: string) {
  return defLedgerBudgetService.GetBudget({
    scope: LedgerBudgetScope.LEDGER_BUDGET_SCOPE_PERSONAL,
    month,
  })
}

/** 查询固定支出规则，包含暂停的规则。 */
export async function listFixedRules() {
  const result = await defLedgerFixedRuleService.ListRules({ include_disabled: true })
  return result.items ?? []
}
