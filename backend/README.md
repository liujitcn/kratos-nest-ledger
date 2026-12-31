# 米罐记账管理系统后端

后端模块为 `github.com/liujitcn/kratos-nest-ledger/backend`，依赖 `kratos-admin/backend` 和 `kratos-admin/backend/api` 的 `v0.1.50`。后端服务入口、业务代码、Proto 和生成文件属于同一 Go 模块。

## 结构

```text
api/proto
internal/{biz,data,service,server,task,module}
configs
migration/assets/v0.0.1/{mysql,postgres}
scripts
Makefile
```

每个业务模块都可以拥有自己的 Proto、模型、Service、Server、Task、国际化、OpenAPI 和迁移资源。`internal/module` 负责汇总各层 ProviderSet。

## 配置和启动

```bash
make init
make run-only
```

配置文件位于 `configs`。运行前准备数据库和缓存，核对 `configs/key.yaml` 的 `file.path`。压缩包与 Docker 镜像不包含 `configs/data.yaml`、`configs/key.yaml` 和本地根密钥，部署时须在运行环境提供对应配置和密钥。

`internal/cmd/server/main.go` 注册 MySQL 和 PostgreSQL 驱动，默认使用 MySQL。需要服务注册时，在 `configs/registry.yaml` 中将 `registry.type` 设为 `consul` 并配置连接地址。启动失败时，入口会记录错误和堆栈。默认 Zap 日志文件为 `logs/info.log`。

## 移动端删除权限升级

个人类目、支付渠道和固定支出规则使用软删除。删除类目或渠道后，历史账目和已有规则仍显示原名称。删除规则时，待确认的生成记录会标为已跳过，已入账的记录和账目保留。

新环境由 `default_data.up.sql` 初始化权限。已有环境升级后，在菜单管理中按下表更新关联接口，保留各菜单的其他授权，再刷新角色权限。旧版已归档的数据保持原状。

| 菜单 | ID | 接口调整 |
| --- | --- | --- |
| 记账类目 | 99102000 | 将归档接口替换为 `/manager.app.v1.LedgerCategoryService/DeleteCategory` |
| 支付渠道 | 99102100 | 将归档接口替换为 `/manager.app.v1.LedgerPaymentChannelService/DeletePaymentChannel` |
| 固定支出 | 99102200 | 增加 `/manager.app.v1.LedgerFixedRuleService/DeleteRule`，保留启用和暂停接口 |

## 开发命令

```bash
make gen
make check
make build
make package-binary
```

`make api` 从 `api/proto` 生成 Go 协议和脱敏包装。`make public-wire wire` 分别刷新模块与服务入口的依赖注入代码。`make package-binary` 将服务程序、运行配置和 `migration/assets` 打入 `dist` 下的压缩包。打包前请核对配置中的凭据和连接信息。三端静态资源和 Docker 镜像由仓库根目录的 Makefile 构建。

标准单表 CRUD 使用管理端代码生成器维护模型、数据层依赖、接口、页面和服务注册，并执行 Go、OpenAPI、脱敏、TypeScript 和 Wire 生成命令。手写扩展仍通过 `internal/data.Models()` 注册模型。Biz 组织和数据库迁移遵循本目录的 [AGENTS.md](AGENTS.md)，`migration/assets/v0.0.1/mysql` 和 `migration/assets/v0.0.1/postgres` 分别维护 MySQL、PostgreSQL 方言脚本。
