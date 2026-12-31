import {
  cpSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from 'node:fs'
import { basename, dirname, relative, resolve } from 'node:path'

const appRoot = resolve(import.meta.dirname, '..')
const workspaceRoot = resolve(appRoot, '../..')
const modules = [
  resolvePackage('@liujitcn/kratos-uni-app-core'),
  resolvePackage('@liujitcn/kratos-uni-app-system'),
  ...scanLocalModules(),
].filter(Boolean)

const pageStyles = {
  'pages/webview/webview': { navigationBarTitleText: '' },
}

const shareTitle = '米罐记账｜轻松记录每一笔收支'

// 公共登录回跳使用 pages/index/index，宿主将它映射到首个业务页「账单」。
// 需要在记账后刷新数据的页面自行挂载底栏，直接接收弹窗的保存事件。
const pageOverrides = {
  '@manager/uni-app-module/views/pages/ledger/bills/index.uvue': {
    route: 'pages/index/index',
    titleKey: 'module.ledger.bills.title',
    sharePreviewTitleKey: 'module.ledger.bills.title',
    tabBar: null,
  },
  '@manager/uni-app-module/views/pages/ledger/statistics/index.uvue': {
    sharePreviewTitleKey: 'module.ledger.tabs.statistics',
    tabBar: null,
  },
  '@manager/uni-app-module/views/pages/ledger/family/index.uvue': {
    sharePreviewTitleKey: 'module.ledger.tabs.family',
    tabBar: null,
  },
  '@manager/uni-app-module/views/pages/ledger/mine/index.uvue': {
    sharePreviewTitleKey: 'core.navigation.my',
    tabBar: null,
  },
  '@manager/uni-app-module/views/pages/ledger/categories/index.uvue': { tabBar: null },
  '@manager/uni-app-module/views/pages/ledger/category-migration/index.uvue': { tabBar: null },
  '@manager/uni-app-module/views/pages/ledger/entry/index.uvue': { tabBar: null },
}

const pages = [
  { route: 'pages/bootstrap/index' },
  ...modules.flatMap((module) =>
    scanViews(module.sourceRoot).map((view) => {
      const source = `${module.packageName}/views/${view}.uvue`
      return { route: view, source, ...pageOverrides[source] }
    }),
  ),
]

const uniquePages = new Map(pages.map((page) => [page.route, page]))
for (const page of uniquePages.values()) {
  if (!page.source) continue
  const target = resolve(appRoot, `${page.route}.uvue`)
  mkdirSync(dirname(target), { recursive: true })
  writeFileSync(target, createPageWrapper(page), 'utf8')
}

const pagesManifest = {
  easycom: {
    autoscan: true,
    custom: {
      '^uni-(.*)': '@dcloudio/uni-ui/lib/uni-$1/uni-$1.uvue',
    },
  },
  pages: [...uniquePages.values()]
    .filter(({ route }) => !route.startsWith('pagesMember/'))
    .map(({ route }) => ({ path: route, style: pageStyle(route) })),
  globalStyle: {
    navigationBarTextStyle: 'black',
    navigationBarTitleText: '',
    navigationBarBackgroundColor: '#F8F8F8',
    backgroundColor: '#F8F8F8',
  },
  subPackages: [
    {
      root: 'pagesMember',
      pages: [...uniquePages.values()]
        .filter(({ route }) => route.startsWith('pagesMember/'))
        .map(({ route }) => ({
          path: route.slice('pagesMember/'.length),
          style: pageStyle(route),
        })),
    },
  ],
}
writeFileSync(resolve(appRoot, 'pages.json'), `${JSON.stringify(pagesManifest, null, 2)}\n`, 'utf8')

const staticRoot = resolve(appRoot, 'static')
rmSync(staticRoot, { recursive: true, force: true })
for (const module of modules) copyStatic(module.staticRoot, staticRoot)

/** 生成指定路由的宿主页面，业务实现由模块提供。 */
function createPageWrapper({
  route,
  source,
  titleKey,
  sharePreviewTitleKey,
  tabBar = '@manager/uni-app-module/views/pages/ledger/components/LedgerTabBar.uvue',
}) {
  const tabImport = tabBar ? `\nimport KratosTabBar from '${tabBar}'` : ''
  const tabView = tabBar ? `\n  <KratosTabBar route="${route}" />` : ''
  const titleImport = titleKey
    ? 't'
    : sharePreviewTitleKey
      ? 'setAppPageTitle, t'
      : 'setAppPageTitle'
  const setTitle = titleKey
    ? `uni.setNavigationBarTitle({ title: t('${titleKey}') })`
    : `setAppPageTitle('${route}')`
  const shareImports = sharePreviewTitleKey
    ? `
// #ifdef MP-WEIXIN
import { onLoad, onShareAppMessage, onShareTimeline } from '@dcloudio/uni-app'
import LedgerSharePreview from '@manager/uni-app-module/views/pages/ledger/components/LedgerSharePreview.uvue'
// #endif`
    : ''
  const shareSetup = sharePreviewTitleKey
    ? `

let isSharePreview = false
// #ifdef MP-WEIXIN
// 朋友圈单页模式只渲染分享预览，避免初始化个人账本页面。
isSharePreview = wx.getEnterOptionsSync().scene === 1154
onLoad(() => {
  if (!isSharePreview) wx.showShareMenu({ menus: ['shareAppMessage', 'shareTimeline'] })
})
onShareAppMessage(() => ({
  title: '${shareTitle}',
  path: '/${route}',
  imageUrl: getShareImageUrl('ledger_share_friend.jpg'),
}))
onShareTimeline(() => ({
  title: '${shareTitle}',
  query: '',
  imageUrl: getShareImageUrl('ledger_share_timeline.jpg'),
}))

/** 复制包内封面，让微信分享弹层可以读取本地图片。 */
function getShareImageUrl(name: string): string {
  const packagedPath = '/static/ledger-images/' + name
  const localPath = wx.env.USER_DATA_PATH + '/' + name
  try {
    wx.getFileSystemManager().copyFileSync(packagedPath, localPath)
    return localPath
  } catch (error) {
    console.warn('复制分享封面失败', error)
    return packagedPath
  }
}
// #endif`
    : ''
  const pageView = sharePreviewTitleKey
    ? `<KratosPage v-if="!isSharePreview" v-bind="$attrs" />
  <!-- #ifdef MP-WEIXIN -->
  <LedgerSharePreview v-else :page-title="t('${sharePreviewTitleKey}')" />
  <!-- #endif -->`
    : `<KratosPage v-bind="$attrs" />`
  return `<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { ${titleImport} } from '@liujitcn/kratos-uni-app-core'
import KratosPage from '${source}'${tabImport}${shareImports}

defineOptions({ inheritAttrs: false })
onShow(() => ${setTitle})${shareSetup}
</script>

<template>
  ${pageView}${tabView}
</template>
`
}

function pageStyle(route) {
  return {
    navigationStyle: 'custom',
    navigationBarTitleText: '',
    ...(pageStyles[route] ?? {}),
  }
}

function scanViews(root) {
  if (!existsSync(root)) return []
  const files = []
  const visit = (directory) => {
    for (const entry of readdirSync(directory, { withFileTypes: true })) {
      const path = resolve(directory, entry.name)
      if (entry.isDirectory()) {
        if (entry.name !== 'components') visit(path)
        continue
      }
      if (entry.name.endsWith('.uvue')) files.push(path)
    }
  }
  visit(root)
  return files.map((file) =>
    relative(root, file)
      .replaceAll('\\', '/')
      .replace(/\.uvue$/, ''),
  )
}

/** 复制模块静态资源，排除隐藏的本地工具文件。 */
function copyStatic(source, target) {
  if (!existsSync(source)) return
  for (const entry of readdirSync(source, { withFileTypes: true })) {
    const from = resolve(source, entry.name)
    const to = resolve(target, entry.name)
    if (existsSync(to)) continue
    mkdirSync(dirname(to), { recursive: true })
    cpSync(from, to, { recursive: true, filter: (path) => !basename(path).startsWith('.') })
  }
}

function resolvePackage(packageName) {
  const packageRoot = resolve(appRoot, 'node_modules', ...packageName.split('/'))
  if (!existsSync(resolve(packageRoot, 'package.json'))) return undefined
  return {
    packageName,
    sourceRoot: resolve(packageRoot, 'src/views'),
    staticRoot: resolve(packageRoot, 'src/static'),
  }
}

function scanLocalModules() {
  const modulesRoot = resolve(workspaceRoot, 'packages/modules')
  if (!existsSync(modulesRoot)) return []
  return readdirSync(modulesRoot, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => {
      const packageRoot = resolve(modulesRoot, entry.name)
      const packageFile = resolve(packageRoot, 'package.json')
      if (!existsSync(packageFile)) return undefined
      const packageName = JSON.parse(readFileSync(packageFile, 'utf8')).name
      if (typeof packageName !== 'string') return undefined
      return {
        packageName,
        sourceRoot: resolve(packageRoot, 'src/views'),
        staticRoot: resolve(packageRoot, 'src/static'),
      }
    })
    .filter(Boolean)
}
