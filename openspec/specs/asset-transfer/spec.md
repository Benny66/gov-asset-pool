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
