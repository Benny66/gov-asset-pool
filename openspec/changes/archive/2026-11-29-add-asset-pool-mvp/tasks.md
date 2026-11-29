## 1. 基座与业务模型（`backend/models/asset_pool.go`）

- [x] 1.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/models/org.go`，实现 Org 模型（name/code 唯一索引、type、parent_id、region、contact、phone、status、sort、remark，全部 snake_case JSON tag）；同时修改 `/Users/shahao/Project/gov-asset-pool/backend/models/user.go`，新增 `OrgID uint`（index）与 `Org *Org`（foreignKey:OrgID，omitempty）。验收：`cd backend && go build ./...` 退出码 0；用户详情响应含 `org_id` 与 `org.name`。
- [x] 1.2 新建 `/Users/shahao/Project/gov-asset-pool/backend/models/asset_pool.go`，实现 Asset、PoolListing、Transfer、TransferFlow、Notice、InventoryTask、InventoryItem 七个模型，字段/类型/索引严格按 `design.md`「数据模型」；其中 `transfers.active_lock` 与 `pool_listings.active_asset_id` 必须是可空唯一索引（`*string` / `*uint` + `uniqueIndex`）。验收：`go build ./...` 通过；`grep` 确认两个可空唯一索引字段存在且为指针类型。
- [x] 1.3 修改 `/Users/shahao/Project/gov-asset-pool/backend/database/database.go`：AutoMigrate 追加 8 张表（orgs + 7 张业务表）；`initBaseData` 追加 `asset_admin`/`transfer_auditor`/`applicant` 三角色及其角色-权限关联，追加全部新权限码（`orgs:*`、`assets:*`(含 import/export)、`inventories:*`、`pools:view/list/audit/edit`、`transfers:view/create/confirm/audit/sign`、`notices:view`、`reports:view`），并追加 `asset_category`、`asset_condition` 字典类型与字典项。验收：空库启动后角色/权限/字典齐全；连续启动两次不产生重复记录；`cd backend && go test ./internal/guard/...` 通过。

## 2. 单位服务与用户归属（`backend/services/org_service.go`）

- [x] 2.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/org_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/org.go`：单位 CRUD、名称/编码唯一校验、停用启用、有启用账号时禁止删除（`errors.New("该单位下仍有账号，无法删除")`）、`/orgs/all` 返回启用单位。验收：重复名称返回业务码 400；有账号删除返回 400；停用单位不出现在 `/orgs/all`。
- [x] 2.2 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/user_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/user.go`：创建/编辑用户校验 `org_id` 存在且启用；用户列表支持 `org_id` 过滤并预加载单位名。验收：缺少或无效 `org_id` 返回 400；`GET /api/users?org_id=3` 结果全部属该单位。

## 3. 资产档案（`backend/services/asset_service.go`）

- [x] 3.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/asset_service.go`：资产 CRUD、`asset_no` 唯一且不可改、`org_id` 取登录态、`qr_token` 用 `crypto/rand` 生成 32 位十六进制、状态机校验（仅 `in_use↔idle`、`in_use/idle→scrapped`）、跨单位读写返回 403、删除前检查上架/调剂引用、照片上传（≤5MB、白名单 jpg/png/webp、存 `backend/static/uploads/`）。验收：重复编号 400；跨单位编辑 403；把 `transferred_out` 改 `in_use` 返回 400；上传 6MB 文件返回 400。
- [x] 3.2 在 `/Users/shahao/Project/gov-asset-pool/backend/services/asset_service.go` 增加 Excel 能力：导入模板、`.xlsx` 导入（excelize，限 2000 行/10MB，逐行校验返回 `{success_count,fail_count,errors:[{row,message}]}`）、当前单位台账导出（列头与模板共用常量）。验收：8 合法 + 2 非法行返回 8/2 与行号；`.csv` 返回 400；导出文件列头与模板一致。
- [x] 3.3 新建 `/Users/shahao/Project/gov-asset-pool/backend/controllers/asset.go`：实现资产全部接口控制器（参数校验 + 调 service + 统一响应），并实现公开详情 `GetPublicAssetByToken`（只返回 name/asset_no/category_code/spec/status/org_name/location/photo_url/tags/remark）。验收：公开接口响应不含 `original_value`/`sn`/`purchase_date`；无效 token 返回 404；分页结构为 `{list,total,page,page_size}`。

