[English](./README-en.md) | 简体中文

# ultimateAdmin

**ultimateAdmin** 是 **ultimateController** 工业运动控制器的嵌入式设备管理门户（Git 子模块：`admin/`），可独立运行或通过 CMake `-DUC_BUILD_ADMIN=ON`（Go 构建标签 `-tags uc_admin`）直接内嵌到 `uc_agent` 服务生命周期中发布。

## 核心能力（Phase 1）

- **用户与 RBAC 权限管理**：
  - 用户、角色（`888` 超级管理员 / `889` 运维工程师 / `890` 只读观察者）、动态菜单与按钮权限、API 同步、操作审计日志、登录日志。
  - SQLite 单机持久化（`WAL`、`busy_timeout=5000`、`foreign_keys=1`），无外部数据库或 Redis 依赖。
- **工业控制器监控（L1 + L2）**：
  - **设备概览（Dashboard）**：节点/主机信息、`agentVersion` / `DeviceContract`、子服务状态清单、PLC 与 EtherCAT 主站摘要，以及宿主机 CPU / 内存 / 运行时长 KPI。
  - **实时监控（Monitor）**：L1 宿主机资源（`gopsutil/v4`，含 CPU 总核与逐核、Load、内存/Swap、磁盘、网卡速率与错包、热传感器温度）；L2 控制器运行态（EtherCAT 主站 AL 状态/WKC/PLL 误差曲线/从站列表、PLC 状态与 IEC 任务周期/超限/抖动、UAP 控制块及 Agent 内部统计）。
  - WebSocket 实时推流（`/api/monitor/ws`，1Hz 采样、`PreparedMessage` 广播、历史窗口 `5m`/`15m`/`1h`）。

## 安全默认配置

- 默认仅监听回环地址 `127.0.0.1:8080`；如需跨网段访问，请显式配置监听地址并启用 `tls_enabled` + 合法 PEM 证书/私钥。
- 数据目录（默认 `/var/lib/ultimateController/admin`）与密钥文件采用最小权限（目录 `0700`，`admin.db` / `jwt.secret` / `initial-admin-password.txt` 为 `0600`）。
- 首次初始化若未配置 `init_password`，会自动生成 16 位密码随机初始口令并写入 `<data_dir>/initial-admin-password.txt`，请首次登录后立即修改密码。
- WebSocket 鉴权支持 `Sec-WebSocket-Protocol: bearer, <token>`、`x-token` 请求头或同源 Cookie 校验（已禁用 URL `?token=` 查询参数传递凭证）。
- 静态资源支持通过 Go `embed.FS`（`server/webdist/dist`）内嵌分发，也可通过 `admin.web_dir`（基于 `os.OpenRoot` 安全挂载）指定外部目录。

## 目录结构

| 路径 | 说明 |
| --- | --- |
| `server/` | Go（`1.26.0`，与 `agent/go.mod` 版本及共享依赖锁定对齐）后端服务、`embedded` 嵌入包与 SQLite/Casbin/Monitor Hub |
| `server/embedded/` | 面向 `uc_agent` 的进程内服务封装（`New` / `Start` / `Stop`） |
| `server/controller/` | L1 `OSCollector`、L2 `ControllerProvider` 接口、环形缓冲区、`Hub` 与 `/api/monitor/ws` |
| `web/` | Vue 3 + Vite + Siemens Industrial Experience (`@siemens/ix` v6) + `@siemens/ix-icons` + 按需 ECharts 6 (`@siemens/ix-echarts`) 前端工作台（默认 Community Dark 工业主题，离线无外网图标依赖） |

## 构建与测试

```bash
# 前端构建并同步产物到 server/webdist/dist（内含 Node 单元测试）
cd admin/web
npm ci && npm run build
node --test tests/*.test.mjs

# 后端（Go 1.26.0，与 agent/go.mod 对齐）
cd ../server
go test -race -count=1 ./...

# 作为 uc_agent 内嵌服务联编（需先编好 HAL 等依赖）
cmake -B build -DUC_BUILD_ADMIN=ON
cmake --build build --target uc_agent -j3
```

在离线或交叉编译环境中，可预先生成 `admin/server/webdist/dist/`，再以 `-DUC_BUILD_ADMIN_FRONTEND=OFF` 跳过 `npm` 构建前端。

## 开源致谢

本项目管理后台基座基于 [gin-vue-admin](https://github.com/flipped-aurora/gin-vue-admin)（MIT License）演进与定制，并保留原有版权归属与开源协议条款。
