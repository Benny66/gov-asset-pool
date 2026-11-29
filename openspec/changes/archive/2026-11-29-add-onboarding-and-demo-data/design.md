## Context

`gov-asset-pool` 已完成三期：一期 MVP（资产/上架/调剂/消息主链路）、二期交互增强（工作台、二维码、导出、草稿）、三期品牌与导航（`brand-identity`、`menu-navigation`、`asset-no-rule`、`ui-e2e`）。四期 `add-onboarding-and-demo-data` 是 **L 级**变更，只做四件事：示例数据、角色引导、逐页引导、字典与菜单入口，**不扩业务功能、不改状态机**。

本期直接复用的既有事实（不重造）：

- **初始化链路**：`backend/database/database.go` 的 `initBaseData()` 内已按顺序执行 `syncPermissions` → `syncDictData` → `ensureAssetNoRuleSeed` → `backfillNoticeCategories` → `syncBusinessRoles` → 角色权限绑定。所有种子都是「逐条 where 判重、命中即 `continue`」写法（`syncDictData:379-400`、`syncBusinessRoles:299-314`、`syncRolePermissionsByCodes:464-481`）。
- **角色与权限**：5 个角色（`admin`、`user`、`asset_admin`、`transfer_auditor`、`applicant`）、42 个权限码，`initBaseData` 已为 `admin` 分配全部权限、为 `user` 分配全部 `:view`、为三个业务角色按码分配。**没有额外权限需求时不允许新增权限码**（护栏 `Test_PermissionCodesRegisteredInBaseData`、`Test_FrontendPermissionCodesRegisteredInBackend`）。
- **状态枚举**（与规格一致，不得改写）：资产 `in_use`/`idle`/`transferring`/`transferred_out`/`scrapped`；上架单 `pending`/`approved`/`locked`/`rejected`/`off`/`closed`；调剂单 `pending_from`/`pending_audit`/`approved`/`rejected`/`signed`/`cancelled`；流转节点 `submit`/`from_confirm`/`audit_pass`/`audit_reject`/`sign`/`cancel`；消息分类 `todo`/`result`/`sign`（`internal/noticecat` 是唯一真相）。
- **唯一索引约束**（种子最容易踩坑处）：`assets.asset_no`、`assets.qr_token`、`pool_listings.active_asset_id`、`transfers.transfer_no`、`transfers.active_lock`、`transfers.public_token`、`orgs.code`、`orgs.name`、`users.username`、`dict_types.code`。
- **包依赖方向**（决定了种子放哪）：`services` 已 import `database`（`asset_no_service.go:12` 用 `AssetNoRuleDictCode` 与 `database.DB`），因此任何需要 `services` 的种子逻辑 MUST NOT 放进 `database` 包，否则 import cycle。
- **前端结构**：`PageShell.vue` 已被 9 个业务页使用（面包屑 + 标题 + `slot`）；`Layout.vue` **一行都不能改**（`docs/map.md:50` + `Test_LayoutMustNotHardcodeMenu`）；`resolveLanding()` 按菜单声明顺序遍历首个有权限叶子；`userInfo` 里**没有** `roles` 字段（`services.Login` 未预加载角色关联），但 `appStore.permissions` 有全量权限码。

## Goals / Non-Goals

**Goals**

- 空库启动后即有可演示的完整闭环：2 个单位、4 个业务账号、15 条资产、6 条上架单、4 条调剂单（含 1 条 `pending_from`）、1 个盘点任务、4 条消息，且状态互相自洽；`/pools` 共享池开箱即有 1 张可申请卡片（L5 · 办公椅 · 市财政局），四类角色的待办按钮（审核 / 确认调出 / 签收 / 结束盘点）逐一点得到。
- 四类角色各自登录后，第一屏就有「你现在该做什么」的可执行指引（页面 + 按钮 + 填写项 + 可见结果），并有常驻入口 `/guide`。
- 八个业务页 + 六个空状态都有引导，形态是「页内引导条 + 独立页」，禁止只靠弹窗。
- 三个硬编码字典改为「读字典 + 回退硬编码」，口径可在字典管理里维护。
- 示例数据**只在空库整批写入一次**，有业务数据的库整批跳过（一行不写），可用 `GOV_ASSET_POOL_DEMO_SEED=off` 关闭。

**Non-Goals**

- 不做多套示例数据、**不做「一键清理示例数据」入口**（只保留环境变量，不新增接口与按钮）、不做数据导入导出模板。
- 不建引导配置表、不新增后端接口/权限码、不引入第三方依赖（`deps.yaml` 不新增/修改任何条目；其中既有的 `qrcode` 两行属一期未提交的历史登记，与本期无关）。
- 不做 spotlight 高亮遮罩、不做走马灯弹窗。
- **移动端与小程序本期不做**：`mobile/`、`miniapp/` 的引导、示例数据与账号提示均不在范围（用户已拍板）。
- 不改 `Layout.vue`、不改 `resolveLanding()`、不改登录落地结果、不改 E2E 五条用例集。
- 不补「消息分类」「资产处置方式」「行政区域」字典（理由见 D12）。

## Decisions

### D1 种子包位置与调用点

新增独立包 **`backend/internal/demoseed/`**（`package demoseed`），入口 `func Seed()`，由 `backend/main.go` 在 `database.Init()` 之后调用：

```go
// backend/main.go
database.Init()

demoseed.Seed()
```

**为什么是独立包而不是 `backend/database/demo_seed.go`**：`backend/services/asset_no_service.go:12` 已 `import "gov-asset-pool/database"`（读 `AssetNoRuleDictCode` 与 `database.DB`）。示例资产必须调用 `services.GenerateAssetNo` 生成编号，若种子写在 `database` 包内就会形成 `database → services → database` 的 **import cycle，编译直接失败**。`internal/demoseed` 允许 import `database` 与 `services` 两边，而没有任何包 import 它（只有 `main.go` 调用），故无循环。

