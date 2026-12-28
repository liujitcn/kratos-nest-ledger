# 业务表与初始化数据

`manager` 在默认数据源注册 11 张 `ledger_*` 业务表。表清单见 [GORM_TABLE](../backend/Makefile) 和 [Models](../backend/internal/data/gen/data/data.go)。用户、租户、角色、文件、菜单和任务调度复用底座。下文按模型说明业务列、索引及写入关系。

## 关联关系

```mermaid
erDiagram
    ledger_category ||--o{ ledger_transaction : "类目"
    ledger_payment_channel o|--o{ ledger_transaction : "可选渠道"
    ledger_transaction ||--o{ ledger_transaction_history : "操作快照"
    ledger_family ||--|{ ledger_family_member : "成员和申请"
    ledger_category ||--o{ ledger_fixed_rule : "支出类目"
    ledger_payment_channel o|--o{ ledger_fixed_rule : "可选渠道"
    ledger_fixed_rule ||--o{ ledger_fixed_occurrence : "计划日期"
    ledger_fixed_occurrence o|--o| ledger_transaction : "入账"
    ledger_category ||--o{ ledger_category_migration : "源或目标"
    ledger_category_migration ||--|{ ledger_category_migration_item : "批次明细"
    ledger_transaction ||--o{ ledger_category_migration_item : "迁移轨迹"
    ledger_budget {
        bigint scope_id
        date budget_month
        bigint amount
    }
```

图中连线表示业务引用。家庭汇总用 `ledger_family_member.user_id` 匹配 `ledger_transaction.created_by`，个人预算用 `scope_id` 匹配同一归属人。两种查询都限定租户，家庭关系和预算月份各自决定统计区间。

## 公共字段

| 字段 | 模型类型与含义 |
| --- | --- |
| `id`、`tenant_id` | 每张表都有 `bigint` 自增主键及租户 ID。跨表查询同时核对租户。 |
| `created_at`、`deleted_at` | 每张表都有创建时间和毫秒级软删除标记，`deleted_at = 0` 表示未删除。流水的 `created_at` 存交易发生时间。 |
| `created_by`、`updated_by`、`updated_at` | 流水、类目、渠道、预算、家庭、成员、固定规则和迁移批次带这三列。发生记录另有 `updated_at`，操作人用 `confirmed_by`。 |

金额使用 `bigint`，单位为分。业务 ID 使用 `bigint`，状态和枚举通常使用 `smallint`。下表中的「时间」对应 Go `time.Time`，「日期」对应数据库 `date`。通用枚举见 [common.proto](../backend/api/proto/manager/common/v1/common.proto)。每张表标题链接到具体模型，可查列类型、可空性和索引名称。

## 流水与预算

### [ledger_transaction](../backend/internal/data/gen/models/ledger_transaction.gen.go) 交易流水

| 字段 | 含义 |
| --- | --- |
| `direction`、`amount` | `1` 支出，`2` 收入。金额使用正数。 |
| `category_id`、`payment_channel_id` | 类目必须匹配方向。`payment_channel_id = 0` 表示未指定渠道。 |
| `attachment_paths` | JSON 路径数组，空数组为 `[]`。应用端上传图片后将路径写入本列。 |
| `created_by`、`created_at` | 归属用户和发生时间。修改日期、补记、固定支出入账都使用这一时间参与汇总。 |

按用户、类目和渠道各有一条索引，列顺序分别为 `(tenant_id, created_by, created_at, deleted_at)`、`(tenant_id, category_id, created_at, deleted_at)`、`(tenant_id, payment_channel_id, created_at, deleted_at)`。

### [ledger_transaction_history](../backend/internal/data/gen/models/ledger_transaction_history.gen.go) 交易修改历史

| 字段 | 含义 |
| --- | --- |
| `transaction_id`、`action` | 流水 ID，`1` 创建、`2` 修改、`3` 删除。 |
| `before_snapshot`、`after_snapshot` | 可空 JSON。创建前、删除后的快照写 `{}`，修改保存前后两份流水快照。 |
| `changed_by`、`changed_at`、`change_reason` | 操作人、实际操作时间、可空的修改原因（最多 255 字符）。 |

按 `(tenant_id, transaction_id, changed_at)` 和 `(tenant_id, changed_by, changed_at)` 建索引。交易删除后历史仍在，应用端历史接口会先读取有效流水并检查本人归属。批量类目迁移通过迁移明细追溯。

