# 初始化与迁移

米罐记账管理端的默认数据、基础配置更新和国际化译文由 `kratos-nest-ledger-backend` 模块嵌入，入口见 [migration.go](../../migration.go)。Core 在 `kratos-admin` 底座迁移完成后执行本模块迁移。当前版本同时提供 `mysql/` 与 `postgres/` 两套方言脚本，文件名、分块结构与数据内容保持一致，仅保留各自数据库方言差异。

## 当前脚本

`v0.0.1` 同时提供 `mysql/` 与 `postgres/` 两套方言脚本，下表的 `*/` 表示两种方言目录下的同名文件：

| 数据库 | 文件 | 作用 |
| --- | --- | --- |
| MySQL、PostgreSQL | `*/default_data.up.sql` | 通过幂等 `INSERT` 初始化记账枚举字典、字典项、固定支出定时任务、管理端与移动端菜单权限、系统记账类目和系统支付渠道。 |
| MySQL、PostgreSQL | `*/default_data_update.up.sql` | 维护 `kratos-admin` 底座存量库的管理端与移动端基础配置、配置与菜单译文、移动端底栏菜单、默认角色菜单权限，并清理底座废弃菜单；只含 `UPDATE` 和用于清理的 `DELETE`，不含 `INSERT`。 |
| MySQL、PostgreSQL | `*/i18n.en-US.up.sql` | 初始化 `en-US` 的 `base_i18n` 翻译数据。 |
| MySQL、PostgreSQL | `*/i18n.ja-JP.up.sql` | 初始化 `ja-JP` 的 `base_i18n` 翻译数据。 |
| MySQL、PostgreSQL | `*/i18n.zh-TW.up.sql` | 初始化 `zh-TW` 的 `base_i18n` 翻译数据。 |

当前纳入迁移资源的 `.up.sql` 文件共有 10 个：MySQL 5 个、PostgreSQL 5 个。

所有脚本统一采用「按块组织、块间空一行、块内无注释与空行、每条 SQL 独占一行」的排版，块首以 `-- <表名|target_key> 中文说明` 标注，块按名称字典序排列；`default_data.up.sql` 与 `default_data_update.up.sql` 按表名分块且块内按固定 ID 升序，`i18n.<locale>.up.sql` 按 `target_key` 分块且块内按 `target_id` 升序。中文主语言文案直接维护在默认数据脚本和更新脚本中，不单独创建 `i18n.zh-CN.up.sql`。两套方言的同名文件块头、块顺序和语句顺序一致。

`default_data.up.sql` 依次写入 `base_dict`、`base_dict_item`、`base_job`、`base_menu`、`ledger_category`、`ledger_payment_channel`。MySQL 使用 `INSERT IGNORE INTO`，PostgreSQL 使用 `INSERT INTO ... ON CONFLICT DO NOTHING`。MySQL 的 `default_data_update.up.sql` 与三个 `i18n.<locale>.up.sql` 保留 `SET NAMES utf8mb4;` 预处理语句，`default_data.up.sql` 直接以数据块开头。PostgreSQL 脚本不使用 `SET NAMES`，标识符使用双引号。

## SQL 内容概览

### `default_data.up.sql`

新环境通过 95 条幂等 `INSERT` 写入以下默认数据。

- `base_dict`：11 条记账枚举字典（ID `1530`–`1620`，间隔 10，另有 `1640`），包括数据归属类型、收支方向、图标类型、交易历史操作类型、固定支出处理方式、账本状态、固定支出周期、家庭状态、家庭成员角色、家庭成员状态和固定支出发生状态。
- `base_dict_item`：33 条字典项（ID `15301`–`16405`）。家庭成员状态 `ledger_family_member_status`（字典 `1620`，字典项 `16201`–`16207`）同时记录成员状态和加入家庭的申请状态：`1` 有效、`2` 已退出、`3` 已撤销、`4` 待审批、`5` 已拒绝、`6` 已撤回、`7` 已过期。
- `base_job` 预置 1 条固定支出发生记录生成任务（ID `99000001`，调用目标 `manager.app.LedgerFixedOccurrence`）。新环境默认每 5 分钟扫描一次到期规则，已执行 `v0.0.1` 迁移的环境不会自动启用该任务。
- `base_menu`：25 条管理端与移动端菜单及按钮权限（ID `40000000`–`99102300`），管理端为「记账管理」分支，移动端在底座菜单下补充账单操作、统计、记一笔、家庭、记账类目、支付渠道、固定支出和预算入口。
- `ledger_category`：18 条系统记账类目（ID `20001`–`20018`，租户 `1`、归属类型 `1`），其中支出类目 12 条（`20001`–`20012`）、收入类目 6 条（`20013`–`20018`）。
- `ledger_payment_channel`：7 条系统支付渠道（ID `21001`–`21007`，租户 `1`、归属类型 `1`），依次为微信、支付宝、现金、抖音、京东、美团、云闪付。

