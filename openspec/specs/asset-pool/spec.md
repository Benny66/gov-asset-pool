# asset-pool Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 闲置资产上架申请

资产管理员 SHALL 能将本单位的闲置资产提交上架到区域公物仓，填写成色标签与说明。上架单初始状态 MUST 为 `pending`（待审核）。系统 MUST 校验：资产归属当前账号单位、资产状态为 `idle`、该资产不存在 `pending` / `approved` / `locked` 的进行中上架单。提交成功后 MUST 生成一条待审核站内消息给审核员。

#### Scenario: 闲置资产提交上架成功
- **WHEN** 持有 `pools:list` 的账号对本单位 `idle` 资产提交 `{asset_id:12, condition:"usable", description:"外观良好，含电源"}`
- **THEN** 系统返回 `code=200`，生成 `status=pending` 的上架单，资产状态仍为 `idle`，审核员收到一条待审核站内消息

#### Scenario: 非闲置资产上架被拒绝
- **WHEN** 账号对 `in_use` 或 `transferring` 状态的资产发起上架
- **THEN** 系统返回业务码 `400` 与提示「仅闲置资产可上架」，不生成上架单

#### Scenario: 同一资产重复上架被拒绝
- **WHEN** 资产已存在 `pending`、`approved` 或 `locked` 的上架单，用户再次提交上架
- **THEN** 系统返回业务码 `400` 与提示「该资产已在上架流程中」，不产生第二条上架单

### Requirement: 上架一级审核

调剂审核员 SHALL 对 `pending` 上架单执行通过或驳回。通过后上架单状态 MUST 置 `approved`，资产状态 MUST 置 `idle` 并进入共享池；驳回 MUST 记录驳回理由，上架单置 `rejected`。每次审核 MUST 记录审核人、审核时间与备注。重复审核（非 `pending`）MUST 被拒绝，避免并发重复入池。

#### Scenario: 审核通过进入共享池
- **WHEN** 持有 `pools:audit` 的审核员对 `pending` 上架单提交 `{action:"approve", remark:"同意入池"}`
- **THEN** 上架单 `status` 变 `approved`、`audited_by` 为审核员、`audited_at` 非空，该资产出现在共享池检索结果中，提交人收到审核通过站内消息

#### Scenario: 驳回需填写理由并回退
- **WHEN** 审核员提交 `{action:"reject", remark:"实物状态与描述不符"}`
- **THEN** 上架单 `status` 变 `rejected` 且 `audit_remark` 为驳回理由，资产状态保持 `idle` 且不出现在共享池，提交人收到含驳回理由的站内消息

#### Scenario: 重复审核被拒绝
- **WHEN** 审核员对已 `approved` 或 `rejected` 的上架单再次提交审核
- **THEN** 系统返回业务码 `400` 与提示「该上架单已审核」，上架单状态不变

#### Scenario: 无上架审核权限被拒绝
- **WHEN** 仅持有 `pools:view` 的账号调用 `PUT /api/pools/listings/:id/audit`
- **THEN** 系统返回 HTTP `403`，上架单状态不变

### Requirement: 公物仓共享池检索

共享池 SHALL 仅展示上架单状态为 `approved` 的资产。系统 MUST 支持按资产类别、所属地区、所属单位、成色标签筛选与关键词（资产名称/规格/备注）模糊搜索，分页返回卡片所需字段（资产图、名称、规格、所属单位、成色标签、备注）。资产详情 MUST 返回完整档案与该资产的历史流转记录（上架审核、调剂申请、调拨、签收）。

#### Scenario: 多条件筛选只返回在池资产
- **WHEN** 用户查询 `GET /api/pools/items?category_code=computer&region=XX区&condition=usable&keyword=笔记本&page=1&page_size=10`
- **THEN** 返回的 `list` 每项对应上架单 `status=approved`、类别为 `computer`、所属单位地区为 `XX区`、成色 `usable` 且名称/规格/备注含「笔记本」，`total` 为命中总数；`pending` 与 `rejected` 的资产不出现在结果中

#### Scenario: 详情返回完整档案与流转历史
- **WHEN** 用户查看共享池中某资产详情 `GET /api/pools/items/:id`
- **THEN** `data` 含资产完整档案字段与 `history` 数组，`history` 按时间正序包含该资产的上架、审核、调剂与签收节点，每项含操作人、操作时间、节点名与备注
