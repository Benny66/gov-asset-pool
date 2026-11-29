## Context

一期 `add-asset-pool-mvp` 已归档并落地：Go/Gin/GORM/SQLite 三层后端、Vue3 + Element Plus + Pinia 前端，`orgs/assets/pool_listings/transfers/transfer_flows/notices/inventory_tasks/inventory_items` 八表、7 组受保护路由 + 1 条公开路由、24 个权限码；资产详情已返回中文 `action_label` 的 `history`，调剂已有完整四节点状态机与事务内消息。

本期是 **L 级体验优化**，基线代码可直接复用，不需要新建业务实体或状态机。硬约束：`frontend/src/layout/Layout.vue` 禁止修改；两级分组菜单不可破坏；不新增依赖；响应协议与分页结构不变；权限码沿用一期。

## Goals / Non-Goals

**Goals:**

- 把一期「能用」的六模块打磨到「好用」：录入少填、图片多传、二维码好打印、导入先看清、共享池好找、调剂好处理、消息不淹没、报表好上报。
- 所有增强均为交互/流程/展示/快捷操作层，数据全部落在一期已有表的新增列或字典中。
- 既有一期接口保持向后兼容；新增接口全部挂既有权限码。
- 49 条场景、33 条任务压进 L 档上限（50 / 34）。

**Non-Goals:**

- 不新增业务实体、审批层级、状态机节点；不改变资产/上架/调剂状态流转。
- 不做 OCR、离线写入队列、暗色主题、短信/企微、电子签章、小程序/移动端。
- 不做图片对象存储、CDN、复杂 BI、可视化报表设计器。
- 不修改 `Layout.vue`，不新增依赖，不新增权限码。

## Decisions

### D1 只做体验层，复用一期数据与状态机

本期所有需求映射到既有表的新增可空列、既有字典与前端能力，**不新建表、不改状态流转**。调剂「签收后自动生成调拨单」按一期语义落地：`order_no` 仍在审批通过时预生成，签收后补齐签收人/时间与 `sign_photo_url`，调拨单进入「已签收」正式态并可打印；不引入第二次单号生成，避免破坏 `transfers` 唯一性与并发条件更新。

### D2 分类联动 = `extra_attrs` + 字典字段模板

- `assets` 新增 `extra_attrs`（TEXT，JSON 对象），专属字段值只进此列，不污染通用列。
- 字段模板放字典类型 `asset_category_fields`：`DictItem.value` = 资产类别码，`DictItem.label` = 类别名，`DictItem.remark` = 字段定义 JSON 数组。**不新建表**：模板量小、由管理员在字典页维护即可，新建表会引入额外 CRUD 与 guard 接线。
- 模板 JSON 受 `DictItem.remark size:500` 限制，单类别建议 ≤6 个字段；超长/非法 JSON 由服务层 `json.Unmarshal` 失败后返回空数组（降级），不阻断保存。
- **接口不复用 `/dict/code/:code`**：该接口挂 `dict:view`，而资产管理员种子不含此码；新增 `GET /assets/category-fields` 挂 `assets:view`，由 service 解析并返回 `{category_code, fields:[]}`，字典缺失返回空数组与 `code=200`。
- PRD 示例「电脑 / 办公柜」映射到既有类别 `electronic`（电子设备）/ `furniture`（家具用具），不新增类别值，避免存量数据语义分裂；种子同时为 `office_equipment` 配置通用办公设备字段。

### D3 多图：`photos` 有序数组 + `photo_url` 兼容

`assets` 新增 `photos`（TEXT，JSON 字符串数组，最多 9 个 URL）；`photo_url` **保留**为第一张图的兼容字段，创建/更新时若 `photos` 非空则服务端强制 `photo_url = photos[0]`。老单图数据 `photos` 为空，前端回退 `photo_url`，无需迁移。

前端压缩用 Canvas：长边 >1600px 等比缩放，输出 JPEG quality 0.8，单张目标 ≤1MB；上传复用既有 `POST /assets/upload-photo`（仍是 jpg/png/webp ≤5MB），逐张上传后收集 URL。拖拽排序用原生 HTML5 DnD（`draggable` + `dragstart/dragover/drop`），不引入排序库。

