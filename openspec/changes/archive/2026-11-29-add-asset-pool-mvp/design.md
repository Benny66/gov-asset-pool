## Context

基线是 Base 脚手架：Go 1.21+ / Gin / GORM / SQLite 后端（`controller → service → model` 三层，`{code,message,data}` 响应），Vue3 + Element Plus + Pinia + Vite 管理端（两级分组菜单、`@`→`src/`）。已有能力：JWT 登录、用户/角色/权限码 RBAC、字典、操作日志、excelize 导出、统一分页。

已知缺口：**基座没有组织（单位）模型**，User 无归属单位；没有资产、公物仓、调剂、消息、报表任何业务语义。本期必须补齐组织维度，并在其上实现 PRD 的六个模块。

约束：仅 Web 管理端（不做 miniapp / mobile）；新增依赖必须登记 `deps.yaml`；`make test` 的 guard 会把分层、响应协议、权限码注册、菜单分组编译成红检查。

## Goals / Non-Goals

**Goals:**

- 新建单位模型与账号归属，落地四类角色与权限码。
- 覆盖 PRD 六模块最小闭环：资产档案（含二维码、Excel 导入、Web 盘点）→ 上架审核入池 → 池检索 → 调剂申请 → 调出确认 → 审核 → 调拨单 → 签收 → 台账/报表。
- 全流程留痕，状态流转有硬约束，越权与非法流转返回明确错误。
- 尽量零新增依赖：Excel 复用 excelize，PDF 用浏览器打印，饼图用 CSS，仅二维码引入 1 个前端库。

**Non-Goals:**

- 不做资产折旧/财务核算、公开拍卖、电子签章、多级国资对接、对外商城、支付。
- 不做短信、不做小程序/移动端改动、不做小程序扫码。
- 不做复杂 BI、自定义报表设计器。
- 不改 `frontend/src/layout/Layout.vue`（`docs/map.md` 明确禁止，有护栏）。

## Decisions

### D1 新建独立 Org 模型，不复用字典

单位需要层级（区/镇 → 单位）、地区归属、联系人、停用状态，且被 User、Asset 外键式引用，字典（键值对）无法承载关联与筛选。新增 `orgs` 表，User 增 `org_id`（索引、单值归属）。备选「用 Dict 存单位」被否：无法建索引与关联，跨单位权限判断会变成字符串匹配。

### D2 调拨语义 = 原记录出库 + 调入方新建记录（口径 2，原样落地）

签收时在同一事务内：调出方原资产 `status=transferred_out` 且 `org_id` 不变（留在原单位台账、只读留档）；调入方新建资产，`org_id`=调入单位、`status=in_use`、`source_asset_id`=原资产 ID、`origin_asset_no`=原资产编号、`asset_no`=`{原编号}-T{transfer_id}`、生成新 `qr_token`。双方台账都能查到，追溯链靠 `source_asset_id` / `origin_asset_no`。

### D3 审批节点 = 上架 1 级 + 调剂 2 级（口径 3，原样落地）

上架：提交 → `pools:audit` 一级通过即入池（可驳回）。调剂：经办人提交 → 调出单位确认（`transfers:confirm`）→ 审核员审批（`transfers:audit`）→ 生成调拨单 → 调入方签收（`transfers:sign`）→ 状态变更。不引入第二级复核，不引入会签。

### D4 上架单状态与资产状态分离

资产状态只表达资产本体生命周期（`in_use`/`idle`/`transferring`/`transferred_out`/`scrapped`）；「是否在池」由 `pool_listings.status`（`pending`/`approved`/`locked`/`rejected`/`off`/`closed`）表达。这样同一资产可保留完整上架历史，下架/驳回无需回滚资产字段。资产在 `idle` 时上架单为 `approved` 即视为「在池」。

### D5 申请即锁定 + 可空唯一索引防并发

提交调剂申请即在事务内把上架单置 `locked`、资产置 `transferring`，从源头阻断二次申请。数据库层再加一道：`transfers.active_lock` 为可空字符串，进行中时写 `asset:<asset_id>`，进入终态（`rejected`/`cancelled`/`signed`）置 `NULL`；SQLite 唯一索引允许多个 `NULL`，因此「同一资产同时只有一条进行中调剂单」由数据库兜底，不依赖先查后写。上架单同理用可空 `active_asset_id` 唯一索引。签收用条件更新 `WHERE id=? AND status='approved'`，`RowsAffected=0` 即返回「已签收或状态不允许」。

