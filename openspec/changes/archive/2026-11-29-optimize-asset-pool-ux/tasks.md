# Tasks — optimize-asset-pool-ux

> 文件优先分组，每组一个主文件（同组可含其配套 controller/页面）。共 21 组、33 条任务。
> 路径均为绝对路径；每条给出目标文件与验收点。完成后将 `- [ ]` 改为 `- [x]`。

## 1. 数据模型（`/Users/shahao/Project/gov-asset-pool/backend/models/asset_pool.go`）

- [x] 1.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/models/asset_pool.go`：`Asset` 增 `ExtraAttrs string`（`gorm:"type:text"`，JSON tag `extra_attrs`）与 `Photos string`（`gorm:"type:text"`，JSON tag `photos`）；`Transfer` 增 `DeliveryMethod string`（size 20，默认 `self_pickup`）、`ExpectedAt string`（size 20）、`SignPhotoURL string`（size 500）、`PublicToken *string`（size 64，uniqueIndex）；`Notice` 增 `Category string`（size 20，index，默认 `''`）。验收：`cd backend && go build ./...` 退出码 0；SQLite 启动 `AutoMigrate` 自动加列；所有 JSON tag 为 snake_case。

## 2. 字典种子与消息分类回填（`/Users/shahao/Project/gov-asset-pool/backend/database/database.go`）

- [x] 2.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/database/database.go`：`syncDictData` 追加字典类型 `asset_category_fields`（项：`electronic`→电子设备、`furniture`→家具用具、`office_equipment`→办公设备，`remark` 存字段定义 JSON，≤500 字符）；新增 `backfillNoticeCategories()` 并在 `initBaseData` 调用，对 `category=''` 的历史消息按 `type` 幂等回填（`transfer_submitted→todo`、`pending_sign→sign`，其余→`result`）。验收：连续启动两次无重复字典项；旧消息可被三类筛选命中；`cd backend && go test ./internal/guard/...` 通过。

## 3. 资产后端（主文件 `/Users/shahao/Project/gov-asset-pool/backend/services/asset_service.go`）

- [x] 3.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/asset_service.go`：`CreateAsset`/`UpdateAsset` 接收并校验 `extra_attrs`（JSON 对象，非法/空按 `{}`）与 `photos`（JSON 数组，≤9，URL 须为 `/static/uploads/` 前缀）；`photos` 非空时强制 `photo_url = photos[0]`；`UpdateAsset`/`DeleteAsset` 对 `transferred_out`/`scrapped` 返回 `errors.New("已归档资产不可修改/不可删除")`；新增 `GetCategoryFields(categoryCode)`（解析 `asset_category_fields` 字典 `remark`，失败返回空数组）与 `MarkIdleByToken(token, userID, isAdmin)`（token→资产→单位校验→复用状态机）。验收：多图保存后 `photo_url` 为首图；归档资产编辑/删除返回 400；字典缺失返回 `fields:[]` 且不报错；跨单位 token 操作返回 `ErrAssetForbidden`。
- [x] 3.2 在同文件新增 `PreviewAssetImport(userID, filename, size, reader)`（复用 `parseAssetImportRows`，并扩展 `validateAssetImportRow` 增加购置日期 `YYYY-MM-DD`、原值数字格式校验；只解析不写库，返回 `{total,valid_count,invalid_count,rows}`）与 `BatchUpdateAssetStatus(userID, isAdmin, ids, status)`（1–100 条，逐行单位+状态机校验，成功计数、失败进 `skipped`，单行失败不回滚）。预览与既有导入共用同一校验器，保证「预览标红 = 确认时跳过」。验收：预览前后资产总数不变；日期/原值格式错误行在预览与确认时均被标记；批量 3 成功 2 跳过且 `skipped` 含原因；超过 100 条返回 400。
- [x] 3.3 修改 `/Users/shahao/Project/gov-asset-pool/backend/controllers/asset.go`：新增 `PreviewAssetImport`、`BatchUpdateAssetStatus`、`GetAssetCategoryFields`、`MarkAssetIdleByToken` 四个 handler；解析参数、调用 service、统一走 `utils.Success/Fail` 与 `failAssetErr`。验收：4 个 handler 编译通过；非法参数返回 `code=400`；跨单位返回 HTTP 403；响应结构符合 `{code,message,data}`。

## 4. 公物仓推荐（`/Users/shahao/Project/gov-asset-pool/backend/services/pool_service.go`）

- [x] 4.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/pool_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/pool.go`：新增 `RecommendPoolItems(userID, limit)`——按 `transfers.to_org_id=本单位` 聚合 `asset.category_code` 取 Top 3，查询 `approved` 在池同类别资产并排除本单位，按上架时间倒序取 `limit`（默认 6，≤12）；无历史或结果为空时降级为最新在池资产（排除本单位），返回 `{list, fallback}` 与 `recommend_reason`。验收：有历史时同类别优先；无历史返回最新；结果不包含本单位资产；空结果 `list` 为 `[]` 而非 `null`。

