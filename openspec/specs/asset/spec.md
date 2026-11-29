# asset Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 资产档案录入与编号唯一

系统 SHALL 提供资产档案的录入、编辑、详情、列表与删除能力。必填字段为资产名称、资产编号、资产类别；可选字段为规格型号、购置日期、原值、所属单位、存放地点、使用部门、SN 序列号、照片、标签、备注。资产编号 MUST 全局唯一，且不可修改。资产 MUST 归属一个单位：非超管账号新增资产时 `org_id` MUST 取自登录态且 MUST NOT 接受前端传入值；超管账号 MUST 可以指定一个启用单位作为 `org_id`，`org_id` 缺省时仍取超管自身所属单位。新增时 MUST 生成不可猜测的 `qr_token`（32 位随机十六进制）。存放地点与使用部门 MUST 以 `location_id` / `dept_id` 引用主数据记录（见 `place-department` 能力），二者均可为空；传入非空 `location_id` / `dept_id` 时 MUST 校验该记录存在且 `org_id` 等于资产的 `org_id`，不满足时 MUST 返回业务码 `400` 并拒绝保存，以防止跨单位挂载。保存成功时 `location` / `use_dept` 字符串字段 MUST 被同步写入所选记录的名称作为快照，并 MUST 以记录名称为准（不以前端传入的文本为准）。导入的「存放地点」「使用部门」列 MUST 按名称匹配同一单位下已存在的记录并回填 `*_id`，未匹配时 MUST 只写入文本、`*_id` 留空，MUST NOT 因未匹配而拒绝该行，也 MUST NOT 自动创建主数据记录。导出、公开扫码详情、二维码打印、盘点表与报表台账 MUST 继续读取 `location` / `use_dept` 字符串快照，其列头与字段口径 MUST NOT 改变。编辑与删除 MUST 限定在资产所属单位内，跨单位操作返回 `403`。

#### Scenario: 资产管理员按记录录入资产成功

- **WHEN** 持有 `assets:create` 的账号提交 `{name:"联想笔记本", asset_no:"ZC2024-0001", category_code:"computer", spec:"T14", original_value:5200, location_id:5, dept_id:3}`，其中记录 5、3 均属于该账号单位
- **THEN** 系统返回 `code=200`，新资产 `status` 为 `in_use`、`org_id` 等于当前账号所属单位、`qr_token` 非空且长度 32，`location_id=5`、`dept_id=3`，且 `location`、`use_dept` 分别等于记录 5、3 的名称

#### Scenario: 资产编号重复被拒绝

- **WHEN** 用户提交的 `asset_no` 与库中既有资产重复
- **THEN** 系统返回 HTTP `200` 且响应体 `code=400`、提示「资产编号已存在」，不创建记录

#### Scenario: 跨单位编辑资产被拒绝

- **WHEN** 归属 A 单位的账号编辑归属 B 单位的资产（`PUT /api/assets/:id`）
- **THEN** 系统返回 HTTP `403`，资产字段不变

#### Scenario: 超管指定他单位建档

- **WHEN** 超管提交 `POST /api/assets` 并携带 `org_id=<B单位>`（启用状态）
- **THEN** 系统返回 `code=200`，新资产 `org_id` 为 B 单位；若 `org_id` 指向停用或不存在的单位，则返回业务码 `400` 与提示「请选择有效单位」

#### Scenario: 非超管无法指定他单位

- **WHEN** 归属 A 单位的非超管账号在 `POST /api/assets` 请求体中携带 `org_id=<B单位>`
- **THEN** 系统返回 HTTP `403` 与响应体 `code=403`，不创建资产

#### Scenario: 跨单位挂载地点被拒绝

- **WHEN** A 单位账号保存资产时传入属于 B 单位的 `location_id`
- **THEN** 系统返回 HTTP `200` 且响应体 `code=400`、提示「存放地点不属于该资产所属单位」，资产记录不变；上传入属于本单位但 `status=0` 的记录时保存成功（停用记录允许保留原有引用）