### D6 二维码：前端本地生成 + 公开页最小披露

后端只保存 `qr_token`（crypto/rand 32 hex）并返回内容 `{origin}/public/asset/{token}`，图片由前端 `qrcode` 库本地生成（Canvas/DataURL），支持浏览器打印张贴，内网离线可用。公开接口 `GET /api/public/assets/:token` 免鉴权，只返回名称、编号、类别、规格、状态、所属单位、存放地点、照片、标签、备注，**不返回原值、SN、购置日期、操作入口**，避免未授权泄露敏感资产信息。备选「后端生成 PNG」需新增 Go 二维码依赖，收益低，否。

### D7 Excel：复用 excelize，后端生成、行级报错

导入模板与导出列头共用一份常量，避免列错位；导入逐行校验，合法行入库、非法行跳过并返回 `{row,message}`，整体仍返回 200（业务码 400 仅用于文件级错误如非 xlsx）。导出用 `Content-Disposition: attachment; filename*=UTF-8''…`（复用字典模块做法）。批量导入上限 2000 行，防内存失控。

### D8 PDF：浏览器打印 CSS，零依赖

「资产调剂调拨单」做成独立全屏打印路由 `/print/transfer/:id`，页面用 A4 `@media print` 样式，`window.print()` 由用户选择「另存为 PDF」。备选 gofpdf 需新增 Go 依赖且中文字体打包麻烦，否。

### D9 图表：CSS `conic-gradient` 饼图，零依赖

资产分布饼图用 `conic-gradient` + 图例渲染，数据来自 `/api/reports/dashboard`。备选 echarts 体积大且本期只有一张饼图，否。若二期看板增多再评估引入。

### D10 盘点：Web 端勾选 + 任务快照

口径 1 明确「盘点在 Web 端按清单勾选标记」。创建任务时把本单位资产快照写入 `inventory_items`（每资产一条，`result=pending`），盘点人逐条标记 `present`/`missing`/`damaged` 并写备注；任务 `finished` 后禁止修改。不做扫码盘点、不做盘盈新增（盘盈可通过新增资产补录）。

### D11 权限码与角色种子

权限码前缀一律用复数（遵循 `docs/map.md` 命名约定，由 `pluralize.sh` 产出）：

| 资源 | 权限码 |
|---|---|
| 单位 | `orgs:view` `orgs:create` `orgs:edit` `orgs:delete` |
| 资产 | `assets:view` `assets:create` `assets:edit` `assets:delete` `assets:import` `assets:export` |
| 盘点 | `inventories:view` `inventories:create` `inventories:edit` |
| 公物仓 | `pools:view` `pools:list` `pools:audit` `pools:edit` |
| 调剂 | `transfers:view` `transfers:create` `transfers:confirm` `transfers:audit` `transfers:sign` |
| 消息 | `notices:view` |
| 报表 | `reports:view` |

角色种子（`initBaseData` 幂等补齐，按 code 跳过已有）：`asset_admin`（资产管理员）、`transfer_auditor`（调剂审核员）、`applicant`（普通经办人）；超级管理员沿用 `is_admin`。角色-权限分配：资产管理员含 assets/inventories 全部 + `pools:view/list/edit` + `transfers:view/confirm/sign` + notices/reports；审核员含 `pools:view/audit` + `transfers:view/audit/confirm` + assets:view + orgs:view + notices/reports；经办人含 `pools:view` + `transfers:view/create` + `assets:view` + notices。自定义权限码（`pools:list/audit/edit`、`transfers:confirm/audit/sign`、`assets:import/export`）由 `make gen` 生成基础四件套后手工补进 `initBaseData` 权限声明块，否则 guard `Test_PermissionCodesRegisteredInBaseData` 会失败。

### D12 前端菜单：两级分组，新增 5 个业务分组

`router/index.js` 根 children 追加 `asset`、`pools`、`transfer`、`report`、`notice` 五个分组，`system` 分组内追加 `org` 叶子。每个分组满足「首叶子 `path: ''` 或分组 `redirect`」，由 ESLint `menu-group.js` 强制。公开详情页与打印页挂在根路由（Layout 外），不进菜单。

### D13 消息入口放独立页面，不改 Layout

`docs/map.md` 禁止改 `Layout.vue`，因此站内消息不做顶栏铃铛小红点，而是「消息中心」分组下的独立页面（未读数在页面内展示）。这是已知交互取舍，二期若允许改 Layout 再上顶栏入口。

