import { t } from '@liujitcn/kratos-uni-app-core'
import { formatSrc } from '@liujitcn/kratos-uni-app-core/utils/index'
// #ifndef H5
import { getRequestAccessToken, siteBaseURL } from '@liujitcn/kratos-uni-app-core/utils/http'
// #endif

/** 微信使用媒体选择器，其他端兼容单个路径和路径数组。取消时返回空列表。 */
export function chooseLedgerImages(count: number): Promise<string[]> {
  return new Promise((resolve, reject) => {
    /** 主动取消选图不视为失败。 */
    const fail = ({ errMsg }: UniNamespace.GeneralCallbackResult) => {
      if (/cancel/i.test(errMsg)) resolve([])
      else reject(new Error(t('module.ledger.settings.choose_failed')))
    }
    // #ifdef MP-WEIXIN
    uni.chooseMedia({
      count,
      mediaType: ['image'],
      success: ({ tempFiles }) => resolve(tempFiles.map((file) => file.tempFilePath)),
      fail,
    })
    // #endif
    // #ifndef MP-WEIXIN
    uni.chooseImage({
      count,
      success: ({ tempFilePaths }) =>
        resolve(Array.isArray(tempFilePaths) ? tempFilePaths : [tempFilePaths]),
      fail,
    })
    // #endif
  })
}

/** 获取账本图片的展示地址，原生端仅向本站文件服务发送认证头。 */
export async function loadLedgerImage(path: string): Promise<string> {
  const url = formatSrc(path)
  // #ifndef H5
  if (siteBaseURL && url.startsWith(`${siteBaseURL}/data/`)) {
    try {
      const token = await getRequestAccessToken()
      const file = await uni.downloadFile({ url, header: { Authorization: token } })
      return file.statusCode === 200 ? file.tempFilePath : ''
    } catch {
      // 单张图片不可用时由组件展示占位，保留账目中的原始路径。
      return ''
    }
  }
  // #endif
  return url
}
