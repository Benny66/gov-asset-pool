# report Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 资产总台账与导出

系统 SHALL 提供资产总台账查询，支持按状态、单位、类别筛选，并按当前权限范围返回数据。导出 MUST 生成 `.xlsx`，列与资产台账一致（资产编号、名称、类别、规格、状态、所属单位、存放地点、使用部门、购置日期、原值、标签、备注），文件名含导出时间。资产管理员 MUST 只导出本单位数据，超级管理员与全局报表角色可导出全部单位数据。

#### Scenario: 按状态筛选导出资产台账
- **WHEN** 用户以 `status=idle` 请求 `GET /api/reports/assets/export?status=idle`
- **THEN** 返回 `Content-Disposition: attachment` 的 xlsx 文件，表头与台账列一致，数据行仅含 `idle` 状态资产，行数与 `GET /api/assets?status=idle` 的 `total` 一致

### Requirement: 调剂记录台账导出

系统 SHALL 提供调剂记录台账，汇总所有调拨历史（单号、资产编号与名称、调出单位、调入单位、申请人、状态、提交时间、审批时间、签收时间），并支持按时间区间与状态筛选导出 `.xlsx`。已驳回与已撤回单据 MUST 保留在台账中并可被筛出，不得物理删除。

#### Scenario: 导出本期调剂记录
- **WHEN** 用户请求 `GET /api/reports/transfers/export?start=2026-11-01&end=2026-11-30`
- **THEN** 返回 xlsx 文件，包含提交时间落在区间内的全部调剂单（含 `rejected` 与 `cancelled`），每行含调出/调入单位名与当前状态中文名

### Requirement: 三张核心看板

系统 SHALL 提供本单位统计看板，包含：资产分布（`in_use`/`idle`/`transferred_out` 三类计数，用于饼图）、闲置资产清单（本单位 `idle` 资产列表）、本期调剂汇总（时间区间内调出数量与调入数量）。看板数据 MUST 限定当前账号所属单位；超级管理员可指定 `org_id` 查看任意单位。饼图 MUST 由前端用 CSS 绘制，不引入图表库。

#### Scenario: 本单位看板三项数据口径
- **WHEN** 归属 A 单位的账号请求 `GET /api/reports/dashboard?start=2026-11-01&end=2026-11-30`
- **THEN** `data.distribution` 含 `in_use`、`idle`、`transferred_out` 三个计数且合计等于 A 单位对应状态资产数；`data.idle_assets` 仅含本单位 `idle` 资产；`data.transfer_summary.out_count` 统计 A 单位作为调出方且状态为 `signed` 的单据数，`in_count` 统计 A 单位作为调入方且状态为 `signed` 的单据数，未签收单据不计入，且三项数据均不含其他单位

### Requirement: 报表权限控制

报表与导出的全部接口 MUST 挂载权限码 `reports:view`；资产台账原始列表权限仍由 `assets:view` 控制。无权限调用 MUST 返回 HTTP `403`，且不得通过导出接口绕过数据范围限制。

#### Scenario: 无报表权限被拒绝
- **WHEN** 仅持有 `assets:view` 的账号请求 `GET /api/reports/dashboard` 或任一 `/api/reports/*/export`
- **THEN** 系统返回 HTTP `403`，不生成任何文件也不返回统计数据
