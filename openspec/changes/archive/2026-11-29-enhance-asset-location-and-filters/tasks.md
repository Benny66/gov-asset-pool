## 1. backend/models/place.go（新建）

- [x] 1.1 新建 `backend/models/place.go`：定义 `StorageLocation` 与 `Department`，字段为内嵌 `BaseModel` + `OrgID uint gorm:"index;not null"` + `Name string gorm:"size:100;not null"` + `Status int gorm:"default:1"` + `Remark string gorm:"size:500"`，JSON tag 用 snake_case（`org_id`/`name`/`status`/`remark`）；两表各自声明复合唯一索引 `(org_id, name)`（`uniqueIndex:uniq_storage_location_org_name,priority:1|2` 与 `uniq_department_org_name`）。**验证**：`cd backend && go build ./...` 通过；确认文件中未引入任何新依赖。

## 2. backend/models/asset_pool.go

- [x] 2.1 在 `Asset` 结构体中，`UseDept` 之后追加 `LocationID *uint \`gorm:"index" json:"location_id"\`` 与 `DeptID *uint \`gorm:"index" json:"dept_id"\``（可空、带索引），并给两字段各加一行注释说明「引用 place-department 主数据；`location`/`use_dept` 为兼容快照」。**验证**：`go build ./...` 通过；`cd backend && go test ./internal/guard -run Test_AllModelsRegisteredInAutoMigrate` 在第 3.1 条完成后转绿（本任务单独执行时该用例应报「place 模型未注册」，属预期）。

## 3. backend/database/database.go

- [x] 3.1 在 `AutoMigrate(...)` 列表中 `&models.Org{}` 之后追加 `&models.StorageLocation{}`、`&models.Department{}`；`【gen:migrate】` 锚点注释必须保留在原位。**验证**：`cd backend && go test ./internal/guard -run 'Test_AllModelsRegisteredInAutoMigrate|Test_RouterAndMigrateGenAnchors'` 两条全绿。

- [x] 3.2 新增导出函数 `BackfillAssetPlaceRefs()`：分别处理 `assets.location → location_id`（表 `storage_locations`）与 `assets.use_dept → dept_id`（表 `departments`），只扫对应 `*_id IS NULL` 且文本 `TRIM` 后非空的行，按 `(org_id, text)` 分组后先查后插（新建 `Status: 1`）再批量回填；任何错误只 `log.Printf` 记录并返回，不得 `log.Fatalf`。在 `Init()` 中 `initBaseData()` 之后调用一次。**验证**：`go build ./...` 通过；用临时库启动一次，`SELECT COUNT(*) FROM storage_locations` 等于资产地点文本去重数；再启动一次该计数不变、各资产 `location_id` 不变（对应 `place-department` 规格「首次执行」「重复执行」「空白文本」三条场景）；代码审阅确认错误分支只 `log.Printf` 不 `log.Fatalf`，启动流程不因迁移失败中断。

## 4. backend/main.go

- [x] 4.1 在 `demoseed.Seed()` 之后追加一次 `database.BackfillAssetPlaceRefs()` 调用，并加注释说明「示例数据在 Init 之后写入，需再迁移一次；函数幂等」。**验证**：删除临时库后以示例数据开关启动，`SELECT COUNT(*) FROM assets WHERE location_id IS NULL AND location != ''` 结果为 0（对应 `place-department` 规格「示例数据同样被回填」场景）。

## 5. backend/services/place_service.go（新建）

- [x] 5.1 实现 `GetPlaceList(kind, page, pageSize, orgID uint, keyword string, status *int)`（按名称模糊、按状态过滤、`id ASC` 排序）、`GetPlaceOptions(kind, orgID uint)`（仅 `status=1`），以及导出包装 `ResolvePlaceOrgID(userID uint) (uint, error)`（内部复用既有未导出的 `resolveOrgID`，供 controller 取登录账号单位）。`kind` 用常量 `PlaceKindLocation`/`PlaceKindDepartment` 区分表名。**验证**：`go build ./...`；`go vet ./...` 无告警；手工 `curl` 两个查询在启用/停用混合数据下返回符合预期。