### [ledger_budget](../backend/internal/data/gen/models/ledger_budget.gen.go) 月度预算

| 字段 | 含义 |
| --- | --- |
| `scope_type`、`scope_id` | 当前写入个人范围 `1` 和当前用户 ID。契约还定义了家庭范围 `2`，业务接口只接受个人预算。 |
| `budget_month`、`amount` | 月初日期和预算金额。已用、剩余和日均可用在查询时计算。 |

唯一索引为 `(tenant_id, scope_type, scope_id, budget_month, deleted_at)`，同一范围同一月份只保留一条有效预算。

## 类目与支付渠道

[ledger_category](../backend/internal/data/gen/models/ledger_category.gen.go) 和 [ledger_payment_channel](../backend/internal/data/gen/models/ledger_payment_channel.gen.go) 分别保存记账类目和支付渠道。两表共用归属、名称、排序、状态和图标字段。

| 字段 | 含义 |
| --- | --- |
| `owner_type`、`created_by` | `1` 系统，`2` 个人。系统项按租户共享，个人项归创建人。 |
| `direction` | 仅类目有此列，收支取值与流水一致。 |
| `name`、`sort_order`、`status` | 名称最多 64 字符，排序为整数，`1` 启用、`2` 归档。软删除另用 `deleted_at`。 |
| `icon_type`、`icon` | `1` 图标键，`2` 图片路径。`icon` 可空，最多 1024 字符。 |

| 表 | 唯一索引 | 查询索引 |
| --- | --- | --- |
| 类目 | `(tenant_id, owner_type, created_by, direction, name, deleted_at)` | `(tenant_id, owner_type, created_by, direction, status, sort_order, deleted_at)` |
| 渠道 | `(tenant_id, owner_type, created_by, name, deleted_at)` | `(tenant_id, owner_type, created_by, status, sort_order, deleted_at)` |

两个唯一索引都包含创建人。应用端选项查询合并启用的系统项和本人项。历史流水回查使用 `Unscoped()` 并限定租户与关联 ID，保留已软删除项的显示信息。

## 家庭与成员

### [ledger_family](../backend/internal/data/gen/models/ledger_family.gen.go) 家庭

| 字段 | 含义 |
| --- | --- |
| `name`、`status`、`created_by` | 名称最多 128 字符。`1` 正常、`2` 归档。创建者同时拥有一条创建者成员关系。 |
| `invite_key`、`invite_version`、`invite_expires_at` | 邀请签名密钥、当前版本和可空的过期时间。刷新时版本递增，成功申请或解散时清空有效期。 |

创建者查询索引为 `(tenant_id, created_by, deleted_at)`。

### [ledger_family_member](../backend/internal/data/gen/models/ledger_family_member.gen.go) 成员和加入申请

| 字段 | 含义 |
| --- | --- |
| `family_id`、`user_id`、`role` | 家庭、用户及角色。`1` 创建者、`2` 普通成员。 |
| `status` | `1` 有效、`2` 已退出、`3` 已撤销、`4` 待审批、`5` 已拒绝、`6` 已撤回、`7` 已过期。 |
| `occupied_user_id` | 有效和待审批时填用户 ID，关系结束时写 `NULL`。 |
| `applied_at`、`application_version` | 申请时间可空。首次申请版本为 1，复用历史关系再次申请时递增。 |
| `visible_from`、`visible_until` | 可空日期，限定该成员的流水可共享区间。 |
| `joined_at`、`left_at` | 加入和离开时间，均可空。 |

- `(tenant_id, family_id, user_id, deleted_at)` 唯一，使再次申请可以复用同一家庭内的成员行。
- `(tenant_id, occupied_user_id)` 唯一，限制同一租户内一个用户只能占用一个有效或待审名额。多个已结束关系可以同时保留空占位。
- `(tenant_id, user_id, status, deleted_at)` 用于按用户和状态检索关系。

## 固定支出

### [ledger_fixed_rule](../backend/internal/data/gen/models/ledger_fixed_rule.gen.go) 周期规则

| 字段 | 含义 |
| --- | --- |
| `user_id`、`name`、`amount` | 规则归属人、名称（最多 128 字符）和支出金额。 |
| `category_id`、`payment_channel_id` | 使用支出类目，渠道可填 0。 |
| `frequency`、`rule_text`、`next_occurrence_on` | `1` 每日、`2` 每周、`3` 每月、`4` 每年。`rule_text` 为说明，最多 128 字符。调度依据周期与下次发生日期。 |
| `action`、`enabled` | `action` 为 `1` 待确认、`2` 自动记账。`enabled` 在表内用 `1` 启用、`2` 暂停，接口使用布尔值。 |

