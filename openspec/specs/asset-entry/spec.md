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

系统 SHALL 在新增资产时回填当前账号上一次成功提交的「存放地点」与「使用部门」，记忆 MUST 按账号与所属单位隔离，并提供一键清除。记忆内容 MUST 记录所选主数据记录的 `id`（`location_id` / `dept_id`），MUST NOT 仅记录自由文本名称。回填时 MUST 按当前表单单位重新拉取记录并在下拉中选中对应项；若记忆中的记录已被删除、已被停用或不属于当前单位，该项 MUST 被丢弃且不阻断表单打开。记忆 MUST 仅保存在浏览器本地（localStorage），MUST NOT 上传服务端或跨账号共享。

#### Scenario: 回填上次选择的地点与部门

- **WHEN** 同一账号在本单位上次新增资产时选择了存放地点「3楼301」与使用部门「办公室」，再次打开新增表单
- **THEN** 两个下拉自动选中上述记录（显示对应名称），用户可直接改选或清空后提交，不影响资产创建

#### Scenario: 记忆中的记录失效则丢弃该项

- **WHEN** 记忆里记录的存放地点已被停用，再次打开新增表单
- **THEN** 存放地点下拉为空（不选中任何项、也不显示「已停用」占位），使用部门仍按记忆正常回填，表单可直接使用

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

### Requirement: 资产表单的单位归属与地点部门联动

资产新增/编辑表单 MUST 提供「所属单位」字段，并沿用 `org-and-user` 能力已确立的身份区分模式（见其「非超管账号的单位锁定」需求）：超管 MUST 可从全部启用单位中选择，非超管该字段 MUST 为禁用态且取值恒为登录账号所属单位，且该路径 MUST NOT 请求 `GET /api/orgs/all`（无 `orgs:view` 的非超管会拿到 403）。

「存放地点」与「使用部门」MUST 由自由文本输入改为单选下拉，选项 MUST 按表单当前 `org_id` 拉取该单位下 `status=1` 的记录（走 `GET /api/places/{locations|departments}/all`）。用户切换「所属单位」时，已选的地点与部门 MUST 被清空，并 MUST 按新单位重新加载选项。编辑既有资产时，若其 `location_id` / `dept_id` 指向的记录不在当前选项内（已停用，或属主单位为历史数据），表单 MUST 追加一个不可再选的占位项，标签为「<记录名>（已停用）」以正确显示原值；用户 MUST 可以改选其他记录或清空该字段。

购置日期 MUST 在**新增**时默认填充当天日期（`YYYY-MM-DD`），并 MUST 允许用户改选任意其他日期；**编辑**既有资产时 MUST NOT 覆盖已保存的日期；该字段为空时 MUST 仍允许保存，MUST NOT 被改为必填。

提交时 MUST 携带 `org_id`（仅超管场景实际生效）、`location_id`、`dept_id`；用户清空地点或部门时 MUST 显式提交 `null`，使服务端将该字段置空，MUST NOT 因「空值被忽略」而保留旧引用。

#### Scenario: 非超管单位字段锁定

- **WHEN** 归属 A 单位的非超管账号打开新增资产表单
- **THEN** 「所属单位」显示 A 单位名称且不可编辑，页面未发起 `GET /api/orgs/all` 请求，地点与部门下拉按 A 单位加载

#### Scenario: 切换单位清空已选并重载选项

- **WHEN** 超管在编辑表单中已选择 A 单位的存放地点「3楼301」与使用部门「综合科」，随后把「所属单位」改为 B 单位
- **THEN** 地点与部门两个下拉的已选值被立即清空，选项重新按 B 单位加载，且不再包含 A 单位的「3楼301」与「综合科」

#### Scenario: 停用记录以只读占位显示

- **WHEN** 编辑一个 `location_id` 指向已停用记录「3楼301」的资产
- **THEN** 存放地点下拉显示「3楼301（已停用）」且该项不可再次被选中，用户可改选其他启用记录或将字段清空；直接保存时该引用保持不变

#### Scenario: 新增默认当天日期且可改

- **WHEN** 用户在 2026-11-30 打开新增资产表单
- **THEN** 购置日期输入框预填「2026-11-30」；用户改选为「2024-05-06」后保存，资产 `purchase_date` 为 `2024-05-06`

#### Scenario: 编辑不覆盖已有日期、空日期可保存

- **WHEN** 编辑一个 `purchase_date` 为「2022-03-15」的资产，以及新增一个未改动日期并被清空的资产
- **THEN** 前者的购置日期输入框仍为「2022-03-15」且保存后不变；后者（日期为空）保存成功，`purchase_date` 为空串，不出现「购置日期必填」类报错

#### Scenario: 清空地点可真正置空

- **WHEN** 用户清空某资产已选的存放地点后保存
- **THEN** 请求中 `location_id` 为 `null`，保存后该资产 `location_id` 为 NULL 且 `location` 快照为空串，列表中存放地点显示为空
