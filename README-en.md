English | [简体中文](./README.md)

# ultimateAdmin

**ultimateAdmin** is the embedded management web portal for the **ultimateController** industrial motion controller (git submodule at `admin/`). It can run standalone or embed directly into `uc_agent` via CMake `-DUC_BUILD_ADMIN=ON` (`-tags uc_admin`).

## Features (Phase 1)

- **Users & Casbin RBAC**: User management, roles (`888` super-admin / `889` operator / `890` viewer), dynamic menus, API discovery/sync, operation audit logs, and login logs backed by single-file SQLite (`WAL`, `busy_timeout=5000`, `foreign_keys=1`).
- **Controller Monitoring (L1 + L2)**:
  - **Dashboard**: Node/device contract metadata, `uc_agent` service inventory, PLC & EtherCAT master summaries, and host CPU/memory/uptime KPIs.
  - **Live Monitor**: L1 host telemetry (`gopsutil/v4`, including per-core CPU, memory/swap, cached disk partitions, NIC rates/errors, and thermal sensors); L2 runtime telemetry (EtherCAT master AL state, WKC, DC PLL error charts, slave table, PLC cycle/overrun/task stats, UAP links, and agent stats) over `/api/monitor/ws` (1 Hz `PreparedMessage` broadcast + `5m`/`15m`/`1h` ring buffer).

## Security Defaults

- Defaults to loopback `127.0.0.1:8080`. Expose on non-loopback interfaces only with `tls_enabled: true` and valid PEM cert/key pairs.
- Enforces `0700` data directory permissions (`default: /var/lib/ultimateController/admin`) and `0600` permissions on `admin.db`, `jwt.secret`, and `initial-admin-password.txt`.
- Generates a random 16-character initial admin password in `<data_dir>/initial-admin-password.txt` when `init_password` is unset.
- Authenticates `/api/monitor/ws` via `Sec-WebSocket-Protocol: bearer, <token>`, `x-token` header, or same-origin cookie checks (`?token=` query strings are ignored and rejected with `401` when no header, subprotocol, or same-origin cookie credential is supplied).
- Serves the SPA from Go `embed.FS` (`server/webdist/dist`) or an external `web_dir` confined via `os.OpenRoot`.

## Build & Test

- **Frontend Stack**: Vue 3 + Vite + Siemens Industrial Experience (`@siemens/ix` v6) + `@siemens/ix-icons` + tree-shaken ECharts 6 (`@siemens/ix-echarts`, dark-first `community` theme with light/system switching, 100% offline).
- **Build & Test**:

```bash
cd admin/web
npm ci && npm run build
node --test tests/*.test.mjs

cd ../server
go test -race -count=1 ./...
```

Go version (`1.26.0`) and shared Go module dependencies in `admin/server/go.mod` stay aligned with `agent/go.mod`. For offline or cross-compile agent builds with pre-synced `admin/server/webdist/dist`, configure CMake with `-DUC_BUILD_ADMIN=ON -DUC_BUILD_ADMIN_FRONTEND=OFF`.

## Upstream Attribution

Derived from [gin-vue-admin](https://github.com/flipped-aurora/gin-vue-admin) under the MIT License; upstream license and copyright attributions are preserved.
