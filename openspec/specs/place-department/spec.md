# place-department Specification

## Purpose

TBD - created by archiving change enhance-asset-location-and-filters. Update Purpose after archive.

## Requirements

### Requirement: 地点与部门主数据归属单位

系统 SHALL 以两张独立表维护「存放地点」（`storage_locations`）与「使用部门」（`departments`），每条记录的字段 MUST 包含 `org_id`（归属单位）、`name`（名称，长度 ≤100）、`status`（`1` 启用 / `0` 停用）、`remark`（备注，长度 ≤500）。每条记录 MUST 归属且仅归属一个单位，`org_id` MUST 指向一个已存在的单位。同一单位内同类记录的 `name` MUST 唯一（数据库层唯一键 `(org_id, name)`），跨单位 MUST 允许同名。两类记录 MUST 分表存储，MUST NOT 合并为「一张表 + kind 字段」。仍被资产引用（存在 `assets.location_id` 或 `assets.dept_id` 指向该记录）的记录 MUST 拒绝删除；停用 MUST 允许。重命名记录 MUST 同步刷新所有引用该记录的资产档案上 `location` / `use_dept` 字符串快照，使展示值与记录名一致。

#### Scenario: 同一单位内名称重复被拒绝

- **WHEN** 持有 `orgs:create` 的账号在 A 单位下已存在「3楼301」时，再次提交 `{org_id:<A单位>, name:"3楼301"}`
- **THEN** 系统返回 HTTP `200` 且响应体 `code=400`、`message` 为「该单位下地点名称已存在」，数据库中 A 单位仍只有一条「3楼301」

#### Scenario: 跨单位允许同名

- **WHEN** A 单位下已有「综合科」，持有 `orgs:create` 的账号在 B 单位下提交 `{org_id:<B单位>, name:"综合科"}`
- **THEN** 系统返回 `code=200`，`data` 含新记录 `id`，且 `org_id` 为 B 单位；A、B 两单位各自拥有独立的「综合科」记录，互不影响

#### Scenario: 被资产引用的记录禁止删除

- **WHEN** 持有 `orgs:delete` 的账号删除一条已被 3 个资产以 `location_id` 引用的存放地点
- **THEN** 系统返回 HTTP `200` 且响应体 `code=400`、`message` 为「该地点已被资产引用，无法删除，可改为停用」，记录与资产的 `location_id` 均保持不变

#### Scenario: 重命名同步资产快照

- **WHEN** 持有 `orgs:edit` 的账号把 A 单位的存放地点「301」改名为「301室」，且有 2 个资产的 `location_id` 指向该记录、`location` 快照均为「301」
- **THEN** 系统返回 `code=200`，该 2 个资产的 `location` 快照均变为「301室」，资产列表、详情与导出中的存放地点随之显示「301室」

### Requirement: 地点与部门维护接口与权限边界

系统 SHALL 提供以下接口：分页列表（`GET /api/places/locations`、`GET /api/places/departments`，支持 `org_id`、`keyword`（按名称模糊）、`status`、`page`、`page_size`）、启用项下拉（`GET /api/places/locations/all`、`GET /api/places/departments/all`）、创建、更新、启停（`PUT /api/places/{locations|departments}/:id/status`）与删除。管理类接口 MUST 复用既有权限码而不新增：查询用 `orgs:view`，创建用 `orgs:create`，更新与启停用 `orgs:edit`，删除用 `orgs:delete`。启用项下拉接口 MUST 只要求登录（不要求 `orgs:view`），否则内置角色 `asset_admin`（权限清单不含 `orgs:view`）会在资产表单里拿到 403；该接口 MUST 对非超管强制本单位并忽略传入的 `org_id`。其余接口对非超管 MUST 强制本单位：请求体或查询参数携带他单位 `org_id` 时 MUST 返回 HTTP `403`（响应体 `code=403`），MUST NOT 静默改写为本单位。`status=0` 的记录 MUST NOT 出现在启用项下拉中，但仍 MUST 在带 `status=0` 的分页列表中可查。

#### Scenario: 无 orgs:view 的账号仍能取本单位下拉

- **WHEN** 一个只持有 `assets:view`/`assets:create`（无 `orgs:view`）且归属 A 单位的账号请求 `GET /api/places/locations/all`
- **THEN** 系统返回 HTTP `200` 且 `code=200`，`data` 为 A 单位下 `status=1` 的存放地点数组，HTTP 状态非 `403`

#### Scenario: 无创建权限被拒绝

