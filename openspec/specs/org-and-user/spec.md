# org-and-user Specification

## Purpose

TBD - created by archiving change add-asset-pool-mvp. Update Purpose after archive.

## Requirements

### Requirement: 单位组织维护

系统 SHALL 提供单位（Org）的新增、编辑、查询、停用与删除能力，单位字段 MUST 包含单位名称、单位编码、单位类型（`region` 区/镇、`unit` 单位）、上级单位、所属地区、联系人、联系电话、状态、排序。单位名称与单位编码 MUST 全局唯一。单位管理接口 MUST 按权限码 `orgs:view` / `orgs:create` / `orgs:edit` / `orgs:delete` 做 RBAC 校验。

#### Scenario: 超级管理员创建单位成功
- **WHEN** 拥有 `orgs:create` 的用户提交 `{name:"XX区财政局", code:"CZJ", type:"unit", region:"XX区", parent_id:0, status:1}`
- **THEN** 系统返回 `code=200`，`data` 含新单位 `id`，该单位状态为启用，可在单位列表与用户表单的单位下拉中出现

#### Scenario: 单位名称重复被拒绝
- **WHEN** 用户提交的新单位名称与已存在单位重名（或单位编码重复）
- **THEN** 系统返回业务码 `400` 与中文提示「单位名称已存在」或「单位编码已存在」，且不创建任何记录

#### Scenario: 无单位新增权限被拒绝
- **WHEN** 仅持有 `orgs:view` 的账号调用 `POST /api/orgs`
- **THEN** 系统返回 HTTP `403` 与业务码 `403`，不写入数据库

#### Scenario: 单位下仍有账号时禁止删除
- **WHEN** 拥有 `orgs:delete` 的用户删除一个仍有 `status=1` 账号归属的单位
- **THEN** 系统返回业务码 `400` 与提示「该单位下仍有账号，无法删除」，单位保留；用户可改为将单位 `status` 置 0 停用

### Requirement: 账号归属唯一单位

每个账号 MUST 归属且仅归属一个单位，User 记录新增 `org_id` 字段（非空、建索引）。创建与编辑用户时 MUST 校验 `org_id` 指向的单位存在且为启用状态。用户列表 MUST 支持按单位筛选，并返回单位名称用于展示。

#### Scenario: 创建账号必须指定有效单位
- **WHEN** 拥有 `users:create` 的用户提交新账号但 `org_id` 为空、或指向不存在/已停用的单位
- **THEN** 系统返回业务码 `400` 与提示「请选择有效单位」，账号不创建

#### Scenario: 用户列表按单位筛选
- **WHEN** 用户以 `org_id=3` 查询 `GET /api/users?org_id=3`
- **THEN** 返回的 `list` 中每个用户的 `org_id` 均为 3，且 `total` 为该系统内该单位账号数

### Requirement: 四类业务角色与权限码种子

系统初始化 MUST 幂等补齐三类业务角色（`asset_admin` 资产管理员、`transfer_auditor` 调剂审核员、`applicant` 普通经办人），超级管理员沿用既有 `is_admin`。所有新增权限码 MUST 在 `initBaseData` 的权限声明块内注册并按 code 幂等写入，同时赋予 `admin` 角色全部权限。审核员 MUST 具备跨单位的公物仓审核与调剂审批可见范围。

#### Scenario: 空库初始化后业务角色可用
- **WHEN** 系统首次启动且库中无业务角色
- **THEN** 角色表存在 `asset_admin`、`transfer_auditor`、`applicant` 三条启用记录，权限表存在 `assets:*`、`pools:*`、`transfers:*`、`inventories:*`、`orgs:*`、`notices:view`、`reports:view` 全部权限码，`admin` 角色已关联全部权限

#### Scenario: 审核员可见跨单位待审数据
- **WHEN** 归属 A 单位的账号持有 `transfer_auditor` 角色并查询待审核调剂单列表
- **THEN** 列表包含所有单位处于 `pending_audit` 的单据，而非仅本单位数据

### Requirement: 用户表单的单位必填选择

用户管理前端（`frontend/src/views/system/user/index.vue`）的新增/编辑用户表单 MUST 提供「单位」字段，取值字段名为 `org_id`，控件位置 MUST 在「角色」字段之前，且为必填。

提交前前端 MUST 校验 `org_id` 不为 0：校验不通过时 MUST 以页面提示（`ElMessage.warning`）告知「请选择单位」，弹窗保持打开，且 MUST NOT 发出 `POST /api/users` 或 `PUT /api/users/:id` 请求。

单位下拉候选项 MUST 来自 `GET /api/orgs/all` 响应体的 `data.list`，且 MUST 只包含 `status=1` 的启用单位；`status=0` 的停用单位 MUST NOT 出现在可选项内。

