# demo-seed-data Specification

## Purpose

TBD - created by archiving change add-onboarding-and-demo-data. Update Purpose after archive.

## Requirements

### Requirement: 示例数据写入门禁（仅空库整批写入）

示例数据 MUST 只在「空库」写入一次。门禁判定 MUST 在初始化流程中角色、权限、字典、编码规则全部就绪之后执行，判据为**业务表全空**：

- `assets` 表为空 **且** `pool_listings` 表为空 **且** `transfers` 表为空 → 视为空库，**整批写入**全部示例数据（单位 `DEMO1`/`DEMO2`、4 个示例账号、15 条资产、6 条上架单、4 条调剂单、1 个盘点任务、4 条消息）。
- 上述任一表已有数据（行数 > 0）→ **整批跳过**，一行示例数据都不写入（不是逐条跳过，是整批短路）。
- 系统内置数据 MUST 不计入「已有业务数据」：`SYS` 单位、`admin` 账号、5 个角色、42 个权限码、6 个字典类型、`asset_no_rule` 均为系统内置，其存在 MUST NOT 阻止门禁放行。
- 门禁 MUST 是**整批**语义：MUST NOT 出现「写了单位却没写资产」「写了 5 条资产就停」这类半成品状态。
- 门禁 MUST 先于环境变量开关之外的所有逻辑：读取 `GOV_ASSET_POOL_DEMO_SEED` 为 `off`/`false`/`0`（忽略大小写）时，**即使空库也 MUST NOT 写入**。
- 判定 MUST NOT 依赖任何「是否已写过示例数据」的标记位/新表/新列。

#### Scenario: 空库整批写入整套示例数据

- **WHEN** 在一个只有系统内置数据（`SYS` 单位、`admin`、角色、权限、字典）且 `assets`/`pool_listings`/`transfers` 三表均为空的数据库上启动后端
- **THEN** 门禁放行，写入完成后 `orgs` 含 `DEMO1`/`DEMO2`，`users` 含 4 个 `*_demo` 账号
- **AND** 示例资产 15 条、示例上架单 6 条、示例调剂单 4 条、盘点任务 1 个（含 5 条盘点项）、示例消息 4 条全部就位，初始化日志出现「示例数据写入完成」

#### Scenario: 已有业务数据时整批跳过

- **WHEN** 在一个已经有 1 条真实资产（`qr_token` 不是 `demoseed*`、单位不是 `DEMO1`/`DEMO2`）的数据库上启动后端
- **THEN** `orgs` 中不存在 `DEMO1`/`DEMO2`，`users` 中不存在任何 `*_demo` 账号
- **AND** `assets`、`pool_listings`、`transfers`、`notices` 行数与启动前完全一致，初始化日志出现「已有业务数据，跳过示例数据」

#### Scenario: 系统内置数据不阻止写入

- **WHEN** 数据库中存在 `SYS` 单位、`admin` 账号与全部角色/权限/字典，但 `assets`/`pool_listings`/`transfers` 三表皆空
- **THEN** 门禁判定为空库并写入整套示例数据
- **AND** `admin` 与 `SYS` 记录未被改动（`admin` 仍可用 `admin123` 登录、`org_id` 仍指向 `SYS`）

#### Scenario: 关闭开关优先于门禁

- **WHEN** 以 `GOV_ASSET_POOL_DEMO_SEED=off` 启动后端连接一个空库
- **THEN** `orgs` 中只有 `SYS`，`users` 中只有 `admin`，`assets`/`pool_listings`/`transfers`/`notices` 均为空
- **AND** 5 个角色、42 个权限码与全部字典仍被正常补齐

### Requirement: 示例单位与示例账号

门禁放行后系统 MUST 写入下列示例单位与示例账号，使四类业务角色各自都有可登录体验的账号。