- [x] 5.2 实现 `CreatePlace` / `UpdatePlace`：名称 `TRIM` 后非空校验、`(org_id, name)` 唯一校验（更新时排除自身，冲突返回 `errors.New("该单位下地点名称已存在")` / `"该单位下部门名称已存在"`）；`UpdatePlace` 在 `name` 变化时于同一事务内 `UPDATE assets SET location = ? WHERE location_id = ?`（部门为 `use_dept`/`dept_id`）。**验证**：同单位重名返回该错误、跨单位同名成功；改名后执行 `SELECT location FROM assets WHERE location_id = <id>` 得到新名称。

- [x] 5.3 实现 `TogglePlaceStatus(kind, id, status)` 与 `DeletePlace(kind, id)`：删除前统计 `assets` 中引用该 ID 的行数，`> 0` 返回 `errors.New("该地点已被资产引用，无法删除，可改为停用")` / `"该部门已被资产引用，无法删除，可改为停用"`；不存在时返回 `errors.New("记录不存在")`。**验证**：有引用时删除返回该错误且记录仍存在；解除引用后删除成功；不存在的 ID 返回「记录不存在」。

## 6. backend/controllers/place.go（新建）

- [x] 6.1 实现 `GetPlaceList`（解析 `org_id`/`keyword`/`status`，非法 `status` 返回 `utils.Fail(c, 400, ...)`）、`GetPlaceOptions`、`CreatePlace`、`UpdatePlace`。非超管：`org_id` 取 `services.ResolvePlaceOrgID(c.GetUint("userID"))`，请求体/查询里出现他单位 `org_id` 时 `utils.Forbidden(c, "无权操作该单位")`；超管未传 `org_id` 时取自身单位（同样用 `ResolvePlaceOrgID`）。业务错误用 `utils.Fail(c, 400, err.Error())`。**验证**：`go build ./...`；`make smoke` 通过；非超管传他单位 `org_id` 得到 HTTP 403 + 响应体 `code=403`。

- [x] 6.2 实现 `TogglePlaceStatus`（`binding:"oneof=0 1"`）与 `DeletePlace`。**验证**：`curl -X PUT /api/places/locations/1/status -d '{"status":0}'` 返回 `code=200`；随后 `GET /api/places/locations/all` 不含该记录；删除被引用记录返回 `code=400` 与指定文案。

## 7. backend/router/router.go

- [x] 7.1 新增 `placeGroup := protected.Group("/places")`：`GET /locations`、`GET /departments` 挂 `orgs:view`；`GET /locations/all`、`GET /departments/all` **不挂**权限码（仅登录）；`POST` 挂 `orgs:create`；`PUT /:id`、`PUT /:id/status` 挂 `orgs:edit`；`DELETE /:id` 挂 `orgs:delete`。所有 `/all` 静态段必须注册在对应 `/:id`（含 `PUT/DELETE`）之前，并加注释说明原因（参照 router.go 既有 122-136 行写法）。`【gen:routes】` 锚点保留原位。**验证**：`cd backend && go test ./internal/guard -run 'Test_FrontendPermissionCodesRegisteredInBackend|Test_RouterAndMigrateGenAnchors'` 通过；`curl /api/places/locations/all` 不返回 403（用只持有 `assets:view` 的账号）。

## 8. backend/services/asset_service.go

- [x] 8.1 `AssetListFilter` 增加 `LocationID uint`、`DeptID uint`；`buildAssetListQuery` 在 `CategoryCode` 条件之后追加 `location_id = ?`、`dept_id = ?`（均 `> 0` 才生效），保持列表与导出共用。**验证**：`go build ./...`；手工请求 `GET /api/assets?location_id=<id>` 只返回该地点资产，且 `GET /api/assets/export?location_id=<id>` 行数与之一致。

- [x] 8.2 新增 `resolveAssetPlaceRefs(orgID uint, locationID, deptID *uint) (locationName, deptName string, err error)`：非空 ID 时查表校验存在且 `org_id == orgID`，不满足返回 `errors.New("存放地点不属于该资产所属单位")` / `"使用部门不属于该资产所属单位"`；命中后返回记录名称用于写快照。不校验 `status`（允许沿用停用记录，见 design D10/开放问题 5）。**验证**：跨单位 ID 返回对应错误；同单位停用记录可正常解析；不存在的 ID 返回同一错误。

