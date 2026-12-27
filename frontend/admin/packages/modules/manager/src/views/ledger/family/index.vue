<template>
  <div class="table-box">
    <ProTable row-key="id" :columns="columns" :request-api="requestTable" />

    <ProDrawer
      ref="detailDrawer"
      v-model="detailVisible"
      :title="t('manager.ledger.dialog.family_detail')"
      size="min(520px, 100vw)"
      destroy-on-close
      @closed="detail = undefined"
    >
      <el-descriptions v-if="detail" border :column="1" :label-width="110">
        <el-descriptions-item :label="t('manager.ledger.field.family_name')">{{ detail.name }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.creator_id')">{{ detail.created_by }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.member_count')">{{ detail.member_count }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.status')">{{
          filterEnum(detail.status, statusOptions)
        }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.created_at')">{{
          formatDateTime(detail.created_at)
        }}</el-descriptions-item>
        <el-descriptions-item :label="t('manager.ledger.field.updated_at')">{{
          formatDateTime(detail.updated_at)
        }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDrawer?.close()">{{ t("common.action.close") }}</el-button>
      </template>
    </ProDrawer>

    <ProDrawer
      v-if="selectedFamily"
      v-model="membersVisible"
      :title="t('manager.ledger.dialog.family_members', { name: selectedFamily.name })"
      size="min(1000px, calc(100vw - 32px))"
      destroy-on-close
    >
      <FamilyMemberTable :key="selectedFamily.id" :family-id="selectedFamily.id" />
    </ProDrawer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { t } from "@liujitcn/kratos-admin-core";
import { useAuthButtons } from "@liujitcn/kratos-admin-core/auth";
import ProDrawer from "@liujitcn/kratos-admin-core/components/Dialog/ProDrawer.vue";
import ProTable from "@liujitcn/kratos-admin-core/components/ProTable";
import type { ColumnProps } from "@liujitcn/kratos-admin-core/components/ProTable/interface";
import { formatDateTime } from "@liujitcn/kratos-admin-core/format";
import { filterEnum } from "@liujitcn/kratos-admin-core/utils";
import { buildPageRequest } from "@liujitcn/kratos-admin-core/table";
import { defLedgerFamilyService } from "@manager/admin-module/api/manager/admin/v1/ledger_family";
import type { LedgerFamily, PageLedgerFamilyRequest } from "@manager/admin-module/rpc/manager/admin/v1/ledger_family";
import { LedgerFamilyStatus } from "@manager/admin-module/rpc/manager/common/v1/common";
import FamilyMemberTable from "./components/FamilyMemberTable.vue";

defineOptions({ name: "LedgerFamily" });

const { BUTTONS } = useAuthButtons();
const detailDrawer = ref<InstanceType<typeof ProDrawer>>();
const detailVisible = ref(false);
const detail = ref<LedgerFamily>();
const selectedFamily = ref<LedgerFamily>();
const membersVisible = ref(false);

const statusOptions = computed(() => [
  { label: t("manager.ledger.family_status.active"), value: LedgerFamilyStatus.LEDGER_FAMILY_STATUS_ACTIVE },
  { label: t("manager.ledger.family_status.archived"), value: LedgerFamilyStatus.LEDGER_FAMILY_STATUS_ARCHIVED }
]);
const columns = computed<ColumnProps[]>(() => [
  { prop: "name", label: t("manager.ledger.field.family_name"), minWidth: 160, search: { el: "input" } },
  { prop: "member_count", label: t("manager.ledger.field.member_count"), minWidth: 110 },
  {
    prop: "status",
    label: t("manager.ledger.field.status"),
    minWidth: 110,
    enum: statusOptions.value,
    search: { el: "select", enum: statusOptions.value }
  },
  { prop: "created_at", label: t("manager.ledger.field.created_at"), cellType: "datetime", minWidth: 180 },
  { prop: "updated_at", label: t("manager.ledger.field.updated_at"), cellType: "datetime", minWidth: 180 },
  {
    prop: "operation",
    label: t("manager.ledger.field.operation"),
    cellType: "actions",
    fixed: "right",
    width: 200,
    actions: [
      { label: t("common.action.detail"), type: "primary", link: true, icon: View, onClick: scope => openDetail(scope.row.id) },
      {
        label: t("manager.ledger.action.view_members"),
        type: "primary",
        link: true,
        icon: User,
        hidden: () => !BUTTONS.value["ledger:family:members"],
        onClick: scope => {
          selectedFamily.value = scope.row as LedgerFamily;
          membersVisible.value = true;
        }
      }
    ]
  }
]);

/** 请求管理端家庭分页列表。 */
async function requestTable(params: PageLedgerFamilyRequest) {
  const data = await defLedgerFamilyService.PageLedgerFamily({
    ...buildPageRequest(params),
    name: params.name || "",
    status: params.status || LedgerFamilyStatus.LEDGER_FAMILY_STATUS_UNSPECIFIED,
    created_by: 0
  });
  return { data: { list: data.families ?? [], total: data.total } };
}

/** 打开家庭详情，成员列表仍由独立按钮授权。 */
async function openDetail(id: number) {
  await detailDrawer.value?.open({
    load: () => defLedgerFamilyService.GetLedgerFamily({ id }),
    commit: family => {
      detail.value = family;
    }
  });
}
</script>