**为什么用 `internal/`**：与既有 `backend/internal/guard`、`backend/internal/noticecat` 惯例一致——「只被本仓引用、不对外暴露」的辅助包放 `internal/`；同时天然避免外部复用导致的门禁语义扩散。

**不采用「`database` 声明 `var AssetNoGenerator` + `services.init()` 注入」**：`init` 里给全局可变状态赋值是隐式副作用，某条构建或测试路径若没 import `services`，资产写入会静默跳过，失败难定位；而显式 `demoseed.Seed()` 调用链一眼可查。

**顺序保证**：`database.Init()` 内部已按 `权限 → 字典 → 编码规则 → 业务角色 → 角色权限` 顺序完成初始化（`initBaseData` 现有顺序），`demoseed.Seed()` 在其返回后执行，因此示例账号能绑到已存在的角色、示例资产能拿到已就绪的 `asset_no_rule` 字典。

包内按职责拆文件/函数：`Seed()` 做门禁与编排，再拆 `seedDemoOrgs` / `seedDemoUsers` / `seedDemoAssets` / `seedDemoListings` / `seedDemoTransfers` / `seedDemoNotices`，顺序即依赖顺序（unit → 账号 → 资产 → 上架单 → 调剂单 → 消息）。

### D2 写入门禁：只在空库整批写入

**门禁判据**（在 `demoseed.Seed()` 入口第一步执行，早于任何写入）：

```go
// 业务表全空才算空库；SYS 单位、admin 账号、角色/权限/字典均为系统内置数据，不参与判定
var n int64
database.DB.Model(&models.Asset{}).Count(&n)
if n == 0 { database.DB.Model(&models.PoolListing{}).Count(&n) }
if n == 0 { database.DB.Model(&models.Transfer{}).Count(&n) }
if n > 0 { log.Printf("已有业务数据，跳过示例数据"); return }
```

- **整批短路**：任一业务表非空即 `return`，一行示例数据都不写。不存在「补一半」「按条跳过」的中间态。
- **不设标记位**：不新增 `seeded` 标记表/列/配置文件字段。空库判定本身就是幂等依据——第一次写入后 `assets` 非空，第二次启动必然短路。
- **执行顺序**：`GOV_ASSET_POOL_DEMO_SEED=off` 检查在前（off 时即使空库也不写），门禁判定在后，两者都在写入之前；两者都位于 `demoseed.Seed()` 内，`main.go` 只负责调用一次。

**为什么不用「逐条判重补写」**：用户已拍板「示例数据只在空库写入，已有业务数据的库一律不写」。逐条补写会让「老库升级」这种场景把演示数据混进真实台账（真实资产 500 条 + 冒出来十几条示例资产），与用户诉求相反。

**行级防御（仅兜底，不是补写入口）**：门禁放行后，仍按业务键做一次「存在即复用、不覆盖」的防御性检查，覆盖「业务表为空但 `DEMO1` 单位或 `*_demo` 账号残留」的边界（例如用户手工删光了资产但没删单位）。这种情况下复用既有行、只补角色绑定，MUST NOT 回写任何既有字段。

| 对象 | 防御键 | 命中行为 |
|---|---|---|
| 单位 | `orgs.code`（`DEMO1`/`DEMO2`） | 复用既有行，不写字段 |
| 用户 | `users.username` | 复用既有行，不写字段 |
| 用户-角色 | `(user_id, role_id)` | `continue` |
| 资产 | `(org_id, name)`，未命中再查 `qr_token = 'demoseed<NN>'` | `continue` |
| 上架单 | `asset_id`（该资产已有任意上架单） | `continue` |
| 调剂单 | `transfers.transfer_no`（`DEMO-TR-0001..0003`） | `continue` |
| 流转节点 | `(transfer_id, node)` | `continue` |
| 消息 | `(user_id, type, related_type, related_id)` | `continue` |

铁律：**种子里不存在任何 `Update` / `Save` / `Updates` 作用于既有行**。

### D3 资产编号自动生成与双判重键

- **编号 MUST 由 `services.GenerateAssetNo(orgID, categoryCode)` 生成**，不硬编码。生成结果形如 `DEMO1-electronic-202611-0001`（默认规则 `{ORG}-{CAT}-{YYYYMM}-{SEQ:4}`）。种子直接调用生成器后落库，与用户手动新增走同一条规则，保证演示编号与真实编号格式一致。
- **不能拿 `asset_no` 当防御键**：编号含流水号，在「单位残留、资产被清空」的边界重跑时生成器会给出 0014 起的编号，键永远不命中 → 触发 `asset_no`/`qr_token` 唯一索引冲突。
- **不能只用 `(org_id, name)`**：用户可能把示例资产改名（如「激光打印机」→「打印机（三楼）」），边界重跑时判重不命中又插一条同名新资产。
- 因此采用**双键防御**：主键 `(org_id, name)` 覆盖正常情况；兜底 `qr_token = 'demoseed<NN>'`（唯一索引）识别被改名的示例资产。`qr_token` 是系统内部生成、页面不展示、无编辑入口的字段，作为示例数据身份标记最安全；`<NN>` 为两位序号（`demoseed01`…`demoseed13`）。注意：该防御只在门禁放行后生效，**不是**重启补写入口。

### D4 三个状态的「自洽铁律」

种子在模型层直写（不调用 `CreateTransfer`/`AuditTransfer` 等业务函数，避免推进真实状态机与发消息的副作用），因此必须手工维持一致性。铁律：