- 示例单位 MUST ≥2 个，且 MUST 构成「调出方 → 调入方」的跨单位关系（调剂业务规则要求「不能申请本单位资产」，只有一个单位时该主线不可演示）。固定取值 `DEMO1`（市财政局）、`DEMO2`（市档案馆），`type` 均为 `unit`，`region` 分别为 `城东区`、`城西区`。
- 示例账号 MUST ≥3 个，覆盖 `asset_admin`、`transfer_auditor`、`applicant` 三个业务角色各至少 1 个；为满足「调入方签收」只能由持有 `transfers:sign` 的账号完成，MUST 含 2 个 `asset_admin`（调出方 `DEMO1`、调入方 `DEMO2`）。
- 示例账号初始密码 MUST 为 `123456`；`admin` 的密码 MUST 保持 `admin123` 不变。
- 行级防御：若 `DEMO1`/`DEMO2` 单位或 `*_demo` 账号已存在（业务表为空但内置/残留数据的边界情况），MUST 复用既有行并按 `(user_id, role_id)` 幂等补角色绑定，MUST NOT 回写既有行的 `password`、`status`、`real_name`、`org_id`、`region` 等任何字段。
- 示例账号的 `users.org_id` MUST 指向真实存在的示例单位，MUST NOT 为 0（`users.org_id` 有外键约束）。

#### Scenario: 空库首启后四个账号可登录

- **WHEN** 空库启动完成，用 `applicant_demo` / `123456` 调用 `POST /api/auth/login`
- **THEN** HTTP 200 且业务码 `code=200`，响应 `data.permissions` 包含 `pools:view` 与 `transfers:create`
- **AND** `asset_admin_demo`、`asset_admin2_demo`、`transfer_auditor_demo` 同样可以 `123456` 登录，且各自 `user_roles` 绑定的是对应业务角色

### Requirement: 示例资产覆盖五个类别与五个状态

示例资产 MUST ≥10 条（固定 15 条），且 MUST 同时覆盖 5 个资产类别（`office_equipment`、`furniture`、`electronic`、`vehicle`、`other`）与 5 个资产状态（`in_use`、`idle`、`transferring`、`transferred_out`、`scrapped`）。

- 示例资产的 `asset_no` MUST 由既有 `services.GenerateAssetNo(orgID, categoryCode)` 按 `asset_no_rule` 字典规则生成，MUST NOT 在种子里硬编码编号字面量。
- 行级防御键 MUST 为 `(org_id, name)`；未命中时 MUST 再用兜底标记 `qr_token = 'demoseed<NN>'`（`qr_token` 列有唯一索引）复查一次。该防御只用于避免「单位已存在但资产缺失」时的唯一索引冲突，MUST NOT 被用作重启补写的入口（补写由门禁统一否决）。
- 位于示例单位的示例资产 MUST 属于 `DEMO1` 或 `DEMO2`，MUST NOT 写入 `SYS` 单位。

#### Scenario: 资产集合完整

- **WHEN** 空库启动完成，查询 `org_id IN (DEMO1 的 id, DEMO2 的 id)` 且 `qr_token LIKE 'demoseed%'` 的资产
- **THEN** 记录数为 15（≥10）
- **AND** `COUNT(DISTINCT category_code) = 5` 且 `COUNT(DISTINCT status) = 5`

#### Scenario: 示例资产编号符合编码规则

- **WHEN** 读取任一示例资产的 `asset_no`
- **THEN** 其值匹配正则 `^DEMO[12]-[a-z_]+-[0-9]{6}-[0-9]{4}$`（单位码 + 类别码 + 年月 + 四位流水）
- **AND** 全库 `asset_no` 与 `qr_token` 均无重复值

#### Scenario: 改过示例资产名称后不新增行

- **WHEN** 用户把示例资产「激光打印机」改名为「打印机（三楼）」，随后重启后端
- **THEN** 该资产仅存在一行且 `name` 保持「打印机（三楼）」
- **AND** 系统未新增任何资产行（业务表非空 → 整批跳过）

### Requirement: 示例上架单与调剂单的状态自洽

门禁放行后 MUST 写入示例上架单 6 条、示例调剂单 4 条与 1 个盘点任务，且上架单状态、调剂单状态、资产状态三者 MUST 互相自洽——不允许出现「调剂单已通过但资产还在闲置」「上架单锁定但无对应调剂单」这类不可能状态。