### D14 字段类型：日期用字符串、金额用 float64

`purchase_date` 用 `YYYY-MM-DD` 字符串（与现有 `last_login_at` 风格一致，避免时区问题）；`original_value` 用 `float64`（MVP 不做财务核算，避免过早引入 decimal 依赖）。统计只需展示与求和，精度满足台账要求。

## 数据模型

所有模型内嵌 `models.BaseModel`（`id`/`created_at`/`updated_at`），JSON tag 全 snake_case。

### orgs

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| name | string(100) | not null, uniqueIndex | 单位名称 |
| code | string(50) | uniqueIndex | 单位编码 |
| type | string(20) | default `unit` | `region` 区/镇、`unit` 单位 |
| parent_id | uint | index, default 0 | 上级单位 |
| region | string(50) | index | 所属地区（跨地区筛选） |
| contact | string(50) | | 联系人 |
| phone | string(20) | | 联系电话 |
| status | int | default 1 | 1 启用 / 0 停用 |
| sort | int | default 0 | 排序 |
| remark | string(500) | | 备注 |

### users（改）

| 变更 | 说明 |
|---|---|
| 新增 `org_id uint` | `gorm:"index"`，账号所属单位 |
| 新增 `org *Org` | `gorm:"foreignKey:OrgID"`，`json:"org,omitempty"` |

### assets

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| asset_no | string(64) | not null, uniqueIndex | 资产编号，不可改 |
| name | string(100) | not null | 资产名称 |
| category_code | string(50) | index | 类别字典码（`asset_category`） |
| spec | string(200) | | 规格型号 |
| purchase_date | string(20) | | 购置日期 |
| original_value | float64 | | 原值 |
| location | string(200) | | 存放地点 |
| use_dept | string(100) | | 使用部门 |
| sn | string(100) | | SN 序列号 |
| photo_url | string(500) | | 照片地址 |
| status | string(20) | index, default `in_use` | 见状态机 |
| tags | string(200) | | 自定义标签，逗号分隔 |
| org_id | uint | index, not null | 所属单位 |
| source_asset_id | *uint | index | 调拨来源资产 ID |
| origin_asset_no | string(64) | index | 来源资产编号（冗余） |
| qr_token | string(64) | uniqueIndex | 二维码 token |
| remark | string(500) | | 备注 |

### pool_listings

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| asset_id | uint | index, not null | 资产 |
| org_id | uint | index | 上架单位 |
| status | string(20) | index, default `pending` | 上架单状态 |
| active_asset_id | *uint | uniqueIndex | 进行中时=asset_id，终态置 NULL（并发兜底） |
| condition | string(50) | | 成色标签快照 |
| description | string(500) | | 上架说明 |
| submitted_by | uint | | 提交人 |
| audited_by | uint | | 审核人 |
| audit_remark | string(500) | | 审核/驳回理由 |
| audited_at | *time.Time | | 审核时间 |
| remark | string(500) | | 备注 |

### transfers

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| transfer_no | string(64) | uniqueIndex | 调剂单号 `DB{yyyyMMdd}{4位}` |
| listing_id | uint | index | 上架单 |
| asset_id | uint | index, not null | 资产 |
| from_org_id | uint | index | 调出单位 |
| to_org_id | uint | index | 调入单位 |
| applicant_id | uint | index | 申请人 |
| purpose | string(500) | not null | 用途 |
| receive_dept | string(100) | | 领用部门 |
| status | string(20) | index | 见状态机 |
| active_lock | *string(64) | uniqueIndex | 进行中 `asset:<id>`，终态 NULL |
| from_confirm_by | uint | | 调出确认人 |
| from_confirm_at | *time.Time | | 调出确认时间 |
| audit_by | uint | | 审批人 |
| audit_at | *time.Time | | 审批时间 |
| audit_remark | string(500) | | 审批备注 |
| reject_reason | string(500) | | 驳回理由 |
| sign_by | uint | | 签收人 |
| sign_at | *time.Time | | 签收时间 |
| order_no | string(64) | | 调拨单号 |
| new_asset_id | *uint | | 调入方新建资产 ID |
| remark | string(500) | | 备注 |

### transfer_flows

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| transfer_id | uint | index, not null | 调剂单 |
| node | string(30) | | `submit` / `from_confirm` / `audit_pass` / `audit_reject` / `sign` / `cancel` / `pool_audit` |
| operator_id | uint | | 操作人 |
| operator_name | string(50) | | 操作人姓名快照 |
| remark | string(500) | | 备注 |