| 调剂单状态 | 资产 `status` | 上架单 `status` | `transfers.active_lock` | `pool_listings.active_asset_id` |
|---|---|---|---|---|
| `pending_from` / `pending_audit` / `approved` | `transferring` | `locked` | `asset:<asset_id>` | 资产 ID（非 NULL） |
| `signed` | `transferred_out` | `closed` | NULL | NULL |
| （无调剂单，仅待审核上架单） | `idle` | `pending` | NULL | 资产 ID（非 NULL） |
| （无调剂单，仅已审核通过的上架单 L5） | `idle` | `approved` | NULL | 资产 ID（非 NULL） |

另两条唯一索引约束必须同时满足，否则第二次启动直接报 `UNIQUE constraint`：

- `pool_listings.active_asset_id`：`pending`/`approved`/`locked` 行填资产 ID，`closed`/`rejected`/`off` 行 MUST 为 `NULL`（同一资产在下架后可再次上架，只能靠 NULL 释放唯一位）。
- `transfers.active_lock`：进行中的单据为 `asset:<asset_id>`，终态（`signed`/`rejected`/`cancelled`）为 `NULL`。

`public_token` 与 `active_lock` **都是 `transfers` 表的列**：`active_lock` 只在进行中单据有值（`asset:<asset_id>`），`public_token` 只给已审批通过的单据（`approved`/`signed`）赋值，用可读固定串 `demopublic02` / `demopublic03`（`uniqueIndex`）。`pool_listings` 表**没有** `public_token` / `active_lock` 列，其「进行中」语义只由 `active_asset_id` 表达，故文档与断言 MUST NOT 给上架单写这两个字段。

### D5 示例数据清单（唯一定义，实施照抄）

**单位（2 个，`orgs`）**

| `code` | `name` | `type` | `region` | `remark` |
|---|---|---|---|---|
| `DEMO1` | 市财政局（示例） | `unit` | 城东区 | 示例单位 · 调出方 |
| `DEMO2` | 市档案馆（示例） | `unit` | 城西区 | 示例单位 · 调入方 |

**账号（4 个，`users` + `user_roles`，密码统一 `123456`）**

| `username` | `real_name` | 角色 `code` | 单位 | 说明 |
|---|---|---|---|---|
| `asset_admin_demo` | 张资产 | `asset_admin` | `DEMO1` | 调出方资产管理员：建资产、上架、调出确认 |
| `transfer_auditor_demo` | 李审核 | `transfer_auditor` | `DEMO1` | 上架审核、调剂审批 |
| `applicant_demo` | 王经办 | `applicant` | `DEMO2` | 调入方经办人：共享池申请、跟踪 |
| `asset_admin2_demo` | 赵资产 | `asset_admin` | `DEMO2` | 调入方资产管理员：**签收**（该角色持有 `transfers:sign`） |

> 为什么 `applicant` 不能签收：`applicant` 的权限码集合里没有 `transfers:sign`（`database.go:281-286`），签收按钮不会出现。业务上签收由调入方资产管理员完成，因此必须有第二个 `asset_admin` 账号，否则 `approved` 状态的示例单永远无人能签收，演示会卡住。

**资产（15 条，`assets`；`qr_token` = 判重兜底键）**

> 表中 `#N` 仅为表内序号；运行时 `id` 由插入顺序决定，断言 MUST 用 `qr_token` / `name` 定位，MUST NOT 硬编码 `id`。

| # | 单位 | `name` | `category_code` | `status` | `qr_token` | 关联 |
|---|---|---|---|---|---|---|
| 1 | DEMO1 | 便携式笔记本电脑 | `electronic` | `in_use` | `demoseed01` | — |
| 2 | DEMO1 | 激光打印机 | `office_equipment` | `in_use` | `demoseed02` | — |
| 3 | DEMO1 | 实木办公桌 | `furniture` | `idle` | `demoseed03` | L1 `pending` |
| 4 | DEMO1 | 公务用车（帕萨特） | `vehicle` | `scrapped` | `demoseed04` | — |
| 5 | DEMO1 | 阅览室书架 | `other` | `in_use` | `demoseed05` | — |
| 6 | DEMO1 | 投影仪 | `electronic` | `transferring` | `demoseed06` | L2 `locked` + T1 |
| 7 | DEMO1 | 铁皮文件柜 | `furniture` | `transferring` | `demoseed07` | L3 `locked` + T2 |
| 8 | DEMO1 | 碎纸机 | `office_equipment` | `transferred_out` | `demoseed08` | L4 `closed` + T3 |
| 9 | DEMO2 | 台式电脑 | `electronic` | `in_use` | `demoseed09` | — |
| 10 | DEMO2 | 复印机 | `office_equipment` | `in_use` | `demoseed10` | — |
| 11 | DEMO2 | 会议桌 | `furniture` | `idle` | `demoseed11` | — |
| 12 | DEMO2 | 饮水机 | `other` | `in_use` | `demoseed12` | — |
| 13 | DEMO2 | 平板电脑 | `electronic` | `idle` | `demoseed13` | T3 签收新建，`source_asset_id` 指向碎纸机（`demoseed08`），`origin_asset_no` = 碎纸机的编号 |
| 14 | DEMO1 | 办公椅 | `furniture` | `idle` | `demoseed14` | L5 `approved`；**共享池唯一可申请卡片** |
| 15 | DEMO1 | 扫描仪 | `office_equipment` | `transferring` | `demoseed15` | L6 `locked` + T4 `pending_from`（演示「确认调出」） |

覆盖校验（**SQL 实测**：全新临时库 + 真实进程启动后查询，非手算）：

