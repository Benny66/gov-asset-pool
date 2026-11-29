# asset-transfer Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 提交调剂申请

普通经办人 SHALL 对共享池中 `approved` 的资产提交调剂申请，填写用途与领用部门。提交成功后 MUST 在事务内完成：调剂单状态置 `pending_from`（待调出单位确认）、生成唯一 `transfer_no`、上架单状态置 `locked`、资产状态置 `transferring`，并通知调出单位。系统 MUST 拒绝：调入单位与调出单位相同、资产不在共享池、该资产已有进行中调剂单（含并发提交）。同一资产在同一时刻 MUST 只能存在一条进行中（`pending_from` / `pending_audit` / `approved`）调剂单。

#### Scenario: 合规提交后资产被锁定
- **WHEN** 归属 B 单位的经办人持有 `transfers:create`，对 A 单位的在池资产提交 `{listing_id:8, purpose:"新入职员工办公使用", receive_dept:"综合科"}`
- **THEN** 系统返回 `code=200` 且 `data.transfer_no` 非空，调剂单 `status=pending_from`、`from_org_id` 为 A 单位、`to_org_id` 为 B 单位，上架单 `status=locked`，资产 `status=transferring`

#### Scenario: 并发重复申请仅一条成功
- **WHEN** 两个账号几乎同时对同一在池资产提交调剂申请
- **THEN** 仅第一条返回 `code=200`；第二条返回业务码 `400` 与提示「该资产已被申请，请选择其他资产」，库中该资产进行中调剂单数量恒为 1

#### Scenario: 申请本单位资产被拒绝
- **WHEN** 归属 A 单位的账号对 A 单位上架的资产提交调剂申请
- **THEN** 系统返回业务码 `400` 与提示「不能申请本单位的资产」，不产生调剂单，资产状态不变

#### Scenario: 无申请权限被拒绝
- **WHEN** 仅持有 `transfers:view` 的账号调用 `POST /api/transfers`
- **THEN** 系统返回 HTTP `403`，不产生调剂单

### Requirement: 调出单位确认

调出单位的资产管理员 SHALL 对待确认调剂单执行确认。确认后调剂单 MUST 置 `pending_audit`（待审核）并通知审核员。仅 `pending_from` 状态可确认；非调出单位账号确认 MUST 返回 `403`。申请人在调出单位确认前 SHALL 可撤回，撤回 MUST 置 `cancelled` 并把上架单恢复 `approved`、资产恢复 `idle`。

#### Scenario: 调出单位确认后进入待审核
- **WHEN** 调出单位持有 `transfers:confirm` 的账号对 `pending_from` 单据提交 `{action:"confirm", remark:"同意调出"}`
- **THEN** 调剂单 `status` 变 `pending_audit`、`from_confirm_by` 与 `from_confirm_at` 非空，审核员收到待审批站内消息

#### Scenario: 非调出单位确认被拒绝
- **WHEN** 调入单位账号或第三方单位账号对 `pending_from` 单据执行确认
- **THEN** 系统返回 HTTP `403`，调剂单状态不变

#### Scenario: 申请人撤回释放资产
- **WHEN** 申请人在 `pending_from` 阶段撤回自己的申请
- **THEN** 调剂单 `status` 变 `cancelled`，关联上架单 `status` 恢复 `approved`，资产 `status` 恢复 `idle`，可被再次申请

### Requirement: 调剂审批

调剂审核员 SHALL 对 `pending_audit` 调剂单执行通过或驳回。通过 MUST 置 `approved`（待签收）并生成可打印的调拨单；驳回 MUST 置 `rejected` 并记录驳回理由，同时把上架单恢复 `approved`、资产恢复 `idle`，并通知申请人。非 `pending_audit` 状态 MUST 拒绝审批，防止重复处理。

#### Scenario: 审批通过生成调拨单
- **WHEN** 持有 `transfers:audit` 的审核员对 `pending_audit` 单据提交 `{action:"approve", remark:"同意调剂"}`
- **THEN** 调剂单 `status` 变 `approved`、`audit_by`/`audit_at` 非空，`data.order_no` 非空可直接用于打印调拨单；申请人收到审核通过消息，调入方收到待签收提醒

#### Scenario: 审批驳回释放资产
- **WHEN** 审核员提交 `{action:"reject", reason:"用途说明不充分"}`
- **THEN** 调剂单 `status` 变 `rejected` 且 `reject_reason` 为驳回理由，上架单恢复 `approved`、资产恢复 `idle`，申请人收到含驳回理由的站内消息

#### Scenario: 重复审批被拒绝
- **WHEN** 审核员对已 `approved`、`rejected`、`signed` 或 `cancelled` 的调剂单再次提交审批
- **THEN** 系统返回业务码 `400` 与提示「当前状态不可审批」，调剂单与资产状态均不变

