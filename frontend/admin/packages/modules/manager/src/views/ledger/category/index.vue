<template>
  <div class="table-box">
    <ProTable ref="proTable" row-key="id" :columns="columns" :header-actions="headerActions" :request-api="requestTable">
      <template #icon="{ row }">
        <LedgerIcon :item="row" />
      </template>
    </ProTable>

    <FormDialog
      ref="formDialogRef"
      v-model="dialog.visible"
      :title="dialog.title"
      width="min(760px, calc(100vw - 32px))"
      label-width="120px"
      :model="formData"
      :fields="formFields"
      :rules="rules"
      :confirm-loading="iconEditorRef?.uploading"
      @confirm="handleSubmit"
      @close="handleCloseDialog"
    >
      <template #ledgerIcon>
        <LedgerIconEditor
          v-if="dialog.visible"
          :key="formData.icon_type"
          ref="iconEditorRef"
          v-model="formData.icon"
          :icon-type="formData.icon_type"
        />
      </template>
    </FormDialog>
  </div>
</template>

<script setup lang="ts">
import { CirclePlus, Delete, EditPen } from "@element-plus/icons-vue";
import { ElMessage } from "element-plus";
import { computed, reactive, ref } from "vue";
import { confirmAction } from "@liujitcn/kratos-admin-core/utils";
import { buildPageRequest, normalizeSelectedIds } from "@liujitcn/kratos-admin-core/table";
import { useAuthButtons } from "@liujitcn/kratos-admin-core/auth";
import { t } from "@liujitcn/kratos-admin-core";
import ProTable from "@liujitcn/kratos-admin-core/components/ProTable";
import FormDialog from "@liujitcn/kratos-admin-core/components/Dialog/FormDialog.vue";
import type { ColumnProps, HeaderActionProps, ProTableInstance } from "@liujitcn/kratos-admin-core/components/ProTable/interface";
import type { ProFormField, ProFormOption } from "@liujitcn/kratos-admin-core/components/ProForm/interface";
import { defLedgerCategoryService } from "@manager/admin-module/api/manager/admin/v1/ledger_category";
import type { LedgerCategory, PageLedgerCategoryRequest } from "@manager/admin-module/rpc/manager/admin/v1/ledger_category";
import { IconType, LedgerDirection, Status } from "@manager/admin-module/rpc/manager/common/v1/common";
import LedgerIcon from "../../../components/LedgerIcon.vue";
import LedgerIconEditor from "../../../components/LedgerIconEditor.vue";
import { ledgerIconFields, resolveLedgerIcon } from "../../../utils/ledgerIcon";

defineOptions({ name: "LedgerCategory" });

const { BUTTONS } = useAuthButtons();
const proTable = ref<ProTableInstance>();
const formDialogRef = ref<InstanceType<typeof FormDialog>>();
const iconEditorRef = ref<InstanceType<typeof LedgerIconEditor>>();
const dialog = reactive({ title: "", visible: false });
const formData = reactive<LedgerCategory>({
  id: 0,
  owner_type: 1,
  direction: LedgerDirection.LEDGER_DIRECTION_EXPENSE,
  name: "",
  icon_type: IconType.ICON_TYPE_ICON,
  icon: "",
  sort_order: 1,
  status: Status.STATUS_ACTIVE,
  created_at: "",
  updated_at: "",
  deleted_at: ""
});

const directionOptions = computed<ProFormOption[]>(() => [
  { label: t("manager.ledger.direction.expense"), value: LedgerDirection.LEDGER_DIRECTION_EXPENSE },
  { label: t("manager.ledger.direction.income"), value: LedgerDirection.LEDGER_DIRECTION_INCOME }
]);
const statusOptions = computed<ProFormOption[]>(() => [
  { label: t("manager.ledger.status.active"), value: Status.STATUS_ACTIVE },
  { label: t("manager.ledger.status.archived"), value: Status.STATUS_ARCHIVED }
]);
const rules = computed(() => ({
  direction: [{ required: true, message: t("manager.ledger.validation.direction"), trigger: "change" }],
  name: [{ required: true, message: t("manager.ledger.validation.name"), trigger: "blur" }],
  sort_order: [{ required: true, type: "number", min: 0, message: t("manager.ledger.validation.sort_order"), trigger: "blur" }]
}));
const formFields = computed<ProFormField[]>(() => [
  { prop: "direction", label: t("manager.ledger.field.direction"), component: "radio-group", options: directionOptions.value },
  { prop: "name", label: t("manager.ledger.field.category_name"), component: "input" },
  ...ledgerIconFields(formData, () => formDialogRef.value?.clearValidate("icon")),
  {
    prop: "sort_order",
    label: t("manager.ledger.field.sort_order"),
    component: "input-number",
    props: { min: 0, precision: 0, style: { width: "100%" } }
  },
  { prop: "status", label: t("manager.ledger.field.status"), component: "radio-group", options: statusOptions.value }
]);
const columns = computed<ColumnProps[]>(() => [
  { type: "selection", width: 55 },
  { prop: "name", label: t("manager.ledger.field.category_name"), minWidth: 160, search: { el: "input" } },
  {
    prop: "direction",
    label: t("manager.ledger.field.direction"),
    minWidth: 100,
    search: { el: "select", enum: directionOptions.value },
    enum: directionOptions.value
  },
  { prop: "icon", label: t("manager.ledger.field.icon"), minWidth: 110 },
  { prop: "sort_order", label: t("manager.ledger.field.sort_order"), minWidth: 90 },
  {
    prop: "status",
    label: t("manager.ledger.field.status"),
    minWidth: 100,
    search: { el: "select", enum: statusOptions.value },
    cellType: "status",
    statusProps: {
      activeValue: Status.STATUS_ACTIVE,
      inactiveValue: Status.STATUS_ARCHIVED,
      activeText: t("manager.ledger.status.active"),
      inactiveText: t("manager.ledger.status.archived"),
      disabled: () => !BUTTONS.value["ledger:category:status"],
      beforeChange: scope => handleBeforeSetStatus(scope.row as LedgerCategory)
    }
  },
  { prop: "created_at", label: t("manager.ledger.field.created_at"), cellType: "datetime", minWidth: 180 },
  {
    prop: "operation",
    label: t("manager.ledger.field.operation"),
    cellType: "actions",
    actions: [
      {
        label: t("manager.ledger.action.edit"),
        type: "primary",
        link: true,
        icon: EditPen,
        hidden: () => !BUTTONS.value["ledger:category:update"],
        onClick: scope => {
          void handleOpenDialog((scope.row as LedgerCategory).id);
        }
      },
      {
        label: t("manager.ledger.action.delete"),
        type: "danger",
        link: true,
        icon: Delete,
        hidden: () => !BUTTONS.value["ledger:category:delete"],
        onClick: scope => {
          handleDelete(scope.row as LedgerCategory);
        }
      }
    ]
  }
]);
const headerActions = computed<HeaderActionProps[]>(() => [
  {
    label: t("manager.ledger.action.create"),
    type: "success",
    icon: CirclePlus,
    hidden: () => !BUTTONS.value["ledger:category:create"],
    onClick: () => {
      void handleOpenDialog();
    }
  },
  {
    label: t("manager.ledger.action.delete"),
    type: "danger",
    icon: Delete,
    hidden: () => !BUTTONS.value["ledger:category:delete"],
    disabled: scope => !scope.selectedList.length,
    onClick: scope => {
      handleDelete(scope.selectedList as LedgerCategory[]);
    }
  }
]);