- [x] 8.3 `CreateAsset` 改为接受可选 `orgID`（新增导出包装 `CreateAssetInOrg` 或在 `models.Asset` 传入前由 controller 赋值）：非超管强制 `resolveOrgID` 结果（忽略传入），超管传入 `org_id` 时先 `EnsureOrgEnabled`，失败返回 `errors.New("请选择有效单位")`；随后调用 8.2 校验并写 `location`/`use_dept` 快照。**验证**：超管按 B 单位建档 `org_id` 正确；非超管传他单位返回 403（由 controller 判定，见 9.2）；挂载他单位地点返回业务码 400。

- [x] 8.4 `UpdateAsset` 支持 `location_id` / `dept_id`：`updates` 中出现这两个键时，值为 `nil` 或 `0` → 同时把 `location_id`/`location`（或 `dept_id`/`use_dept`）置空；正数 → 走 8.2 校验后写 ID 与记录名快照，并删除 `updates` 中的 `location`/`use_dept` 文本键（以记录名为准）。**验证**：不传该字段时原值不变（D6 关键点）；传 `null` 后 `location_id` 为 NULL 且 `location` 为空串；传他单位 ID 返回 400 且资产不变。

- [x] 8.5 `ImportAssets` 在写入前按 `(orgID, TRIM(文本))` 查 `storage_locations` / `departments`，命中则填 `LocationID`/`DeptID`，未命中只写文本且不创建记录；行级校验口径不变（不新增非法原因）。**验证**：导入含「已存在地点名」与「不存在地点名」两行的文件，两行均成功，前者 `location_id` 非空、后者为空，且 `storage_locations` 未新增记录。

## 9. backend/controllers/asset.go

- [x] 9.1 `GetAssetList` 与 `ExportAssets` 增加 `location_id`、`dept_id` 查询参数解析（`strconv.Atoi`，`< 0` 或非数字返回 `utils.Fail(c, 400, "无效的 location_id")` / `"无效的 dept_id"`），写入 `filter.LocationID` / `filter.DeptID`。**验证**：非法值返回 `code=400`；`location_id=0` 视为不筛选；两个接口对同一组参数返回同口径结果。

- [x] 9.2 `CreateAsset` 请求体增加 `OrgID *uint json:"org_id"`、`LocationID *uint`、`DeptID *uint`；非超管携带非本单位的 `org_id` 时 `utils.Forbidden(c, "无权操作该单位")`。`UpdateAsset` 请求体把 `LocationID`、`DeptID` 改为 `json.RawMessage`，仅 `len(raw) > 0` 时写入 `updates`（`"null"` → `nil`，数字 → 该值），其余字段行为不变。**验证**：`make smoke`；`PUT` 不带 `location_id` 时资产地点不变；带 `"location_id": null` 时被清空；带他单位 `org_id` 的 `POST` 返回 HTTP 403。

## 10. frontend/src/api/index.js

- [x] 10.1 新增 8 个封装：`getPlaceList(kind, params)`、`getPlaceOptions(kind, params)`、`createPlace(kind, data)`、`updatePlace(kind, id, data)`、`togglePlaceStatus(kind, id, data)`、`deletePlace(kind, id)`（`kind` 取 `'locations'|'departments'`，拼到 `/places/${kind}`）。**验证**：`cd frontend && npm run lint` 通过；页面调用后 Network 面板请求路径与 7.1 的注册路径一致。

## 11. frontend/src/views/system/place/index.vue（新建）

- [x] 11.1 页面骨架：`PageShell title="地点与部门"` + `el-tabs`（存放地点 / 使用部门），每个 tab 内有搜索卡片（关键字、状态、单位选择——单位选择仅 `appStore.isAdmin` 渲染，选项取 `getAllOrgs()`）、`el-table`（名称/所属单位/状态/备注/操作）、`el-pagination`；两 tab 各自的 `query` 与分页状态独立保存。**验证**：`npm run lint` 通过；`npm run dev` 下切换 tab 条件互不干扰；非超管看不到单位选择且列表只有本单位数据。

- [x] 11.2 新增/编辑弹窗：名称（必填）、所属单位（超管可选启用单位，非超管 `disabled` 且固定本单位）、状态开关、备注；提交调 `createPlace`/`updatePlace`，重名错误由全局拦截器 toast。**验证**：同单位重名提交后出现「该单位下地点名称已存在」提示且弹窗不关闭；跨单位同名可成功。

- [x] 11.3 操作列：启停按钮（`v-permission="'orgs:edit'"`，`ElMessageBox` 二次确认）、删除按钮（`v-permission="'orgs:delete'"`，二次确认，被引用时的 400 文案由拦截器显示）。**验证**：停用后该记录从资产表单下拉消失；删除被引用记录时出现「该地点已被资产引用，无法删除，可改为停用」且列表行仍在。

