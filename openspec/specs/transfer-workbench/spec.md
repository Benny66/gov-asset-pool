# transfer-workbench Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 极简申请表单

调剂申请表单 MUST 自动带入资产名称、编号、调出单位等资产信息，用户仅需填写领用部门、用途、期望交付时间、备注四项，并在「自取／配送」中选择交付方式。选择「配送」时期望交付时间 MUST 为必填；选择「自取」时 SHOULD 默认取当天日期。表单 MUST NOT 要求用户重复选择资产或填写申请单位。

#### Scenario: 四项信息完成申请

- **WHEN** 用户从共享池快速申请入口提交 `{receive_dept:"综合科", purpose:"新入职员工办公", expected_at:"2026-12-05", remark:"", delivery_method:"delivery"}`
- **THEN** 系统返回 `code=200` 与 `transfer_no`，调剂单保存交付方式与期望交付时间，资产信息由后端按上架单自动带入

### Requirement: 流程卡片式工作台

系统 SHALL 提供「待办工作台」页面，登录后按「待我处理／审核中／已完成／已驳回」四组展示调剂单卡片，每组 MUST 显示单据数量；卡片 MUST 展示资产名称、申请人、所属单位与当前可执行操作按钮。工作台数据 MUST 按当前账号的权限码与所属单位计算，MUST NOT 依赖用户名硬编码。

#### Scenario: 工作台按四组展示卡片与数量

- **WHEN** 持有 `transfers:confirm` 的资产管理员打开待办工作台
- **THEN** 页面展示四个分组及各自数量，卡片展示资产名、申请人、调出/调入单位与「确认」「详情」等可用按钮

#### Scenario: 不同角色的待我处理组不同

- **WHEN** 审核员与资产管理员分别打开待办工作台
- **THEN** 审核员「待我处理」仅含 `pending_audit` 单据，资产管理员「待我处理」仅含本单位 `pending_from` 与本单位 `approved` 待签收单据，双方均不出现不可操作的他单位单据

### Requirement: 驳回理由模板

调剂审核员驳回时系统 MUST 提供内置理由模板：资产已被其他单位申领、资产故障待维修、本单位内部优先使用；审核员 MUST 可选择一个模板并补充文字，最终驳回理由 MUST 为「模板 + 补充文字」。驳回成功后 MUST 自动向申请人发送含驳回理由的站内通知。

#### Scenario: 选择模板驳回并自动通知

- **WHEN** 审核员选择模板「资产故障待维修」并补充「屏幕有裂痕」后确认驳回
- **THEN** 调剂单 `reject_reason` 为「资产故障待维修：屏幕有裂痕」，状态变为 `rejected`，申请人收到含该理由的站内消息

### Requirement: 多方协同节点可视化

调剂单详情 MUST 以横向进度条展示「提交申请 → 调出确认 → 审核 → 签收」四个协同节点，每个已完成节点 MUST 标注操作人与操作时间，未到达节点 MUST 置灰；驳回或撤回 MUST 在对应节点以终止态标识。

#### Scenario: 详情展示节点操作人与时间

- **WHEN** 一张调剂单已完成调出确认、尚未审批时打开详情
- **THEN** 「提交申请」「调出确认」节点高亮并显示操作人与时间，「审核」「签收」节点置灰，驳回/撤回节点不出现

### Requirement: 签收照片与自动推送

调入方签收 SHALL 支持上传签收照片（可选，最多 1 张），照片地址保存到调剂单 `sign_photo_url`。签收 MUST 在既有事务内完成资产状态变更与调拨单数据补全，并在事务内自动向调出单位确认人与审核员推送「已签收」站内消息。

#### Scenario: 上传照片签收后自动推送双方

- **WHEN** 调入方上传签收照片并确认签收
- **THEN** 调剂单 `status=signed`、`sign_photo_url` 非空，原资产 `transferred_out` 且调入方新建资产，调出单位持有 `transfers:confirm` 的账号与审核员各收到一条「调拨单已签收」消息

### Requirement: 调拨单二维码脱敏溯源

调拨单打印页 MUST 自带二维码，二维码内容 MUST 指向该调剂单的公开摘要页；公开摘要页 MUST 免登录展示调拨单号、资产名称、调出单位→调入单位、当前状态、各节点时间，MUST NOT 展示原值、SN、申请人手机号、用途、备注等敏感或业务细节。历史单据无 `public_token` 时 MUST 不展示二维码且不报错。

#### Scenario: 扫码打开调拨单摘要页

- **WHEN** 用手机扫描调拨单二维码
- **THEN** 免登录打开摘要页，展示单号、资产名、双方单位、当前状态与各节点时间，页面无编辑入口

#### Scenario: 摘要页不泄露敏感字段

- **WHEN** 未登录用户请求调拨单公开摘要接口
- **THEN** 响应仅含 `order_no`、`transfer_no`、`asset_name`、`from_org_name`、`to_org_name`、`status`、`status_label`、`nodes`，不含 `original_value`、`sn`、`phone`、`purpose`、`remark`

### Requirement: 已签收与已归档只读

已签收（`signed`）的调剂单 MUST NOT 再执行确认、审批、签收、撤回任一操作；已归档资产（`transferred_out`／`scrapped`）MUST NOT 再编辑或删除。上述操作 MUST 返回业务码 `400` 与友好中文提示，MUST NOT 产生任何数据变更。

#### Scenario: 已签收单据再次操作被拒绝

- **WHEN** 用户对 `signed` 调剂单再次提交审批或签收
- **THEN** 系统返回业务码 `400` 与提示「该调拨单已签收，不可再修改」，调剂单与资产状态不变
