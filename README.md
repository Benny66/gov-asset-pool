# 公物仓 · 国有资产业务管理平台

> 面向机关事业单位的**国有资产共享调剂一体化平台**：覆盖资产建档、一物一码、盘点、公物仓上架审核、跨单位调剂调拨、签收归档、统计报表与站内消息完整业务闭环。Go + Gin + GORM 后端，Vue3 管理端 / 移动 H5 / 微信小程序三端协同，单进程即可部署。

---

## 平台能力一览

| 业务域 | 能力 |
|---|---|
| 📦 资产档案 | 台账 CRUD、分类专属字段、资产编码规则、批量改状态、照片与标签、Excel 模板导入 / 预览 / 导出、一物一码二维码 |
| ✅ 资产盘点 | 建盘点任务、逐项核对（正常 / 异常）、盘点导出、任务自动汇总 |
| 🏬 公物仓 | 闲置资产上架、上架审核、共享池浏览与智能推荐、快速申请、下架 |
| 🔁 调剂调拨 | 调出确认 → 审核 → 线下交付（自取 / 配送）→ 签收留痕，流转节点全程追溯，调拨单可打印 / 扫码查看 |
| 💬 消息中心 | 待办 / 结果 / 签收提醒三类站内消息，未读数、一键已读 |
| 📊 统计报表 | 资产看板、资产明细 / 调剂单 / 闲置资产三类导出 |
| 🧭 新手入门 | 按角色展示操作路径，降低上手成本 |
| ⚙️ 系统管理 | 用户、角色、权限（RBAC）、单位、地点与部门、字典（Excel 导入导出）、编码规则、操作日志 |

平台内置 **4 类角色**（`admin` 超级管理员、`asset_admin` 资产管理员、`transfer_auditor` 调剂审核员、`applicant` 普通经办人），权限码粒度到「资源:动作」，受保护路由统一由后端护栏校验；开箱即写的演示数据让用户登录后即可看到完整业务链路。

---

## 业务闭环

```
资产建档 ──► 一物一码 ──► 日常盘点 ──► 闲置上架 ──► 上架审核
                                                      │
                                                      ▼
     报表统计 ◄── 签收归档 ◄── 线下交付 ◄── 调剂审批 ◄── 共享池申请 / 智能推荐
```

- 每件资产生成唯一资产编号与二维码 token，手机扫码可免登录查看资产信息（最小披露）。
- 调剂单经「调出确认 → 审核 → 交付 → 签收」四步闭环，签收后自动生成调入方资产档案，留流转节点与签收照片。
- 调剂单审批通过后生成公开摘要 token，扫码或链接即可查看，无需登录。

---

## 技术架构

```
                    ┌──────────────────────────────────────┐
                    │        统一协议 / 横切能力            │
                    │  JSON 响应 · JWT 鉴权 · RBAC · 日志   │
                    │  品牌配置 · 架构护栏 · Excel 导入导出 │
                    └──────────────────────────────────────┘
                                       │
        ┌──────────────┬───────────────┼───────────────┬──────────────┐
        ▼              ▼               ▼               ▼              ▼
   backend/        frontend/       mobile/         miniapp/      deploy/
  Go + Gin +      Vue3 +          Vue3 + Vant     uniapp +       单进程打包
  GORM            Element Plus    移动 H5          Vue3           与部署脚本
  SQLite/MySQL    Pinia           Pinia           微信小程序
```

| 层 | 技术栈 |
|---|---|
| 后端 | Go 1.21+ / Gin / GORM / SQLite（纯 Go 驱动，WAL）+ MySQL 双驱动 / JWT / bcrypt / yaml / excelize |
| 管理端 | Vue3 / Vite / Element Plus / Pinia / Vue Router / axios / dayjs / qrcode（本地离线生成二维码） |
| 移动端 | Vue3 / Vite / Vant / Pinia / Vue Router / axios（端口 5174） |
| 小程序 | uniapp / Vue3 / Pinia / uni-mp-weixin（微信 mp-weixin） |
| 存储 | 默认 SQLite 单文件（零外部依赖）；可切换 MySQL |

依赖清单的唯一真相见 [`deps.yaml`](deps.yaml)：新增依赖 MUST 在此登记并附理由，`make test` 会双向校验防止漏登记或僵尸条目。

---

## 快速开始

### 环境要求