- 上架单 MUST 覆盖 `pending`（待审核）、`approved`（已通过、在共享池中）、`closed`（已关闭）三种状态，并 MUST 至少含 3 条 `locked`（被调剂流程占用）。
- **MUST 至少含 1 条 `approved` 上架单**：共享池查询只取 `pool_listings.status = approved`，缺这一条则 `/pools` 恒为 0 张卡片，「在共享池点【快速申请】」的引导落空、经办人链路不可演示。该单据（固定为 L5，关联 `demoseed14`「办公椅」）MUST 满足 `audited_by`/`audited_at` 非空、`active_asset_id` 非 NULL；其关联资产 MUST 为 `idle`、属于 `DEMO1` 且未被任何其他上架单或调剂单引用——资产单位与经办人 `applicant_demo` 的 `DEMO2` 不同，否则「不能申请本单位资产」会让卡片点不动（池子非空但不可申请等于假修）。`pool_listings` 表无 `active_lock` / `public_token` 列（两者属 `transfers`），MUST NOT 作为上架单的断言条件。
- 调剂单 MUST 覆盖 `pending_from`（待调出确认）、`pending_audit`（待审核）、`approved`（已通过，待签收）三种状态，并 MUST 含 1 条 `signed`（已签收）以演示完整闭环。
- 状态一致性 MUST 满足：调剂单 `pending_audit` / `approved` 对应的资产 `status = transferring`、上架单 `status = locked`、`transfers.active_lock` 非空且形如 `asset:<asset_id>`；`signed` 的调剂单对应资产 `status = transferred_out`、`active_lock` 为 NULL、上架单 `status = closed`。
- 每个示例调剂单 MUST 带 ≥1 条 `transfer_flows` 流转节点（T1～T3 各 ≥2 条、T4 仅 `submit`），节点取值 MUST 来自既有枚举（`submit`、`from_confirm`、`audit_pass`、`audit_reject`、`sign`、`cancel`），合计 10 条。
- `pool_listings.active_asset_id` 有唯一索引：`pending` / `approved` / `locked` 行 MUST 填该资产 ID，`closed` 行 MUST 为 NULL。
- 调剂单号 MUST 为固定值 `DEMO-TR-0001`～`DEMO-TR-0003`（便于人工核对与引导文案引用）。
- 已签收的示例调剂单 MUST 在调入单位生成一条 `status = idle` 的新资产记录，其 `source_asset_id` 指向被调出资产、`origin_asset_no` 等于被调出资产的编号，且 `transfers.new_asset_id` 指向该新资产。

#### Scenario: 上架单集合含待审核与已关闭

- **WHEN** 空库启动完成，查询示例单位下的 `pool_listings`
- **THEN** 记录数为 6
- **AND** 至少 1 条 `status = pending`、至少 1 条 `status = approved`、至少 1 条 `status = closed`、至少 3 条 `status = locked`
- **AND** `approved` 那条（L5）`active_asset_id` 非 NULL，其关联资产 `status = idle` 且 `org_id` 为 `DEMO1`（即共享池里那张卡片不属于经办人所在单位）
- **AND** 以 `applicant_demo` 调 `GET /api/pools/items` 返回 `total ≥ 1`，且返回卡片的所属单位不是 `DEMO2`

- **不变量（防回归）**：`demoseed14`（办公椅）的 L5 MUST 始终为 `approved`，`GET /api/pools/items` 的 `total` MUST ≥1；T4/L6 等新增待办单据 MUST NOT 占用 `#14`。任何为了让「确认调出」有按钮而新增的调剂单 MUST 自带独立资产 + 独立上架单（示例中为 `#15` + L6），否则共享池会被清空、经办人链路当场失效。

#### Scenario: 调剂单与资产、上架单状态自洽

- **WHEN** 查询 `transfer_no = DEMO-TR-0001` 的调剂单
- **THEN** 其 `status = pending_audit`，`active_lock` 非空
- **AND** 其关联资产 `status = transferring`，关联上架单 `status = locked`
- **AND** 查询 `transfer_no = DEMO-TR-0002` 的调剂单时 `status = approved`，`audit_by` 非 0、`audit_at` 非空、`public_token` 非空

#### Scenario: 已签收调剂单生成调入方新资产

- **WHEN** 查询 `transfer_no = DEMO-TR-0003` 的调剂单
- **THEN** 其 `status = signed`，`sign_by` 非 0，`active_lock` 为 NULL
- **AND** `new_asset_id` 指向一条属于 `DEMO2` 且 `status = idle` 的资产，该资产的 `source_asset_id` 等于被调出资产 ID
- **AND** 被调出资产 `status = transferred_out`，对应上架单 `status = closed` 且 `active_asset_id` 为 NULL

