<template>
  <UploadImg
    v-if="iconType === IconType.ICON_TYPE_IMAGE"
    v-model:image-url="icon"
    :api="uploadIcon"
    :disabled="uploading"
    :drag="false"
    width="120px"
    height="120px"
  />
  <el-radio-group v-else v-model="icon" class="ledger-icon-options">
    <el-radio v-for="(component, key) in ledgerIcons" :key="key" :value="key" border>
      <el-icon :size="18"><component :is="component" /></el-icon>
      {{ t(`manager.ledger.icon.${key}`) }}
    </el-radio>
    <el-radio v-if="icon && !Object.hasOwn(ledgerIcons, icon)" :value="icon" border>
      <el-icon :size="18"><component :is="ledgerIconComponent(icon)" /></el-icon>
      {{ icon }}
    </el-radio>
  </el-radio-group>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { t } from "@liujitcn/kratos-admin-core";
import { defFileService } from "@liujitcn/kratos-admin-core/api/base/v1/file";
import UploadImg from "@liujitcn/kratos-admin-core/components/Upload/Img.vue";
import { IconType } from "@manager/admin-module/rpc/manager/common/v1/common";
import { ledgerIconComponent, ledgerIcons } from "../utils/ledgerIcon";

defineProps<{ iconType: IconType }>();
const icon = defineModel<string>({ required: true });
const uploading = ref(false);

/** 沿用文件服务的授权访问模式，上传失败时保留原图片。 */
async function uploadIcon(file: File) {
  uploading.value = true;
  try {
    const data = await defFileService.UploadFile(file, "ledger");
    if (!data.url) throw new Error(t("core.upload.image_failed"));
    return data;
  } finally {
    uploading.value = false;
  }
}

defineExpose({ uploading });
</script>

<style scoped lang="scss">
.ledger-icon-options {
  gap: 8px;
  .el-radio {
    min-width: 110px;
    padding-right: 9px;
    margin-right: 0;
  }
  :deep(.el-radio__label) {
    display: inline-flex;
    gap: 4px;
    align-items: center;
  }
}
</style>
