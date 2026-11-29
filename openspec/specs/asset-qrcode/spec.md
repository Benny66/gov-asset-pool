# asset-qrcode Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 保存后二维码预览与打印

资产新建成功后系统 MUST 立即弹出二维码预览弹窗，展示二维码图片、资产编号与名称，并提供「打印」按钮。二维码图片 MUST 由前端本地生成（复用 `qrcode`），MUST NOT 依赖外部二维码服务；用户关闭弹窗后 MUST 可在资产列表再次打开同一预览。

#### Scenario: 新建保存后立即预览并可打印

- **WHEN** 用户成功新增一条资产
- **THEN** 弹窗自动展示该资产二维码与编号，点击「打印」打开仅含二维码、编号、名称的打印窗口，关闭弹窗后列表可再次打开二维码预览

### Requirement: A4 一页多码排版

系统 SHALL 支持勾选多个资产后生成 A4 多码排版并打印：一页 MUST 按固定网格排列多个资产码（默认 3 列 × 4 行），每个码下方 MUST 标注资产编号与名称。排版 MUST 使用浏览器打印 CSS 实现，MUST NOT 新增 PDF/排版依赖；超过单页容量时 MUST 自动分页。

#### Scenario: 勾选多个资产打印 A4 多码

- **WHEN** 用户勾选 10 个资产并点击「批量打印二维码」
- **THEN** 打开打印预览，10 个二维码按 3 列网格排布，单页最多 12 个、超出自动续页，每个码下方显示对应资产编号与名称

### Requirement: 扫码轻量页最小披露

手机扫码 MUST 打开免登录轻量页，页面 MUST 仅展示资产名称、编号、类别、规格、状态、所属单位、存放地点、照片、标签、备注；MUST NOT 展示原值、SN、购置日期，MUST NOT 在未登录状态展示任何操作入口。

#### Scenario: 未登录扫码仅看公开信息

- **WHEN** 未登录用户通过手机相机打开 `/public/asset/{token}`
- **THEN** 页面展示上述最小披露字段，页面不存在「标记闲置」或其他编辑入口，接口响应不含 `original_value`、`sn`、`purchase_date`

### Requirement: 登录后扫码标记闲置

已登录且持有 `assets:edit`、资产归属当前账号单位且资产状态为 `in_use` 的用户，扫码页 SHALL 展示「标记闲置」按钮；点击并二次确认后 MUST 将该资产状态改为 `idle`，并提示成功。无权限、跨单位或资产状态不允许时 MUST NOT 展示可操作入口；直接调用接口 MUST 返回 `403` 或业务码 `400`。

#### Scenario: 有权限用户扫码标记闲置成功

- **WHEN** 归属 A 单位、持有 `assets:edit` 的账号扫码打开本单位一条 `in_use` 资产，点击「标记闲置」并确认
- **THEN** 接口返回 `code=200`，资产状态变为 `idle`，页面状态标签同步更新为「闲置」

#### Scenario: 无权限或跨单位不可操作

- **WHEN** 未持有 `assets:edit` 的账号，或归属 B 单位的账号扫码打开 A 单位资产
- **THEN** 页面不展示「标记闲置」按钮；若绕过前端直接调用标记接口，系统返回 HTTP `403`，资产状态不变