### D4 录入记忆纯前端

「记住本单位/存放地点/使用部门」中，单位来自登录态不可改；存放地点与使用部门由前端在创建成功后写入 `localStorage`，键为 `asset_entry_memory:<userID>:<orgID>`，新增时回填。记忆不上服务端、不跨账号共享；退出登录时清理草稿但保留记忆（记忆本身不含敏感信息，且同账号复用价值高）。

### D5 二维码增强全部前端完成

保存后预览、A4 多码、打印均复用已登记的 `qrcode` 与浏览器打印 CSS，零新增依赖。A4 多码数据源直接用资产列表返回的 `qr_token`（`models.Asset` 已含该字段），前端拼 `{origin}/public/asset/{token}`，**不新增批量二维码接口**。A4 版式：3 列 × 4 行 = 12 码/页，`@page { size: A4; margin: 10mm }`，超出自动分页。

### D6 扫码标记闲置：新增受保护 by-token 接口

公开详情不能返回内部 `asset_id`（避免无谓暴露与枚举），因此新增 `PUT /api/assets/by-token/:token/mark-idle`，挂 `assets:edit`：service 按 `qr_token` 查资产 → 校验归属单位 → 复用 `UpdateAssetStatus(..., "idle")`。扫码页仅在「已登录 + `assets:edit` + 资产属于本单位」时展示按钮；未登录/无权限/跨单位不展示入口，绕过前端调用由后端 `403/400` 拦截。

### D7 导入预览只读解析，确认复用既有导入

新增 `POST /assets/import/preview`（`assets:import`，multipart）：复用 `parseAssetImportRows`，并扩展 `validateAssetImportRow` 增加购置日期 `YYYY-MM-DD`、原值数字格式校验，返回逐行 `{row,name,asset_no,category_code,valid,errors}` 与统计，**不写库**。确认导入仍调用既有 `POST /assets/import`（合法入库、非法跳过），与预览共用同一校验器，保证「预览标红 = 确认时跳过」。预览与确认之间可能发生并发重复编号，确认阶段会再次校验并以确认结果为准（文档明示，不引入预占锁）。

### D8 批量状态：逐行独立、复用状态机

新增 `PUT /assets/batch-status`（复用 `assets:edit`，**不新增权限码**）：body `{ids:[], status:"idle"}`，单次 ≤100 条；逐条执行单位归属 + `isManualAssetTransition` 校验，成功计数、失败进 `skipped`，**单行失败不回滚其他行**（与导入「合法行入库」语义一致）。本期只开放 `idle`，其他目标状态返回 `400`。

### D9 智能推荐：SQL 统计历史类别，不建推荐表

`GET /pools/recommendations`（`pools:view`）：先按 `transfers.to_org_id = 当前单位` 聚合 `asset.category_code` 取 Top 3（历史申请类别），再查 `pool_listings.status=approved` 且类别命中的在池资产，排除本单位，按上架时间倒序取 `limit`（默认 6）；无历史或结果为空时降级为「最新在池资产」。响应复用共享池卡片字段并附 `recommend_reason`（类别中文名）与 `fallback` 标记。不落推荐表、不引算法依赖。

### D10 工作台：单接口聚合四组，避免 N 次请求

新增 `GET /transfers/workbench?limit=5`（`transfers:view`），返回 `{counts, groups:{pending,auditing,done,rejected}}`；每组列表复用 `TransferView` 组装逻辑。口径：

| 分组 | 口径（按当前账号权限 + 单位） |
|---|---|
| 待我处理 pending | `transfers:confirm` 且本单位 `pending_from`；`transfers:audit` 且 `pending_audit`；`transfers:sign` 且本单位 `approved`；超管按审核员口径 |
| 审核中 auditing | 我提交的 `pending_from/pending_audit/approved` |
| 已完成 done | 我提交的或我单位为调入方的 `signed` |
| 已驳回 rejected | 我提交的或我单位为调入方的 `rejected`（`cancelled` 不进看板，仍在「全部记录」可查） |

