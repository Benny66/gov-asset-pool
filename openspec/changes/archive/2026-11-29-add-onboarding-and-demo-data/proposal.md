# 提案：示例数据、角色引导与新手不迷路

## Why

系统已经跑通「资产入库 → 置闲置 → 上架 → 审核 → 共享池申请 → 调出确认 → 审批 → 签收」的完整闭环（一期 MVP、二期交互增强、三期品牌与导航），但**交付、演示、新人上手**三件事同时卡在同一个地方：库是空的、指引是散的。

具体四个缺口：

1. **空库只有 `admin` 一个账号**。`backend/database/database.go` 已定义 5 个角色、42 个权限码，但只有 1 个用户、1 个单位（`SYS`）、0 条业务数据。结果是：客户拿到系统点进去看到一张空看板；跨单位调剂这条最有价值的主线（要求「不能申请本单位资产」）**根本无法演示**，因为只有一个单位；新增的 `asset_admin` / `transfer_auditor` / `applicant` 三个角色没有任何账号，权限差异看得见、摸不着。
2. **四类角色不知道自己的活儿从哪开始**。角色、权限码、菜单都是给熟练用户的：资产管理员登录后看板能看，但「我要上架一个资产」应该先点哪里、点完看到什么，系统里没有任何一处说明。
3. **引导只有弹窗**。现有的提示都是 `ElMessage` / `ElMessageBox` 级别的瞬时提示，关掉即消失，且说明的是「刚才那次操作」，不是「你现在该做什么」。首次使用者退不出「我该先点什么」的困境。
4. **字典覆盖不全**。单位类型（区/镇、单位）、调剂交付方式（自取/配送）、常用调剂用途在当前代码里是**页面内硬编码常量**，改口径要改前端，也无法在字典管理里维护。

本期把「一个新人 / 一个新部署，从登录到跑完一条调剂链路」变成无需人工指导的路径。

## What Changes

- **示例数据（demo-seed-data）**：启动初始化流程在既有种子的同一处接入一个**空库门禁**——`assets`、`pool_listings`、`transfers` 三张业务表全空时才写入整套示例数据：示例单位 2 个（`DEMO1`/`DEMO2`，构成「调出方 → 调入方」的跨单位关系）、示例账号 4 个（资产管理员 ×2、调剂审核员 ×1、经办人 ×1，密码统一 `123456`，`admin` 保持 `admin123`）、示例资产 15 条（覆盖 5 个类别 × 5 个状态，编号走既有 `GenerateAssetNo` 自动生成规则）、示例上架单 6 条（含待审核、**已通过（L5，共享池唯一可申请卡片）**、已锁定与已关闭）、示例调剂单 4 条（含待调出确认 / 待审核 / 已通过 / 已签收，且与资产、上架单状态自洽）、盘点任务 1 个（`ongoing`，绑定 5 条资产、5 条 `pending` 盘点项）、示例消息 4 条（含待办 / 审批结果 / 签收提醒）。**任一业务表已有数据则整批跳过，一行都不写**；`SYS` 单位与 `admin` 属系统内置数据，不计入判定；`GOV_ASSET_POOL_DEMO_SEED=off` 时即使空库也不写。
- **角色引导（role-onboarding）**：按权限码确定性解析出 4 类角色（管理员 / 资产管理员 / 调剂审核员 / 经办人，外加只读兜底「巡检」），每类角色给出一份 ≥3 步的「该做什么」，并规定登录后看到的**第一个引导入口**：落地页顶部引导条 + 侧边栏「新手入门 → 新手引导」独立页（`/guide`）。
- **逐页引导（page-guide）**：`/report`、`/asset/list`、`/asset/inventory`、`/pools`、`/pools/listings`、`/transfer/workbench`、`/transfer`、`/notice` 八页各配引导条，**每条指引 MUST 写全四要素**：在哪个页面 → 点什么按钮 → 填什么/选什么 → 完成后看到什么；引导条可收起并按要求持久记忆；6 个列表页补空状态指引（无数据时给「下一步 + 可点按钮」）。
- **字典与菜单入口（menu-and-dict）**：`GET /api/dict/code/:code` 的鉴权由 `dict:view` 放开为「仅登录」（否则 4 个示例账号的资产类别/单位类型/交付方式/常用用途下拉全部 403，字典消费等于白做），管理类字典接口仍受 `dict:*` 保护；`syncDictData` 幂等补 3 个字典类型（单位类型 `org_type`、交付方式 `delivery_method`、常用调剂用途 `transfer_purpose`），并把 3 处前端硬编码常量改为「读字典 + 字典为空时回退硬编码」；「新手引导」作为新叶子落在新增的第 7 个顶级分组「新手入门」（位于消息中心之后、系统管理之前），`meta.permission` 复用既有 `notices:view`，**不新增权限码**。
- **菜单口径微调**：`menu-navigation` 已归档规格把分组次序与叶子枚举写成 `MUST`，本期新增第 7 组必然触及该条，故带一份 MODIFIED delta（系统管理仍为末位、`resolveLanding()` 遍历语义不变）。