## 4. 简易盘点（`backend/services/inventory_service.go`）

- [x] 4.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/inventory_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/inventory.go`：创建任务时快照本单位资产写入盘点项（result=pending，total_count=条数）、盘点项分页（keyword/result）、勾选标记（更新 result/checked_by/checked_at 并维护 checked_count）、结束任务（ongoing→finished）、盘点清单导出。验收：创建后 items 数等于 total_count；finished 后标记返回 400；勾选后 checked_count 递增且不重复计数。

## 5. 公物仓共享池（`backend/services/pool_service.go`）

- [x] 5.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/pool_service.go`：上架申请（校验资产属本单位、`status=idle`、无进行中上架单，写入 `active_asset_id`）、一级审核（仅 pending，通过置 approved / 驳回置 rejected 并清空 active_asset_id）、下架（仅 approved→off）、共享池检索（只查 approved，支持 category_code/region/org_id/condition/keyword）、详情（档案 + 按时间正序 history）。验收：非 idle 上架 400；重复上架 400；重复审核 400；pending/rejected 不出现在池中；详情 history 含上架与审核节点。
- [x] 5.2 新建 `/Users/shahao/Project/gov-asset-pool/backend/controllers/pool.go`：上架/审核/下架/池检索/详情控制器，权限码按 `design.md` 挂载。验收：`PUT /api/pools/listings/:id/audit` 仅 `pools:audit` 可进；分页与统一响应格式正确。

## 6. 调剂调拨（`backend/services/transfer_service.go`）

- [x] 6.1 在 `/Users/shahao/Project/gov-asset-pool/backend/services/transfer_service.go` 实现提交、调出确认、撤回：单事务内写调剂单（`transfer_no` 取当日序号）、置 `active_lock=asset:<id>`、listing→locked、asset→transferring，并向调出单位/审核员发站内消息；撤回恢复 listing→approved、asset→idle 并清空 active_lock。验收：同单位申请 400；两个并发请求仅一条成功（唯一索引报错转 400）；非调出单位确认 403；撤回后资产可被再次申请。
- [x] 6.2 在同文件实现审批与签收：审批仅 `pending_audit`，通过置 approved 并写 order_no，驳回置 rejected 且恢复 listing/asset 并写 reject_reason；签收用 `WHERE id=? AND status='approved'` 条件更新，事务内原资产→transferred_out、新建调入资产（`source_asset_id`/`origin_asset_no`/`asset_no={原编号}-T{id}`/新 qr_token/status=in_use/org_id=调入单位）、listing→closed、清空 active_lock。验收：签收后双方台账各有一条正确记录；重复/并发签收仅一次成功；非调入单位签收 403。
- [x] 6.3 新建 `/Users/shahao/Project/gov-asset-pool/backend/controllers/transfer.go`：列表（scope=mine/todo_from/todo_audit/todo_sign/all + status）、详情（含 history）、调拨单数据（order_no、双方单位名、资产明细、用途、领用部门、审批人/时间）、确认/审批/签收/撤回入口。验收：scope 过滤正确；调拨单接口字段齐全可渲染打印页；每条流转节点写入 `transfer_flows`。

## 7. 站内消息（`backend/controllers/notice.go`）