```sql
SELECT status, COUNT(*) FROM assets GROUP BY status ORDER BY status;
-- idle 4 / in_use 6 / scrapped 1 / transferred_out 1 / transferring 3 = 15
SELECT category_code, COUNT(*) FROM assets GROUP BY category_code ORDER BY category_code;
-- electronic 4 / furniture 4 / office_equipment 4 / other 2 / vehicle 1 = 15
SELECT COUNT(DISTINCT status), COUNT(DISTINCT category_code) FROM assets;  -- 5 | 5
```

即状态 **`in_use` 6 / `idle` 4 / `transferring` 3 / `transferred_out` 1 / `scrapped` 1 = 15**，类别 **`electronic` 4 / `furniture` 4 / `office_equipment` 4 / `other` 2 / `vehicle` 1 = 15**，`COUNT(DISTINCT status)=5`、`COUNT(DISTINCT category_code)=5` 均成立。其余字段给合理值（`spec`、`purchase_date`、`original_value`、`location`、`use_dept`、`sn`），`extra_attrs` 与 `photos` 留空串。

另注：`demoseed14`（办公椅）运行时 `id=13`、T3 签收新建的 `demoseed13`（平板电脑）运行时 `id=14`——**业务键与自增 id 不同序**，故断言一律用 `qr_token`/`name`，`pool_listings` 与 `transfers` 的外键同理按业务键核对（实测 `pool_listings.id=5 → asset_id=13`、`transfers.new_asset_id=14`）。

**为什么必须新增 `#14`，而 `#5` 保持 `in_use`**：

1. **池里的卡片必须是 `DEMO1` 资产**——这是本质约束，不是「有 approved 就行」。`transfer_service.go:186` 有「不能申请本单位的资产」规则，而经办人 `applicant_demo` 属 `DEMO2`；若拿 `DEMO2` 的 `idle` 资产（`#11 会议桌` / `#13 平板电脑`）上架，`/pools` 会有卡片，但经办人一点就被拒——池子非空却点不动，等于假修。
2. **不能复用 `#3 实木办公桌`**：`DEMO1` 里唯一的 `idle` 资产是 `#3`，它已被 L1（`pending`）占用；`pool_listings.active_asset_id` 唯一索引不允许同一资产同时挂两条活跃上架单。
3. 因此新增 `#14`：`DEMO1` + `furniture` + `idle` + 未被任何上架单/调剂单引用，编号仍走 `GenerateAssetNo` 自动生成（`DEMO1-furniture-202611-0003`）。L1～L4 与 `#5` 的既有状态一律不动，`T1/T2/T3` 的自洽关系因此完全不受影响。

**上架单（6 条，`pool_listings`）**

| 键 | 资产 | 单位 | `status` | `active_asset_id` | `condition` | 提交人 | 说明 |
|---|---|---|---|---|---|---|---|
| L1 | #3 实木办公桌 | DEMO1 | `pending` | #3 | `good` | `asset_admin_demo` | 待审核（演示审核员在「待审核」页签「通过 / 驳回 + 审核备注」） |
| L2 | #6 | DEMO1 | `locked` | #6 | `good` | `asset_admin_demo` | 被 T1 占用 |
| L3 | #7 | DEMO1 | `locked` | #7 | `normal` | `asset_admin_demo` | 被 T2 占用 |
| L4 | #8 | DEMO1 | `closed` | NULL | `normal` | `asset_admin_demo` | 已关闭（T3 完成后） |
| L5 | #14 办公椅 | DEMO1 | `approved` | #14 | `good` | `asset_admin_demo` | **共享池唯一可申请卡片**（已审核通过，`audited_by`/`audited_at` 非空） |
| L6 | #15 扫描仪 | DEMO1 | `locked` | #15 | `good` | `asset_admin_demo` | 被 T4 `pending_from` 占用（「确认调出」演示前提）；`audited_by`/`audited_at` 非空（先审核通过再被申请） |

上架单 SQL 实测（`SELECT id, asset_id, status, active_asset_id FROM pool_listings ORDER BY id;`）：`1|3|pending|3`、`2|6|locked|6`、`3|7|locked|7`、`4|8|closed|NULL`、`5|13|approved|13`、`6|14|locked|14`——即 **6 条**，`approved` 落在 L5（资产为 `办公椅`），T4 占用的 L6（扫描仪）为 `locked`。

**必须保留 ≥1 条 `approved` 上架单**：共享池查询只取 `pool_listings.status = approved`（`pool_service.go` 的 `poolItemBaseQuery`），只有 `pending`/`locked`/`closed` 时 `/pools` 恒为 0 张卡片，引导条「在共享池卡片点【快速申请】」直接落空、经办人第一步无法执行。L5 的资产 MUST 属于 `DEMO1`（与经办人所在 `DEMO2` 不同单位），否则「不能申请本单位资产」（`transfer_service.go:186`）会让申请提交失败——**池子非空但点不动等于假修**。该资产 MUST `idle` 且未被其他上架单/调剂单引用，否则撞 `active_asset_id` 唯一索引。上架单只有 `active_asset_id` 一个「占用」字段，无 `active_lock` / `public_token`。

**调剂单（4 条，`transfers`）+ 流转节点（10 条，`transfer_flows`）**