`counts` 为各组总数（不受 limit 截断）。看板页头红色角标与 `document.title` 前缀的数据来自消息待处理数（见 D11），不改 `Layout.vue`。

### D11 消息三分类：`notices.category` + 启动回填 + 待处理角标

新增 `notices.category`（`todo/result/sign`，默认空串，索引），发送消息时按 `type` 映射：`transfer_submitted→todo`、`pending_sign→sign`、`transfer_approved/transfer_rejected/pool_audited/transfer_signed→result`。启动时 `backfillNoticeCategories()` 对 `category=''` 的历史行按 type 幂等回填，未知 type 归 `result`。

未处理数口径改为 `is_read=false AND category IN ('todo','sign')`；`GET /notices/unread-count` 默认返回待处理数，并支持 `?scope=all` 返回全部未读数（消息页用于「全部标记已读」可用性与总量展示，字段名不变）。消息中心仍展示全部未读，仅角标口径收窄。

### D12 调拨单二维码：`public_token` + 脱敏摘要

`transfers` 新增 `public_token *string`（size 64，可空唯一索引，审批通过时生成 32 位十六进制，签收时缺失则补生成；历史已签收单为空）。新增公开接口 `GET /api/public/transfers/:token`，仅返回 `order_no/transfer_no/asset_name/from_org_name/to_org_name/status/status_label/nodes[{label,operated_at}]`；**不返回** `asset_no/original_value/sn/phone/purpose/remark/operator_name`。`GET /transfers/:id/order` 增加 `qr_content`（`{origin}/public/transfer/{token}`）与 `sign_photo_url`，打印页前端用 `qrcode` 渲染；无 token 的历史单不展示二维码、不报错。

### D13 默认落地按权限码组合，而非用户名

`router/index.js` 根路由 `redirect` 改为函数 `resolveLanding()`，直接读 `localStorage` 的 `userInfo`/`permissions`（避免 Pinia 初始化时序问题）；登录页沿用 `router.push('/')`，由 redirect 分流：

```
isAdmin || (has('transfers:audit') && has('reports:view'))  → /report
has('transfers:view')                                      → /transfer/workbench
has('reports:view')                                        → /report
has('notices:view')                                        → /notice
否则                                                        → /system/user
```

资产管理员虽有 `reports:view` 但无 `transfers:audit` → 工作台；审核员两者都有 → 看板；经办人无 `reports:view` → 工作台；仅报表权限的「主管」→ 看板；无业务权限的账号回落到系统管理，避免 403 死循环。后续新增「主管」角色只需授予权限码组合即可改变落地，无需改代码。

### D14 规避 `Layout.vue` 禁令的四处落点

| 需求 | 落点（均不改 Layout） |
|---|---|
| 面包屑固定顶部 | 新建 `components/PageShell.vue`（`el-breadcrumb` + 标题 + 默认插槽，`position: sticky; top: 0`），业务页包裹使用 |
| 未处理红色角标 | 工作台页头 `el-badge` + `document.title` 前缀 `(n) 系统名`；角标数来自 `/notices/unread-count` |
| 网络状态条 | 新建 `components/NetworkStatusBar.vue`，在 `App.vue` 根层挂载（`position: fixed`） |
| 高对比主题开关 | 新建 `components/UxSettings.vue`（右下角浮动按钮），在 `App.vue` 挂载；主题类挂在 `document.body` |

### D15 只读与防误操作：后端硬拦截 + 前端隐藏

- `UpdateAsset`/`DeleteAsset`：资产状态为 `transferred_out`/`scrapped` 时返回 `400「已归档资产不可修改/不可删除」`。
- 调剂单无通用编辑接口；`confirm/audit/sign/cancel` 已有状态守卫，本期把终态提示改为更明确文案（如「该调拨单已签收，不可再修改」）。
- 前端对已归档行隐藏编辑/删除按钮，删除/驳回/撤回统一 `ElMessageBox.confirm`，确认按钮使用具体动作文案。

### D16 快捷键、草稿、高对比实现