- [x] 7.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/notice_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/notice.go`：内部发送函数（按权限码找接收人，业务事务内调用）、本人消息分页（is_read 过滤）、未读数、单条已读、全部已读；非本人操作返回 404。验收：3 条未读 → 已读 1 条后未读数为 2；读他人消息返回 404；业务回滚时不产生消息。

## 8. 台账与报表（`backend/controllers/report.go`）

- [x] 8.1 新建 `/Users/shahao/Project/gov-asset-pool/backend/services/report_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/report.go`：dashboard（本单位 in_use/idle/transferred_out 计数、闲置清单、本期 signed 调出/调入汇总）、资产总台账导出、调剂记录台账导出（含 rejected/cancelled）、闲置清单导出；全部限本单位，超管可传 `org_id`。验收：分布三项合计等于该单位对应状态资产数；未签收不计入汇总；导出数据行数与列表 `total` 一致。

## 9. 路由接线（`backend/router/router.go`）

- [x] 9.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/router/router.go`：在 `【gen:routes】` 前注册 orgs/assets/inventories/pools/transfers/notices/reports 七组受保护路由，权限码与 `design.md` 完全一致；静态段 `/assets/import-template`、`/assets/export` 必须先于 `/assets/:id` 注册；新增公开路由 `api.GET("/public/assets/:token", controllers.GetPublicAssetByToken)`（放在 protected 之外）。验收：`make test` 中权限码注册 guard 通过；未带 token 访问受保护路由 401、访问公开路由 200。

## 10. 前端接口层（`frontend/src/api/index.js`）

- [x] 10.1 修改 `/Users/shahao/Project/gov-asset-pool/frontend/src/api/index.js`：按模块追加 7 组 API 定义（含 `responseType:'blob'` 的 5 个导出、FormData 的导入与照片上传、公开详情）。验收：`make lint` 通过；函数路径与后端路由逐一对应，无绕过 `utils/request.js` 的直接 axios 引用。

## 11. 前端路由与菜单（`frontend/src/router/index.js`）

- [x] 11.1 修改 `/Users/shahao/Project/gov-asset-pool/frontend/src/router/index.js`：新增 `asset`、`pools`、`transfer`、`report`、`notice` 五个分组（首叶子 `path:''`，各叶子带 `meta.title/icon/permission`），`system` 分组追加 `org` 叶子；根路由追加 `/public/asset/:token` 与 `/print/transfer/:id` 两个 Layout 外路由；`beforeEach` 白名单放行 `/public/` 与 `/print/` 前缀。验收：`make lint` 的 menu-grouping 规则通过；直接访问 `/pools`、`/transfer`、`/report`、`/notice` 不 404；未登录可打开公开详情页。

## 12. 单位管理页（`frontend/src/views/system/org/index.vue`）

- [x] 12.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/system/org/index.vue`：单位列表（分页/关键字/状态筛选）、新增/编辑对话框、停用启用、删除二次确认；按钮用 `v-permission` 控制。验收：CRUD 全流程可用；删除有账号单位时展示后端中文错误；表单必填校验生效。

## 13. 资产台账页（`frontend/src/views/asset/list/index.vue`）

- [x] 13.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/asset/list/index.vue`：筛选（状态/类别/关键字）、分页表格、新增/编辑对话框（含照片上传）、删除、标记闲置/恢复使用/报废、二维码弹窗（用 `qrcode` 生成并支持打印）、Excel 导入对话框（展示行级错误）、导出按钮。验收：二维码可渲染并打印；导入失败行展示行号与原因；导出触发文件下载；状态按钮按当前状态禁用非法项。
- [x] 13.2 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/asset/detail/index.vue`（或以抽屉形式挂在上页，路由 `/asset/list` 内弹层）：完整档案 + 上架/调剂历史时间线。验收：字段完整（含原值/SN，仅登录态可见）；历史按时间正序展示操作人/时间/备注。

## 14. 盘点页（`frontend/src/views/asset/inventory/index.vue`）

- [x] 14.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/asset/inventory/index.vue`：任务列表 + 新建任务 + 任务明细（盘点项分页、逐条选择 present/missing/damaged 并填备注、结束任务、导出清单）。验收：勾选后 `checked_count` 刷新；`finished` 任务禁用勾选与结束按钮；导出下载 xlsx。

## 15. 共享池页（`frontend/src/views/pool/browse/index.vue`）