| 键 | `transfer_no` | 上架单 | 资产 | 调出→调入 | 申请人 | `status` | 关键字段 |
|---|---|---|---|---|---|---|---|
| T1 | `DEMO-TR-0001` | L2 | #6 | DEMO1→DEMO2 | `applicant_demo` | `pending_audit` | `active_lock='asset:6'`、`from_confirm_by=asset_admin_demo`、`from_confirm_at` 非空、`delivery_method=self_pickup`、`purpose=新入职员工办公使用`、`receive_dept=综合科` |
| T2 | `DEMO-TR-0002` | L3 | #7 | DEMO1→DEMO2 | `applicant_demo` | `approved` | `active_lock='asset:7'`、`audit_by=transfer_auditor_demo`、`audit_at` 非空、`audit_remark=同意调剂`、`order_no=DEMO-ORD-0002`、`public_token='demopublic02'`、`delivery_method=delivery`、`expected_at` 非空 |
| T3 | `DEMO-TR-0003` | L4 | #8 | DEMO1→DEMO2 | `applicant_demo` | `signed` | `active_lock=NULL`、`sign_by=asset_admin2_demo`、`sign_at` 非空、`new_asset_id` 指向 `平板电脑`（`demoseed13`）、`order_no=DEMO-ORD-0003`、`public_token='demopublic03'` |
| T4 | `DEMO-TR-0004` | L6 | #15 扫描仪 | DEMO1→DEMO2 | `applicant_demo` | `pending_from` | `active_lock='asset:14'`（运行时 id）、`from_confirm_by=0`/`from_confirm_at=NULL`（尚未确认）、`audit_by=0`、`delivery_method=self_pickup`、`receive_dept=综合科`；流转节点只有 1 条 `submit`——供 `asset_admin_demo` 在工作台点「确认调出」 |

流转节点：T1 `submit`(applicant_demo) + `from_confirm`(asset_admin_demo)；T2 再加 `audit_pass`(transfer_auditor_demo)；T3 再加 `sign`(asset_admin2_demo)。`operator_name` 填对应 `real_name`。`created_at` 依次递增，使详情时间线有次序感。

**盘点任务（1 个任务 / 5 条盘点项，`inventory_tasks` + `inventory_items`）**

| 字段 | 实测值 |
|---|---|
| `inventory_tasks.name` | `2026 年第四季度资产盘点` |
| `inventory_tasks.org_id` | `DEMO1` |
| `inventory_tasks.status` | `ongoing` |
| `inventory_tasks.total_count` / `checked_count` | `5` / `0` |
| `inventory_items` | 5 条，`task_id` 指向该任务、`result` 全为 `pending`、`checked_by=0` |
| `created_by` | `asset_admin_demo` |

为什么只绑 5 条而不是全量：`total_count=5` 让进度条为 `0/5`，「逐条选结果 → 进度增长」与「结束盘点」都能演示；绑全量会把单位台账整体卷进来，列表过长且进度条满格时「结束盘点」的演示意义变弱。

作用：让 `/asset/inventory` 开箱即有「进行中」任务，`结束盘点` 与「盘点结果」下拉都点得到；`checked_count(0) < total_count(5)`。

**消息（4 条，`notices`）**

| 收件人 | `type` | `category` | `related` | `title` | `is_read` |
|---|---|---|---|---|---|
| `asset_admin2_demo` | `pending_sign` | `sign` | T2 | 调剂单 `DEMO-TR-0002` 待签收 | false |
| `transfer_auditor_demo` | `transfer_submitted` | `todo` | T1 | 调剂申请 `DEMO-TR-0001` 待审批 | false |
| `applicant_demo` | `transfer_approved` | `result` | T2 | 调剂申请 `DEMO-TR-0002` 已通过审批 | true |
| `applicant_demo` | `transfer_signed` | `sign` | T3 | 调剂单 `DEMO-TR-0003` 已完成签收 | true |

`category` MUST 与 `internal/noticecat.ByType` 一致——已逐条核对：`transfer_submitted→todo`、`pending_sign→sign`、`transfer_signed→sign`、`transfer_approved→result`（`noticecat.ByType` 的 `default` 分支兜底为 `result`）。种子里**不硬编码**映射结果，一律调用 `noticecat.ByType(type)` 求值，故文档与实现不会因后续新增类型而漂移。

### D6 关闭开关

读取环境变量 `GOV_ASSET_POOL_DEMO_SEED`，取值 `off`/`false`/`0`（忽略大小写）时 `demoseed.Seed()` 直接 `return` 并打一行日志——**即使空库也不写入**。**不写 `config.yaml` 结构**：那会改动配置体系（`docs/配置体系.md` 有既定字段表），而这是一个部署开关，环境变量足够且不污染配置文档。默认开启。

开关与门禁的先后：`env off` → `门禁（业务表非空）` → `写入`。两者都是整批 `return`，日志分别写明「已被 GOV_ASSET_POOL_DEMO_SEED 关闭」与「已有业务数据，跳过示例数据」，便于排查为什么没数据。

### D7 引导形态：PageShell 挂载 + 独立页

- 引导条组件 `frontend/src/components/GuideBar.vue` **由 `PageShell.vue` 统一挂载**（在 `<h2>` 标题与 `<slot />` 之间）。8 个目标页全部使用 `PageShell`，一处挂载即全覆盖，避免 8 份复制粘贴。
- 为什么不是「每页各写一份引导条」：内容会漂移；为什么不是「挂 `Layout.vue`」：`Layout.vue` 有护栏禁止改（且它是布局容器，不该知道业务引导）。
- 为什么必须有独立页 `/guide`：引导条只有 2～4 条，讲不清「跨页面的一条完整链路」（申请 → 调出确认 → 审批 → 签收跨 3 个页面）。独立页承载角色清单 + 8 步流程 + 示例账号表。
- 弹窗被明确排除：`ElMessage`/`ElMessageBox` 关掉即消失，无法承载「下一步该做什么」的常驻信息。
- 引导条结构：`标题（角色名 · 该页该做什么）` + `步骤列表（每条：页面 → 按钮 → 填什么 → 看到什么）` + `「查看完整指引」链接` + `「收起」按钮`。用 `el-alert` 的 `type="info"` + `closable` 视觉语言但**不用它的 `close-text`**（需要自定义收起记忆），实作为 `section` + `el-icon`。
- 权限过滤：`guides.js` 每条指引可带 `need: 'pools:list'`，渲染前用 `appStore.hasPermission(need)` 过滤；过滤后为空则整条引导条不渲染（不显示空壳）。