### notices

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| user_id | uint | index, not null | 接收人 |
| title | string(200) | not null | 标题 |
| content | string(500) | | 正文 |
| type | string(30) | index | `transfer_submitted` / `transfer_approved` / `transfer_rejected` / `pending_sign` / `pool_audited` |
| related_type | string(30) | | `transfer` / `pool_listing` |
| related_id | uint | | 关联业务 ID |
| is_read | bool | index, default false | 已读 |
| read_at | *time.Time | | 已读时间 |

### inventory_tasks

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| name | string(100) | not null | 任务名称 |
| org_id | uint | index | 单位 |
| status | string(20) | default `ongoing` | `ongoing` / `finished` |
| total_count | int | | 快照总数 |
| checked_count | int | | 已标记数 |
| created_by | uint | | 创建人 |
| finished_at | *time.Time | | 结束时间 |
| remark | string(500) | | 备注 |

### inventory_items

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| task_id | uint | index, not null | 盘点任务 |
| asset_id | uint | index, not null | 资产 |
| result | string(20) | default `pending` | `pending`/`present`/`missing`/`damaged` |
| checked_by | uint | | 盘点人 |
| checked_at | *time.Time | | 盘点时间 |
| remark | string(500) | | 备注 |

索引补充：`(task_id, asset_id)` 建普通复合索引；`notices(user_id, is_read)` 建复合索引支撑未读数。

## 状态机

### 资产状态

```
[*] → in_use
in_use  --标记闲置(人工)-->  idle
idle    --恢复使用(人工)-->  in_use
in_use  --报废(人工)-->      scrapped
idle    --报废(人工)-->      scrapped
idle    --提交调剂申请(系统)--> transferring
transferring --驳回/撤回(系统)--> idle
transferring --调入方签收(系统)--> transferred_out
transferred_out / scrapped 为终态，禁止手工改出
```

### 上架单状态

```
pending --审核通过--> approved
pending --审核驳回--> rejected
approved --提交调剂申请--> locked
approved --下架--> off
locked  --驳回/撤回--> approved
locked  --签收完成--> closed
rejected / off / closed 为终态
```

### 调剂单状态

```
pending_from  --调出单位确认--> pending_audit
pending_from  --申请人撤回-->   cancelled
pending_audit --审批通过-->     approved
pending_audit --审批驳回-->     rejected
approved      --调入方签收-->   signed
cancelled / rejected / signed 为终态
```

### 盘点状态

```
ongoing --结束盘点--> finished
盘点项 result: pending → present | missing | damaged（finished 前可反复改）
```

## API 清单

统一前缀 `/api`；除公开接口外全部经 `JWTAuth` + `OperationLogger`，并按下表权限码挂 `PermissionRequired`。响应遵循 `{code,message,data}`；分页 `{list,total,page,page_size}`。

### 单位

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/orgs` | `orgs:view` | 分页，支持 keyword/status/type |
| GET | `/orgs/all` | `orgs:view` | 启用单位下拉（含 region 去重列表） |
| GET | `/orgs/:id` | `orgs:view` | 详情 |
| POST | `/orgs` | `orgs:create` | name/code 唯一 |
| PUT | `/orgs/:id` | `orgs:edit` | 唯一性校验 |
| PUT | `/orgs/:id/status` | `orgs:edit` | 停用/启用 |
| DELETE | `/orgs/:id` | `orgs:delete` | 有启用账号则 400 |

### 资产

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/assets` | `assets:view` | 默认本单位；支持 status/category/org_id/keyword |
| GET | `/assets/import-template` | `assets:import` | 下载 xlsx 模板（静态段需在 `/:id` 前注册） |
| GET | `/assets/export` | `assets:export` | 本单位台账 xlsx |
| GET | `/assets/:id` | `assets:view` | 详情（单位隔离） |
| POST | `/assets` | `assets:create` | org_id 取登录态；生成 qr_token |
| PUT | `/assets/:id` | `assets:edit` | 不许改 asset_no |
| PUT | `/assets/:id/status` | `assets:edit` | 仅 in_use↔idle、→scrapped |
| DELETE | `/assets/:id` | `assets:delete` | 有上架/调剂引用则 400 |
| POST | `/assets/import` | `assets:import` | multipart，行级报错 |
| POST | `/assets/upload-photo` | `assets:edit` | multipart，≤5MB，存 `static/uploads/`，返回 url |
| GET | `/assets/:id/qrcode` | `assets:view` | 返回 `{qr_token, qr_content}` |
| GET | `/public/assets/:token` | 无（公开） | 最小披露字段 |