规则列表索引为 `(tenant_id, user_id, enabled, next_occurrence_on, deleted_at)`。

### [ledger_fixed_occurrence](../backend/internal/data/gen/models/ledger_fixed_occurrence.gen.go) 发生记录

| 字段 | 含义 |
| --- | --- |
| `rule_id`、`user_id`、`occurrence_on` | 规则、归属人和计划发生日期。 |
| `status` | `1` 待确认、`2` 已确认、`3` 已自动记账、`4` 已跳过、`5` 失败。扫描失败时由事务回滚并记录任务日志。 |
| `transaction_id`、`idempotency_key` | 入账后关联流水，幂等键最多 160 字符。未入账时业务层按无正数流水 ID 处理。 |
| `confirmed_by`、`confirmed_at`、`error_message` | 人工确认或跳过的操作人和时间、错误说明（最多 512 字符），均可空。 |

唯一索引分别为 `(tenant_id, rule_id, occurrence_on, deleted_at)`、`(tenant_id, idempotency_key, deleted_at)`。列表索引为 `(tenant_id, user_id, occurrence_on, status, deleted_at)`。发生记录通过流水或当前规则查询金额，处理过程见[固定支出如何入账](系统总体设计.md#固定支出如何入账)。

## 类目迁移

### [ledger_category_migration](../backend/internal/data/gen/models/ledger_category_migration.gen.go) 迁移批次

| 字段 | 含义 |
| --- | --- |
| `user_id`、`source_category_id`、`target_category_id` | 发起人和两个不同的同方向类目。 |
| `mode`、`status` | 范围 `1` 全部、`2` 选中。当前同步成功提交时批次状态为 `2`。 |
| `requested_count`、`success_count`、`failed_count` | 记录实际命中数、成功数和失败数。提交成功时命中数等于成功数，失败数为 0。 |
| `request_id`、`error_message` | 客户端请求号最多 128 字符，错误说明可空、最多 512 字符。 |

唯一索引为 `(tenant_id, user_id, request_id, deleted_at)`，用户查询索引为 `(tenant_id, user_id, created_at, deleted_at)`。

### [ledger_category_migration_item](../backend/internal/data/gen/models/ledger_category_migration_item.gen.go) 逐笔迁移明细

| 字段 | 含义 |
| --- | --- |
| `migration_id`、`transaction_id` | 迁移批次和被修改的流水。 |
| `from_category_id`、`to_category_id` | 迁移前、后的类目 ID。 |
| `status`、`error_message` | 当前成功明细状态为 `1`。错误说明可空、最多 512 字符。 |

唯一索引为 `(tenant_id, migration_id, transaction_id, deleted_at)`。按 `(tenant_id, transaction_id, created_at)` 可追溯同一笔流水历次类目迁移。

## 初始化和已有数据库

[项目资源](../backend/internal/module/resources.go)将模型注册到默认数据源。开启 `enable_migrate` 后由框架处理模型迁移。初始化 SQL 通过 [migration.go](../backend/migration/migration.go) 嵌入，按 `admin` 在前、`kratos-nest-ledger-backend` 在后的顺序执行。

| 资源 | 当前内容 |
| --- | --- |
| `default_data.up.sql` | 字典、固定支出任务、菜单和按钮。租户 1 预置系统类目 `20001` 至 `20018`（12 个支出、6 个收入）和渠道 `21001` 至 `21007`。 |
| `default_data_update.up.sql` | 调整底座配置及译文、移动端底栏、通知接口和角色菜单。 |
| `i18n.en-US.up.sql`、`i18n.ja-JP.up.sql`、`i18n.zh-TW.up.sql` | 初始化字典、字典项、任务和菜单译文。简体中文为源语言。 |

[MySQL](../backend/migration/assets/v0.0.1/mysql) 和 [PostgreSQL](../backend/migration/assets/v0.0.1/postgres) 各维护一套脚本。已记录本模块 `v0.0.1` 的环境会跳过该版本。升级时按[接口与权限](接口与权限.md)核对实际菜单、角色和固定支出任务。新增业务表时先准备开发库结构，再同步 `GORM_TABLE` 并用项目命令生成模型。详见[迁移规则](../backend/AGENTS.md)和[开发与部署指南](开发与部署指南.md)。