- **快捷键**：`composables/useHotkeys.js` 在 `App.vue` 全局注册一次 `keydown`，命中 `Ctrl/Cmd+S`、`Ctrl/Cmd+F`、`Esc` 时派发 `window` 自定义事件（`app-save`/`app-search`/`app-escape`；用连字符而非 `前缀:动作`，因为前端权限码护栏把引号包裹的 `词:词` 当作权限码校验，冒号命名会被误报）；页面按需监听并 `preventDefault`。资产页同时注册三者；其他页只注册搜索与 Esc。
- **草稿**：`useFormDraft(key, form)` 组合式函数，500ms 防抖写 `localStorage`；进入表单检测草稿并弹「恢复/清除」；成功提交清理；失败保留。退出登录时清理 `asset_draft:*`（避免共用电脑泄露），保留 `asset_entry_memory:*`。
- **高对比**：`body.contrast-high` 下覆盖 `--el-text-color-primary/regular/secondary`、`--el-border-color*`、`--el-bg-color` 等 CSS 变量，并加深表格边框；仅两套主题，无暗色。

### D17 体量与实现批次

- 场景 **49**（L 上限 50）：`asset-entry` 9、`asset-qrcode` 5、`pool-discovery` 7、`transfer-workbench` 9、`notice-center` 4、`report-export` 6、`ux-platform` 9。
- 任务 **33**（L 上限 34），按文件优先分 **21 组**，详见 `tasks.md`。
- 实现批次 6 批（每批 ≤8 条）：①模型/字典/公共组件（任务 1.1–2.1、10.1–12.1）②资产后端与路由（3.1–4.1、8.1）③调剂/消息/报表后端（5.1–7.1）④资产页与扫码页（9.1、13.1–14.1）⑤共享池/调剂/工作台/打印页（15.1–18.2）⑥消息/报表/路由收尾与验证（19.1–21.2）。

## 数据模型

所有新增列均可空/有默认值，`AutoMigrate` 直接追加，无需重建库。

### assets（改）

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| extra_attrs | TEXT | 默认 `{}` | 分类专属字段 JSON 对象；空串按 `{}` 处理 |
| photos | TEXT | 默认 `[]` | 有序图片 URL JSON 数组，最多 9 项 |

保留 `photo_url`：当 `photos` 非空时服务端强制等于第一项；老数据 `photos` 为空时前端回退 `photo_url`。

### transfers（改）

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| delivery_method | string(20) | 默认 `self_pickup` | `self_pickup` 自取 / `delivery` 配送 |
| expected_at | string(20) | | 期望交付日期 `YYYY-MM-DD`（配送必填） |
| sign_photo_url | string(500) | | 签收照片地址（可空） |
| public_token | *string(64) | uniqueIndex | 调拨单公开摘要 token，审批通过时生成、签收缺失补生成；历史/未审批为 NULL |

### notices（改）

| 字段 | 类型 | 约束/索引 | 说明 |
|---|---|---|---|
| category | string(20) | index，默认 `''` | `todo` 待办 / `result` 审批结果 / `sign` 签收提醒；启动回填 |

### 字典（种子）

新增字典类型 `asset_category_fields`（名称「资产分类字段模板」），不新增表。`DictItem.value` = 类别码，`label` = 类别名，`remark` = 字段定义 JSON（≤500 字符）。

### 迁移与老数据

- `AutoMigrate` 追加列（SQLite 支持 ADD COLUMN；MySQL 同理），无破坏性变更。
- 启动时 `backfillNoticeCategories()`：`category=''` 的行按 `type` 映射回填，幂等；未知 type → `result`。
- `public_token` 仅对新增审批通过的调剂单生成；历史单为空，打印页不显示二维码。
- `extra_attrs`/`photos` 为空串或非法 JSON 时服务层统一按 `{}`/`[]` 返回，不报错。

## API 增改清单

统一前缀 `/api`；新增接口全部挂既有权限码，不新增权限码。业务错误 HTTP 200 + `code:400`。

### 新增

