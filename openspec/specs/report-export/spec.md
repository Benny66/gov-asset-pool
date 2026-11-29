# report-export Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 按角色分流默认落地

登录成功或访问根路径时，系统 MUST 按权限码分流默认页面：超级管理员、持有 `transfers:audit` 且持有 `reports:view`、或仅持有 `reports:view` 的账号默认进入统计看板 `/report`；持有 `transfers:view` 的业务账号（资产管理员、经办人等）默认进入待办工作台 `/transfer/workbench`；其余账号按 `notices:view` → `/notice`、否则 `/system/user` 回落，MUST NOT 落入 403。判定 MUST 基于权限码与 `is_admin`，MUST NOT 硬编码用户名或角色名称；侧边栏 MUST 保持可自由切换。

#### Scenario: 资产管理员默认进入工作台

- **WHEN** 持有 `assets:create`、`pools:list`、`reports:view` 但不持有 `transfers:audit` 的资产管理员登录
- **THEN** 登录后落地 `/transfer/workbench`，侧边栏「统计报表」仍可点击进入

#### Scenario: 审核员默认进入统计看板

- **WHEN** 持有 `transfers:audit` 与 `reports:view` 的审核员登录
- **THEN** 登录后落地 `/report`，顶部标题显示「资产看板」

### Requirement: 导出即当前筛选视图

报表/台账页的导出按钮 MUST 携带当前页面的全部筛选条件（关键词、状态、类别、时间区间、单位等）请求导出接口；导出数据 MUST 与当前列表视图同口径，MUST NOT 导出全量或忽略筛选。导出完成后 MUST 提示成功并触发浏览器下载。

#### Scenario: 按当前筛选导出结果一致

- **WHEN** 用户在资产台账筛选 `status=idle&category_code=electronic` 后点击导出
- **THEN** 导出请求携带相同参数，xlsx 数据行数与当前列表 `total` 一致，仅含闲置的电子设备

### Requirement: 导出文件名带日期

导出的 Excel 文件名 MUST 以 `YYYY-MM-DD_` 开头并包含业务名称，例如 `2026-11-29_公物仓调剂台账.xlsx`。文件名 MUST 通过 `Content-Disposition: attachment; filename*=UTF-8''…` 返回，中文 MUST 正确解码。

#### Scenario: 调剂台账导出文件名含日期

- **WHEN** 用户在 2026-11-29 导出调剂记录台账
- **THEN** 下载文件名为 `2026-11-29_公物仓调剂台账.xlsx`，中文无乱码

### Requirement: Excel 表头格式可直接打印

导出的 xlsx MUST 对表头行设置加粗字体、底色、居中、边框，并按内容设置列宽与行高；数据区 MUST 保持可读对齐。文件 MUST 可直接打印上报，MUST NOT 要求用户手工调整格式。

#### Scenario: 导出文件表头带格式

- **WHEN** 用户打开任一导出文件
- **THEN** 首行表头加粗、带底色、居中且有边框，列宽足以完整显示列名与常见内容，直接打印无截断

### Requirement: 台账固定列

报表/台账表格横向滚动时，资产编号、资产名称、状态三列 MUST 固定在左侧，MUST NOT 随横向滚动消失；操作列 SHOULD 固定在右侧。

#### Scenario: 横向滚动固定列保持可见

- **WHEN** 用户将台账表格横向滚动到最右侧
- **THEN** 资产编号、资产名称、状态三列仍固定显示在左侧，其余列正常滚动