| 工具 | 版本 |
|---|---|
| Go | ≥ 1.21 |
| Node.js | ≥ 18 |
| npm | ≥ 9 |

### 1. 启动后端

```bash
cd backend
cp config.example.yaml config.yaml   # 可选：按需修改端口、数据库、品牌
go mod tidy
go run main.go                       # 或在仓库根目录执行 make dev-backend
```

服务默认监听 `http://localhost:8080`。首次启动自动迁移建表、幂等写入基础数据（角色、权限、字典、用户），并在空库时写入演示数据。

### 2. 启动管理端

```bash
cd frontend
npm install
npm run dev                          # 或根目录 make dev-frontend
```

访问 <http://localhost:5173>，使用 `admin / admin123` 登录。dev 环境已代理 `/api`、`/static` 到后端 8080。

### 3. 登录即可体验

用管理员登录后可看到完整业务链路；也可切换下方演示账号体验不同角色视角：

| 账号 | 角色 | 说明 |
|---|---|---|
| `admin` / `admin123` | 超级管理员 | 全权限 |
| `asset_admin_demo` / `123456` | 资产管理员 | 调出方，资产建档 / 上架 |
| `transfer_auditor_demo` / `123456` | 调剂审核员 | 上架审核与调剂审批 |
| `applicant_demo` / `123456` | 普通经办人 | 调入方，发起调剂申请 |
| `asset_admin2_demo` / `123456` | 资产管理员 | 调入方，签收资产 |

> 演示数据只在业务表为空时写入一次；设置环境变量 `GOV_ASSET_POOL_DEMO_SEED=off` 可关闭，生产环境建议关闭。

### 4.（可选）启动移动端与小程序

```bash
# 移动 H5（http://localhost:5174，地址由 mobile/.env 的 VITE_API_BASE 决定）
cd mobile && npm install && npm run dev

# 微信小程序
cd miniapp && npm install && npm run build:mp-weixin
# 用微信开发者工具导入 miniapp/dist/dev/mp-weixin/
```

小程序需在 `miniapp/src/manifest.json` 填 `appid`；真机联调时 `VITE_API_BASE` 需为后端 HTTPS 域名并配置 request 合法域名。微信登录 `/api/auth/mp-login` 需在 `config.yaml` 的 `wechat` 段填 `app_id` / `secret`，不配置不影响其他功能。

---

## 核心业务说明

**资产编码与一物一码**：`系统管理 → 编码规则` 可配置资产编号前缀、年份、流水位宽并实时预览；建档时自动生成编号与二维码 token。资产详情支持多张照片（最多 9 张）、分类专属字段、存放地点与部门主数据联动。

**公物仓与调剂**：资产管理员将闲置资产上架 → 审核员审核通过后进入共享池 → 经办人从共享池快速申请调剂 → 调出方确认 → 审核员审批 → 线下交付（自取 / 配送，配送需填期望日期）→ 调入方签收（支持签收照片）→ 系统自动生成调入方资产档案。全流程写流转节点，消息中心实时推送待办与结果。

**扫码免登录页**：资产二维码打开 `/public/asset/:token`（最小披露字段）；调剂单公开摘要为 `/public/transfer/:token`；调拨单打印页 `/print/transfer/:id` 可直接浏览器打印或另存 PDF。

**统计报表**：资产看板汇总存量 / 闲置 / 调剂数据，支持按单位、状态筛选，并提供资产明细、调剂单、闲置资产三类 Excel 导出。

---

## 统一命令入口

根目录 `Makefile` 收编所有命令：

```bash
make test                            # 后端全部测试（含 internal/guard 架构护栏）
make lint                            # go vet + 四端 ESLint（含菜单归组规则）
make smoke                           # 冒烟：构建 → 启动 → 登录 → 受保护路由 → 断言 → 清理
make e2e                             # Playwright 6 条关键路径 E2E（自动拉起前后端、独立端口与临时库）
make gen name=<模块> [group=<分组>]   # 从 _example/ 黄金范例生成新业务模块骨架并自动接线
make init name=<项目> [app_name=...]  # 一键初始化新项目（改模块名 / 包名 / 品牌 / 密钥 / 端口）
make package [TARGET=--linux]        # 多平台部署包（默认本地平台，另支持 --windows）
make dev                             # 并行启动后端 + 前端（Ctrl-C 同时退出）
make dev-mp / build-mp               # 小程序开发 / 构建 mp-weixin 产物
```