| 方法 | 路径 | 权限码 | 参数/要点 |
|---|---|---|---|
| POST | `/assets/import/preview` | `assets:import` | multipart `file`；只解析不写库；返回 `{total,valid_count,invalid_count,rows:[{row,name,asset_no,category_code,valid,errors}]}`；限 2000 行/10MB |
| PUT | `/assets/batch-status` | `assets:edit` | `{ids:[uint],status:"idle"}`；1–100 条；返回 `{success_count,skipped:[{id,asset_no,reason}]}` |
| GET | `/assets/category-fields` | `assets:view` | `?category_code=electronic`；返回 `{category_code,fields:[{key,label,type,required,unit}]}`；缺失返回空数组 |
| PUT | `/assets/by-token/:token/mark-idle` | `assets:edit` | 按 `qr_token` 定位；校验本单位 + `in_use→idle`；返回 `code=200` |
| GET | `/pools/recommendations` | `pools:view` | `?limit=6`（默认 6，≤12）；返回 `{list,fallback}`，卡片字段同 `/pools/items` |
| GET | `/transfers/workbench` | `transfers:view` | `?limit=5`；返回 `{counts,groups}`，见 D10 |
| GET | `/public/transfers/:token` | 无（公开） | 脱敏摘要，见 D12；无效 token 返回 `code=404` |
| POST | `/transfers/sign-photo` | `transfers:sign` | multipart `file`；复用 `SaveAssetPhoto` 的 5MB/格式校验；返回 `{url}`；供签收人上传（避免耦合 `assets:edit`） |

### 改造

| 方法 | 路径 | 变更 |
|---|---|---|
| POST | `/assets` | 接收 `extra_attrs`（对象/JSON 串）、`photos`（数组）；服务端校验并回填 `photo_url` |
| PUT | `/assets/:id` | 同上；`transferred_out`/`scrapped` 拒绝编辑 |
| DELETE | `/assets/:id` | `transferred_out`/`scrapped` 拒绝删除 |
| POST | `/transfers` | 新增 `expected_at`、`delivery_method`；`delivery` 时 `expected_at` 必填；资产信息仍由 `listing_id` 带入 |
| PUT | `/transfers/:id/sign` | 新增 `sign_photo_url`；签收事务内新增「已签收」通知给调出确认人与审核员 |
| GET | `/transfers/:id/order` | 响应增加 `qr_content`、`sign_photo_url`；无 `public_token` 时 `qr_content` 为空 |
| GET | `/notices` | 新增 `?category=todo/result/sign` 过滤；响应含 `category` |
| GET | `/notices/unread-count` | 默认口径收窄为未读 `todo`+`sign`；新增 `?scope=all` 返回全部未读数 |
| GET | `/reports/assets/export` | 支持 `keyword/status/category_code/org_id`；文件名 `YYYY-MM-DD_资产总台账.xlsx`；表头样式 |
| GET | `/reports/transfers/export` | 新增 `keyword`（单号/资产名）；文件名 `YYYY-MM-DD_公物仓调剂台账.xlsx`；表头样式 |
| GET | `/reports/idle-assets/export` | 文件名 `YYYY-MM-DD_闲置资产清单.xlsx`；表头样式 |

**路由注册顺序**：`/assets/category-fields`、`/assets/import/preview`、`/assets/batch-status`、`/assets/by-token/...` 均须在 `/assets/:id` 之前注册；`/transfers/workbench` 在 `/transfers/:id` 之前；公开摘要挂在 `api` 组而非 `protected`。

## 字典模板格式示例

`asset_category_fields` 字典项：

| label | value | remark（字段定义 JSON） |
|---|---|---|
| 电子设备 | `electronic` | 见下 |
| 家具用具 | `furniture` | 见下 |
| 办公设备 | `office_equipment` | 见下 |

```json
[
  {"key":"cpu","label":"CPU","type":"text","required":false,"unit":""},
  {"key":"memory","label":"内存","type":"number","required":false,"unit":"GB"},
  {"key":"disk","label":"硬盘","type":"number","required":false,"unit":"GB"},
  {"key":"screen_size","label":"屏幕尺寸","type":"number","required":false,"unit":"英寸"}
]
```