#### Scenario: 超管新增用户可选任意启用单位并创建成功

- **WHEN** 超级管理员（`is_admin=1`）在用户管理页点击「新增用户」，填写用户名，在「单位」下拉中选中启用单位「市财政局」（`id=2`），点击「确定」
- **THEN** 前端发出 `POST /api/users`，请求体含 `org_id=2`；后端返回 HTTP 200 且响应体 `code=200`；弹窗关闭、列表刷新，该用户所在行「单位」列显示「市财政局」

#### Scenario: 未选单位时前端拦截且不发请求

- **WHEN** 任意账号在「新增用户」表单只填了用户名、未选择单位，点击「确定」
- **THEN** 页面提示「请选择单位」，弹窗保持打开、已填内容不丢失；浏览器网络面板中 MUST NOT 出现任何 `POST /api/users` 请求

#### Scenario: 停用单位不出现在单位下拉

- **WHEN** 超级管理员打开用户表单的单位下拉，且系统中存在 `status=0` 的停用单位「XX 镇财政所」
- **THEN** 下拉候选中不包含该停用单位；接口 `GET /api/orgs/all` 的 `data.list` 本身也只返回启用单位

### Requirement: 非超管账号的单位锁定

登录态 `is_admin` 为假的账号 MUST NOT 能在界面上选择自己所属单位之外的单位。其用户表单「单位」字段 MUST 呈现为不可编辑（`disabled` 下拉或只读文本），取值固定为当前登录账号的 `userInfo.org_id`；提交时 MUST 以该值作为 `org_id`。

非超管账号的用户管理流程 MUST NOT 依赖 `GET /api/orgs/all`（该接口要求权限码 `orgs:view`，非超管可能不具备，误调会得到 HTTP 403）；非超管模式下 MUST NOT 发出该请求。

页面初始化 MUST NOT 因账号缺少某个参照数据权限码而中断：`GET /api/roles/all`（要求 `roles:view`）MUST 仅在账号具备该权限码时调用，且其异常 MUST NOT 阻断单位数据的加载；否则非超管打开页面会收到全局 HTTP 403 错误提示，且单位字段无法渲染。

非超管账号自身 `userInfo.org_id` 为 0（历史数据未回填单位）时，单位字段 MUST 提示「未归属单位，请联系管理员」，提交 MUST 被前端拦截且不发出请求。

#### Scenario: 非超管新增用户时单位锁为本单位

- **WHEN** 某单位账号（`is_admin=0`，`org_id=2`，持有 `users:view` 与 `users:create`）打开「新增用户」表单
- **THEN** 「单位」字段显示为其所属单位名称且不可编辑，无法改为其他单位；填写用户名后提交，请求体 `org_id=2`，后端返回 `code=200`

#### Scenario: 非超管不触发 orgs/all 请求

- **WHEN** 上述非超管账号打开用户管理页，并反复打开「新增用户」与「编辑」弹窗
- **THEN** 浏览器网络面板中 MUST NOT 出现 `GET /api/orgs/all` 请求，页面无 HTTP 403 报错；若该账号同时不具备 `roles:view`，亦 MUST NOT 出现 `GET /api/roles/all` 请求，且无全局错误提示，单位字段照常渲染

#### Scenario: 非超管自身未归属单位时禁止建号

- **WHEN** 非超管账号的 `userInfo.org_id` 为 0（历史数据未归属单位）打开「新增用户」表单
- **THEN** 「单位」字段显示「未归属单位，请联系管理员」；点击「确定」被前端拦截提示，不发请求

### Requirement: 编辑用户的单位回填与变更

打开编辑弹窗时 MUST 把 `form.org_id` 回填为该用户列表行的当前 `org_id`。提交时 MUST 携带 `org_id`；未改动单位时 MUST 原值回传，MUST NOT 省略该字段，MUST NOT 传 0。

超级管理员 MUST 能把用户改到任意启用单位；非超管 MUST 保持用户原单位不变（字段不可编辑）。

非超管编辑**任意**用户（含不属于自己单位的用户）时，提交的 `org_id` MUST 取该用户在打开编辑弹窗时的原始 `org_id`，MUST NOT 取当前登录账号的 `userInfo.org_id`。即防篡改的目的是阻止非超管把账号建到别的单位，MUST NOT 反过来把他人账号挪到自己单位。

若用户当前单位已被停用，单位字段 MUST 展示为「<单位名称>（已停用）」的回填项且该项不可作为保存值；操作者 MUST 改选一个启用单位后才能保存，未改选时点击「确定」MUST 被前端拦截、不发请求。