## 5. 调剂后端（主文件 `/Users/shahao/Project/gov-asset-pool/backend/services/transfer_service.go`）

- [x] 5.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/transfer_service.go`：`CreateTransfer` 增参 `expectedAt`/`deliveryMethod`（`delivery` 时 `expected_at` 必填，默认 `self_pickup`）；`AuditTransfer` 通过时若 `public_token` 为空则生成 32 位十六进制并写库；`SignTransfer` 增参 `signPhotoURL`（写 `sign_photo_url`，若 `public_token` 为空同样补生成），事务内新增向调出单位 `transfers:confirm` 与审核员 `transfers:audit` 的「调拨单已签收」消息（新类型 `transfer_signed`，失败只记日志）；终态操作提示改为「该调拨单已签收，不可再修改」。验收：配送缺期望时间返回 400；审批通过后 `public_token` 非空；签收后双方收到消息且 `sign_photo_url` 落库；重复签收仍返回 400。
- [x] 5.2 在同文件新增 `GetTransferWorkbench(userID, isAdmin, limit)`：按 D10 口径返回 `{counts, groups:{pending,auditing,done,rejected}}`，每组列表复用 `TransferView` 组装，`counts` 为总数不受 limit 截断，空组返回 `[]`。验收：审核员「待我处理」仅含 `pending_audit`；资产管理员仅含本单位 `pending_from` 与本单位 `approved`；`cancelled` 不出现在看板；`counts` 与分组总数一致。
- [x] 5.3 修改 `/Users/shahao/Project/gov-asset-pool/backend/controllers/transfer.go`：`CreateTransfer` 解析 `expected_at`/`delivery_method`；`SignTransfer` 解析 `sign_photo_url`；新增 `UploadTransferSignPhoto`（multipart，复用 `services.SaveAssetPhoto`，返回 `{url}`）；新增 `GetTransferWorkbench`；`GetTransferOrder` 响应增加 `qr_content`（`{origin}/public/transfer/{token}`，无 token 为空）与 `sign_photo_url`；新增 `GetPublicTransferByToken`（只返回 `order_no/transfer_no/asset_name/from_org_name/to_org_name/status/status_label/nodes[{label,operated_at}]`）。验收：workbench 结构正确；签收照片上传返回可访问 URL；公开摘要不含 `asset_no/original_value/sn/phone/purpose/remark/operator_name`；无效 token 返回 `code=404`。

## 6. 消息分类与角标口径（`/Users/shahao/Project/gov-asset-pool/backend/services/notice_service.go`）

- [x] 6.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/notice_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/notice.go`：新增 `NoticeCategoryTodo/Result/Sign` 常量与 `noticeCategoryByType` 映射；`SendNoticeTx`/`SendNoticeByPermissionTx` 写入 `Category`；`GetNoticeList` 增 `category` 过滤参数并由 controller 解析 `?category=`；`GetNoticeUnreadCount(scope)` 不传 `scope` 统计全部未读、`?scope=pending` 只统计 `category IN ('todo','sign')`（与前端工作台角标、消息页页头两处调用一致）；新增 `NoticeTypeTransferSigned`。验收：三类筛选分别命中；5 条未读（2 todo+1 sign+2 result）`scope=pending` 为 3、不传为 5；标记已读后角标递减；未知类型归 `result`。

## 7. 报表导出（主文件 `/Users/shahao/Project/gov-asset-pool/backend/services/report_service.go`）

