import { readFileSync, rmSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { normalizePath, type Plugin } from 'vite'

/** 让 uni-app 按会员分包内的虚拟路径编译组件，保留模块原有的相对依赖。 */
export function createWeixinPackagePlugin(appRoot: string): Plugin {
  const memberRoot = `${normalizePath(appRoot)}/pagesMember/`
  const sources = new Map<string, string>()
  const unusedImages = new Set(['center_bg.png', 'navigator_bg.png'])

  return {
    name: 'ledger-weixin-package',
    apply: 'build',
    enforce: 'pre',
    /** 合并宿主和模块各自解析的相同依赖。 */
    config() {
      return {
        resolve: { dedupe: ['@liujitcn/kratos-uni-app-system', 'qrcode-generator'] },
        css: {
          preprocessorOptions: {
            scss: {
              /** 分包组件的 @use 仍以原始文件为基准。 */
              importer(url: string, prev: string) {
                const source = sources.get(normalizePath(prev))
                return source ? { file: resolve(dirname(source), url) } : null
              },
            },
          },
        },
      }
    },
    /** 仅下沉会员页及其专用组件，登录页共用的 MFA 面板等继续从主包加载。 */
    async resolveId(id, importer) {
      if (sources.has(id)) return id
      if (!importer || id.includes('?')) return
      // core 入口也转导出设置页，必须与会员页解析到同一组件，否则主包会再编译一份。
      if (
        !importer.startsWith(memberRoot) &&
        !importer.endsWith('/kratos-uni-app-core/src/index.ts')
      ) {
        return
      }
      const source = sources.get(importer.split('?')[0])
      if (!source && !id.endsWith('.uvue')) return

      const resolved = await this.resolve(id, source ?? importer, { skipSelf: true })
      if (!resolved?.id.endsWith('.uvue')) return resolved
      const view = resolved.id.match(/\/kratos-uni-app-system\/src\/views\/pagesMember\/(.+)$/)
      const settings = resolved.id.match(
        /\/kratos-uni-app-core\/src\/components\/((?:KratosSettingsPage|MfaManageDialog)\.uvue)$/,
      )
      const component = view?.[1] ?? settings?.[1]
      if (!component) return resolved

      const virtualId = `${memberRoot}components/${component}`
      sources.set(virtualId, resolved.id)
      return virtualId
    },
    /** 监听真实的模块源码，无需在宿主复制会员组件。 */
    load(id) {
      const source = sources.get(id)
      if (!source) return
      this.addWatchFile(source)
      return readFileSync(source, 'utf8')
    },
    /** 只缩小底座的默认头像和标志，保留编译器生成的资源引用。 */
    async generateBundle(_, bundle) {
      for (const asset of Object.values(bundle)) {
        if (asset.type !== 'asset' || typeof asset.source === 'string') continue
        const match = asset.fileName.match(/^assets\/(avatar|logo_icon)\.[\w-]+\.png$/)
        if (!match) continue
        const name = `${match[1]}.png`
        if (!readFileSync(resolve(appRoot, 'static/images', name)).equals(asset.source)) continue

        const { default: sharp } = await import('sharp')
        asset.source = await sharp(asset.source)
          .resize(160, 160, { fit: 'inside', withoutEnlargement: true })
          .png({ palette: true, quality: 92 })
          .toBuffer()
        unusedImages.add(name)
      }
    },
    writeBundle: {
      order: 'post',
      sequential: true,
      /** 等待 uni:copy 完成，仅移除微信输出中的重复原图和未使用的背景图。 */
      handler({ dir }) {
        if (!dir) return
        for (const name of unusedImages) {
          rmSync(resolve(dir, 'static/images', name), { force: true })
        }
      },
    },
  }
}