### 盘点

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/inventories` | `inventories:view` | 本单位任务分页 |
| POST | `/inventories` | `inventories:create` | 快照本单位资产 |
| GET | `/inventories/:id` | `inventories:view` | 任务 + 盘点项分页（keyword/result） |
| PUT | `/inventories/:id/items/:itemId` | `inventories:edit` | 标记 result/remark |
| PUT | `/inventories/:id/finish` | `inventories:edit` | ongoing→finished |
| GET | `/inventories/:id/export` | `inventories:view` | 盘点清单 xlsx |

### 公物仓

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/pools/items` | `pools:view` | 仅 approved；category/region/org_id/condition/keyword |
| GET | `/pools/items/:id` | `pools:view` | 档案 + history 时间线 |
| GET | `/pools/listings` | `pools:view` | scope=mine/pending/all |
| POST | `/pools/listings` | `pools:list` | 仅 idle + 无进行中上架单 |
| PUT | `/pools/listings/:id/audit` | `pools:audit` | approve/reject，仅 pending |
| PUT | `/pools/listings/:id/off` | `pools:edit` | 仅 approved 可下架 |

### 调剂

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| POST | `/transfers` | `transfers:create` | 事务：锁资产/上架单 + 生成单号 + 通知 |
| GET | `/transfers` | `transfers:view` | scope=mine/todo_from/todo_audit/todo_sign/all + status |
| GET | `/transfers/:id` | `transfers:view` | 详情 + history |
| PUT | `/transfers/:id/confirm` | `transfers:confirm` | 仅调出单位 |
| PUT | `/transfers/:id/audit` | `transfers:audit` | approve/reject，仅 pending_audit |
| PUT | `/transfers/:id/sign` | `transfers:sign` | 事务：原资产出库 + 新建调入资产 + listing closed |
| PUT | `/transfers/:id/cancel` | `transfers:create` | 仅申请人、仅 pending_from |
| GET | `/transfers/:id/order` | `transfers:view` | 调拨单结构化数据（打印用） |