归属 `org_id=0` 的历史用户 MUST 由超级管理员补选单位后再保存：非超管对该类用户的单位字段处于不可编辑态，无法把 `org_id` 由 0 改为有效值，故非超管保存此类用户 MUST 被前端拦截（提示「请选择单位」）——这是预期行为，MUST NOT 当作缺陷放宽。该类数据 MUST NOT 由建号/改号接口产生（`EnsureOrgEnabled` 已禁止），只可能来自历史库。

#### Scenario: 超管编辑用户改单位后列表与详情同步

- **WHEN** 超级管理员对原属单位 A 的用户点击「编辑」，把单位改为启用单位 B，点击「确定」
- **THEN** 请求体 `org_id` 为单位 B 的 `id`，后端返回 `code=200`；列表该行「单位」列随即显示单位 B 名称；再次打开该用户编辑弹窗时单位回填为单位 B

#### Scenario: 编辑不改单位直接保存不置 0

- **WHEN** 超级管理员打开某用户（`org_id=2`）编辑弹窗，不触碰「单位」字段，直接点击「确定」
- **THEN** 请求体 `org_id=2`（非 0），后端返回 `code=200`，该用户 `org_id` 保持 2

#### Scenario: 非超管编辑用户不能改单位

- **WHEN** 非超管账号（`org_id=8`）编辑本单位的一名用户（`org_id=8`），尝试切换「单位」字段
- **THEN** 「单位」字段不可编辑且取值恒为 `userInfo.org_id`；保存后该用户 `org_id` 仍为 8

#### Scenario: 非超管编辑他单位用户后单位保持不变

- **WHEN** 非超管账号（`org_id=8`）在用户列表中打开一名属于其他单位的用户（`org_id=6`）的编辑弹窗，仅修改姓名后点击「确定」
- **THEN** 请求体 `org_id=6`（等于被编辑用户原单位，而非编辑者单位 8），后端返回 `code=200`；保存后该用户 `org_id` 仍为 6，列表「单位」列不变

#### Scenario: 归属停用单位的用户必须改选单位才能保存

- **WHEN** 超级管理员编辑一个当前所属单位已被停用（`status=0`）的用户
- **THEN** 单位字段显示「<原单位名称>（已停用）」；直接点「确定」被前端拦截并提示改选启用单位，不发请求；改选任一启用单位后保存成功

### Requirement: 用户列表的单位展示

用户列表 MUST 新增「单位」列，位置 MUST 在「角色」列之前，取值 MUST 为接口返回的 `row.org.name`。

`org` 缺失（`null` / `undefined`，对应历史数据 `org_id=0`）时 MUST 显示占位「—」，MUST NOT 抛出渲染错误或影响同行其他列与分页。

列表数据 MUST 继续复用既有 `GET /api/users`（服务端已 `Preload("Org")`）；MUST NOT 为本列新增接口或修改后端返回结构。

#### Scenario: 列表展示单位名称

- **WHEN** 超级管理员打开用户管理列表，某行数据 `org_id=2`、`org` 为 `{id:2, name:"市财政局"}`
- **THEN** 该行「单位」列显示「市财政局」

#### Scenario: 用户未归属单位时显示占位

- **WHEN** 列表某条数据的 `org` 为 `null`（历史数据 `org_id=0`）
- **THEN** 该行「单位」列显示「—」，其余列与分页操作正常

### Requirement: 前端校验与后端兜底的分层

前端对 `org_id` 的必填与可选范围校验 MUST 只承担体验优化职责；服务端 `EnsureOrgEnabled` MUST 保持为最终判定，前端 MUST NOT 假定可替代后端校验，也 MUST NOT 为绕过场景在后端放宽校验。

绕过前端直接提交无效 `org_id` 时，后端 MUST 维持既有响应口径：HTTP 状态码 200，业务码 `400`，`message` 为「请选择有效单位」，且不创建账号。

无建号权限的账号直接调用建号接口时，后端 MUST 维持既有响应口径：HTTP 状态码 403，业务码 `403`，不创建账号。

> 口径说明：本项目业务错误统一用 HTTP 200 + 响应体 `code` 承载（`utils.Fail`），仅认证/鉴权失败使用 HTTP 401/403（`utils.Unauthorized` / `utils.Forbidden`）。上文中「HTTP 200」与「业务码 400」是两层，不可混写。

#### Scenario: 绕过前端提交无效单位

- **WHEN** 直接以 `org_id=0`，或 `org_id` 指向一个 `status=0` 的停用单位，调用 `POST /api/users`
- **THEN** 返回 HTTP 状态码 200、响应体 `{"code":400,"message":"请选择有效单位","data":null}`，用户表中无新增记录

#### Scenario: 无建号权限的账号调用建号接口

- **WHEN** 不持有 `users:create` 权限码的账号调用 `POST /api/users`
- **THEN** 返回 HTTP 状态码 403、响应体 `code=403`，用户表中无新增记录
