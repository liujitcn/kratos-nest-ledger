<template>
  <div class="table-box">
    <ProTable row-key="id" :columns="columns" :request-api="requestTable" />
  </div>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { t } from "@liujitcn/kratos-admin-core";
import ProTable from "@liujitcn/kratos-admin-core/components/ProTable";
import type { ColumnProps } from "@liujitcn/kratos-admin-core/components/ProTable/interface";
import { buildPageRequest } from "@liujitcn/kratos-admin-core/table";
import { defLedgerFamilyMemberService } from "@manager/admin-module/api/manager/admin/v1/ledger_family_member";
import type { PageLedgerFamilyMemberRequest } from "@manager/admin-module/rpc/manager/admin/v1/ledger_family_member";
import { LedgerFamilyMemberRole, LedgerFamilyMemberStatus } from "@manager/admin-module/rpc/manager/common/v1/common";

defineOptions({ name: "FamilyMemberTable" });

const props = defineProps<{ familyId: number }>();

const roleOptions = computed(() => [
  { label: t("manager.ledger.family_role.owner"), value: LedgerFamilyMemberRole.LEDGER_FAMILY_MEMBER_ROLE_OWNER },
  { label: t("manager.ledger.family_role.member"), value: LedgerFamilyMemberRole.LEDGER_FAMILY_MEMBER_ROLE_MEMBER }
]);
const statusOptions = computed(() => [
  { label: t("manager.ledger.member_status.active"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_ACTIVE },
  { label: t("manager.ledger.member_status.left"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_LEFT },
  { label: t("manager.ledger.member_status.revoked"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_REVOKED },
  { label: t("manager.ledger.member_status.pending"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_PENDING },
  { label: t("manager.ledger.member_status.rejected"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_REJECTED },
  { label: t("manager.ledger.member_status.withdrawn"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_WITHDRAWN },
  { label: t("manager.ledger.member_status.expired"), value: LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_EXPIRED }
]);
const columns = computed<ColumnProps[]>(() => [
  { prop: "user_name", label: t("manager.ledger.field.user_name"), minWidth: 150, showOverflowTooltip: true, render: scope => scope.row.user_name || `ID: ${scope.row.user_id}` },
  { prop: "role", label: t("manager.ledger.field.role"), minWidth: 110, enum: roleOptions.value, search: { el: "select", enum: roleOptions.value } },
  { prop: "status", label: t("manager.ledger.field.status"), minWidth: 110, enum: statusOptions.value, search: { el: "select", enum: statusOptions.value } },
  { prop: "joined_at", label: t("manager.ledger.field.joined_at"), cellType: "datetime", minWidth: 180 },
  { prop: "visible_from", label: t("manager.ledger.field.visible_from"), minWidth: 130 },
  { prop: "visible_until", label: t("manager.ledger.field.visible_until"), minWidth: 130 }
]);

/** 请求管理端家庭成员分页列表。 */
async function requestTable(params: PageLedgerFamilyMemberRequest) {
  const data = await defLedgerFamilyMemberService.PageLedgerFamilyMember({
    ...buildPageRequest(params),
    family_id: props.familyId,
    user_id: 0,
    role: params.role || LedgerFamilyMemberRole.LEDGER_FAMILY_MEMBER_ROLE_UNSPECIFIED,
    status: params.status || LedgerFamilyMemberStatus.LEDGER_FAMILY_MEMBER_STATUS_UNSPECIFIED
  });
  return { data: { list: data.members ?? [], total: data.total } };
}
</script>