### 消息

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/notices` | `notices:view` | 仅本人；is_read 过滤 |
| GET | `/notices/unread-count` | `notices:view` | `{unread_count}` |
| PUT | `/notices/:id/read` | `notices:view` | 非本人 404 |
| PUT | `/notices/read-all` | `notices:view` | 全部已读 |

### 报表

| 方法 | 路径 | 权限码 | 要点 |
|---|---|---|---|
| GET | `/reports/dashboard` | `reports:view` | distribution + idle_assets + transfer_summary |
| GET | `/reports/assets/export` | `reports:view` | 资产总台账 xlsx |
| GET | `/reports/transfers/export` | `reports:view` | 调剂记录台账 xlsx（含驳回/撤回） |
| GET | `/reports/idle-assets/export` | `reports:view` | 闲置资产清单 xlsx |

## 前端路由与页面清单

`path: '/'` 下两级结构（分组 → 叶子），新增 5 个分组 + `system` 下 1 个叶子：

| 分组 path / 标题 | 叶子 path | 页面文件 | meta.permission |
|---|---|---|---|
| `asset` 资产管理 | `list` | `views/asset/list/index.vue` | `assets:view` |
| | `inventory` | `views/asset/inventory/index.vue` | `inventories:view` |
| `pools` 公物仓 | ``（首叶子） | `views/pool/browse/index.vue` | `pools:view` |
| | `listings` | `views/pool/listing/index.vue` | `pools:view` |
| `transfer` 调剂管理 | ``（首叶子） | `views/transfer/index.vue`（tab：我的申请 / 待办 / 全部记录） | `transfers:view` |
| `report` 统计报表 | ``（首叶子） | `views/report/dashboard/index.vue` | `reports:view` |
| `notice` 消息中心 | ``（首叶子） | `views/notice/index.vue` | `notices:view` |
| `system` 系统管理（既有） | `org` | `views/system/org/index.vue` | `orgs:view` |

Layout 外的独立路由（不进菜单、路由守卫白名单放行）：

| 路径 | 页面 | 说明 |
|---|---|---|
| `/public/asset/:token` | `views/public/AssetPublic.vue` | 免登录开放详情页（手机扫码打开） |
| `/print/transfer/:id` | `views/transfer/order/Print.vue` | 调拨单打印页，`@media print` + `window.print()` |

页面内部要点：资产列表含状态标签、二维码弹窗、导入对话框、导出按钮；共享池为卡片网格 + 筛选栏 + 申请对话框；调剂页按 `appStore.hasPermission` 显示「待确认 / 待审核 / 待签收」操作按钮；看板饼图用 `conic-gradient`；消息页展示未读数与已读操作。

## 关键实现约束

- 事务只在 service 层，用 `database.DB.Transaction`；controller 不感知事务。
- 权限校验与数据范围分离：RBAC 管「能不能进」，service 管「能看哪些行」（`org_id` 过滤，审核员按角色放宽）。
- 状态流转统一在 service 内先校验合法性再更新，非法返回 `errors.New("当前状态不允许该操作")`，controller 转业务码 400。
- `transfer_no` / `order_no` 用 `DB{yyyyMMdd}{4位序号}`，在事务内取当日最大序号 +1；唯一索引兜底。
- 通知生成必须在业务事务内或紧随其后且失败不回滚主流程（消息失败只记日志，不阻断调剂），但业务失败绝不产生消息。
- 操作日志复用 `OperationLogger`，不重复写 `transfer_flows` 之外的操作审计。

## 复用点（不要重造）

| 能力 | 复用对象 |
|---|---|
| 登录/JWT/当前用户 | `middleware.JWTAuth()`、`c.GetUint("userID")` |
| RBAC | `middleware.PermissionRequired(code)`、`initBaseData` 权限块 |
| 审计 | `middleware.OperationLogger()` + `OperationLog` |
| 响应/分页 | `utils.Success/SuccessPage/Fail/GetPageParams` |
| Excel | `github.com/xuri/excelize/v2` + 字典模块的 `serveXLSX` 写法 |
| 字典 | 新增 `asset_category`、`asset_condition` 字典类型与项 |
| 前端请求 | `utils/request.js`（blob 已支持） |
| 前端权限 | `v-permission` 指令、`appStore.hasPermission` |
| 生成器 | `make gen name=...` 生成三层骨架并自动注册路由/迁移/权限码锚点 |

## 体量说明

- **场景 50 条**（L 上限 55）：`org-and-user` 8、`asset` 11、`asset-pool` 9、`asset-transfer` 14、`notice` 4、`report` 4。
- **任务 33 条**（L 上限 34，M 上限 24）：按文件优先分 22 组，详见 `tasks.md`。
- 超出 M 档（24）的理由：本变更跨端（Go + Vue）、新增 8 张表、4 套状态机、47 个接口。调剂与签收涉及事务、并发唯一性、跨单位越权三类高风险边界，压到 24 条会让「一任务一验收点」无法成立。已通过「一个文件组内合并同层任务」把 40 条压到 33 条，未超过 L 上限。
- **实现批次 6 批**（每批 ≤12 条）：①基座与组织（组 1–2）②资产与盘点（组 3–4）③公物仓与调剂后端（组 5–7）④消息/报表/路由（组 8–9）⑤前端基础与资产/盘点/单位页（组 10–14）⑥前端池/调剂/报表/公开页与验证（组 15–22）。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| SQLite 并发写弱 | 并发申请/签收可能竞争 | 可空唯一索引（D5）+ 条件更新；SQLite 单写天然串行，事务内判断+RowsAffected 校验 |
| 图片存本地磁盘 | 私有化部署需持久化目录 | 复用 `backend/static/`（已在 `.gitignore` 外按需挂载），限制 5MB 与扩展名白名单 |
| 消息无顶栏入口 | 用户可能漏看 | 消息页显示未读数；调剂列表页对「待办」高亮；二期再改 Layout |
| `float64` 金额 | 求和有浮点误差 | MVP 只展示/汇总台账，不做财务对账；二期改 decimal |
| 状态字符串硬编码 | 前后端枚举漂移 | 状态常量集中在 Go service 与前端 `constants/asset.js` 各一份，字段值以本文档为准 |
| 二维码依赖 | 新增 1 个前端包 | 登记 `deps.yaml`：`qrcode`（本地生成，离线可用） |
| 导入大文件 | 内存占用 | 限 2000 行 + 文件大小 10MB，超限 400 |