- [x] 7.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/services/report_service.go` 与 `/Users/shahao/Project/gov-asset-pool/backend/controllers/report.go`：资产/调剂台账导出支持 `keyword/status/category_code/org_id`（调剂台账 `keyword` 匹配单号与资产名）；新增 `styleHeaderRow`（加粗、底色、居中、边框、列宽、行高）；三个导出文件名改为 `YYYY-MM-DD_资产总台账.xlsx`、`YYYY-MM-DD_公物仓调剂台账.xlsx`、`YYYY-MM-DD_闲置资产清单.xlsx`。验收：导出参数与列表筛选一致且行数等于 `total`；文件名日期正确、中文不乱码；表头有样式；`downloadBlob` 解析文件名成功。

## 8. 后端路由（`/Users/shahao/Project/gov-asset-pool/backend/router/router.go`）

- [x] 8.1 修改 `/Users/shahao/Project/gov-asset-pool/backend/router/router.go`：注册 `POST /assets/import/preview`、`PUT /assets/batch-status`、`GET /assets/category-fields`、`PUT /assets/by-token/:token/mark-idle`（均先于 `/assets/:id` 注册），`GET /pools/recommendations`，`GET /transfers/workbench` 与 `POST /transfers/sign-photo`（先于 `/transfers/:id`），公开 `GET /api/public/transfers/:token`（挂 `api` 组，非 `protected`）；权限码分别挂 `assets:import`/`assets:edit`/`assets:view`/`assets:edit`/`pools:view`/`transfers:view`/`transfers:sign`/无。验收：`make test` 权限码注册 guard 通过；路由无冲突；未登录访问公开摘要 200、访问受保护接口 401。

## 9. 前端接口层（`/Users/shahao/Project/gov-asset-pool/frontend/src/api/index.js`）

- [x] 9.1 修改 `/Users/shahao/Project/gov-asset-pool/frontend/src/api/index.js`：追加 `previewAssetImport`（FormData）、`batchUpdateAssetStatus`、`getAssetCategoryFields`、`markAssetIdleByToken`、`getPoolRecommendations`、`getTransferWorkbench`、`getPublicTransfer`（`skipGlobalError`）、`uploadTransferSignPhoto`（FormData）；`getNoticeUnreadCount` 支持 `scope` 参数；`createTransfer`/`signTransfer` 支持新参数；导出接口透传筛选参数。验收：`make lint` 通过；路径与后端一一对应；无绕过 `utils/request.js` 的直接 axios 引用。

## 10. 面包屑容器（`/Users/shahao/Project/gov-asset-pool/frontend/src/components/PageShell.vue`）

- [x] 10.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/components/PageShell.vue`：`props` 接收 `title`，从 `route.matched` 派生「分组 / 页面」面包屑，`position: sticky; top: 0`，提供默认插槽；在 `views/asset/list`、`views/asset/inventory`、`views/pool/browse`、`views/pool/listing`、`views/transfer/index`、`views/transfer/workbench`、`views/report/dashboard`、`views/notice/index`、`views/system/org` 接入。验收：内容滚动时面包屑与标题固定；点击分组可返回分组默认页；`make lint` 通过；`git diff -- frontend/src/layout/Layout.vue` 为空。

## 11. 全局体验层（`/Users/shahao/Project/gov-asset-pool/frontend/src/App.vue`）

- [x] 11.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/components/NetworkStatusBar.vue` 与 `UxSettings.vue`，在 `App.vue` 挂载：网络条监听 `online/offline`（离线常驻、恢复 3 秒后隐藏）；设置按钮切换 `body.contrast-high` 并持久化 `ux_contrast`；在 `frontend/src/assets/styles/global.css` 增加高对比变量覆盖；`stores/app.js` 的 `logout()` 清理 `asset_draft:*`。验收：断网/恢复提示正确；刷新后高对比保持；仅浅色两套；`Layout.vue` 未改。

- [x] 11.2 修改 `/Users/shahao/Project/gov-asset-pool/frontend/src/App.vue`：全局注册快捷键监听并派发 `window` 自定义事件 `app-save`/`app-search`/`app-escape`（连字符命名，避免被前端权限码护栏误判为 `资源:动作`）（`Ctrl/Cmd+S`、`Ctrl/Cmd+F`、`Esc`），无页面处理器时不拦截默认行为。验收：资产页 `Ctrl+S` 在输入框聚焦时也能触发提交（主场景就是边填边存）、`Ctrl+F` 在非输入框内聚焦搜索（输入框内保留浏览器原生查找、不抢焦点）、`Esc` 关闭弹窗；不影响登录页。

## 12. 组合式函数（主文件 `/Users/shahao/Project/gov-asset-pool/frontend/src/composables/useHotkeys.js`）

- [x] 12.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/composables/useHotkeys.js` 与 `useFormDraft.js`：前者封装事件监听/注销与 `preventDefault`；后者按 `key` 500ms 防抖写 localStorage、返回 `hasDraft/restoreDraft/clearDraft`。验收：页面卸载后监听注销；草稿在刷新后可恢复、提交成功后清除、退出登录后 `asset_draft:*` 为空。