```json
[
  {"key":"material","label":"材质","type":"text","required":false,"unit":""},
  {"key":"size","label":"尺寸","type":"text","required":false,"unit":"cm"},
  {"key":"drawers","label":"抽屉数","type":"number","required":false,"unit":"个"}
]
```

`type` 仅支持 `text/number/select`；`select` 需额外 `options:["A","B"]`。模板非法或缺失 → 空数组，前端只渲染通用字段。

## 状态与流程图

### 调剂节点进度条

```
提交申请 ──> 调出确认 ──> 审核 ──> 签收
 submit      from_confirm   audit     sign
   │              │           │         │
   └── 撤回 ──────┘           └─ 驳回 ──┘
      cancel                    reject
```

每个节点取 `transfer_flows` 中最新的对应 `node` 记录：已完成显示操作人 + `created_at`；未到达置灰；`audit_reject`/`cancel` 在对应节点标红终止。

### 消息分类与角标

```
type                      category   计入待处理角标
transfer_submitted          todo          是
pending_sign                sign          是
transfer_approved           result        否
transfer_rejected           result        否
pool_audited                result        否
transfer_signed             result        否
category=''（历史）         启动回填       按上表
```

### 导入流程

```
上传 xlsx → preview（解析 + 行级校验，不写库）
          ├─ 有错误行 → 预览标红，用户可下载修正后重传
          └─ 用户确认 → POST /assets/import（合法行入库，非法行跳过）
```

### 签收事务（在既有事务上追加）

```
条件更新 approved→signed（RowsAffected=0 即返回 400）
→ 原资产 transferring→transferred_out
→ 调入方新建资产（沿用一期规则）
→ listing locked→closed
→ 写 sign 流转 + sign_photo_url
→ 通知调出单位 transfers:confirm + 审核员 transfers:audit（消息失败只记日志）
```

### 默认落地

```
isAdmin || (transfers:audit && reports:view) ? /report : /transfer/workbench
```

## 前端组件与页面改造清单

| 文件 | 类型 | 改造要点 |
|---|---|---|
| `components/PageShell.vue` | 新增 | 面包屑 + 页标题 + 插槽；`sticky top:0`；从 `route.matched` 派生层级；接入资产档案/盘点、共享池/上架管理、调剂/工作台、报表、消息、单位管理 |
| `components/NetworkStatusBar.vue` | 新增 | 监听 online/offline；离线常驻、恢复 3s 后隐藏 |
| `components/UxSettings.vue` | 新增 | 右下角浮动按钮；高对比开关；写 `localStorage.ux_contrast` |
| `assets/styles/global.css` | 改 | `body.contrast-high` 变量覆盖；无暗色 |
| `composables/useHotkeys.js` | 新增 | 全局 keydown → 自定义事件；页面监听 |
| `composables/useFormDraft.js` | 新增 | 防抖草稿、恢复/清除；键含 userID |
| `views/asset/list/index.vue` | 改 | 精简/完整模式、分类字段、记忆填充、多图拍照压缩排序、保存后二维码、A4 多码、导入预览、批量状态、PageShell |
| `views/public/AssetPublic.vue` | 改 | 登录且有权限时展示「标记闲置」 |
| `views/pool/browse/index.vue` | 改 | 推荐区、常驻筛选 + 条件标签、常用筛选、卡片信息 + 快速申请、详情分区 |
| `views/transfer/index.vue` | 改 | 驳回模板、节点进度条、签收照片、PageShell |
| `views/transfer/workbench/index.vue` | 新增 | 四组卡片看板、数量、页头角标、`document.title` |
| `views/transfer/order/Print.vue` | 改 | 调拨单二维码（qrcode）、签收照片展示 |
| `views/public/TransferPublic.vue` | 新增 | 免登录脱敏摘要页 |
| `views/notice/index.vue` | 改 | 三分类筛选、快捷跳转、角标口径文案 |
| `views/report/dashboard/index.vue` | 改 | 新增资产总台账表格（复用 `getAssetList`，关键词/状态/类别筛选）、当前视图导出、固定列、`Ctrl/Cmd+F` 聚焦搜索、PageShell |
| `router/index.js` | 改 | 根 redirect 函数、`transfer/workbench` 叶子、公开摘要路由、面包屑 meta |
| `api/index.js` | 改 | 7 个新增 API + 改造 API 参数 |
| `App.vue` | 改 | 挂载 NetworkStatusBar/UxSettings、注册全局快捷键 |
| `stores/app.js` | 改 | `logout()` 清理 `asset_draft:*` 草稿（保留录入记忆） |

