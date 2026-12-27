import { t } from '@liujitcn/kratos-uni-app-core'
import { useThemeStore } from '@liujitcn/kratos-uni-app-core/stores'
import { ref } from 'vue'

/** 同一列表只展开一行，删除经确认和服务端校验后再更新列表。 */
export function useLedgerDelete() {
  const themeStore = useThemeStore()
  const openedId = ref(0)
  const deleting = ref(false)

  /** 收起滑动区，取消或失败时保留原数据。 */
  async function confirmDelete(content: string, remove: () => Promise<unknown>) {
    if (deleting.value) return false
    openedId.value = 0
    deleting.value = true
    try {
      const result = await uni.showModal({
        title: t('common.action.delete'),
        content,
        confirmText: t('common.action.delete'),
        cancelText: t('common.action.cancel'),
        confirmColor: themeStore.colors.danger,
        cancelColor: themeStore.colors.textMuted,
      })
      if (!result.confirm) return false
      await remove()
      uni.showToast({ title: t('module.ledger.entry.deleted'), icon: 'success' })
      return true
    } catch (error) {
      uni.showToast({
        title: error instanceof Error ? error.message : t('module.ledger.settings.delete_failed'),
        icon: 'none',
      })
      return false
    } finally {
      deleting.value = false
    }
  }

  return { openedId, deleting, confirmDelete }
}
