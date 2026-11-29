# asset-entry Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 精简模式智能表单

系统 SHALL 默认以「精简模式」呈现资产录入表单：仅对资产名称、资产编号、资产类别三个必填项做必填校验与标红，其余通用字段留空 MUST NOT 阻断提交。系统 MUST 提供展开「完整模式」的入口以查看全部字段，模式切换 MUST NOT 丢失已填内容。

#### Scenario: 精简模式只校验必填项

- **WHEN** 用户仅填写资产名称、资产编号、资产类别后提交
- **THEN** 系统返回 `code=200` 并创建资产，规格、购置日期、原值等可选字段留空不报错

### Requirement: 分类联动字段模板

系统 SHALL 依据 `asset_category_fields` 字典中该资产类别的字段模板动态渲染「分类专属字段」，字段定义 MUST 支持 `key`/`label`/`type`/`required`/`unit` 五要素。专属字段值 MUST 以 JSON 对象存入资产 `extra_attrs`，MUST NOT 写入通用字段列。切换类别时 MUST 隐藏不属于新类别的专属字段并清除其已填值。

#### Scenario: 选择电子设备带出硬件字段

- **WHEN** 用户选择资产类别「电子设备」并填写 CPU、内存、硬盘
- **THEN** 表单展示对应专属字段，保存后这些值写入 `extra_attrs`（如 `{"cpu":"i5-1240P","memory":"16","disk":"512"}`），通用字段不受影响

#### Scenario: 切换类别隐藏并清除不适用的专属字段

- **WHEN** 用户先选「电子设备」并填写 CPU，再改选「家具用具」
- **THEN** 硬件类字段从表单隐藏且已填 CPU 被清除，最终提交的 `extra_attrs` 不含 `cpu`

### Requirement: 字段模板缺失降级

当 `asset_category_fields` 未配置该类别、字段定义非合法 JSON、或接口不可用时，系统 MUST 降级为仅展示通用字段，MUST NOT 返回错误、阻断保存或展示异常堆栈。

#### Scenario: 字典缺失时只显示通用字段

- **WHEN** 某资产类别在 `asset_category_fields` 中没有任何配置
- **THEN** 前端只渲染通用字段，保存请求正常返回 `code=200`，`extra_attrs` 为空对象 `{}`

### Requirement: 录入记忆填充

系统 SHALL 在新增资产时回填当前账号上一次成功提交的「存放地点」与「使用部门」，记忆 MUST 按账号与所属单位隔离，并提供一键修改。记忆 MUST 仅保存在浏览器本地（localStorage），MUST NOT 上传服务端或跨账号共享。

#### Scenario: 新增时自动回填上次地点与部门

- **WHEN** 同一账号在本单位上次新增资产时填写了存放地点「3楼301」与使用部门「办公室」，再次打开新增表单
- **THEN** 两个字段自动回填上述值，用户可直接修改或清空后提交，不影响资产创建

### Requirement: 拍照与多图管理

系统 SHALL 支持调用摄像头拍照或选择本地图片，一次可选择多张（上限 9 张）；上传前 MUST 在浏览器端压缩。系统 MUST 按用户排序保存图片列表到 `photos`，并自动将第一张写入 `photo_url` 以兼容既有字段；用户 MUST 可拖拽调整图片顺序。

#### Scenario: 多图上传首图为主图

- **WHEN** 用户一次选择 3 张图片，拖拽调整顺序后保存资产
- **THEN** 3 张图片压缩后上传成功，`photos` 按调整后的顺序保存 3 个地址，`photo_url` 等于第一张地址

### Requirement: Excel 导入先预览再入库

系统 SHALL 提供导入预览接口：上传 `.xlsx` 后仅解析并返回逐行结果（行号、名称、编号、类别、是否合法、错误原因），MUST NOT 写库。编号重复、必填缺失、格式错误的行 MUST 在预览中标红。用户确认后 MUST 复用既有导入接口，仅写入合法行并返回成功/失败统计。

#### Scenario: 预览阶段标红错误行且不写库

- **WHEN** 用户上传含 2 行重复编号与 1 行必填缺失的 xlsx 并请求预览
- **THEN** 预览返回 `{total, valid_count, invalid_count, rows}`，错误行 `valid=false` 且带中文原因，资产总数与预览前一致

#### Scenario: 确认后仅写入合法行

- **WHEN** 用户在预览页点击「确认导入」
- **THEN** 系统写入全部合法行、跳过错误行，返回 `{success_count, fail_count, errors}`，资产列表刷新后仅新增合法行

### Requirement: 批量状态变更

系统 SHALL 支持勾选多个资产后一键变更为指定手工状态（本期仅开放「标记闲置」）。每条 MUST 复用单资产状态机与单位归属校验；非法状态或跨单位的行 MUST 跳过并在结果中列明，MUST NOT 因单行失败回滚其他已成功行。单次批量上限 MUST 为 100 条。

#### Scenario: 批量标记闲置跳过非法行

- **WHEN** 用户勾选 5 个资产（3 个在用、2 个已调出）执行批量标记闲置
- **THEN** 返回 `{success_count:3, skipped:[{id,asset_no,reason}]}`，3 个在用资产变 `idle`，2 个已调出资产状态不变且原因为「当前状态不允许该操作」