### Requirement: 调入方签收与资产变更

调入单位经办人 SHALL 对 `approved` 单据执行签收。签收 MUST 在单个事务内完成四件事：调剂单状态置 `signed` 并记录 `sign_by`/`sign_at`；调出方原资产状态置 `transferred_out`（保留在原单位台账，只读留档）；为调入单位新建一条资产记录，`status=in_use`、`org_id` 为调入单位、`source_asset_id` 指向原资产、`origin_asset_no` 冗余原资产编号、`asset_no` 由原编号派生 `{原编号}-T{transfer_id}`、生成新 `qr_token`；上架单置 `closed`。重复或并发签收 MUST 只成功一次。

#### Scenario: 签收生成调入方新资产
- **WHEN** 调入单位持有 `transfers:sign` 的账号对 `approved` 单据签收
- **THEN** 原资产 `status=transferred_out` 且仍归属调出单位；新增一条资产记录，`org_id` 为调入单位、`status=in_use`、`source_asset_id` 等于原资产 ID、`origin_asset_no` 等于原资产编号；调剂单 `status=signed`；双方台账均可查到对应记录

#### Scenario: 重复签收返回失败
- **WHEN** 两个账号同时对同一 `approved` 单据签收，或对已 `signed` 单据再次签收
- **THEN** 仅第一次返回 `code=200`；其余返回业务码 `400` 与提示「该调拨单已签收或状态不允许签收」，资产不重复新建

#### Scenario: 非调入单位签收被拒绝
- **WHEN** 调出单位账号或第三方单位账号对该单据执行签收
- **THEN** 系统返回 HTTP `403`，调剂单与资产状态不变

### Requirement: 流转留痕与调拨单

调剂流程的每个节点（提交、调出确认、审批通过、审批驳回、撤回、签收）MUST 写入一条流转记录，含节点名、操作人、操作时间与备注，供详情页时间线展示。审核通过后的调拨单 MUST 能通过接口取到结构化数据（调拨单号、调出/调入单位、资产名称/编号/规格、用途、领用部门、审批人、审批时间），用于前端打印存档。

#### Scenario: 全流程留痕且可打印调拨单
- **WHEN** 一张调剂单依次完成提交、确认、审批通过、签收后查询详情
- **THEN** `history` 按时间正序含 4 条流转记录（`submit`、`from_confirm`、`audit_pass`、`sign`），每条含 `operator_name`、`created_at`、`remark`；调拨单接口返回 `order_no`、双方单位名与资产明细，打印页可完整渲染

### Requirement: 签收新建资产的地点与部门按名称继承

`SignTransfer` 为调入单位新建资产时，MUST 解析并写入 `location_id` / `dept_id`，规则如下。

**匹配来源与范围**：以原资产的 `location`（存放地点文本）与 `use_dept`（使用部门文本）为关键字，分别到 `storage_locations` 与 `departments` 中查找。关键字 MUST 先做 `TRIM`（去掉首尾空白）；查询条件 MUST 为「`org_id` 等于调剂单调入方单位（`to_org_id`）**且** `name` 等于 `TRIM` 后的文本」，即**匹配范围 MUST 限定在调入方单位内**，MUST NOT 跨单位查找、MUST NOT 用原资产的归属单位作为匹配范围。若同一单位内存在多条同名记录（应被 `(org_id, name)` 唯一键排除，属异常数据），MUST 取 `id` 最小的一条。

**命中时**：新资产的 `location_id` / `dept_id` MUST 写入命中记录的 `id`；对应快照字段 `location` / `use_dept` MUST 写入**命中记录的 `name`**，即 MUST 以记录名称为准，MUST NOT 沿用原资产文本（与七期「保存时快照以主数据记录名为准」同口径）。

**未命中时**：原文本经 `TRIM` 后为空，或该单位下不存在同名记录，则 `location_id` / `dept_id` MUST 保持 `NULL`，`location` / `use_dept` MUST 原样复制原资产文本（保持既有行为：不改写、不清空、不 `TRIM` 后回写），且签收 MUST 照常成功。

**禁止项**：

- MUST NOT 复制原资产的 `location_id` / `dept_id` 到新资产（原记录属调出方单位，构成跨单位引用，违反 `asset` 能力「`location_id` / `dept_id` 的 `org_id` 必须等于资产 `org_id`」的约束）。
- MUST NOT 因未命中而在 `storage_locations` / `departments` 中创建记录，也 MUST NOT 修改现有记录（与七期导入「按名称匹配、不创建」同口径）。
- MUST NOT 校验命中记录的 `status`：命中 `status=0`（停用）的记录同样 MUST 写入其 `id`（与 `resolveAssetPlaceRefs` 刻意不校验停用、允许资产沿用停用记录的既有口径一致）。