- **WHEN** 仅持有 `orgs:view` 的账号调用 `POST /api/places/departments`
- **THEN** 系统返回 HTTP `403` 与响应体 `code=403`，数据库中不新增任何部门记录

#### Scenario: 非超管指定他单位被拒绝

- **WHEN** 归属 A 单位、非超管的账号调用 `POST /api/places/locations` 并提交 `{org_id:<B单位>, name:"B库房"}`
- **THEN** 系统返回 HTTP `403` 与响应体 `code=403`，不创建记录；改用 A 单位 `org_id` 或不传 `org_id` 时创建成功且 `org_id` 为 A 单位

#### Scenario: 停用后不再出现在下拉

- **WHEN** 账号把某存放地点 `status` 置 `0`，随后请求 `GET /api/places/locations/all`
- **THEN** 该记录不在 `data` 中；以 `GET /api/places/locations?status=0` 查询时该记录仍在 `list` 中且 `status` 为 `0`

### Requirement: 地点与部门维护入口

系统管理分组 SHALL 提供叶子页面「地点与部门」，路径 `/system/place`，页面 MUST 以两个 tab 分别维护存放地点与使用部门。菜单可见性与直接访问权限 MUST 由 `orgs:view` 控制；页面内新增按钮 MUST 受 `orgs:create` 控制、编辑与启停 MUST 受 `orgs:edit` 控制、删除 MUST 受 `orgs:delete` 控制。页面 MUST 提供单位（仅超管可选，非超管锁定本单位）、关键字、状态筛选与分页，并 MUST 展示名称、所属单位、状态、备注与操作列。

#### Scenario: 有权限可见并可切换两类

- **WHEN** 持有 `orgs:view` 的账号登录后展开系统管理分组
- **THEN** 侧边栏出现「地点与部门」，进入后默认展示「存放地点」tab，点击「使用部门」tab 后列表切换为部门数据且各自保留自己的筛选条件

#### Scenario: 无权限不可见且直访被拦

- **WHEN** 不持有 `orgs:view` 的账号登录后查看侧边栏，并直接访问 `/system/place`
- **THEN** 侧边栏不出现「地点与部门」，直接访问被路由守卫导向 `/403`（前端页面，非 HTTP 状态码）

### Requirement: 存量地点与部门文本的一次性迁移

系统 MUST 在数据库初始化流程内执行一次幂等迁移，把资产档案上既有的自由文本 `location` / `use_dept` 转为对应主数据记录并回填 `location_id` / `dept_id`：按 `(org_id, 去除首尾空格后的文本)` 去重建记录（新建记录 `status=1`、`remark` 留空），空白文本 MUST 跳过（对应 `*_id` 保持 NULL），已存在同名记录 MUST 复用而不重复创建，已有 `*_id` 且非空的资产 MUST NOT 被改动。迁移 MUST 幂等：重复启动 MUST NOT 产生重复记录、MUST NOT 改变已回填结果。迁移过程中出现任何错误 MUST 只记录日志并继续启动流程，MUST NOT 阻断服务启动。示例数据写入之后 MUST 再执行一次同一迁移，使示例资产同样具备 `*_id`。

#### Scenario: 首次执行建记录并回填

- **WHEN** 库中存在 A 单位 3 个资产，其中 2 个 `location="3楼301"`、1 个 `location="3楼302"`，且 `location_id` 均为 NULL，系统启动
- **THEN** A 单位下新增 2 条存放地点记录（「3楼301」「3楼302」），对应的 2 个资产 `location_id` 指向「3楼301」、1 个资产 `location_id` 指向「3楼302」，`location` 文本保持不变

#### Scenario: 重复执行不重复建

- **WHEN** 在上一场景已完成后再次启动服务
- **THEN** `storage_locations` 中 A 单位的「3楼301」「3楼302」仍各只有一条，各资产的 `location_id` 与首次执行后完全一致，`updated_at` 不因迁移而变化

#### Scenario: 空白文本跳过

- **WHEN** 某资产 `use_dept` 为空串或全空格、`dept_id` 为 NULL，系统启动
- **THEN** 不创建任何部门记录，该资产 `dept_id` 仍为 NULL，资产其余字段不变

#### Scenario: 示例数据同样被回填

- **WHEN** 空库首次启动（示例数据开关打开），示例资产带「城东区财政局三楼301」等地点文本写入
- **THEN** 示例资产写入完成后同一迁移再执行一次，示例资产的 `location_id` / `dept_id` 均非 NULL，且地点/部门记录数等于示例数据中去重后的文本数