### D8 localStorage 记忆键与角色解析

- 记忆键：`guide:collapsed:<roleKey>:<routeName>`，值 `'1'`。按「角色 + 页面」隔离的原因：同一台电脑换账号演示时，`admin` 收起过的 `/report` 不会让新登录的经办人看不到引导（角色不同即不同键）；而同一角色在其他页面仍展开。
- 读写封装 `safeGet/safeSet`（`try/catch`），无痕模式 `localStorage` 抛错时退化为「不记忆、始终展开」。
- 角色解析（`resolveRoleKey`）优先级见 `specs/role-onboarding`：`is_admin` → `transfers:audit` → `pools:list` → `transfers:create` → `viewer`。**不读 `userInfo.roles`**（登录响应没预加载角色，改后端属超范围）；不读角色中文名（改名即失效）。
- 复用一个 `roleKey` computed（`frontend/src/components/GuideBar.vue` 内导出 `useRoleKey()`），`/guide` 页复用同一函数，避免两处解析漂移。

### D9 逐页引导内容（8 页 × ≥2 条，实施照抄）

> 每条均为「页面 → 按钮 → 填/选 → 结果」四要素；按钮文案均取自页面源码实际字面量。

| 路由 | 指引 1 | 指引 2 | 指引 3（有则写） |
|---|---|---|---|
| `/report` 资产看板 | → 把「统计区间」选为本年 → 「资产分布」图显示 5 种状态各自的资产数（示例数据） | → 看「闲置资产清单」表 → 点「导出闲置清单」→ 浏览器下载 CSV，文件名含日期，可对外征集需求 | 资产台账卡片 →「导出资产台账」→ 下载全量台账 |
| `/asset/list` 资产档案 | →「新增资产」→ 只填名称 + 类别，编号留空（自动生成）→ 保存后弹二维码弹窗，编号形如 `DEMO1-electronic-202611-0014` | → 选中一行点「标记闲置」→ 状态列变「闲置」，只有闲置资产能上架 | 顶部输入编号/名称 →「查询」→ 列表只剩匹配行 |
| `/asset/inventory` 资产盘点 | →「新建盘点任务」→ 填任务名称（如 `2026 年第四季度盘点`）→ 列表新增一行，进度 `0/N` | → 行内打开任务 → 逐条把「盘点结果」选为「在册 / 盘亏 / 损坏」→ 进度条数字增长 | 任务完成后 →「结束盘点」→ 状态变「已完成」，可「导出清单」 |
| `/pools` 共享池 | → 卡片「快速申请」→ 填领用部门 `综合科`、用途（点「常用用途」标签）、交付方式「自取」→ 提交后提示「调剂申请已提交，单号 `DEMO-TR-…`」 | → 顶部按类别/成色/地区筛选 →「查询」→ 只剩符合条件的卡片，可先看清再申请 | — |
| `/pools/listings` 上架管理 | →「上架资产」→ 选闲置资产 + 成色「良好」+ 填上架说明 → 「本单位上架单」出现「待审核」 | → 切「待审核」页签 → 行内「通过」（或「驳回」+ 审核备注）→ 通过后资产出现在共享池；驳回后不出现 | — |
| `/transfer/workbench` 待办工作台 | → 「待我处理」卡片「确认调出」→ 卡片离开「待我处理」，状态进「审核中」，申请人收到「待审批」消息 | →「审批」→ 弹窗点「通过」（或点「驳回」→ 驳回模板 + 补充说明）→ 卡片移入「已完成」/「已驳回」 | ③ →「签收」→ 上传签收照片（可选）→ 调入单位资产档案新增一条「闲置」资产；④ → 卡片行内「详情」→ 弹窗显示单据全貌（资产、调出→调入、用途、当前状态），`need: 'transfers:view'` |
| `/transfer` 调剂单 | → 切「待办处理」→ 选「待签收」→ 行内「确认签收」→ 状态变「已签收」 | → 行内「详情」→ 看流转时间线，判断当前卡在谁那里 | → 行内「打印」→ 打开调拨单打印页，可直接打印或另存 PDF |
| `/notice` 站内消息 | → 顶部选「待办通知」→ 行内「标记已读」→ 该行状态变「已读」，未读角标 -1 | →「全部标记已读」→ 角标清零，列表状态列全部变「已读」 | — |

工作台的 4 条里第 4 条（行内「详情」，`need: 'transfers:view'`）是**为权限过滤兜底**：`applicant` 与 `viewer` 只有 `transfers:view`，前三条的按钮（`transfers:confirm`/`audit`/`sign`）全部会被隐藏，若没有这一条，该页过滤后剩 0 条、整条引导条不渲染，恰好是最需要引导的经办人看不到任何说明。因此**每页 MUST 至少保留 1 条仅依赖 `transfers:view` / `pools:view` / `assets:view` 这类只读权限的指引**。

空状态指引（`GuideEmpty`）：

| 页面 | 文案 | 按钮 | 跳转 |
|---|---|---|---|
| `/asset/list` | 先新增一条资产，或让管理员批量导入台账 | **新增第一条资产**（与工具栏「新增资产」区分，避免 Playwright 严格模式命中 2 个同名按钮） | 打开新增弹窗（页内，不跳转） |
| `/asset/inventory` | 还没有盘点任务，先建一个把台账核一遍 | **新建第一个盘点任务**（与工具栏「新建盘点任务」区分） | 打开新建弹窗 |
| `/pools` | 共享池还空着：先去资产档案把闲置资产上架，别人才能申请 | 去上架管理 | `/pools/listings` |
| `/pools/listings` | 没有上架单：先挑一件闲置资产上架 | 上架资产 | 打开上架弹窗 |
| `/transfer/workbench` | 暂无待办：去共享池挑一件闲置资产发起申请（仅当四个分组 total 全为 0 时整页渲染**一条**；部分分组为空时仍显示该分组原有的「暂无待办」，避免同一条引导重复 4 次） | 去共享池 | `/pools` |
| `/transfer` | 还没有调剂单。去共享池挑一件闲置资产，提交申请后这里就会出现记录。 | 去共享池 | `/pools` |
| `/notice` | 暂无消息：有审批、签收进展时会在这里提醒你 | （无按钮） | — |

