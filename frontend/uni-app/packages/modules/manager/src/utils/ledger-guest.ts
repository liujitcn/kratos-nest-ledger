import { t } from '@liujitcn/kratos-uni-app-core'
import {
  LedgerCategoryDirection,
  type LedgerCategoryItem,
} from '../rpc/manager/app/v1/ledger_category'
import type { LedgerPaymentChannelItem } from '../rpc/manager/app/v1/ledger_payment_channel'
import type { LedgerTransactionDirection } from '../rpc/manager/app/v1/ledger_transaction'
import { IconType, OwnerType, Status } from '../rpc/manager/common/v1/common'

/** 登录前后的表单仅在当前应用进程内交接的草稿。 */
export interface LedgerEntryDraft {
  amount: number
  categoryId: number
  paymentChannelId: number
  date: string
  direction: LedgerTransactionDirection
}

/** 需要登录才能继续的记账操作。 */
export type LedgerEntryLoginAction = 'save' | 'attachment'

/** 登录回跳期间暂存草稿，返回原账本标签时取走。 */
export const guestEntryHandoff: { draft?: LedgerEntryDraft } = {}

// 与 default_data.up.sql 的系统类目、渠道编号和排序一致。
const expenseCategories = [
  [20001, 'icons.food'],
  [20002, 'icons.bus'],
  [20003, 'icons.bag'],
  [20004, 'guest.housing'],
  [20005, 'guest.utilities'],
  [20006, 'guest.telecom'],
  [20007, 'guest.healthcare'],
  [20008, 'guest.education'],
  [20009, 'icons.fun'],
  [20010, 'guest.travel'],
  [20011, 'guest.social_gifts'],
  [20012, 'guest.other_expense'],
] as const

const incomeCategories = [
  [20013, 'guest.salary'],
  [20014, 'icons.bonus'],
  [20015, 'guest.investment'],
  [20016, 'guest.side_income'],
  [20017, 'guest.reimbursement'],
  [20018, 'guest.other_income'],
] as const

const channels = [
  [21001, 'guest.wechat_pay'],
  [21002, 'guest.alipay'],
  [21003, 'icons.cash'],
  [21004, 'guest.douyin'],
  [21005, 'guest.jd'],
  [21006, 'guest.meituan'],
  [21007, 'guest.unionpay'],
] as const

/** 试填使用完整的系统预置类目，登录后校验服务端实际可用的类目。 */
export function createGuestCategories(): LedgerCategoryItem[] {
  return [
    {
      direction: LedgerCategoryDirection.LEDGER_CATEGORY_DIRECTION_EXPENSE,
      items: expenseCategories,
    },
    { direction: LedgerCategoryDirection.LEDGER_CATEGORY_DIRECTION_INCOME, items: incomeCategories },
  ].flatMap(({ direction, items }) =>
    items.map(([id, label], index) => ({ ...createGuestOption(id, label, index + 1), direction })),
  )
}

/** 试填使用系统预置渠道，登录后以账号可用的渠道为准。 */
export function createGuestChannels(): LedgerPaymentChannelItem[] {
  return channels.map(([id, label], index) => createGuestOption(id, label, index + 1))
}

/** 游客选项使用固定编号匹配图标，不请求服务端或用户数据。 */
function createGuestOption(id: number, label: string, sortOrder: number) {
  return {
    id,
    name: t(`module.ledger.${label}`),
    owner_type: OwnerType.OWNER_TYPE_SYSTEM,
    icon_type: IconType.ICON_TYPE_ICON,
    icon: '',
    sort_order: sortOrder,
    status: Status.STATUS_ACTIVE,
    editable: false,
  }
}
