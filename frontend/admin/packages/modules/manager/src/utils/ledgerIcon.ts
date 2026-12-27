import * as Icons from "@element-plus/icons-vue";
import { t } from "@liujitcn/kratos-admin-core";
import type { ProFormField } from "@liujitcn/kratos-admin-core/components/ProForm/interface";
import { IconType, LedgerDirection } from "@manager/admin-module/rpc/manager/common/v1/common";
import type { LedgerCategory } from "@manager/admin-module/rpc/manager/admin/v1/ledger_category";

/** 类目和支付渠道共用的图标信息，只有类目有收支方向；系统种子数据按编号识别图标。 */
export type LedgerIconItem = Pick<LedgerCategory, "id" | "name" | "icon_type" | "icon"> & { direction?: LedgerDirection };

/** 两端可选的账本图标键，历史 Element Plus 名称仅用于展示。 */
export const ledgerIcons = {
  food: Icons.Food,
  bus: Icons.Van,
  bag: Icons.ShoppingBag,
  homecat: Icons.House,
  fun: Icons.Headset,
  gift: Icons.Present,
  calendar: Icons.Calendar,
  receipt: Icons.Tickets,
  wallet: Icons.Wallet,
  bonus: Icons.Coin,
  work: Icons.Suitcase,
  other: Icons.MoreFilled,
  chat: Icons.ChatDotRound,
  cash: Icons.Money,
  card: Icons.CreditCard
};

/** 系统种子类目、渠道与内置图标的对应关系，与初始化脚本的固定编号保持一致；名称可被管理员修改，不能用名称匹配。 */
const categoryIconsById: Record<number, keyof typeof ledgerIcons> = {
  20001: "food",
  20002: "bus",
  20003: "bag",
  20004: "homecat",
  20005: "receipt",
  20006: "receipt",
  20007: "receipt",
  20008: "receipt",
  20009: "fun",
  20010: "homecat",
  20011: "gift",
  20012: "other",
  20013: "wallet",
  20014: "bonus",
  20015: "wallet",
  20016: "work",
  20017: "receipt",
  20018: "other"
};

const channelIconsById: Record<number, keyof typeof ledgerIcons> = {
  21001: "chat",
  21002: "wallet",
  21003: "cash",
  21004: "fun",
  21005: "bag",
  21006: "food",
  21007: "card"
};

const categoryIcons = new Map<string, keyof typeof ledgerIcons>([
  ["餐饮", "food"],
  ["交通", "bus"],
  ["购物", "bag"],
  ["居住", "homecat"],
  ["居家", "homecat"],
  ["水电燃气", "receipt"],
  ["通讯", "receipt"],
  ["医疗", "receipt"],
  ["教育", "receipt"],
  ["学习", "receipt"],
  ["娱乐", "fun"],
  ["旅行", "homecat"],
  ["人情", "gift"],
  ["送礼", "gift"],
  ["其他支出", "other"],
  ["工资", "wallet"],
  ["奖金", "bonus"],
  ["投资收益", "wallet"],
  ["兼职收入", "work"],
  ["报销", "receipt"],
  ["其他收入", "other"],
  ["其他", "other"]
]);
const channelIcons = new Map<string, keyof typeof ledgerIcons>([
  ["微信", "chat"],
  ["支付宝", "wallet"],
  ["现金", "cash"],
  ["抖音", "fun"],
  ["京东", "bag"],
  ["美团", "food"],
  ["云闪付", "card"]
]);

/** 列表和详情回填共用移动端的旧数据回退规则，系统数据先按固定编号匹配，不改写已有图标或图片路径。 */
export function resolveLedgerIcon(item: LedgerIconItem) {
  const icon = item.icon || "";
  if (item.icon_type === IconType.ICON_TYPE_IMAGE || (!item.icon_type && icon.includes("/"))) {
    return { icon_type: IconType.ICON_TYPE_IMAGE, icon };
  }
  const icon_type = IconType.ICON_TYPE_ICON;
  if (icon) return { icon_type, icon };
  const byId = item.direction === undefined ? channelIconsById[item.id] : categoryIconsById[item.id];
  if (byId) return { icon_type, icon: byId };
  if (item.direction === undefined) return { icon_type, icon: channelIcons.get(item.name) ?? "wallet" };
  const match = categoryIcons.get(item.name) ?? [...categoryIcons].find(([keyword]) => item.name.includes(keyword))?.[1];
  return { icon_type, icon: match ?? (item.direction === LedgerDirection.LEDGER_DIRECTION_INCOME ? "wallet" : "other") };
}

/** 仅从已知组件中解析图标，兼容旧选择器保存的组件名。 */
export function ledgerIconComponent(icon: string) {
  if (Object.hasOwn(ledgerIcons, icon)) return ledgerIcons[icon as keyof typeof ledgerIcons];
  const name = icon.replace(/^el-icon-/, "");
  return Object.hasOwn(Icons, name) ? Icons[name as keyof typeof Icons] : ledgerIcons.other;
}

/** 仅在用户切换类型时清值，详情回填和重置表单不触发 change。 */
export function ledgerIconFields(item: LedgerIconItem, clearIconValidation: () => void): ProFormField[] {
  return [
    {
      prop: "icon_type",
      label: t("manager.ledger.field.icon_type"),
      component: "radio-group",
      options: [
        { label: t("manager.ledger.icon_type.icon"), value: IconType.ICON_TYPE_ICON },
        { label: t("manager.ledger.icon_type.image"), value: IconType.ICON_TYPE_IMAGE }
      ],
      props: {
        onChange: () => {
          item.icon = "";
          clearIconValidation();
        }
      },
      rules: [{ required: true, message: t("manager.ledger.validation.icon_type"), trigger: "change" }]
    },
    {
      prop: "icon",
      label: t(
        item.icon_type === IconType.ICON_TYPE_IMAGE ? "manager.ledger.field.image_upload" : "manager.ledger.field.icon_select"
      ),
      component: "slot",
      slotName: "ledgerIcon",
      rules: [{ required: true, message: t("manager.ledger.validation.icon"), trigger: "change" }]
    }
  ];
}
