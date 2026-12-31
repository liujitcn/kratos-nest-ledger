# 米罐记账项目文档

米罐记账以个人流水为记账单位。加入家庭后，成员可以在家庭页汇总查看彼此可见的流水，每笔账的归属人仍是原记账人。管理端负责查询流水和家庭、维护系统类目和支付渠道。

## 使用入口

| 想解决的问题 | 文档 |
| --- | --- |
| 从哪里记一笔、设置预算、邀请家人或迁移类目？ | [功能总览](功能总览.md) |
| 一笔账如何写入、共享、统计？固定支出何时入账？ | [系统总体设计](系统总体设计.md) |
| 交易时间、成员关系、迁移批次和固定支出分别存在哪些表？ | [业务表与初始化数据](database.md) |
| 页面调用哪个接口？角色需要哪些菜单和按钮？ | [接口与权限](接口与权限.md) |
| 记账页、弹窗和提交操作如何复用组件？ | [UI 设计规范](design-language.md) |
| 如何启动、生成代码、验证改动和部署？ | [开发与部署指南](开发与部署指南.md) |

## 代码入口

| 端 | 当前业务范围 | 入口 |
| --- | --- | --- |
| Go 后端 | `manager` 模块，管理端 5 个服务、应用端 12 个服务，另有固定支出扫描任务 | [服务装配](../backend/bootstrap.go) · [契约](../backend/api/proto/manager) · [业务实现](../backend/internal/biz/manager) |
| 管理端 | 交易流水、家庭账本、记账类目、支付渠道 4 个页面。家庭账本通过「查看成员」打开独立抽屉 | [宿主模块](../frontend/admin/apps/admin/src/module-manifest.ts) · [管理页面](../frontend/admin/packages/modules/manager/src/views/ledger) |
| uni-app x | 账单、统计、记一笔、家庭、我的及其子页，共 9 个记账页面 | [视图注册](../frontend/uni-app/packages/modules/manager/src/index.mjs) · [业务页面](../frontend/uni-app/packages/modules/manager/src/views/pages/ledger) |
| Taro | 宿主已加载 `manager` 和语言资源，并生成应用端 RPC 类型。当前 `managerPages` 和 `views` 均为空，记账页面在 uni-app 端使用 | [模块入口](../frontend/taro-app/packages/modules/manager/src/index.ts) · [页面清单](../frontend/taro-app/packages/modules/manager/src/pages.ts) |

项目版本、镜像推送和发版命令见[仓库说明](../README.md)。开发规则见[项目规则](../AGENTS.md)、[后端规则](../backend/AGENTS.md)和[前端规则](../frontend/AGENTS.md)。
