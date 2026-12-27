<template>
  <div class="table-box">
    <ProTable row-key="id" :columns="columns" :request-api="requestTable" :search-col="{ xs: 1, sm: 2, md: 3, lg: 5, xl: 5 }" />

    <ProDrawer
      ref="detailDrawer"
      v-model="detailVisible"
      :title="t('manager.ledger.dialog.transaction_detail')"
      size="min(520px, 100vw)"
      append-to-body
      destroy-on-close
      @closed="detail = undefined"
    >
      <el-descriptions v-if="detail" border :column="1" :label-width="110">
        <el-descriptions-item :label="t('manager.ledger.field.transaction_id')">{{ detail.id }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.consumer')">{{ formatConsumer(detail) }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.direction')">{{ filterEnum(detail.direction, directionOptions) }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.category_name')">{{ detail.category_name }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.channel_name')">{{ detail.payment_channel_name || t('common.value.none') }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.amount')">
          {{ (detail.amount / 100).toLocaleString(getCurrentLocale(), { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }}
        </el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.transaction_date')">{{ formatTransactionDate(detail.created_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.updated_at')">{{ formatDateTime(detail.updated_at) }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.attachment_files')">
          <el-space v-if="attachments.length" wrap>
            <el-image
              v-for="(src, index) in attachments"
              :key="index"
              class="transaction-attachment"
              :src="src"
              :alt="t('manager.ledger.field.attachment_number', { number: index + 1 })"
              fit="cover"
              :preview-src-list="attachments"
              :initial-index="index"
              preview-teleported
            >
              <template #error>
                <el-link type="primary" :href="src" target="_blank" rel="noopener noreferrer">
                  {{ t('manager.ledger.field.attachment_number', { number: index + 1 }) }}
                </el-link>
              </template>
            </el-image>
          </el-space>
          <span v-else>{{ t('common.value.none') }}</span>
        </el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDrawer?.close()">{{ t('common.action.close') }}</el-button>
      </template>
    </ProDrawer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import dayjs from "dayjs";
import { getCurrentLocale, t } from "@liujitcn/kratos-admin-core";
import ProDrawer from "@liujitcn/kratos-admin-core/components/Dialog/ProDrawer.vue";
import ProTable from "@liujitcn/kratos-admin-core/components/ProTable";
import type { ColumnProps } from "@liujitcn/kratos-admin-core/components/ProTable/interface";
import { formatDateTime, formatSrc } from "@liujitcn/kratos-admin-core/format";
import { buildPageRequest } from "@liujitcn/kratos-admin-core/table";
import { filterEnum } from "@liujitcn/kratos-admin-core/utils";
import { defLedgerTransactionService } from "@manager/admin-module/api/manager/admin/v1/ledger_transaction";
import type { LedgerTransaction, PageLedgerTransactionRequest } from "@manager/admin-module/rpc/manager/admin/v1/ledger_transaction";
import { LedgerDirection } from "@manager/admin-module/rpc/manager/common/v1/common";

defineOptions({ name: "LedgerTransaction" });

const detailDrawer = ref<InstanceType<typeof ProDrawer>>();
const detailVisible = ref(false);
const detail = ref<LedgerTransaction>();
const attachments = computed(() => (detail.value?.attachment_paths ?? []).map(formatSrc).filter(Boolean));
const today = dayjs();

const directionOptions = computed(() => [
  { label: t("manager.ledger.direction.expense"), value: LedgerDirection.LEDGER_DIRECTION_EXPENSE },
  { label: t("manager.ledger.direction.income"), value: LedgerDirection.LEDGER_DIRECTION_INCOME }
]);
const columns = computed<ColumnProps[]>(() => [
  {
    prop: "user_name",
    label: t("manager.ledger.field.consumer"),
    minWidth: 140,
    search: { el: "input", order: 2, props: { placeholder: t("manager.ledger.placeholder.consumer"), maxlength: 50 } },
    render: scope => formatConsumer(scope.row as LedgerTransaction)
  },
  {
    prop: "direction",
    label: t("manager.ledger.field.direction"),
    minWidth: 100,
    enum: directionOptions.value,
    search: { el: "select", order: 3, enum: directionOptions.value }
  },
  { prop: "category_name", label: t("manager.ledger.field.category_name"), minWidth: 140 },
  { prop: "payment_channel_name", label: t("manager.ledger.field.channel_name"), minWidth: 140 },
  { prop: "amount", label: t("manager.ledger.field.amount"), cellType: "money", minWidth: 130, align: "right" },
  { prop: "attachment_paths", label: t("manager.ledger.field.attachments"), minWidth: 100, render: scope => String(scope.row.attachment_paths?.length ?? 0) },
  {
    prop: "created_at",
    label: t("manager.ledger.field.transaction_date"),
    minWidth: 130,
    render: scope => formatTransactionDate(scope.row.created_at),
    search: {
      el: "date-picker",
      order: 1,
      lg: { span: 2 },
      xl: { span: 2 },
      defaultValue: [today.startOf("month").format("YYYY-MM-DD"), today.endOf("month").format("YYYY-MM-DD")],
      props: {
        type: "daterange",
        editable: false,
        rangeSeparator: "~",
        startPlaceholder: t("common.placeholder.start_date"),
        endPlaceholder: t("common.placeholder.end_date"),
        valueFormat: "YYYY-MM-DD"
      }
    }
  },
  {
    prop: "operation",
    label: t("manager.ledger.field.operation"),
    cellType: "actions",
    fixed: "right",
    actions: [
      { label: t("common.action.detail"), type: "primary", link: true, icon: View, onClick: scope => openDetail(scope.row.id) }
    ]
  }
]);

/** 请求管理端交易分页列表。 */
async function requestTable(params: PageLedgerTransactionRequest) {
  const data = await defLedgerTransactionService.PageLedgerTransaction({
    ...buildPageRequest(params),
    month: params.month || "",
    created_at: params.created_at ?? [],
    user_name: params.user_name || "",
    direction: params.direction || LedgerDirection.LEDGER_DIRECTION_UNSPECIFIED,
    category_id: 0,
    payment_channel_id: 0,
    created_by: 0
  });
  return { data: { list: data.transactions ?? [], total: data.total } };
}

/** 按交易编号加载详情，仅展示最后一次打开的记录。 */
async function openDetail(id: number) {
  await detailDrawer.value?.open({
    load: () => defLedgerTransactionService.GetLedgerTransaction({ id }),
    commit: transaction => {
      detail.value = transaction;
    }
  });
}

/** 优先显示交易归属用户名，账号缺失时保留用户 ID。 */
function formatConsumer(transaction: LedgerTransaction) {
  if (transaction.user_name) return transaction.user_name;
  return transaction.created_by ? `ID: ${transaction.created_by}` : t("common.value.unknown");
}

/** 保留交易发生地的日期，避免转换为浏览器时区后跨日。 */
function formatTransactionDate(value: string) {
  return value?.slice(0, 10) || "-";
}
</script>

<style scoped lang="scss">
.transaction-attachment {
  width: 80px;
  height: 80px;
}
</style>