## Capabilities

### New Capabilities

- `demo-seed-data`：示例单位 / 账号 / 资产 / 上架单 / 调剂单 / 消息的**空库整批写入**，含门禁判据、整批短路与关闭开关。
- `role-onboarding`：4 类业务角色的角色识别优先级、任务清单（四要素）、首个引导入口与独立引导页。
- `page-guide`：八页逐页引导条的内容要求、可收起与记忆、空状态指引、与三期口径的边界。
- `menu-and-dict`：3 个新字典类型与前端消费回退、**业务字典读取权限放开为「仅登录」**（否则非管理员所有业务下拉 403），「新手引导」菜单入口的落地位置与权限码。

### Modified Capabilities

- `menu-navigation`：分组次序与组内叶子枚举由 6 组扩为 7 组（新增「新手入门」组，位置在消息中心之后、系统管理之前）；`resolveLanding()` 的「按菜单声明顺序遍历首个有权限叶子」语义不变，系统管理 MUST 仍为末位。

## Impact

- **后端**：新增 `backend/internal/demoseed/` 包（示例数据种子，入口 `Seed()`，由 `main.go` 在 `database.Init()` 之后调用——`database` 包不能反向 import `services`，否则 import cycle）；`backend/database/database.go` 只补 3 类字典；`backend/main.go` 增加一行接线；复用 `services.GenerateAssetNo`（自动编号）、`internal/noticecat`（消息分类映射），不改状态机、不改接口、不新增路由。
- **前端**：新增 `frontend/src/config/guides.js`（引导数据：角色清单 / 逐页步骤 / 空状态）、`frontend/src/components/GuideBar.vue`（页内引导条）、`frontend/src/components/GuideEmpty.vue`（空状态指引）、`frontend/src/views/guide/index.vue`（新手引导页）；改动 `components/PageShell.vue`（挂引导条）、`router/index.js`（新增分组与叶子）、`views/system/org/index.vue`、`views/pool/browse/index.vue`、`views/transfer/index.vue`（字典消费）与 6 个列表页（空状态）。
- **不动**：`frontend/src/layout/Layout.vue`（`docs/map.md` 明令禁止 + `Test_LayoutMustNotHardcodeMenu` 硬禁）、`resolveLanding()` 遍历逻辑、登录落 `/report` 的既有结果、`deps.yaml` 与任何第三方依赖、`openspec/specs/ui-e2e` 的 5 条用例（本期为「新增 6、7 两条」给出口径判断：**不扩**，理由见 design D8）、已归档变更。
- **体量**：5 个能力域（4 新增 + 1 修改）、20 条需求、40 条场景、30 条任务（L 档上限 40 场景 / 30 任务，场景压线未超限）。
- **风险**：示例数据混入真实台账（由空库门禁整批拦截，另用固定前缀 `DEMO1`/`DEMO2`/`DEMO-TR-` 与 `qr_token` 标记隔离，并提供 `GOV_ASSET_POOL_DEMO_SEED=off`）；门禁按「任一业务表非空即跳过」实现，第二次启动必然短路，不会重复写入。

## Non-Goals

- **不做多租户 / 多套示例数据**。只有一组示例数据，不做「示例数据集选择」、**不做「一键清理示例数据」入口**（只保留环境变量，不新增接口与按钮）、不做数据导入导出模板。
- **移动端与小程序本期不做**。`mobile/`、`miniapp/` 的引导、示例数据与账号提示均不在范围。
- **不建引导配置表、不新增后端接口**。引导是前端静态配置（`config/guides.js`），按权限码匹配；无多租户与动态配置需求，建表属过度设计。
- **不用弹窗做引导**。禁止「登录后弹一个走马灯/弹窗」作为唯一形态；引导必须是页内常驻可收起的引导条 + 独立页。
- **不做交互式高亮遮罩（spotlight）**。不引入 `driver.js` 类库、不做元素挖孔高亮；引导条只写清位置与按钮文案。
- **不改状态机、不改权限码集合**。资产/上架/调剂状态枚举与流转规则一字不改；不新增权限码（引导入口复用 `notices:view`）。
- **不扩 E2E 用例集**。`openspec/specs/ui-e2e` 的 5 条关键路径不变，引导与示例数据的验证走 `make smoke` + 手工核对清单。
- **不补「消息分类」「资产处置方式」字典**。消息分类的单一真相在后端 `internal/noticecat`，再建同义字典会产生两处真相；处置方式当前只有 `scrapped` 一个终态、无处置流程，建字典会变成无人消费的僵尸项。