## 13. 资产页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/asset/list/index.vue`）

- [x] 13.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/asset/list/index.vue`：精简/完整模式切换；按 `getAssetCategoryFields` 动态渲染分类专属字段并写 `extra_attrs`，切换类别清空不适用字段；新增时回填记忆中的存放地点/使用部门并支持一键改；接入 `useFormDraft`（恢复/清除草稿）；资产编号/名称/状态列 `fixed="left"`；接入 `PageShell`。验收：仅 3 个必填校验；电子设备带出 CPU/内存/硬盘；切家具用具后 CPU 被清；回填上次地点/部门；刷新后可恢复草稿；横向滚动固定列可见。
- [x] 13.2 在同页实现拍照/多选图片（`capture` 支持直接拍照）、Canvas 压缩（长边 1600、JPEG 0.8）、首图主图、原生拖拽排序；保存成功后自动弹出二维码预览并可打印；勾选多条生成 A4 多码打印（3 列 × 4 行，超出分页）。验收：3 图按拖拽顺序保存且 `photo_url` 为首图；保存后弹窗出现；10 码打印为 3 列并自动续页。
- [x] 13.3 在同页实现导入预览对话框（调 `previewAssetImport`，错误行标红展示原因，确认后调既有 `importAssets`）与批量勾选「标记闲置」（调 `batchUpdateAssetStatus`，展示 `skipped` 明细）；对 `transferred_out`/`scrapped` 行隐藏编辑/删除/状态按钮。验收：预览后资产数不变；确认仅新增合法行；批量结果含成功数与跳过原因；归档行无操作入口。

## 14. 扫码页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/public/AssetPublic.vue`）

- [x] 14.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/public/AssetPublic.vue`：读取登录态与 `assets:edit`，当资产归属本单位且状态为 `in_use` 时展示「标记闲置」按钮，二次确认后调 `markAssetIdleByToken` 并刷新状态；未登录/无权限/跨单位/非在用状态不展示入口。验收：有权限用户操作后状态变「闲置」；无权限直接调用显示 403 提示；未登录页面无任何操作按钮。

## 15. 共享池页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/pool/browse/index.vue`）

- [x] 15.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/pool/browse/index.vue`：搜索框上方新增推荐区，调 `getPoolRecommendations`，展示类别推荐理由与降级标记。验收：有历史申请时同类优先；无历史展示最新；无数据时推荐区隐藏且不报错。
- [x] 15.2 在同页实现筛选器常驻不折叠、选中条件生成标签、标签 `×` 取消并刷新；「我的常用筛选」支持命名保存、套用、删除（localStorage，按账号隔离）；注册 `Ctrl/Cmd+F` 聚焦关键字搜索。验收：标签与筛选项双向同步；清空条件后标签区隐藏；刷新后常用筛选仍在；快捷键聚焦搜索框。
- [x] 15.3 在同页实现卡片信息前置（主图/名称/成色绿黄语义标签/所属单位/存放地）与「快速申请」弹窗（资产信息自动带入，不跳详情）；详情改为上下分区（轮播 + 可调剂高亮；基础档案/历史平铺/备注）。验收：`good` 绿色「完好可用」、`normal` 黄色「需简单维修」；快速申请直接弹窗；历史节点全部展开且正序。

## 16. 调剂列表页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/index.vue`）

- [x] 16.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/index.vue`：审批驳回改为「模板选择 + 补充文字」弹窗（三个内置模板，提交理由为「模板：补充」）；详情增加横向节点进度条（操作人/时间，未到置灰，驳回/撤回标红）；签收弹窗支持上传 1 张照片（调 `uploadTransferSignPhoto`）；已签收行隐藏操作按钮；接入 `PageShell`。验收：驳回理由格式正确且申请人收到通知；节点进度与 `history` 一致；签收照片落库；`signed` 行无审批/签收按钮。

## 17. 待办工作台（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/workbench/index.vue`）

