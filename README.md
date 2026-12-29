# 米罐记账管理系统

项目基于 `kratos-admin v0.1.48`，后端和 API 模块使用 `v0.1.48`，管理端、uni-app 和 Taro 的底座包锁定在 `0.1.48`。本地业务模块为 `manager`，应用和业务包独立维护版本。

管理端通过官方 npm 包加载 RAG 知识库和 BI 分析，模块注册见 `frontend/admin/apps/admin/src/module-manifest.ts`。对应服务由 Admin Backend 提供，无需创建同名本地模块。

## 目录

```text
.
├── backend
│   ├── AGENTS.md
│   ├── api/proto
│   ├── internal/{biz,data,service,server,task,module}
│   ├── configs
│   ├── migration/assets/v0.0.1/{mysql,postgres}
│   ├── scripts
│   └── Makefile
├── frontend
│   ├── AGENTS.md
│   ├── admin/AGENTS.md
│   ├── uni-app/AGENTS.md
│   └── taro-app/AGENTS.md
├── scripts
├── AGENTS.md
├── Makefile
└── README.md
```

前端源码、语言注册和检查构建文件由生成阶段写入；后端业务代码和服务入口属于同一个 Go module。项目只维护自己的业务模块，不修改生成器模板之外的公共运行时。

## 启动与验证

```bash
make -C backend init
make -C frontend init
make -C backend run-only
make gen I18N_OFFLINE=1
make check
```

具体配置位于 `backend/configs`。生产环境应替换示例密钥、数据库和缓存连接信息。

`make gen` 会读取开发库表结构，生成 Go、OpenAPI、Wire 和三端 RPC，最后同步和校验语言包。仅更新接口时可执行 `make -C backend api openapi public-wire wire` 和 `make -C frontend ts`。新增语言用 `make i18n-add I18N_LOCALE=de-DE`，发布前用 `make i18n-check` 核对业务文案、SQL 和多语言 OpenAPI。

## 打包与容器

后端压缩包和镜像都排除开发库配置 `data.yaml` 与本机密钥配置 `key.yaml`。部署时在运行配置目录提供这两个文件，并确认密钥路径在服务运行环境中可读。Docker 使用 `backend/runtime/configs` 挂载到 `/app/configs`。

- `make build-frontend` 构建三个 H5 宿主，分别输出到 `backend/web/{admin,uni-app,taro-app}`。前端构建和开发目标默认先清理旧宿主产物。
- `make package` 先生成 `backend/dist/kratos-nest-ledger-backend-linux-amd64.tar.gz`，再检查并打包三端的私有业务模块。
- `make docker-build` 先构建三个 H5 宿主，再用 Buildx 在镜像内编译后端，默认将 `linux/amd64,linux/arm64` 双架构镜像写入本机。单平台可用 `make docker-build DOCKER_PLATFORM=linux/amd64`，显式指定的 `DOCKER_PLATFORMS` 优先。构建默认沿用本机的 Go 模块代理，可用 `DOCKER_GOPROXY` 覆盖。
- `make docker-config` 首次初始化 `backend/runtime/configs`，并将数据库等服务的本机地址改为 `host.docker.internal`。已有目录会保留，升级时请在宿主机补齐缺少的配置。容器以只读方式挂载该目录。
- `make docker-run APP_ENV=prod` 启动容器，默认映射 HTTP 7001 和 gRPC 6001，可用 `DOCKER_HTTP_PORT` 和 `DOCKER_GRPC_PORT` 覆盖宿主机端口。`make docker-stop` 停止容器，保留宿主机的数据、日志、备份和配置。

### 推送 Docker 镜像

先登录目标仓库并执行 `make docker-build`。构建、运行和推送使用同一个本地镜像，`IMAGE` 默认为 `kratos/kratos-nest-ledger`，`TAG` 默认读取 `backend/internal/const/app.go` 中的 `Version`。构建时若指定了 `IMAGE` 或 `TAG`，运行和推送时使用相同的值。仓库地址不带标签。

| 命令 | 推送目标 |
| --- | --- |
| `make docker-push` | 所有已配置的仓库，默认仅推送到华为云 SWR |
| `make docker-push-hw` | 仅推送到 SWR，`DOCKER_PUSH_IMAGE` 默认为 `swr.cn-north-4.myhuaweicloud.com/liujitcn/$(IMAGE)` |
| `make docker-push-harbor HARBOR_PUSH_IMAGE=harbor.example.com/kratos/kratos-nest-ledger` | 仅推送到指定的 Harbor 仓库 |

推送成功后会删除本地推送标签，最后一个推送目标完成后会删除本地构建镜像标签。

## 版本发布

[CI](.github/workflows/ci.yml) 检查推送到 `main` 的提交和面向 `main` 的拉取请求。[镜像发布](.github/workflows/release.yml) 只在推送与后端版本一致的根标签 `vX.Y.Z` 时，检查并发布 `linux/amd64` 和 `linux/arm64` 镜像到 `swr.cn-north-4.myhuaweicloud.com/liujitcn/kratos/kratos-nest-ledger:X.Y.Z`。

在仓库的 Actions Secrets 中配置 `SWR_USERNAME` 和 `SWR_PASSWORD`。从 Actions 选择「华为云 SWR 镜像发布」并在 `main` 手动运行，可验证登录和双架构构建，不会推送镜像。

```bash
make tag DRY_RUN=1
make tag VERSION=0.0.1
make tag
```

`make tag` 更新 `backend/internal/const/app.go` 的 `Version`，检查国际化、执行后端测试并打包三端业务模块，提交并推送默认分支以及 `vX.Y.Z`、`backend/vX.Y.Z` 两个 tag。不指定版本时依据远端 tag 自动递增，已发布的同一提交只补推缺失的 tag。Docker 镜像默认使用该后端版本作为 tag。前端业务包为私有包，仅支持本地构建和打包。

## 扩展业务模块

开发前先读[项目规则](AGENTS.md)，再按改动范围查阅[后端规则](backend/AGENTS.md)、[前端通用规则](frontend/AGENTS.md) 以及相应端的 `AGENTS.md`。首个业务页面可直接参考官方模块中的页面和请求封装。

新增模块时，在下列目录增加同名业务代码和资源：

```text
backend/api/proto/<module>
backend/internal/{biz,data,service,server,task}/<module>
backend/internal/module
backend/internal/i18n/assets
backend/internal/openapi/assets
```

数据库迁移遵循 `backend/AGENTS.md`，按执行依赖顺序将新增 SQL 追加到对应的已有脚本末尾，不为新模块单独创建迁移文件。

完成 Proto、代码生成、模型注册、迁移和前端 RPC 后，执行 `make -C backend gen`、`make -C backend test` 和 `make -C frontend check`。