**不引入新错误**：匹配失败 MUST NOT 使签收返回错误。本行为不新增 HTTP 状态码，也不新增业务码，且 MUST NOT 改动任何既有提示文案；签收的既有响应与错误口径 MUST 保持不变——非调入单位签收返回 `HTTP 403`；重复或并发签收返回业务码 `400`（HTTP 状态码仍为 200，提示文案沿用既有实现）。

**与签收主流程的关系**：地点/部门解析 MUST 在签收的同一个数据库事务内、创建新资产之前完成；其成功与否 MUST NOT 影响签收其余步骤。签收成功时调剂单 MUST 仍为 `status=signed` 且 `sign_by` / `sign_at` 非空、`new_asset_id` MUST 指向新资产、`active_lock` MUST 为 `NULL`、上架单 MUST 为 `closed`；原资产 MUST 仍为 `transferred_out` 且 `org_id` 保持调出单位，新资产 MUST `org_id = to_org_id`、`status=in_use`、`source_asset_id` 指向原资产；双方台账各有一条记录（不得重复创建）。

#### Scenario: 调入方单位存在同名地点时挂接该记录

- **WHEN** 调剂单 `to_org_id` 为 B 单位，原资产 `location` 为「三楼301」，B 单位的 `storage_locations` 中存在 `name="三楼301"` 的记录（`id=9`）
- **THEN** 签收返回 HTTP 200 且响应体 `code=200`；新建资产 `location_id=9`、`location="三楼301"`，且库中该资产可按 `location_id=9` 被资产列表筛选命中

#### Scenario: 调入方单位无同名地点时只保留文本

- **WHEN** 调剂单 `to_org_id` 为 B 单位，原资产 `location` 为「临时仓库」，B 单位的 `storage_locations` 中不存在名称为「临时仓库」的记录
- **THEN** 签收返回 `code=200`；新建资产 `location_id` 为 `NULL`、`location="临时仓库"`，`storage_locations` 表行数不变，该资产在按地点筛选时不被命中但关键字可检索到

#### Scenario: 原资产地点与部门文本为空

- **WHEN** 原资产 `location` 与 `use_dept` 均为空字符串，调入方单位下无对应空名记录
- **THEN** 签收返回 `code=200` 且不报错；新建资产 `location_id` 与 `dept_id` 均为 `NULL`、`location` 与 `use_dept` 均为空字符串，不创建任何空名记录

#### Scenario: 跨单位同名地点不会误挂调出方记录

- **WHEN** 调出方 A 单位有 `storage_locations` 记录「三楼301」（`id=5`），调入方 B 单位也有同名记录「三楼301」（`id=9`），原资产 `org_id` 为 A、`location="三楼301"`
- **THEN** 签收后新建资产 `org_id` 为 B、`location_id=9`（B 单位记录），MUST NOT 为 `5`；`location` 为「三楼301」

#### Scenario: 命中停用记录照常挂接

- **WHEN** 调入方 B 单位存在名称为「三楼301」的记录但 `status=0`（已停用），原资产 `location="三楼301"`
- **THEN** 签收返回 `code=200`；新建资产 `location_id` 指向该停用记录、`location="三楼301"`，签收不因记录停用而失败，也不因此把 `location_id` 置空

#### Scenario: 使用部门按同一规则解析

- **WHEN** 原资产 `use_dept="综合科"`，调入方 B 单位存在 `departments` 记录 `name="综合科"`（`id=3`）；同一单据中原资产 `location` 为「临时仓库」而 B 单位无此地点
- **THEN** 新建资产 `dept_id=3`、`use_dept="综合科"`，同时 `location_id` 为 `NULL`、`location="临时仓库"`；两个字段各自独立匹配、互不影响

#### Scenario: 文本首尾空白不影响匹配

- **WHEN** 原资产 `location` 为「" 三楼301 "」（首尾含空格），调入方 B 单位存在 `name="三楼301"` 的记录（`id=9`）
- **THEN** 匹配成功，新建资产 `location_id=9` 且 `location="三楼301"`（取记录名，去掉了首尾空白）

#### Scenario: 签收主流程不受影响

- **WHEN** 调入方单位持有 `transfers:sign` 的账号对 `approved` 单据签收，且地点与部门均未命中同名记录
- **THEN** 返回 `code=200`；调剂单 `status=signed`、`sign_by` / `sign_at` 非空、`new_asset_id` 指向新资产、`active_lock` 为 `NULL`；上架单 `status=closed`；原资产 `status=transferred_out` 且 `org_id` 仍为调出单位；新资产 `org_id` 为调入单位、`status=in_use`、`source_asset_id` 等于原资产 ID、`asset_no` 为 `{原编号}-T{transfer_id}`、`qr_token` 非空且不等于原资产 `qr_token`；双方台账各有且仅有一条对应记录