/** 请求系统类目分页列表。 */
async function requestTable(params: PageLedgerCategoryRequest) {
  const data = await defLedgerCategoryService.PageLedgerCategory(buildPageRequest(params));
  return { data: { list: data.categories ?? [], total: data.total } };
}

/** 打开类目编辑弹窗。 */
async function handleOpenDialog(id?: number) {
  resetForm();
  dialog.title = id ? t("manager.ledger.action.edit_category") : t("manager.ledger.action.create_category");
  await formDialogRef.value?.open({
    load: () => (id ? defLedgerCategoryService.GetLedgerCategory({ id }) : undefined),
    commit: data => {
      if (data) Object.assign(formData, data, resolveLedgerIcon(data));
    }
  });
}

/** 关闭类目编辑弹窗。 */
function handleCloseDialog() {
  formDialogRef.value?.close();
  resetForm();
}

/** 重置类目表单。 */
function resetForm() {
  formDialogRef.value?.resetFields();
  formDialogRef.value?.clearValidate();
  Object.assign(formData, {
    id: 0,
    owner_type: 1,
    direction: LedgerDirection.LEDGER_DIRECTION_EXPENSE,
    name: "",
    icon_type: IconType.ICON_TYPE_ICON,
    icon: "",
    sort_order: 1,
    status: Status.STATUS_ACTIVE,
    created_at: "",
    updated_at: "",
    deleted_at: ""
  });
}

/** 提交类目表单。 */
function handleSubmit() {
  formDialogRef.value?.validate()?.then(valid => {
    if (!valid || iconEditorRef.value?.uploading) return;
    const data = JSON.parse(JSON.stringify(formData)) as LedgerCategory;
    const request = data.id
      ? defLedgerCategoryService.UpdateLedgerCategory({ category: data })
      : defLedgerCategoryService.CreateLedgerCategory({ category: data });
    request.then(() => {
      ElMessage.success(t(data.id ? "manager.ledger.message.update_success" : "manager.ledger.message.create_success"));
      handleCloseDialog();
      proTable.value?.getTableList();
    });
  });
}

/** 切换类目状态前确认。 */
async function handleBeforeSetStatus(row: LedgerCategory) {
  const nextStatus = row.status === Status.STATUS_ACTIVE ? Status.STATUS_ARCHIVED : Status.STATUS_ACTIVE;
  const action = t(nextStatus === Status.STATUS_ACTIVE ? "manager.ledger.status.active" : "manager.ledger.status.archived");
  try {
    await confirmAction(t("manager.ledger.dialog.confirm_category_status", { action, name: row.name }), {
      title: t("common.title.notice")
    });
    await defLedgerCategoryService.SetLedgerCategoryStatus({ id: row.id, status: nextStatus });
    ElMessage.success(t("manager.ledger.message.status_success", { action }));
    proTable.value?.getTableList();
    return true;
  } catch {
    return false;
  }
}

/** 删除类目，兼容单条删除和批量删除。 */
function handleDelete(selected?: LedgerCategory | LedgerCategory[] | number | string | Array<number | string>): void {
  const rows = Array.isArray(selected)
    ? (selected.filter(item => typeof item === "object") as LedgerCategory[])
    : selected && typeof selected === "object"
      ? [selected]
      : [];
  const ids = (
    rows.length ? rows.map(item => item.id) : normalizeSelectedIds(selected as number | string | Array<number | string>)
  ).join(",");
  if (!ids) {
    ElMessage.warning(t("manager.ledger.message.select_delete"));
    return;
  }
  const idList = rows.length ? rows.map(item => item.id) : ids.split(",").map(item => Number(item));
  confirmAction(t("manager.ledger.dialog.delete", { count: idList.length }), { title: t("manager.ledger.title") }).then(() =>
    Promise.all(idList.map(id => defLedgerCategoryService.DeleteLedgerCategory({ id }))).then(() => {
      ElMessage.success(t("manager.ledger.message.delete_success"));
      proTable.value?.getTableList();
    })
  );
}
</script>
