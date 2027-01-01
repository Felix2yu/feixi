# AGENTS.md（feixi）

跨仓库契约以 `Felix2yu/.github` 为准，尤其是 `docs/api-contract.md`、`docs/backup.md`、
`docs/makefile.md`、`docs/build-script.md`。

## 项目概览

飞檄（feixi）是定时任务 / 守护进程的死信开关：检查项到点未 ping 即告警，带状态徽章、
对外状态页与通知重试。Go 1.27（chi + modernc SQLite 纯 Go 驱动），单二进制内嵌 Svelte 5
（SvelteKit 3 + adapter-static）前端产物；通知走 apprise URL。

## 目录

- `cmd/feixi/`：唯一 main 包（`backup` 子命令入口）
- `internal/server/`：HTTP 路由、鉴权与 API/前端接口
- `internal/store/`：SQLite 存储与迁移
- `internal/engine/`、`internal/daemon/`、`internal/cronex/`：调度、状态判定与 cron 解析
- `internal/ping/`、`internal/notify/`：ping 处理与通知投递
- `internal/badge/`、`internal/format/`、`internal/tzutil/`、`internal/safenet/`、`internal/hcimport/`
- `web/`：Svelte 前端（SvelteKit 3 文件路由 + adapter-static，构建产物进 `internal/web/dist`，`go:embed` 嵌入）

## 命令

```bash
make web     # pnpm install + 构建前端，拷进 internal/web/dist
make build   # 编译二进制（bin/feixi）
make run     # 编译并启动
make dev     # 只起后端，前端另跑 pnpm dev
make test    # 运行测试
make lint    # vet / 静态检查
make fmt     # gofmt
make docker  # 构建镜像
```

前端一律用 pnpm，不生成其它 lock 文件。

## HTTP 与运维契约

- 存量多版本 API 路径 `/api/v1|v2|v3` 共用实现，保留现状；必须保留免鉴权 `GET /healthz`。
- 错误体保持本仓既有 JSON 格式；面向用户的校验错误保留中文原文，内部错误写日志且
  不回传 `err.Error()`；5xx 只给通用文案。
- `backup` 子命令：只读打开 SQLite，`VACUUM INTO` 到 stdout，日志走 stderr。
- 环境变量统一 `FEIXI_` 前缀（如 `FEIXI_NAG_PERIOD` 等），新增配置遵守该前缀。

## 改动后自查

1. `gofmt -l ./cmd ./internal` 无输出
2. `go vet ./...`
3. `go test ./...`
4. 前端改动至少运行 `make web` 确认嵌入产物同步

## 不要做

- 不要在 `/api`、`/front`、`/ping` 上擅自加鉴权或改名（定位内网开放，公网靠反代）。
- 不要改变既有状态语义（持久态仅成功/开始/日志/失败，延迟与运行中为派生态）。
- 不要把内部错误细节拼进 5xx 响应体。