### D10 引导页 `/guide` 结构

三段式（`el-card` 三块）：

1. **我的任务清单**：角色名 + ≥3 步四要素列表，每步显示「① 去 `<路径>` 点「按钮」→ 填 X → 看到 Y」；`viewer` 角色额外显示「联系管理员在 `/system/user` 分配角色」提示块。
2. **业务全流程**：`el-steps` 8 步（资产入库 → 标记闲置 → 上架申请 → 上架审核 → 共享池申请 → 调出确认 → 调剂审批 → 签收），每步 `description` 写「谁来做 + 在哪页做」。
3. **示例账号表**：`el-table` 四列（用户名 / 密码 / 角色 / 单位），`admin` 行密码 `admin123`，其余 `123456`，表格上方 `el-alert` 提示「演示账号，请勿用于生产环境」。

页面只读，不发请求（数据全部来自 `config/guides.js`）。

### D11 菜单入口与权限码复用

- 新增顶级分组「新手入门」：`path: 'guide'`、`meta: { title: '新手入门', icon: 'Compass' }`、单叶子 `path: ''`、`name: 'GuideHome'`、`meta: { title: '新手引导', icon: 'Reading', permission: 'notices:view' }`。
- **位置为什么在消息中心之后、系统管理之前**：放在最前会因「叶子无 `reports:view`」的风险扰动 `resolveLanding()` 结果（无 `reports:view` 的角色落地会变成 `/guide`，属未授权行为变更）；放在系统管理之后会破坏「系统管理必须末位」的既有口径。插在倒数第二位两者都不违反。
- **为什么复用 `notices:view` 而不新增权限码**：新增权限码要同步 `initBaseData` 注册、角色分配、护栏测试与前端路由四处，收益仅是「语义更贴切」；而 `notices:view` 是 5 个角色全部持有的码，正好等价于「所有登录用户可见」。为避免权限码膨胀（三期已因此新增一枚），本期不新增。已在 `specs/menu-and-dict` 固化这一决定（权限码总数仍是 42）。
- **为什么不用 `redirect`**：单叶子 `path: ''` 已满足 `menu-group.js` 的可达性要求（与公物仓、消息中心分组同构），加 `redirect` 属重复。
- `guide` 前缀与既有 `/public/**`、`/print/**` 无冲突，且不在守卫白名单内（需登录），符合「登录后才需要引导」。

### D12 字典补齐与消费回退

新增 3 类：`org_type`、`delivery_method`、`transfer_purpose`（值见 `specs/menu-and-dict`）。全部走 `syncDictData` 的 `seeds` 切片，判重沿用 `(dict_type_id, value)`。`org_type` 的 `sort` 为「单位 = 1、区/镇 = 2」——`单位` 排首位，与单位表单 `type` 默认值 `unit` 及字典缺失时的回退顺序一致，避免下拉首项与默认值不一致。

- 消费方与回退：`views/system/org/index.vue`（类型下拉与标签）、`views/pool/browse/index.vue`（交付方式单选 + 「常用用途」快捷标签）、`views/transfer/index.vue`（交付方式标签）。读字典失败或返回空数组时 MUST 回退到原硬编码常量（`TYPE_LABELS`、`DELIVERY_LABELS`、两项单选），保证字典被停用时页面不空白。
- 「常用用途」快捷标签：`el-tag` 可点，点击把字典 `label` 填入 `purpose` 输入框；字段仍是自由文本（不改成下拉），避免限制真实用途表达。
- **不建 `notice_category`**：`internal/noticecat` 已是分类映射的单一真相，前端 `TYPE_LABELS`/分类页签与之对齐；再建同义字典会出现「后端映射改了、字典没改」的漂移。
- **不建 `asset_disposal`（处置方式）**：当前只有 `scrapped` 终态，无处置申请/审批流程，字典项无消费方。
- **不建 `region`（行政区域）**：共享池「地区」筛选项来自 `GET /api/orgs` 的 `regions` 字段（按单位聚合派生），另建字典会与聚合结果不一致。
- 示例单位 `region` 取 `城东区`/`城西区`，正好让地区筛选有可选项，无需额外数据。

### D13 E2E 是否扩到 6 条：不扩

`openspec/specs/ui-e2e` 现有 5 条关键路径。本期**不新增**第 6、7 条，理由：

1. 引导与示例数据的断言是「文案内容」而非「路径可通」，用 Playwright 断言中文字符串极易因文案微调变红，维护成本高于收益；
2. 现有 5 条用例的造数逻辑（`frontend/e2e/fixtures/seed.js`）与本期示例数据会产生**双重造数**，两套数据共存反而增加不稳定性；
3. 本期验证走 `make test`（后端幂等与状态自洽的护栏）+ `make smoke`（接口链路）+ 手工核对清单（见 tasks 验证组），已足以覆盖。

因此 `ui-e2e` spec 不产生 delta。

### D14 体量说明