- [x] 15.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/pool/browse/index.vue`：卡片网格（资产图/名称/规格/所属单位/成色/备注）、筛选栏（类别/地区/单位/成色/关键词）、详情抽屉（档案 + 流转历史）、调剂申请对话框（用途必填、领用部门）。验收：筛选条件变化后重新请求并正确渲染；本单位资产不显示「申请调剂」按钮；提交成功后跳转 `/transfer` 并提示单号。

## 16. 上架管理与审核页（`frontend/src/views/pool/listing/index.vue`）

- [x] 16.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/pool/listing/index.vue`：两个 tab（本单位上架单 / 待审核），上架单可下架；审核通过/驳回（驳回理由必填），仅 `pools:audit` 可见审核按钮。验收：审核通过后共享池可搜到该资产；驳回不填理由被前端拦截；非 pending 单据不显示审核按钮。

## 17. 调剂工作台与调拨单（`frontend/src/views/transfer/index.vue`）

- [x] 17.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/index.vue`：三个 tab（我的申请 / 待办处理 / 全部记录），待办 tab 再分「待调出确认 / 待审核 / 待签收」；操作按钮按 `appStore.hasPermission` 显示；支持撤回、确认、审批（驳回理由必填）、签收，跳转详情抽屉与打印。验收：无权限按钮不渲染；状态标签与 `design.md` 枚举一致；签收成功后提示并刷新列表。
- [x] 17.2 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/order/Print.vue`：调拨单打印页（A4 版式、`@media print` 隐藏按钮、`window.print()` 另存 PDF），数据取 `GET /api/transfers/:id/order`。验收：打印预览含单号、双方单位、资产明细、用途、领用部门、审批人/时间；无数据时展示空态不报错。

## 18. 统计看板（`frontend/src/views/report/dashboard/index.vue`）

- [x] 18.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/report/dashboard/index.vue`：资产分布饼图（CSS `conic-gradient` + 图例，不引图表库）、闲置资产清单表、本期调剂汇总（调出/调入数）、时间区间选择、三个导出按钮。验收：饼图比例与计数一致；空数据显示 0 与空态；导出按钮按 `reports:view` 显示并下载文件。

## 19. 资产开放详情页（`frontend/src/views/public/AssetPublic.vue`）

- [x] 19.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/public/AssetPublic.vue`：无 Layout、免登录，按 `:token` 调公开接口展示最小档案（名称/编号/类别/规格/状态/单位/地点/照片/标签/备注），无效 token 展示空态。验收：未登录可直接打开；页面不渲染原值、SN、购置日期与任何操作按钮；移动端窄屏可读。

## 20. 消息中心（`frontend/src/views/notice/index.vue`）

- [x] 20.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/notice/index.vue`：未读数展示、消息列表（按已读过滤/分页）、单条已读、全部已读、点击关联业务跳转（调剂单/上架单）。验收：已读后未读数实时减少；关联跳转落到正确页面；非本人消息不可操作。

## 21. 依赖登记（`deps.yaml`）

- [x] 21.1 修改 `/Users/shahao/Project/gov-asset-pool/deps.yaml` 与 `/Users/shahao/Project/gov-asset-pool/frontend/package.json`：登记并安装 `qrcode`（理由：前端本地生成一物一码二维码，内网离线可用）；不引入其他依赖。验收：`cd frontend && npm install` 成功；`make test` 的依赖 guard 双向校验通过（无漏登记、无僵尸条目）。

## 22. 验证收口

- [x] 22.1 在项目根执行 `make test` 与 `make lint`，修复所有失败（含 guard 分层/权限码/菜单分组规则），证据写入 `/tmp/workbuddy-add-asset-pool-mvp-verify.log`。验收：两条命令退出码均为 0。
- [x] 22.2 在项目根执行 `make build` 与 `make smoke`，修复失败，证据追加到同一日志。验收：两条命令退出码均为 0；smoke 覆盖登录 → 受保护路由 → 公开详情路由。
