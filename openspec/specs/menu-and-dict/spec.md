# menu-and-dict Specification

## Purpose

TBD - created by archiving change add-onboarding-and-demo-data. Update Purpose after archive.

## Requirements

### Requirement: 补齐三个业务字典类型

`backend/database/database.go` 的 `syncDictData` MUST 幂等补齐下列字典类型与字典项，判重 MUST 沿用既有口径（类型按 `dict_types.code`、项按 `(dict_type_id, value)`），命中即跳过，MUST NOT 覆盖管理员改过的 `label` / `sort` / `status` / `remark`。

| `DictType.Code` | `DictType.Name` | 字典项（`label` / `value` / `sort`） |
|---|---|---|
| `org_type` | 单位类型 | 单位 / `unit` / 1；区/镇 / `region` / 2 |
| `delivery_method` | 交付方式 | 自取 / `self_pickup` / 1；配送 / `delivery` / 2 |
| `transfer_purpose` | 常用调剂用途 | 新入职员工办公使用 / `onboarding` / 1；临时项目借用 / `project` / 2；设备老化更新 / `replace` / 3；会议与培训保障 / `meeting` / 4 |

- 只允许新增上述 3 个类型；MUST NOT 修改既有 5 个字典类型（`user_status`、`common_status`、`asset_category`、`asset_condition`、`asset_category_fields`）与 `asset_no_rule`。
- MUST NOT 新增「消息分类」字典：`notices.category` 的单一真相在后端 `internal/noticecat`，另建同义字典会产生两处真相。
- MUST NOT 新增「资产处置方式」字典：当前只有 `scrapped` 一个终态且无处置流程，字典项无消费方。
- `region`（行政区域）MUST NOT 建字典：共享池「地区」筛选项由 `GET /api/orgs` 响应的 `regions` 字段（单位聚合派生）提供，另建字典会产生两处真相。

#### Scenario: 三个字典类型被补齐

- **WHEN** 空库启动后调用 `GET /api/dict/code/org_type`（及 `/api/dict/code/delivery_method`、`/api/dict/code/transfer_purpose`）
- **THEN** 三个请求均返回 HTTP 200 且业务码 `code=200`，`data` 条数与上表一致
- **AND** `org_type` 返回的 `value` 集合为 `{region, unit}` 且按 `sort` 升序为「单位、区/镇」；`delivery_method` 为 `{self_pickup, delivery}`

#### Scenario: 管理员改过的字典项不被覆盖

- **WHEN** 管理员把 `delivery_method` 中 `delivery` 的 `label` 改为「送货上门」后重启后端
- **THEN** 该项 `label` 仍为「送货上门」
- **AND** 不产生第二条 `value = delivery` 的字典项

### Requirement: 业务字典读取权限边界

`GET /api/dict/code/:code` MUST 只要求**登录态**（JWT 有效），MUST NOT 要求 `dict:view` 或任何其它权限码；其余字典接口 MUST 保持既有权限码不变（`GET /dict/types`、`/dict/types/:id`、`/dict/items` 为 `dict:view`；写操作与导入导出为 `dict:create` / `dict:edit` / `dict:delete`）。

- 理由：字典读是**所有业务页面的下拉基础数据**（`asset_category`、`org_type`、`delivery_method`、`transfer_purpose`），不是管理操作；只有 `admin` 持有 `dict:view` 会让 4 个示例账号的业务下拉全部 403。
- MUST NOT 通过「给业务角色补 `dict:view`」解决：`/system/dict` 菜单叶子的 `meta.permission` 即 `dict:view`，补了会让业务角色的侧边栏出现「系统管理 → 字典管理」入口，属语义错误。
- 安全边界：`code` 为路径参数，只返回该类型下 `status=1` 的条目；业务字典只含枚举 `label`/`value`/`sort`，无敏感字段；写与管理接口全部维持原权限保护。

#### Scenario: 非管理员可读业务字典但不可读字典管理接口

- **WHEN** 以 `applicant_demo`（无 `dict:view`）调用 `GET /api/dict/code/asset_category` 与 `GET /api/dict/types`
- **THEN** 前者返回 HTTP 200 且业务码 `code=200`，`data` 为 5 条资产类别（非空）
- **AND** 后者返回业务码 `code=403`（无 `dict:view` 被拒），且该账号登录后侧边栏不含「系统管理 → 字典管理」

### Requirement: 前端消费字典并提供回退

下列 3 处前端硬编码常量 MUST 改为「优先读字典，字典为空或接口失败时回退硬编码」：

| 位置 | 现状 | 改为 |
|---|---|---|
| `frontend/src/views/system/org/index.vue` | `TYPE_LABELS = { unit: '单位', region: '区/镇' }` 与两处 `el-option` 硬编码 | 读 `org_type` 字典渲染下拉与标签 |
| `frontend/src/views/pool/browse/index.vue` | 快速申请弹窗的交付方式单选（`self_pickup` / `delivery`）与「用途」自由输入 | 交付方式读 `delivery_method` 字典；「用途」输入框上方增加「常用用途」快捷标签，点击把 `label` 填入 `purpose`（仍可手动改写） |
| `frontend/src/views/transfer/index.vue` | `DELIVERY_LABELS = { self_pickup: '自取', delivery: '配送' }` | 读 `delivery_method` 字典；无字典时回退原常量 |

- 回退 MUST 保留原有文案，MUST NOT 因字典缺失出现空白下拉或 `undefined` 文案；
- 字典读取 MUST 走既有 `getDictItemsByCode` 接口，MUST NOT 新增接口或依赖；
- 快捷标签点击 MUST 只填入文本，MUST NOT 改变 `purpose` 的必填校验与长度上限。

#### Scenario: 字典缺失时回退不空白

- **WHEN** 把 `org_type` 字典类型停用（或接口返回空数组）后打开 `/system/org`
- **THEN** 「类型」下拉仍显示「单位」「区/镇」两项，表格类型列仍显示中文标签
- **AND** 页面无报错、无空白选项、无 `undefined` 文案

### Requirement: 「新手引导」菜单入口

前端路由 MUST 新增顶级分组「新手入门」，用于承载新手引导页的常驻入口：

- 分组 `path: 'guide'`，`meta: { title: '新手入门', icon: 'Compass' }`，`children` MUST 只有 1 个叶子；
- 叶子 `path: ''`、`name: 'GuideHome'`、`component: () => import('@/views/guide/index.vue')`、`meta: { title: '新手引导', icon: 'Reading', permission: 'notices:view' }`；
- 完整访问路径 MUST 为 `/guide`；
- `meta.permission` MUST 复用既有权限码 `notices:view`，本期 MUST NOT 新增任何权限码（四类业务角色与 `user` 角色均持有该码，入口对全部登录用户可见）；
- 分组 MUST 满足 `eslint-rules/menu-group.js`：非空 `meta.title` + `meta.icon`、`children` 非空、且存在 `path: ''` 的子项。

#### Scenario: 四类角色都能看到入口且未新增权限码

- **WHEN** 分别以 `admin`、`asset_admin_demo`、`transfer_auditor_demo`、`applicant_demo` 登录
- **THEN** 侧边栏均出现「新手入门 → 新手引导」，点击进入 `/guide`，不跳转到前端 `/403` 路由页（前端路由守卫行为，与 HTTP 状态码无关）
- **AND** 执行 `make test` 时权限码总数仍为 42，`Test_PermissionCodesRegisteredInBaseData` 与 `Test_FrontendPermissionCodesRegisteredInBackend` 通过，`make lint` 的 `menu-group` 规则通过