- 能力域 5 个：`demo-seed-data`（6 需求 / 14 场景）、`role-onboarding`（4 / 11）、`page-guide`（4 / 8）、`menu-and-dict`（4 / 5）、`menu-navigation`（修改，2 / 2）。
- 合计 **20 条需求 / 40 条场景**、**30 条任务**（L 档上限 40 场景 / 30 任务；无超限）。5 个能力域中 4 个新增 + 1 个修改（`menu-navigation` 的次序枚举必须随新增分组更新，否则规格与实现矛盾）。
- 任务按「文件优先」分 17 组，每组一个主文件（验证组除外）；新增 5 个文件（`backend/internal/demoseed/`（新建包，入口 `seed.go`）、`frontend/src/config/guides.js`、`frontend/src/components/GuideBar.vue`、`frontend/src/components/GuideEmpty.vue`、`frontend/src/views/guide/index.vue`），其余为既有文件改动。

### D15 业务字典读取权限：`GET /api/dict/code/:code` 放开为「仅登录」

**问题（验官第 2 轮发现）**：`GET /api/dict/code/:code` 原要求 `dict:view`，而该权限只有 `admin` 角色持有。后果是**所有非管理员的业务下拉恒为空**：`asset_category`（新增资产类别）、`org_type`（单位类型）、`delivery_method`（交付方式）、`transfer_purpose`（常用用途）全部 403，`/pools` 的「常用用途」快捷标签对 4 个示例账号永远不渲染——四期辛苦做的字典消费与引导，在业务角色账号上一点也看不到。

**决策**：把 `GET /api/dict/code/:code` 的鉴权从 `middleware.PermissionRequired("dict:view")` 改为**仅要求登录**（挂在 `protected` 组内、去掉权限中间件）；其余字典接口一律保持原状：

| 接口 | 鉴权（不变） |
|---|---|
| `GET /dict/types`、`GET /dict/types/:id`、`GET /dict/items` | `dict:view` |
| `POST/PUT/DELETE /dict/**`、导出/导入 | `dict:create` / `dict:edit` / `dict:delete` |

**为什么放开**：字典读是「所有业务页面的下拉基础数据」，属于页面渲染前置数据，不是管理操作。管理页面（`/system/dict`）才是管理操作，其读写仍全部受 `dict:*` 保护。

**为什么不给业务角色补 `dict:view`（否决方案）**：`router/index.js` 的 `/system/dict` 叶子 `meta.permission` 就是 `dict:view`，一旦把它授给 `asset_admin` / `transfer_auditor` / `applicant`，这三个角色的侧边栏就会出现「系统管理 → 字典管理」入口。业务人员看到管理菜单是**语义错误**，也会让「按权限过滤菜单」的引导口径失真（引导讲的是「你只能做这些事」）。用一个读接口的鉴权放宽换掉一次权限模型的污染，代价更小。

**安全边界**：业务字典只含枚举 `label`/`value`/`sort`，不含单位、人员、金额等敏感信息；`code` 为路径参数，只返回该类型下 `status=1` 的条目；写操作、类型管理、条目管理、导入导出全部维持原权限码不变，故不存在「越权改字典」的路径。

**归属能力域**：`menu-and-dict`（该能力域本就负责「字典供给 + 前端消费」，读取权限是消费能否成立的前提）。

## Risks / Trade-offs

| 风险 | 缓解 |
|---|---|
| 示例数据混入真实台账 | **空库门禁**（`assets`/`pool_listings`/`transfers` 任一非空即整批跳过）+ `GOV_ASSET_POOL_DEMO_SEED=off` + 固定前缀隔离（`DEMO1`/`DEMO2`/`DEMO-TR-`/`demoseed<NN>`）+ 引导页明示「演示账号，请勿用于生产环境」 |
| 第二次启动撞唯一索引（`active_asset_id`/`active_lock`/`public_token`） | 门禁在第二次启动即整批短路（业务表已非空），不会重复写入；数据本身仍按 D4 铁律逐条核对，`closed` 行 `active_asset_id` 必须为 NULL |
| 用户改名后示例资产重复插入 | 业务表非空 → 整批跳过，不会重写；另有 `qr_token` 兜底键防止边界情况撞唯一索引 |
| 种子写失败阻断启动 | 逐条 `Create` 失败仅打日志，`demoseed.Seed()` 不返回错误、不 panic |
| 引导文案与实际按钮漂移 | 内容表 D9 的按钮文案逐条取自源码字面量；`guides.js` 每条带 `page` 字段，手工核对清单逐页对照 |
| 引导条挤占首屏 | 默认仅显示标题 + 首条指引，展开才显示全部步骤；可收起并记忆 |
| 新增菜单分组破坏 `resolveLanding()` | 分组放在倒数第二位；`admin` 仍落 `/report`、`applicant` 仍落 `/asset/list`（已写成 scenario） |
| 字典停用导致下拉空白 | 三处消费均回退硬编码常量（已写成 scenario） |
| 回滚 | 示例数据：设 `GOV_ASSET_POOL_DEMO_SEED=off`（已写入的行需手工清理，条件为 `assets.qr_token LIKE 'demoseed%'`、`orgs.code IN ('DEMO1','DEMO2')`、`transfers.transfer_no LIKE 'DEMO-TR-%'`，本期不提供清理入口）；引导：删除 `GuideBar` 挂载与 `/guide` 路由即可，无数据依赖 |

## Open Questions

1. **引导文案的维护责任方**。`config/guides.js` 是业务文案，本期由规格给出（D9），后续文案调整是否需要走变更流程（而非直接改文件）尚未定。
2. **空库门禁的例外诉求**。若后续出现「客户希望在一个已有少量真实数据的验收库上补演示数据」的场景，需要重新评估是否提供显式的补写入口（当前口径为整批跳过，不做例外）。

> 已拍板、不再作为开放问题：移动端/小程序本期不做（`mobile/`、`miniapp/` 不在范围）；不提供「一键清理示例数据」入口，只保留 `GOV_ASSET_POOL_DEMO_SEED` 环境变量。
