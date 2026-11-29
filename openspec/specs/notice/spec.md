# notice Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 业务事件触发站内消息

系统 SHALL 在关键业务节点自动生成站内消息，消息 MUST 含标题、正文、类型、关联业务对象（类型+ID）、接收人、已读标记。至少覆盖：调剂申请提交、审核通过、审核驳回、待签收提醒、上架审核结果。消息 MUST 在业务事务提交后生成，接收人 MUST 精确到具体账号而非广播。

#### Scenario: 申请提交通知调出单位
- **WHEN** 经办人成功提交一张调剂申请
- **THEN** 调出单位中持有 `transfers:confirm` 的账号各生成一条类型为 `transfer_submitted` 的未读消息，正文含申请单号与资产名称，其他单位账号不产生该消息

#### Scenario: 审核结果通知申请人
- **WHEN** 审核员对调剂单执行通过或驳回
- **THEN** 申请人收到一条类型为 `transfer_approved` 或 `transfer_rejected` 的消息；驳回时正文 MUST 包含驳回理由

### Requirement: 待签收与上架审核提醒

审批通过后系统 MUST 向调入单位持有 `transfers:sign` 的账号生成待签收提醒（类型 `pending_sign`）。上架单审核完成后 MUST 向上架提交人生成上架审核结果消息（类型 `pool_audited`），驳回时含理由。上述消息与业务状态在同一事务提交成功后才可生成，业务失败 MUST NOT 产生消息。

#### Scenario: 审批通过触发待签收提醒
- **WHEN** 调剂单审批通过进入 `approved`
- **THEN** 调入单位持有 `transfers:sign` 的每个账号各有一条 `pending_sign` 未读消息；若审批事务回滚，则这些消息一条也不存在

### Requirement: 未读数与已读标记

系统 SHALL 提供当前账号的站内消息列表、未读数量查询、单条已读与全部已读能力，接口 MUST 按权限码 `notices:view` 校验且只能读写本人消息。消息列表 MUST 支持按已读状态过滤并分页返回。

#### Scenario: 未读数与已读标记且不可越权
- **WHEN** 账号有 3 条未读消息，查询未读数后对其中 1 条标记已读，随后又尝试标记一条属于他人的消息
- **THEN** 未读数接口先返回 `data.unread_count=3`；标记本人消息返回 `code=200` 后该消息 `is_read=true` 且 `read_at` 非空、未读数变为 2；标记他人消息返回业务码 `404` 与提示「消息不存在」，该消息状态不变