#### Scenario: 导入按名称挂接已有记录

- **WHEN** 用户导入 2 行资产，同一单位下已存在存放地点「3楼301」，第 1 行地点列填「3楼301」、第 2 行填「临时仓库」（库中不存在）
- **THEN** 两行均导入成功；第 1 行 `location_id` 指向「3楼301」且 `location` 为「3楼301」，第 2 行 `location_id` 为 NULL、`location` 为「临时仓库」，且库中不新增「临时仓库」记录

#### Scenario: 字段扩展后导出与公开详情不破

- **WHEN** 用户导出资产台账，并匿名访问某资产的公开详情 `GET /api/public/assets/:token`
- **THEN** 导出的列头仍为「资产名称、资产类别、规格型号、购置日期、原值、存放地点、使用部门、资产编号、SN 序列号、标签、备注」共 11 列且存放地点/使用部门有值；公开详情仍返回 `location` 字段且不含 `original_value`、`sn`、`purchase_date`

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

### Requirement: 资产列表关联字段筛选

资产列表与导出的筛选条件 MUST 包含：关键字（对资产名称、资产编号、规格型号、SN 序列号模糊匹配）、状态、资产类别、所属单位（仅超管可指定，非超管 MUST 被强制为本单位且不报错）、存放地点（`location_id`）、使用部门（`dept_id`）；各条件之间 MUST 为 AND 组合。地点与部门条件 MUST 按 `location_id` / `dept_id` 等值匹配，MUST NOT 按名称模糊匹配。列表与导出 MUST 复用同一条件集合，保证「导出即当前筛选视图」。前端筛选区的「重置」MUST 一次清空全部筛选条件并回到第 1 页。查询无命中 MUST 返回空 `list` 与 `total=0`，MUST NOT 返回错误或兜底全量。对于尚未回填 `*_id` 的存量/导入资产，按地点或部门筛选 MUST 不命中（其名称仍可通过关键字检索），页面 MUST 以筛选提示说明这一点。

#### Scenario: 按存放地点筛选

- **WHEN** 用户选择存放地点「3楼301」（`location_id=5`）并查询
- **THEN** 返回的 `list` 每项 `location_id` 均为 `5`，`total` 等于该地点在查询单位下的资产数，其他地点的资产不出现

#### Scenario: 地点与状态组合筛选

- **WHEN** 用户选择使用部门「综合科」（`dept_id=3`）与状态「闲置」（`status=idle`）并查询
- **THEN** 返回的 `list` 每项同时满足 `dept_id=3` 且 `status='idle'`，任一条件不满足的记录不出现

#### Scenario: 超管按单位筛选、非超管强制本单位

- **WHEN** 超管请求 `GET /api/assets?org_id=<B单位>&location_id=5`；随后 A 单位非超管账号请求 `GET /api/assets?org_id=<B单位>`
- **THEN** 前者返回 B 单位下 `location_id=5` 的资产；后者不报错，但结果仍限定在 A 单位内（`org_id` 参数被忽略），`list` 中不存在 B 单位资产

#### Scenario: 重置清空全部条件

- **WHEN** 用户已设置关键字「笔记本」、类别「电子设备」、状态「在用」、存放地点与使用部门后点击「重置」
- **THEN** 5 个条件全部清空、页码回到 1，列表返回本单位全量资产且 `total` 等于重置前无条件查询的 `total`

#### Scenario: 无命中返回空列表

- **WHEN** 用户选择的单位、地点与部门组合下没有任何资产
- **THEN** 系统返回 `code=200`、`data.list` 为空数组、`data.total=0`，页面展示空状态而非错误提示

#### Scenario: 导出与列表同口径

- **WHEN** 用户以「单位 + 存放地点 + 状态」筛选后点击导出
- **THEN** 导出请求携带相同的 `org_id`、`location_id`、`status` 参数，xlsx 数据行数等于当前列表 `total`
