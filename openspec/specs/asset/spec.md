# asset Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 资产档案录入与编号唯一

系统 SHALL 提供资产档案的录入、编辑、详情、列表与删除能力。必填字段为资产名称、资产编号、资产类别；可选字段为规格型号、购置日期、原值、存放地点、使用部门、SN 序列号、照片、标签、备注。资产编号 MUST 全局唯一，且不可修改。资产新增时 MUST 自动归属当前账号所属单位（`org_id` 取自登录态，不接受前端传入），并 MUST 生成不可猜测的 `qr_token`（32 位随机十六进制）。编辑与删除 MUST 限定在资产所属单位内，跨单位操作返回 `403`。

#### Scenario: 资产管理员录入资产成功
- **WHEN** 持有 `assets:create` 的账号提交 `{name:"联想笔记本", asset_no:"ZC2024-0001", category_code:"computer", spec:"T14", original_value:5200, location:"3楼301", use_dept:"办公室"}`
- **THEN** 系统返回 `code=200`，新资产 `status` 为 `in_use`，`org_id` 等于当前账号所属单位，`qr_token` 非空且长度 32，`asset_no` 为 `ZC2024-0001`

#### Scenario: 资产编号重复被拒绝
- **WHEN** 用户提交的 `asset_no` 与库中既有资产重复
- **THEN** 系统返回业务码 `400` 与提示「资产编号已存在」，不创建记录

#### Scenario: 跨单位编辑资产被拒绝
- **WHEN** 归属 A 单位的账号编辑归属 B 单位的资产（`PUT /api/assets/:id`）
- **THEN** 系统返回 HTTP `403`，资产字段不变

### Requirement: 资产状态流转约束

资产状态 MUST 为 `in_use`（在用）、`idle`（闲置待调剂）、`transferring`（调剂中）、`transferred_out`（已调拨出库）、`scrapped`（报废）五者之一。合法手工流转仅限 `in_use ↔ idle` 与 `in_use/idle → scrapped`；`transferring` 与 `transferred_out` MUST 只能由调剂流程驱动，禁止手工设置。`transferred_out` 与 `scrapped` 为只读留档状态，MUST NOT 再参与上架或调剂。

#### Scenario: 非法状态流转被拒绝
- **WHEN** 用户尝试将 `transferred_out` 的资产手工改回 `in_use`
- **THEN** 系统返回业务码 `400` 与提示「当前状态不允许该操作」，资产状态保持 `transferred_out`

#### Scenario: 报废资产不可再次上架
- **WHEN** 用户对 `scrapped` 状态的资产发起公物仓上架
- **THEN** 系统返回业务码 `400` 与提示「已报废资产不可上架」，不生成上架单

### Requirement: 资产 Excel 批量导入

系统 SHALL 支持通过 `.xlsx` 批量导入存量资产，导入列 MUST 与系统提供的导入模板一致（资产名称、资产类别、规格型号、购置日期、原值、存放地点、使用部门、资产编号、SN 序列号、标签、备注）。系统 MUST 校验文件类型、必填列与逐行数据；合法行入库，非法行跳过并返回行号与原因。导入资产 MUST 归属当前账号所属单位，状态默认 `in_use`，并自动生成 `qr_token`。

#### Scenario: 部分合法行导入成功
- **WHEN** 用户上传 10 行数据，其中 8 行合法、2 行缺少资产名称
- **THEN** 系统返回 `code=200`，`data` 为 `{success_count:8, fail_count:2, errors:[{row:3,message:"资产名称不能为空"},{row:7,message:"资产名称不能为空"}]}`，库中新增 8 条资产

#### Scenario: 非 xlsx 文件被拒绝
- **WHEN** 用户上传扩展名为 `.csv` 或 `.xls` 的文件
- **THEN** 系统返回业务码 `400` 与提示「仅支持 .xlsx 格式文件」，不写入任何资产

### Requirement: 二维码与资产开放详情页

系统 MUST 为每个资产提供二维码内容（`{origin}/public/asset/{qr_token}`），由前端本地渲染二维码图片供打印张贴。系统 SHALL 提供免登录的开放详情接口与页面，凭 `qr_token` 返回资产的最小披露档案（名称、资产编号、类别、规格、状态、所属单位、存放地点、照片、标签、备注），MUST NOT 返回原值、SN 序列号、购置日期与流转操作入口。

#### Scenario: 扫码匿名查看资产最小档案
- **WHEN** 未登录用户访问 `GET /api/public/assets/:token` 且 token 有效
- **THEN** 系统返回 `code=200`，`data` 含 `name`、`asset_no`、`category_code`、`spec`、`status`、`org_name`、`location`、`photo_url`、`tags`、`remark`，且不含 `original_value`、`sn`、`purchase_date`

#### Scenario: 无效 token 返回不存在
- **WHEN** 未登录用户访问不存在的 `qr_token`
- **THEN** 系统返回业务码 `404` 与提示「资产不存在」，页面展示空态而非报错堆栈

### Requirement: Web 端简易盘点

系统 SHALL 支持创建盘点任务：创建时按当前单位的资产快照生成盘点清单（每个资产一条盘点项，初始结果 `pending`），并记录任务总数。盘点人 MUST 在 Web 端逐条勾选标记结果为 `present`（在册）、`missing`（盘亏）、`damaged`（损坏）并可填写备注。任务状态为 `ongoing` 时可反复修改；结束任务后状态置 `finished`，MUST NOT 再修改任何盘点项。

#### Scenario: 勾选标记盘点结果
- **WHEN** 盘点人对 `ongoing` 任务的某条盘点项提交 `{result:"missing", remark:"库房未见实物"}`
- **THEN** 系统返回 `code=200`，该盘点项 `result` 为 `missing`、`checked_by` 为当前账号、`checked_at` 非空，任务 `checked_count` 加 1

#### Scenario: 已结束盘点任务禁止修改
- **WHEN** 对 `finished` 状态的盘点任务提交盘点项结果
- **THEN** 系统返回业务码 `400` 与提示「盘点任务已结束，不可修改」，盘点项保持原值