### `default_data_update.up.sql`

该脚本只更新 `kratos-admin` 提供的 `base_*` 表，不修改 `ledger_*` 业务表，也不修改 `default_data.up.sql` 自己插入的记录；共 26 条语句（24 条 `UPDATE`、2 条 `DELETE`），不含 `INSERT`，按表名分块涉及：

- `base_config`：9 条 `UPDATE`，更新管理端（`site=2`）的 `copyright`、`icp`、`sysName`、`watermark`，移动端（`site=3`）的 `mainTitle`、`subTitle`、`appLogo`，以及按 `key` 匹配的 `privacyProtocol`、`serviceProtocol` 协议文案。
- `base_i18n`：8 条 `UPDATE`、1 条 `DELETE`，用 `CASE locale` 同时更新 `zh-CN`、`zh-TW`、`en-US`、`ja-JP` 四种语言的 7 项 `base_config.value` 配置译文和底座「账单」菜单 `99010000` 的标题译文；删除底座废弃菜单 `99050000`、`99050100` 的菜单译文。
- `base_menu`：3 条 `UPDATE`、1 条 `DELETE`，调整底座移动端「账单」`99010000` 和「我的」`99100000` 的路径、组件、元信息与接口授权；删除底座废弃菜单 `99050000`、`99050100` 之前，先把这两个「消息」菜单承载的通知与消息详情接口幂等并入移动端根菜单 `99000000`——底座应用壳登录后会定时轮询 `GetNotificationSummary` 并订阅通知 SSE，接口随菜单删除后所有移动端角色都会收到 403。
- `base_role`：4 条 `UPDATE`，从默认角色 `2`、`3`、`4`、`5`（租户 `1`）的 `menus` 中移除废弃菜单 `99050000`、`99050100`，并按角色幂等补齐记账管理端菜单、移动端常用菜单和预算按钮权限：角色 `2`、`3` 增加管理端 `40000000` 分支的 14 个菜单，角色 `4` 增加 `99020000`、`99030000`，角色 `2`、`3`、`4`、`5` 中已有菜单数据的角色增加移动端通用菜单；最后一条为默认租户下所有已授权移动端入口 `99000000` 的角色（含 `4`、`5` 及自定义移动端角色）幂等补齐全部 21 个移动端菜单。

PostgreSQL 版本与 MySQL 版本逐条对应：标识符改为双引号，`CURRENT_TIMESTAMP(3)` 保留，更新脚本中的 `NOW()` 改写为 `LOCALTIMESTAMP(3)`；`base_menu` 的 `meta`、`api` 以合法 JSON 字面量写入 `json` 列，`99000000` 的接口并集与 `base_role` 的四条 JSON 菜单授权改写为等价的 `jsonb` 语句——两条角色语句按原顺序过滤掉 `99050000`、`99050100` 后重新聚合，其余语句在保留现有顺序的前提下按固定顺序追加缺失项，不覆盖已有的自定义内容。`base_i18n` 的 `CASE locale` 更新与两条 `DELETE` 在两种方言中语义一致。

### `i18n.<locale>.up.sql`

三个语言脚本各用 70 条幂等 `INSERT` 写入 `base_i18n`，按 `target_key` 字典序分块、块内按 `target_id` 升序。