---

## 工程护栏

架构约定被「编译」成会失败的检查，靠自动化而不是人工 review 保证一致性：

- **后端护栏**（`backend/internal/guard/`，`make test` 强制）：三层职责不得越界、响应 MUST 走统一封装、受保护路由权限码 MUST 已注册、模型 MUST 内嵌 `BaseModel`、依赖 MUST 在 `deps.yaml` 登记等。
- **前端护栏**（根 `eslint.config.js`，`make lint` 强制）：禁止直接 `import axios`（走 `@/utils/request`）、状态管理目录统一 `stores/`、菜单 MUST 归入两级分组等。
- **端到端**（`make e2e`）：登录落地页、资产建档与二维码、共享池快速申请、调剂待办工作台、报表导出、新手引导层级共 6 条关键路径。

---

## 配置与部署

配置文件 `backend/config.yaml`（未纳入版本控制，从 `config.example.yaml` 复制）支持三层覆盖：**默认值 → YAML → 环境变量**。关键项：

- `server.port` / `server.mode`：监听端口与运行模式（部署用 `release`）。
- `database.type` / `sqlite.dsn` 或 `mysql.*`：切换数据库。
- `jwt.secret` / `expire_seconds`：**部署前务必替换密钥**。
- `app.*`：系统名称、副标题、页脚、logo、favicon、登录背景图（放 `backend/static/`）。
- `wechat.*`：小程序登录凭证（可选，敏感信息避免放环境变量）。

打包部署：

```bash
make package TARGET=--linux          # 生成 deploy/ 部署包（后端二进制 + 前端产物 + 配置 + 启动脚本）
cd deploy && ./start.sh              # 单进程托管桌面端 /、移动端 /m/ 与静态资源，SPA 自动回退
```

---

## 目录结构

```
gov-asset-pool/
├── Makefile / deps.yaml / AGENTS.md     # 命令入口 / 依赖登记 / 跨端开发宪法
├── contracts/openapi.yaml              # 接口契约
├── scripts/                            # init.sh 初始化 / package.sh 打包
├── docs/                               # 规范文档与界面截图
├── openspec/                           # 变更提案与已生效规格（changes / specs）
├── backend/                            # Go 后端
│   ├── main.go / config / database     # 入口 / 配置 / 迁移与基础数据
│   ├── models / services / controllers # 三层：数据模型 / 业务 / 接口
│   ├── middleware / router / utils     # JWT·日志·权限 / 路由接线 / 响应封装
│   ├── internal/guard / demoseed       # 架构护栏测试 / 演示数据
│   ├── scripts/                        # gen-module.sh 生成器 / smoke.sh
│   └── static/                         # 品牌资源与上传目录
├── frontend/                           # Web 管理端（Vue3 + Element Plus）
│   └── src/views/                      # asset / pool / transfer / report / notice / guide / system / public
├── mobile/                             # 移动端 H5（Vue3 + Vant）
├── miniapp/                            # 微信小程序（uniapp）
└── deploy/                             # 打包产物（gitignore）
```

> 新增业务模块 MUST 参考 `backend/_example/`（唯一黄金范例），优先用 `make gen` 生成骨架。详细约定见 [`docs/map.md`](docs/map.md) 与 [`AGENTS.md`](AGENTS.md)。

---

## 文档导航

| 想了解 | 阅读 |
|---|---|
| 跨端铁律 / 依赖登记 / 验证入口 | [`AGENTS.md`](AGENTS.md) |
| 后端分层 / RBAC 接线 / 数据库 | [`backend/CLAUDE.md`](backend/CLAUDE.md) |
| 前端请求封装 / 菜单结构 / 命名 | [`frontend/CLAUDE.md`](frontend/CLAUDE.md) |
| 代码导航地图 | [`docs/map.md`](docs/map.md) |
| 接口契约 | [`contracts/openapi.yaml`](contracts/openapi.yaml) |
| 协议 / 鉴权 / 规范 / 配置 / 依赖 | `docs/API协议.md`、`docs/鉴权与权限.md`、`docs/代码规范.md`、`docs/后端分层规范.md`、`docs/配置体系.md`、`docs/依赖管理.md` |
| 业务规格（资产 / 公物仓 / 调剂 / 报表等） | [`openspec/specs/`](openspec/specs/) |

---

## License

[MIT](./LICENSE) © Benny66