## 兼容与回滚

- **向后兼容**：新增接口均为增量；既有接口仅增加可选参数与响应字段，老前端可忽略。新增列为空时行为与一期一致（`photos` 空回退 `photo_url`，`category` 空回填）。
- **老数据**：`AutoMigrate` 加列不重建表；通知分类启动回填幂等；历史调剂单无 `public_token` 时调拨单页不显示二维码。
- **localStorage**：记忆/草稿/主题键带前缀与版本；损坏 JSON 一律 try-catch 降级为空，不阻断页面。
- **回滚**：回滚代码即可；新增列可保留（无 NOT NULL 约束），回滚后旧代码忽略新列。无语义迁移需要撤销。
- **权限回滚**：未新增权限码，回滚不涉及种子变更；`asset_category_fields` 字典留存在库不影响旧逻辑。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| 字典 `remark` 仅 500 字符 | 复杂类别模板放不下 | 模板字段 ≤6 个，超长时拆分为通用字段；解析失败降级 |
| 图片存本地磁盘 | 私有化部署需持久化目录 | 沿用一期 `static/uploads/` 与 5MB 限制；前端压缩降低体积 |
| 导入预览与确认间并发重复 | 预览合法、确认失败 | 确认阶段重新校验，返回行级错误；文档明示不预占 |
| 批量状态部分成功 | 用户误以为全成功 | 返回 `skipped` 明细并在前端逐条展示失败原因 |
| 角标口径收窄 | 用户可能忽略审批结果 | 消息中心仍展示全部未读；三类筛选与数量提示 |
| 公开摘要 token 泄露 | 被猜测遍历 | 32 位十六进制随机 token；仅最小披露；不返回业务细节 |
| 工作台四组查询 | 数据量大时慢 | `status/from_org_id/to_org_id/applicant_id` 均有索引；每组 limit，counts 单独聚合 |
| 高对比覆盖 Element 变量 | 局部组件对比异常 | 只覆盖文本/边框/背景变量，不覆盖品牌色；仅浅色 |
| 快捷键与浏览器冲突 | Ctrl+S/F 被拦截困扰 | 仅在业务页注册；输入框内 Ctrl+S 仍保存、Esc 关弹窗；无处理器时不拦截 |

## 复用点（不要重造）

| 能力 | 复用对象 |
|---|---|
| 二维码渲染/打印 | `qrcode`（已登记）、`views/asset/list` 的打印窗口写法 |
| Excel 导入导出 | `excelize`、`asset_service` 的 `AssetImportHeaders`/解析器、`serveAssetXLSX` |
| 状态机与事务 | `UpdateAssetStatus`、`SignTransfer`、`releaseTransferAssets`、`writeTransferFlow` |
| 消息发送 | `SendNoticeTx` / `SendNoticeByPermissionTx` |
| 列表组装 | `TransferView`、`loadAssetMap/loadOrgNameMap/loadUserNameMap`、`GetTransferList` |
| 前端请求/权限 | `utils/request.js`、`v-permission`、`appStore.hasPermission` |
| 字典 | `syncDictData` 幂等补齐、`/dict` 管理页维护模板 |
| 布局派生 | `router/index.js` 两级分组 + `menu-group.js` 规则 |

## 体量说明

- 能力域 **7** 个，需求 **38** 条，场景 **49** 条（L 上限 50）。
- 任务 **33** 条、**21** 个文件组（L 上限 34）；未超过 L 档，无需压缩场景。
- 未新增依赖、未新增权限码、未新增数据库表；改动集中在 3 张表的可空列与 1 个字典类型。
- 实现批次 6 批（见 D17），每批 ≤8 条，保证「一任务一验收点」。