- [x] 17.1 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/workbench/index.vue`：调 `getTransferWorkbench`，按「待我处理／审核中／已完成／已驳回」四组卡片展示数量、资产名、申请人、单位与操作按钮；操作成功后刷新看板。验收：四组数量与卡片一致；按钮按权限码与状态显示；空组展示空态。
- [x] 17.2 在同页页头增加红色数字角标（仅 `todo`+`sign` 未读数）与 `document.title` 前缀 `(n) 系统名`，标记已读后刷新角标；路由 `/transfer/workbench` 接入 `transfer` 分组。验收：角标数正确、`result` 不计入；处理完待办后角标消失、标题恢复；`Layout.vue` 未改。

## 18. 调拨单打印与公开摘要（主文件 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/order/Print.vue`）

- [x] 18.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/transfer/order/Print.vue`：用 `qrcode` 将 `order.qr_content` 渲染为二维码并放入打印区；展示 `sign_photo_url`；`qr_content` 为空时不展示二维码、不报错。验收：二维码可被手机扫描；历史无 token 单据正常打印；打印样式不溢出 A4。
- [x] 18.2 新建 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/public/TransferPublic.vue`：调 `getPublicTransfer` 展示单号、资产名、双方单位、状态、节点时间；无效 token 展示空态。验收：免登录可访问；页面无编辑入口；响应/页面不含原值、SN、手机号、用途、备注。

## 19. 消息页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/notice/index.vue`）

- [x] 19.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/notice/index.vue`：增加「全部／待办通知／审批结果／签收提醒」分类筛选（传 `category`）；页头未读数与「全部标记已读」可用性使用不带 `scope` 的全部未读数；`TYPE_LABELS` 补 `transfer_signed`；保留快捷跳转与自动已读；修正 `pool_listing` 跳转路径为 `/pools/listings`，并在 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/pool/listing/index.vue` 支持 `highlight` 查询参数定位记录（无匹配时停留列表不报错）。验收：三类筛选结果正确；result 未读时页头仍可全部已读；工作台角标与默认待处理数一致；transfer 与 pool_listing 消息均能直达对应单据。

## 20. 报表页（`/Users/shahao/Project/gov-asset-pool/frontend/src/views/report/dashboard/index.vue`）

- [x] 20.1 改造 `/Users/shahao/Project/gov-asset-pool/frontend/src/views/report/dashboard/index.vue`：新增资产总台账表格（复用 `getAssetList`，关键词/状态/类别筛选；无 `assets:view` 时隐藏表格仅保留看板）并联动三个导出接口（导出即当前筛选）；台账资产编号/名称/状态 `fixed="left"`；接入 `PageShell`；注册 `Ctrl/Cmd+F` 聚焦搜索；导出提示文件名。验收：导出参数与筛选一致且行数等于列表；横向滚动固定列可见；文件名以日期开头；快捷键聚焦搜索框。

## 21. 前端路由与最终验证（`/Users/shahao/Project/gov-asset-pool/frontend/src/router/index.js`）

- [x] 21.1 修改 `/Users/shahao/Project/gov-asset-pool/frontend/src/router/index.js`：根路由 `redirect` 改为 `resolveLanding()`（读 localStorage 的 `userInfo`/`permissions`：`isAdmin || (transfers:audit && reports:view)` → `/report`；否则 `transfers:view` → `/transfer/workbench`；否则 `reports:view` → `/report`；否则 `notices:view` → `/notice`；否则 `/system/user`）；`transfer` 分组新增 `workbench` 叶子（`meta.permission=transfers:view`）；新增 `/public/transfer/:token` Layout 外路由（白名单已覆盖 `/public/`）；为业务路由补齐面包屑 `meta`。验收：资产管理员登录落工作台、审核员落看板、仅报表权限账号落看板、无业务权限账号不 403；直接访问 `/transfer/workbench` 不 404；`make lint` 的 menu-grouping 通过。
- [x] 21.2 运行 `make test`、`make lint`、`make smoke`，并手工回归关键路径：精简表单/分类字段、多图与二维码、导入预览、批量闲置、推荐与快速申请、极简申请、驳回模板、工作台分组、签收照片与推送、调拨单扫码、消息三类与角标、当前筛选导出、快捷键/草稿/高对比/面包屑。验收：三条命令全部通过；`deps.yaml` 无新增项；`git diff -- frontend/src/layout/Layout.vue` 为空；49 条场景关键路径通过。
