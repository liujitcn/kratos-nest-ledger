<template>
  <el-image
    v-if="src"
    class="ledger-image"
    :src="src"
    :alt="item.name"
    fit="contain"
    :preview-src-list="[src]"
    preview-teleported
  >
    <template #error>
      <el-icon :size="22"><PictureFilled /></el-icon>
    </template>
  </el-image>
  <el-icon v-else :size="22" :title="item.name">
    <component :is="icon.icon_type === IconType.ICON_TYPE_IMAGE ? PictureFilled : ledgerIconComponent(icon.icon)" />
  </el-icon>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { PictureFilled } from "@element-plus/icons-vue";
import { formatSrc } from "@liujitcn/kratos-admin-core/format";
import { IconType } from "@manager/admin-module/rpc/manager/common/v1/common";
import { ledgerIconComponent, resolveLedgerIcon, type LedgerIconItem } from "../utils/ledgerIcon";

const props = defineProps<{ item: LedgerIconItem }>();
const icon = computed(() => resolveLedgerIcon(props.item));
const src = computed(() => (icon.value.icon_type === IconType.ICON_TYPE_IMAGE ? formatSrc(icon.value.icon) : ""));
</script>

<style scoped lang="scss">
.ledger-image {
  width: 36px;
  height: 36px;
  vertical-align: middle;
}
</style>
