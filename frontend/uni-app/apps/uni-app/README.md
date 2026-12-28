# @liujitcn/kratos-uni-app

`apps/uni-app` 是 `uni-app` 的私有 uni-app x 宿主，负责组合模块并提供 H5、微信小程序和 App 的构建入口，不承载可复用业务实现。

## 目录结构

```text
apps/uni-app
├── App.uvue                 # 应用根组件和全局样式入口
├── main.ts                  # Vue 与 Kratos uni-app x 启动入口
├── manifest.json            # uni-app x 平台配置
├── module-manifest.ts       # 唯一模块清单
├── pages/                   # x 页面
├── pagesMember/             # x 分包页面
├── scripts/generate-pages.mjs
├── pages.json               # x 页面路由
├── index.html               # H5 HTML 入口
├── package.json             # 宿主命令和运行依赖
└── vite.config.ts           # 模块页面装配与 uni-app 插件
```

## 模块装配

`module-manifest.ts` 默认注册 core 和 system，并按声明顺序加载本地模块与已发布模块。业务页面、API 和状态应放在所属模块，宿主仅维护组合关系和平台配置。

## 命令

宿主命令使用绝对路径设置 `UNI_INPUT_DIR`，确保构建产物包含 `static/` 下的导航图标等资源。

在 workspace 根目录执行：

```bash
pnpm dev:h5
pnpm dev:mp-weixin
pnpm build:h5
pnpm build:mp-weixin
pnpm --filter @liujitcn/kratos-uni-app dev:app
pnpm --filter @liujitcn/kratos-uni-app build:app
```

## 微信小程序

发布时运行 `pnpm build:mp-weixin`，在微信开发者工具导入 `apps/uni-app/dist/build/mp-weixin`。`dist/dev/mp-weixin` 用于调试。上传前在「代码依赖分析」中核对主包大小和分包引用，磁盘文件大小不等于微信编译后的包大小。

微信分包和图片优化由 core 的 `createKratosUniPlugin()` 接管。会员页实现和专用设置组件编译到 `pagesMember/components`，登录页与设置页共用的 MFA 组件留在主包。默认头像和标志的模块导入与 `static/images` 共用轻量图，底栏图标仍按运行时路径加载。业务图片优先使用模块导入，不要动态拼接 `center_bg.png` 或 `navigator_bg.png`，未被引用的默认背景会在微信构建时移除。