- `base_dict.name`：11 条记账枚举字典名称；
- `base_dict_item.label`：33 条字典项标签；
- `base_job.name` 包含 1 条固定支出定时任务名称译文。
- `base_menu.meta.title`：25 条管理端与移动端菜单及按钮标题。

三种语言的 `target_id` 与 `default_data.up.sql` 中的 `base_dict`、`base_dict_item`、`base_job`、`base_menu` 固定 ID 一一对应。`base_config` 的配置记录和译文由底座预置，因此 `base_config.value` 的四种语言译文在 `default_data_update.up.sql` 中更新，不在三个 i18n 脚本中重复插入。新增或调整字典、定时任务、菜单时，必须同步维护三种语言脚本的对应译文。系统类目和支付渠道的名称不提供译文，各语言直接使用 `default_data.up.sql` 中的名称。

## 菜单与固定编号

管理端顶级菜单（`base_menu.parent_id=0`）及移动端入口：

| 编号 | 名称 | 主要范围 |
| --- | --- | --- |
| `40000000` | 记账管理 | 管理端顶级菜单，下挂交易流水、家庭账本、记账类目、支付渠道。 |
| `40000200` | 交易流水 | 管理端页面菜单。 |
| `40000300` | 家庭账本 | 管理端页面菜单，按家庭查看成员。 |
| `40000400` | 查看成员 | 家庭账本下的按钮权限 `ledger:family:members`，授权 `LedgerFamilyMemberService/PageLedgerFamilyMember`。 |
| `40000500` | 记账类目 | 页面菜单，按钮权限 `40000501`–`40000504` 为新增、编辑、删除、修改状态。 |
| `40000600` | 支付渠道 | 页面菜单，按钮权限 `40000601`–`40000604` 为新增、编辑、删除、修改状态。 |
| `99020000` | 统计 | 移动端「账单」底栏页面，依赖底座菜单 `99000000`。 |
| `99030000` | 记一笔 | 移动端页面菜单。 |
| `99040000` | 家庭 | 移动端页面菜单，下挂 `99040100` 家庭管理、`99040200` 家庭邀请。 |
| `99102000` | 记账类目 | 移动端「我的」下页面菜单，下挂 `99102001` 类目迁移。 |
| `99102100` | 支付渠道 | 移动端「我的」下页面菜单。 |
| `99102200` | 固定支出 | 移动端「我的」下页面菜单。 |
| `99102300` | 设置月度预算 | 移动端按钮权限。 |

存量库将原「家庭成员」页面 `40000400` 改为「家庭账本」`40000300` 下的「查看成员」按钮：类型改为 `3`，路径改为 `ledger:family:members`，清空路由名、组件和重定向，排序设为 `1`。保留原成员分页接口授权，同步菜单标题和译文，核对自定义角色同时拥有父页面与按钮权限后重新登录。

管理端记账类目和支付渠道页面只授予分页查询，详情和修改由编辑按钮授权，新增、删除和状态变更各自按按钮授权。账单首页通过概览读取预算，家庭信息由家庭页查询。固定支出菜单 99102200 包含规则列表、详情、创建、更新、启停和发生记录列表、确认、跳过共八项操作。

已迁移的环境需核对上述菜单的接口清单和既有角色授权，通过菜单管理保存变更并刷新权限。仅更新初始化文件不会修改存量库。

移动端家庭菜单沿用原有菜单 ID、权限标识和角色授权。`base_menu.api` 使用 `/manager.app.v1.<服务名>/<方法名>`，`base_api` 的 HTTP 方法和路径由 Core 根据 OpenAPI 同步，不在本模块的初始化脚本中写入。

- `99040000` 家庭：保留 `LedgerFamilyService/GetFamily`、`LedgerFamilyMemberService/ListMembers` 及概览、交易查询权限。
- `99040100` 家庭管理包含 `LedgerFamilyService` 的 `CreateFamily`、`RenameFamily`、`DissolveFamily` 和 `LedgerFamilyMemberService` 的 `LeaveFamily`、`ReviewApplication`、`RemoveMember`。
- `99040200` 家庭邀请：`LedgerFamilyService` 的 `GetInviteQr`、`PreviewFamily` 和 `LedgerFamilyMemberService` 的 `ApplyFamily`、`WithdrawApplication`。