## 12. frontend/src/router/index.js

- [x] 12.1 系统管理 `children` 中，在 `dict` 与 `asset-no-rule` 之间插入 `{ path: 'place', name: 'SystemPlace', component: () => import('@/views/system/place/index.vue'), meta: { title: '地点与部门', icon: 'Location', permission: 'orgs:view' } }`。**验证**：`make lint`（含 `eslint-rules/menu-group.js`）通过；以 admin 登录侧边栏顺序为「…字典管理、地点与部门、编码规则、操作日志」；无 `orgs:view` 的账号看不到该项。

## 13. frontend/src/views/asset/list/index.vue

- [x] 13.1 筛选区新增三项：单位（仅 `appStore.isAdmin` 渲染，选项 `getAllOrgs()`）、存放地点、使用部门（选项走 `getPlaceOptions`，跟随筛选单位；超管未选单位时 `disabled` 且 placeholder「请先选择单位」）；`query` 初始值补 `org_id`/`location_id`/`dept_id`；`fetchList` 与 `handleExport` 同步带上这三个参数；`handleReset` 一并清空并把地点/部门下拉恢复为禁用态。**验证**：组合筛选后列表与导出条数一致；点「重置」五个条件全空、页码回 1（对应 `asset` 规格「重置清空全部条件」）。

- [x] 13.2 编辑表单在「资产类别」之后新增「所属单位」字段：单个 `el-select`，`:disabled="!appStore.isAdmin"`；`isAdmin` 为真才调 `getAllOrgs()`，非超管不请求且值取 `appStore.userInfo.org_id`；编辑时若原单位已停用，追加「<单位名>（已停用）」不可选项占位。**验证**：非超管打开表单单位禁用、无 `/orgs/all` 请求、无 403 toast；超管可切换；停用单位场景下原值可正确显示。

- [x] 13.3 存放地点、使用部门由 `el-input` 改为 `el-select`（`clearable`、`:loading`、选项来自 `getPlaceOptions(kind, {org_id: form.org_id})`）；`handleOrgChange` 在单位变化时清空 `location_id`/`dept_id` 并按新单位重载；编辑时若已选 ID 不在选项内，追加 `{ id, name: '<名称>（已停用）', disabled: true }` 占位。**验证**：切换单位后两项被清空且选项换为新单位；停用记录显示「（已停用）」且不可再选、可清空（对应 `asset-entry` 规格三条联动场景）。

- [x] 13.4 购置日期默认值：`openCreate()` 中把 `form.purchase_date` 置为当天 `YYYY-MM-DD`（用本地时区拼接，不用 `toISOString()`）；`openEdit()` 不触碰该字段；草稿恢复后以草稿值为准；保持非必填（`rules` 不加该字段）。**验证**：新增表单预填当天日期且可改选；编辑一个 `purchase_date` 为「2022-03-15」的资产时输入框仍为原值；清空日期可保存成功。

- [x] 13.5 录入记忆与 payload：`saveMemory`/`loadMemory` 改存 `{location_id, dept_id, org_id}`，读到旧结构（含文本字段）时忽略不报错，回填时若 ID 不在当前选项内则丢弃该项并重算 `memoryApplied`；`handleSubmit` payload 增加 `org_id`（超管取 `form.org_id`，非超管取 `appStore.userInfo.org_id`）、`location_id`、`dept_id`（清空时显式传 `null`），保留 `location`/`use_dept` 以供旧接口兼容。**验证**：新增成功后再次打开表单地点/部门自动选中；清空地点保存后列表该行存放地点为空；`PUT` 请求体含 `"location_id": null`。

## 14. 全量验证

- [x] 14.1 依次执行 `make build`、`make lint`、`make test`（含 guard）、`make smoke`、`make e2e`，全部退出码 0；并手工回归：资产列表按地点/部门/单位筛选、编辑页联动与日期默认、地点部门维护页 CRUD 与删除保护、导入导出列头与行数、公开扫码详情页、报表台账与盘点表地点列。日志写入 `/tmp/workbuddy-enhance-asset-location-and-filters-verify.log`。**验证**：命令退出码全为 0，`make e2e` 仍为 6 条用例全绿（未新增用例）。
