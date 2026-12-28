import { t } from '@liujitcn/kratos-uni-app-core'
import {
  LedgerCategoryDirection,
  type LedgerCategoryItem,
} from '../rpc/manager/app/v1/ledger_category'
import type { LedgerTransactionDirection } from '../rpc/manager/app/v1/ledger_transaction'
import { IconType, OwnerType, Status } from '../rpc/manager/common/v1/common'

/** 登录前后的表单仅在当前小程序进程内交接的草稿。 */
export interface LedgerEntryDraft {
  amount: number
  categoryId: number
  date: string
  direction: LedgerTransactionDirection
}

/** 登录回跳期间暂存草稿，返回原账本标签时取走。 */
export const guestEntryHandoff: { draft?: LedgerEntryDraft } = {}

/** 试填使用部分内置类目，登录后校验服务端实际可用的类目。 */
export function createGuestCategories(): LedgerCategoryItem[] {
  const expense = LedgerCategoryDirection.LEDGER_CATEGORY_DIRECTION_EXPENSE
  const income = LedgerCategoryDirection.LEDGER_CATEGORY_DIRECTION_INCOME
  return [
    { id: 20001, direction: expense, name: t('module.ledger.icons.food') },
    { id: 20002, direction: expense, name: t('module.ledger.icons.bus') },
    { id: 20003, direction: expense, name: t('module.ledger.icons.bag') },
    { id: 20013, direction: income, name: t('module.ledger.guest.salary') },
    { id: 20014, direction: income, name: t('module.ledger.icons.bonus') },
  ].map((category, index) => ({
    ...category,
    owner_type: OwnerType.OWNER_TYPE_SYSTEM,
    icon_type: IconType.ICON_TYPE_ICON,
    icon: '',
    sort_order: index + 1,
    status: Status.STATUS_ACTIVE,
    editable: false,
  }))
}