存量库需为家庭管理按钮 `99040100` 补充 `RenameFamily` 和 `DissolveFamily` 权限。两者分别使用 `PUT` 和 `DELETE` 请求 `/api/v1/app/ledger/family/{family_id}`，仅当前家庭创建者可操作。解散会归档家庭、停止共享，并使邀请二维码和待审申请失效。每个人的流水都会保留。家庭流水列表通过 `family_member_id` 区分成员。

其它固定编号：字典项 `15301`–`16405` 归属字典 `1530`–`1640`；系统记账类目使用 `20001`–`20018`，系统支付渠道使用 `21001`–`21007`。移动端「账单」`99010000`、「我的」`99100000` 和角色 `2`、`3`、`4`、`5` 均由底座预置，由 `default_data_update.up.sql` 调整。移动端根菜单 `99000000` 保留底座的 `ListBaseMenu`、`SubscribeSse`、`Logout`、`GetI18nCustom`，并承接已删除「消息」`99050000`、「消息详情」`99050100` 的通知接口授权；所有移动端角色都包含根菜单，应用壳的通知轮询和 SSE 因此保持有权限。固定 ID、菜单层级、角色 `menus` 以及 `base_i18n.target_id` 必须保持一致。

## 更新和核对

- 修改前读取后端 `Version`，只修改当前版本目录内已有脚本；新增语句按用途归入对应表分块，保持块字典序、固定 ID 升序与每条 SQL 独占一行，译文同步三种语言。[后端迁移规则](../../../AGENTS.md)
- 新环境按顺序执行：`default_data.up.sql`、`default_data_update.up.sql`、`i18n.en-US.up.sql`、`i18n.ja-JP.up.sql`、`i18n.zh-TW.up.sql`；MySQL 环境执行 `mysql/` 下脚本，PostgreSQL 环境执行 `postgres/` 下同名脚本，顺序一致。
- 新增或修改 SQL 时，`mysql/` 与 `postgres/` 必须同步修改并保持语句一一对应；PostgreSQL 的 `base_role` 更新依赖 `jsonb` 转换与数组拼接，`base_menu.meta`、`base_menu.api` 与 `base_role.menus` 按 `json` 列写入。
- 已记录 `v0.0.1` 的库会跳过该版本。存量库如需要新的默认菜单、类目、支付渠道或译文，应在测试环境核对现有固定 ID 和自定义数据后，再补充对应语句。
- 调整 `base_menu`、`base_role` 或 `base_i18n` 前，先在测试库确认底座 `kratos-admin` 的默认菜单、角色和配置 ID 与脚本一致；脚本中的 `DELETE` 仅用于清理已废弃的底座菜单 `99050000`、`99050100`，重复执行无副作用。
- 迁移后核对管理端「记账管理」菜单、移动端底栏「账单」「我的」及其子页面是否可见，并检查默认角色授权、四语言译文和系统类目、支付渠道初始化结果。PostgreSQL 下如 `ledger_category`、`ledger_payment_channel` 的自增序列未覆盖脚本写入的固定 ID，需要另行校准序列后再验证新增记录。

## 迁移边界

- 保留历史版本目录和已经发布的 SQL，不通过修改旧语句修复线上数据；如需修复，先在独立环境准备可审计的补偿 SQL，再由部署平台按版本执行。
- `default_data.up.sql` 只写幂等 `INSERT`（MySQL `INSERT IGNORE` / PostgreSQL `ON CONFLICT DO NOTHING`），`default_data_update.up.sql` 只写 `UPDATE` 和用于清理的 `DELETE`，不写 `INSERT`；两者都不修改 `ledger_*` 表结构。
- 新增表、索引、菜单、权限、默认配置和译文时，保持 SQL 的依赖顺序；先写被引用的数据，再写引用它的数据。同时同步两套方言脚本，保持块头、块顺序、数据值、固定 ID 和语句数量一致（PostgreSQL 不含 `SET NAMES`）。没有对应脚本时先确认，不得自行创建迁移文件或版本目录。