### Requirement: 示例数据覆盖四类角色的待办按钮可点性

示例数据 MUST 让四类角色的「引导指名要点的按钮」在演示环境里真实存在，MUST NOT 出现「引导写在页面上、按钮却点不到」的空指引。至少满足：

| 角色 | 待办来源 | MUST 存在的状态 | 对应按钮 |
|---|---|---|---|
| 调剂审核员 | 上架审核 | ≥1 条 `pool_listings.status = pending` | `/pools/listings` 待审核页签「通过 / 驳回」 |
| 调剂审核员 | 调剂审批 | ≥1 条 `transfers.status = pending_audit` | 工作台「审批」 |
| 调出方资产管理员 | 调出确认 | ≥1 条 `transfers.status = pending_from`（`from_org_id` = 其单位） | 工作台「确认调出」 |
| 调入方资产管理员 | 签收 | ≥1 条 `transfers.status = approved`（`to_org_id` = 其单位） | 工作台「签收」 |
| 资产管理员 | 盘点 | ≥1 条 `inventory_tasks.status = ongoing` 且 `checked_count < total_count`（示例：`2026 年第四季度资产盘点`，`total_count=5`、`checked_count=0`、5 条 `pending` 盘点项） | `/asset/inventory`「结束盘点」「盘点结果」下拉 |

- `pending_from` 的 `active_lock` MUST 非空（形如 `asset:<asset_id>`），其对应上架单 `locked`、资产 `transferring`。
- 新增任何待办类单据 MUST NOT 破坏既有硬验收：`GET /api/pools/items` 的 `total` MUST 仍 ≥1（即 MUST 至少保留 1 条 `approved` 上架单不被新单据占用）。

#### Scenario: 四类角色的待办按钮都可点

- **WHEN** 以 `transfer_auditor_demo`、`asset_admin_demo`、`asset_admin2_demo`、`applicant_demo` 分别登录并打开 `/transfer/workbench` 与 `/asset/inventory`
- **THEN** 审核员的「待我处理」分组出现「审批」按钮（`pending_audit`）、资产管理员（DEMO1）出现「确认调出」按钮（`pending_from`）、调入方资产管理员（DEMO2）出现「签收」按钮（`approved`）
- **AND** `/asset/inventory` 存在 1 条进行中的盘点任务，行内「结束盘点」按钮可点；同一次检查中 `GET /api/pools/items` 的 `total` 仍 ≥1

### Requirement: 示例站内消息

门禁放行后 MUST 写入示例站内消息 ≥3 条（固定 4 条），且 `category` MUST 由 `internal/noticecat.ByType(type)` 求值（MUST NOT 在种子里硬编码），即：`transfer_submitted` → `todo`、`pending_sign` → `sign`、`transfer_signed` → `sign`、`transfer_approved` → `result`（`noticecat.ByType` 的 `default` 分支兜底 `result`）。

- 消息 MUST 至少覆盖 `todo`、`sign`、`result` 三类 `category`，使 `/notice` 页三个分类页签都有数据。
- 消息 MUST 发给示例账号（`asset_admin_demo` / `asset_admin2_demo` / `transfer_auditor_demo` / `applicant_demo`）；`related_type` + `related_id` MUST 指向真实存在的示例调剂单。
- 消息 MUST 至少含 1 条 `is_read = false` 的 `todo` 或 `sign` 消息，使工作台角标与「待处理」口径有数据。

#### Scenario: 消息集合覆盖三类分类

- **WHEN** 空库启动完成，查询发给示例账号的 `notices`
- **THEN** 记录数为 4（≥3）
- **AND** `category` 去重后包含 `todo`、`sign`、`result` 三个值，且不存在 `category` 为空串的行

#### Scenario: 消息分类与类型映射一致

- **WHEN** 遍历每条示例消息
- **THEN** `type = pending_sign` 的消息 `category = sign`、`type = transfer_signed` 的消息 `category = sign`（两者同属签收提醒）
- **AND** `type = transfer_submitted` 的消息 `category = todo`
- **AND** `type = transfer_approved` 的消息 `category = result`
