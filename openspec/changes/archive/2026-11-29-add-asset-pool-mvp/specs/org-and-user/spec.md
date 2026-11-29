## ADDED Requirements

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
