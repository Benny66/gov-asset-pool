## Context

**现状（已核实，实现者不必重新排查）**

数据模型（`backend/models/asset_pool.go:6-30`）

- `Asset.Location string gorm:"size:200"`、`Asset.UseDept string gorm:"size:100"`：自由文本，无任何归属单位概念。
- `Asset.PurchaseDate string gorm:"size:20"`：`YYYY-MM-DD` 字符串，非必填。
- `Asset.OrgID uint gorm:"index;not null"`：资产归属单位，新增时由服务端从登录态取（`asset_service.go:639`）。
- **不存在**地点表、部门表。`models/org.go` 的 `Org` 是唯一的「单位」主数据，`Status int` 1/0、`DeleteOrg` 已有「仍有启用账号则禁止删除」的先例。

服务层（`backend/services/asset_service.go`）

- `AssetListFilter`（57-62 行）只有 `Keyword / Status / CategoryCode / OrgID`。
- `buildAssetListQuery`（170-186 行）列表、导出、报表共用；`GetAssetList`（189-211 行）非超管强制本单位，`isAdmin && filter.OrgID > 0` 才按传入 `org_id`。
- `CreateAsset`（594-643 行）强制 `asset.OrgID = resolveOrgID(userID)`，不收前端 `org_id`。
- `UpdateAsset`（679-712 行）删掉 `org_id`/`status`/`qr_token`，其余字段靠 controller 组装的 `map` 更新。
- `ExportAssets`（922-955 行）列序来自 `AssetImportHeaders`；`ImportAssets`（958-1026 行）逐行写 `Location`/`UseDept` 文本；`GetPublicAssetByToken`（771-803 行）返回 `Location`；`AssetImportPreviewRow`/`AssetDetail` 均基于 `models.Asset`。
- 另有 4 处读这两个字符串字段：`inventory_service.go:192-193,320`、`report_service.go:134`、`transfer_service.go:546-547`（调拨签收时新资产复制原资产的地点/部门）。

控制层（`backend/controllers/asset.go`）

- `GetAssetList`（22-45 行）/`ExportAssets`（237-259 行）都自行解析 `keyword/status/category_code/org_id`，非法 `org_id` 返回 `code=400`。
- `CreateAsset`（64-109 行）/`UpdateAsset`（112-185 行）用匿名 struct 接参，**空值即忽略**（`if req.Location != ""`），因此当前无法把地点/部门清空。

路由（`backend/router/router.go`）

- 系统管理相关组（`/users`、`/roles`、`/permissions`、`/logs`、`/dict`、`/orgs`）与业务组各自成组，权限码在每组内逐条 `middleware.PermissionRequired(...)` 声明。
- 静态段必须先于 `/:id` 注册（122-136 行、109-111 行两处注释明确记录过这个坑）。
- `dictGroup.GET("/code/:code", ...)`（103 行）是「只要求登录、不挂权限码」的既有先例，理由写在注释里：四类业务角色都要读，挂 `dict:view` 会让非 admin 全部 403。

前端（`frontend/src/views/asset/list/index.vue`，1635 行）

- 筛选区只有关键字/类别/状态（7-26 行）；`query = reactive({page, page_size, keyword, status, category_code})`（552 行）；`fetchList`（~700 行）与 `handleExport`（1365 行）各自拼参数。
- 编辑表单：购置日期 `el-date-picker` 无默认值（288-290 行）；存放地点、使用部门是 `el-input`（297-306 行）；**没有「所属单位」字段**。
- `emptyForm()` 无 `org_id` / `location_id` / `dept_id`；`openEdit` 只回填 `location`/`use_dept` 文本（830-860 行）；`handleSubmit` payload 只带两个文本字段（1041-1058 行）。
- 录入记忆（`MEMORY_KEY = 'asset_form_memory'`，`loadMemory`/`saveMemory`/`clearMemoryFields`，771-812 行）按 `org_id` 隔离，存的是两个自由文本。
- `appStore.hasPermission('orgs:view')` 守卫 + `getAllOrgs()` 的用法已存在（`loadDicts`，~715 行），`orgMap` 仅用于详情展示。

前端页面范式（`frontend/src/views/system/org/index.vue`，333 行）

- `PageShell` + `el-card.search-card`（inline 表单）+ `el-card`（toolbar + `el-table` + `el-pagination`）+ `el-dialog` 表单；按钮用 `v-permission="'orgs:create'"` 等；状态列用 `el-tag` + 启停按钮。

可复用的六期模式（`openspec/changes/archive/2026-11-29-fix-user-org-binding/design.md`）

- D2：`isAdmin` 才调 `getAllOrgs()`，非超管不请求（无 `orgs:view` 会 403）。
- D3：非超管用 `disabled` 的 `el-select`，不用 `v-if` 切两套模板。
- D4：停用值追加「（已停用）」不可选项占位。
- 结论：本期资产表单的「所属单位」与地点/部门联动，整体沿用同一套模式。

**关键约束**

- 后端 guard 测试会红：① 内嵌 `BaseModel` 的模型必须注册进 `AutoMigrate`（`Test_AllModelsRegisteredInAutoMigrate`）；② 前端出现的权限码必须已在 `router.go` 注册（`Test_FrontendPermissionCodesRegisteredInBackend`）；③ `Layout.vue` 不得出现 `'/system/` 字面量（`Test_LayoutMustNotHardcodeMenu`）；④ `router.go` 的 `【gen:routes】` 与 `database.go` 的 `【gen:migrate】` 锚点必须保留。
- `ui-e2e` 主规格把「恰为 6 条 spec」写成了验收口径，本期**不新增** E2E 用例，只做回归。
- 响应口径现状：`utils.Fail(c, code, msg)` 返回 **HTTP 200 + 响应体 `code`**；`utils.Forbidden` 返回 **HTTP 403 + 响应体 `code=403`**；`failAssetErr` 把 `ErrAssetForbidden` 映射为 403、`ErrAssetNotFound` 映射为 `code=404`。规格里的错误场景一律按此区分层级。
- 前端草稿机制 `useFormDraft` 会把 `form` 整体存进 localStorage；新增字段会自动纳入草稿，不需要额外改造。

**档位与体量**

L 档（跨端：数据模型 + 迁移 + 接口 + 页面；含不可逆数据迁移）。场景 39 / 需求 9 / 任务 29，均未超过 L 档上限（场景 ≤40、任务 ≤30），无需额外豁免说明。

## Goals / Non-Goals

**Goals**

1. 地点与使用部门成为单位下属主数据：可归属、可查询、同单位名称唯一、可启停、可维护。
2. 存量自由文本被无痛转为主数据记录并回填引用，改造后既有功能（导入导出、公开详情、打印、盘点、报表、调拨）零感知。
3. 资产表单：所属单位 + 地点/部门联动下拉 + 购置日期默认当天。
4. 列表筛选：单位（超管）/ 地点 / 部门与既有条件可组合，导出同口径。
5. 不新增权限码、不新增依赖、不改 `Layout.vue`、不新增 E2E 用例。

**Non-Goals**

1. **不删除** `Asset.Location` / `Asset.UseDept` 两个字符串字段。它们是导入导出、公开详情、打印、盘点、报表、调拨单的唯一数据来源，删列会牵动 6 个后端文件与 5 个前端页面。
2. 不做地点/部门的层级、地址、容量、负责人等扩展字段（未来需要时在各自表上加列，这正是选两张独立表的原因）。
3. 不做地点/部门的数据导入、批量维护、排序拖拽。
4. 不做移动端/小程序改造（`mobile/`、`miniapp/` 均未引用这两个字段）。
5. 不改公开扫码页、打印页、报表页的字段展示与列头。
6. 不新增 E2E 用例、不改 `ui-e2e` 口径。
7. 不做历史自由文本的清洗/归一（如「3F301」与「3楼301」合并）。迁移只按字面去重，归一需人工在维护页处理。

## Decisions

### D1 地点与部门用两张独立表，不用「一张表 + kind 字段」

**决策**：新建 `StorageLocation`（表 `storage_locations`）与 `Department`（表 `departments`），字段同构：`BaseModel` + `OrgID uint (index)` + `Name string (size:100)` + `Status int (default:1)` + `Remark string (size:500)`，唯一键 `(org_id, name)`（GORM 用 `uniqueIndex:uniq_storage_location_org_name,priority:1/2` 形式声明复合唯一索引）。

**备选与否决理由**

- 合表 `Place{Kind: 'location'|'department'}`：省一套 CRUD，但两者语义与生命周期不同——部门后续要层级与负责人，地点后续要地址与容量，合表后任一扩展都要拆表；且合表后「所有地点」与「所有部门」查询都要带 `kind` 条件，索引从 `(org_id, kind, name)` 变成三列复合，join 到资产时也要带 `kind` 前缀，可读性更差。否决。
- 存成字典（`dict_type` = 地点/部门）：字典项无 `org_id`，「按单位归属」这条核心需求直接落不了地。否决。

### D2 `Asset` 追加可空 `*uint` 引用，保留字符串字段做兼容快照

**决策**：`Asset` 追加 `LocationID *uint gorm:"index"`、`DeptID *uint gorm:"index"`（JSON `location_id` / `dept_id`）；`Location` / `UseDept` 保留，语义降级为「快照」，保存时由服务端按所选记录的名称写入。

**理由**：`Location`/`UseDept` 被 6 个后端文件 + 5 个前端页面直接读取（见 Context）。全部改成 join 解析等于把本期扩成一次全站重构，风险与收益不成比例；而快照方案下这些读取点一行都不用改，导入导出的列头与顺序也不变。代价是同一语义存两份，靠「服务端统一写入」保证一致（D8 再补重命名场景）。

**备选与否决理由**

- 只加 `*_id`、删除字符串列：`ExportAssets`、`GetPublicAssetByToken`、`inventory_service`、`report_service`、`transfer_service` 五处 + 前端 5 个页面全部要改并加 join，超出本期范围，且公开扫码页会因 join 失败而白屏。否决。
- 用视图/虚拟列：SQLite 与 MySQL 双库下行为不一致，且改动 schema 生成流程，否决。

### D3 迁移放在数据库初始化流程内，并导出为可重复调用的幂等函数

**决策**：在 `backend/database/database.go` 新增导出函数 `BackfillAssetPlaceRefs()`：

1. 查 `assets.location` 非空且 `location_id IS NULL` 的行，按 `(org_id, TRIM(location))` 分组；
2. 对每组先查 `storage_locations` 是否已有 `(org_id, name)`，无则插入（`status=1`）；
3. 用得到的 `id` 批量回填这些行的 `location_id`；
4. `use_dept` → `departments.dept_id` 同理；
5. 任一步失败：`log.Printf` 记录后返回，**不** `log.Fatalf`。

在 `Init()` 的 `AutoMigrate` 之后、`initBaseData()` 之后调用一次；并在 `backend/main.go` 的 `demoseed.Seed()` **之后**再调用一次。

**为什么需要第二次调用**：`main.go` 的执行顺序是 `database.Init()` → `demoseed.Seed()`（`main.go:19-22`）。示例数据是在 `Init()` 之后才写入的，若只在 `Init()` 内跑，空库首次启动时示例资产的 `*_id` 全为 NULL，要等第二次启动才补上。函数本身幂等，多调一次零成本。

**备选与否决理由**

- 只在 `Init()` 内跑：空库首启的示例数据缺 ID（见上），会让验收时「按地点筛选」在示例数据上全部空结果，误判为功能坏了。否决。
- 用 GORM `Migrator` 的 `AfterMigrate` 钩子：仍是 `Init()` 时点，解决不了 seed 顺序问题。否决。
- 引入迁移框架（golang-migrate 等）：需新增依赖并登记 `deps.yaml`，与本期约束冲突。否决。
- 迁移失败即 `log.Fatalf`：历史脏数据会让服务彻底起不来，运维代价过大。否决（改为记日志、下次启动重试）。

### D4 启用项下拉只要求登录，管理操作复用 `orgs:*`

**决策**：`GET /api/places/{locations|departments}/all` 挂在 `protected` 组但**不挂** `PermissionRequired`；其余 `GET 列表 / POST / PUT / PUT status / DELETE` 分别挂 `orgs:view / orgs:create / orgs:edit / orgs:edit / orgs:delete`。**不新增权限码。**

**理由**：资产表单与资产列表筛选要用这两个下拉，而内置角色 `asset_admin` 的权限清单不含 `orgs:view`（`database.go` 的 `rolePermissionSeeds`），挂上就必然 403；这与 `dictGroup.GET("/code/:code")` 的处理完全同构（同样写在注释里）。管理操作复用 `orgs:*` 的理由与六期 D15 一致：它们同属「单位下的基础数据」，不新增权限码可避免权限矩阵、角色种子与前端菜单三处扩散。

**备选与否决理由**

- 新增 `places:view/create/edit/delete`：需同步权限种子、四类角色的权限清单、前端 `v-permission`，且会触发 guard 的前端权限码校验连锁改动。收益仅是权限粒度更细，本期不需要。否决。
- 用 `assets:view` 保护下拉：语义错位（地点部门不是资产），且会让只持有 `pools:view` 的账号在共享池相关页拿不到数据。否决。
- 用 `orgs:view` 保护下拉：`asset_admin` 必然 403，直接复现六期踩过的坑。否决。

**两处越权处理的差异是刻意的**：`GET /api/assets?org_id=<他单位>` 对非超管是**静默忽略**（沿用既有实现，见 `GetAssetList`），本期 MUST NOT 改动，否则会打破既有列表契约与 E2E 造数逻辑；而新增的 `places` 写入类接口没有兼容包袱，选择**显式 403**，让越权立刻可见。两处口径分别写在 `asset`「资产列表关联字段筛选」与 `place-department`「地点与部门维护接口与权限边界」的对应场景里，实现时不要"统一"成一种。

### D5 维护入口：`/system/place` 单页两 tab，不新增页面文件之外的结构

**决策**：新建 `frontend/src/views/system/place/index.vue`，`PageShell title="地点与部门"` + `el-tabs`（两个 tab：存放地点 / 使用部门），每个 tab 内是「搜索卡片 + 表格 + 分页 + 新增/编辑弹窗」，结构与 `system/org/index.vue` 同构；路由在 `frontend/src/router/index.js` 的系统管理 `children` 中插入 `{ path: 'place', name: 'SystemPlace', component: () => import('@/views/system/place/index.vue'), meta: { title: '地点与部门', icon: 'Location', permission: 'orgs:view' } }`，位置在 `dict` 之后、`asset-no-rule` 之前。

**理由**：两类记录字段同构、操作同构，一个页面两 tab 省掉一次路由与菜单改动，也符合「单位下的基础数据」这一分组语义。`icon` 用 Element Plus 图标集中已存在的 `Location`（与 `OfficeBuilding`、`Collection` 等同批已在使用）。

**备选与否决理由**

- 拆成 `/system/location` 与 `/system/department` 两个菜单：系统管理组会从 7 项变 9 项，侧边栏拥挤，且两页 90% 代码重复。否决。
- 把维护入口放进「单位管理」页的 drawer：单位页已有 333 行，再塞两套表格会失控，且「地点与部门」是跨单位可查的（超管场景），与单位页的单一主数据视角不同。否决。

### D6 `PUT /api/assets/:id` 用 `json.RawMessage` 区分「不传」与「清空」

**决策**：`UpdateAsset` controller 的请求结构体里，`location_id` / `dept_id` 用 `json.RawMessage`；`len(raw) > 0` 才处理：值为 `null` 或 `0` → `location_id = NULL` 且 `location = ''`；正数 → 校验归属后写 `location_id` 并按记录名写 `location`。`location` / `use_dept` 文本字段保持在「非空才更新」的旧行为（兼容旧调用方），但当 `location_id` 出现时一律以记录名为准，忽略传入文本。

**理由**：`*uint` 无法区分「字段缺失」与「显式 null」（两者都是 nil）。若改用「nil 即清空」，任何不传该字段的旧调用方都会误清数据。`json.RawMessage` 的「出现即 `len > 0`」判定与文件里 `extra_attrs` / `photos` 的既有写法完全一致（`controllers/asset.go:173-178`），实现者不需要新范式。

**备选与否决理由**

- 用 `*uint` + 额外 `clear_location: bool` 标记：多一个易漏传的字段，前端要同步两处，否决。
- 前端永远传 `location_id`、后端 nil 即清空：会静默破坏任何未升级的调用方（如 smoke 脚本、第三方集成），否决。

### D7 删除保护用「拒绝」而非「级联置空」

**决策**：删除地点/部门前统计 `assets.location_id = id`（或 `dept_id = id`）的行数，`> 0` 时返回业务码 `400`「该地点已被资产引用，无法删除，可改为停用」。

**理由**：与既有 `DeleteOrg`「该单位下仍有账号，无法删除」完全同口径，用户已被训练成「先停用再观察」。级联置空会让资产的存放地点无声消失，属于不可逆的信息损失。

**备选与否决理由**：级联把引用置 NULL 并保留文本快照——看似不丢信息，但会让「列表按地点筛选」突然漏掉这批资产，且用户无从知晓，否决。

### D8 重命名同步刷新资产快照

**决策**：`UpdateStorageLocation` / `UpdateDepartment` 在 `name` 变化时，于同一事务内 `UPDATE assets SET location = ? WHERE location_id = ?`（部门同理）。

**理由**：D2 的双写一致性靠「所有写入都经服务端」来保证，重命名是唯一绕过该路径的写入点；不同步会出现「列表显示旧名、筛选按 ID 命中却是新名」的矛盾，导出也会带旧名上报。

**备选与否决理由**：不同步、把快照当历史留存——与「快照仅为兼容而非留档」的定位矛盾，且用户会当成 bug 上报，否决。

### D9 导入按名称挂接、未命中只存文本、不自动建记录

**决策**：`ImportAssets` 对该行 `(org_id, 地点文本)` 先查 `storage_locations`，命中则写 `LocationID`，未命中只写 `Location` 文本。两个字段互不影响，行级校验口径不因此收紧。

**理由**：导入是批量灌历史数据的通道，用户手里的 Excel 里的地点名往往与主数据不完全一致；若未命中就报错，导入可用性大幅下降（且既有 `asset` 主规格承诺「合法行入库、非法行返回原因」，新增一种非法原因属行为收紧）。同时 MUST NOT 自动建记录——否则一次误导入就会污染主数据，而主数据创建应走维护页（或迁移这种一次性可控路径）。

**备选与否决理由**

- 未命中即报错：会打破既有导入契约，用户存量 Excel 全部导不进，否决。
- 未命中自动创建记录：把「数据清洗」变成导入的副作用，且无审批，否决。

### D10 筛选条件按 ID 等值匹配；地点/部门下拉跟随「筛选单位」，未选单位时禁用

**决策**

- 后端：`AssetListFilter` 加 `LocationID uint`、`DeptID uint`，`buildAssetListQuery` 分别加 `location_id = ?` / `dept_id = ?`（`> 0` 才生效）。列表、导出共用（导出即筛选视图）。
- 前端：筛选区新增「单位」（仅 `appStore.isAdmin` 渲染）、「存放地点」、「使用部门」。地点/部门的选项来源是**当前筛选单位**：非超管恒为本人单位；超管未选单位时两个下拉 `disabled`，placeholder 为「请先选择单位」。
- `GET /api/places/{...}/all`：非超管忽略 `org_id` 强制本单位；超管未传 `org_id` 时返回其自身单位。

**理由**：跨单位按同一 ID 筛选没有语义，而「不传单位就返回全部单位记录」会让不同单位的同名地点在下拉里合并成一个选项，选中后筛出跨单位结果——这是个看起来能用、实际语义错误的坑。显式禁用一步，换来零歧义。

**备选与否决理由**：超管未选单位时返回全部单位记录（label 拼「单位/地点」）——选项可达数十条且需额外拼标签逻辑，否决（已列入开放问题：若用户反馈操作繁琐，可后续再放开）。

**已知副作用**：仅有文本、`*_id` 为 NULL 的历史/导入资产不会命中地点/部门条件。这是 D2/D9 的必然结果，已在 `asset` 规格里写成显式行为，并要求页面给出筛选提示。

### D11 资产表单「所属单位」沿用六期 D2/D3/D4

**决策**

- 表单在读字段顺序上把「所属单位」放在「资产类别」之后；模板用单个 `el-select`，`:disabled="!appStore.isAdmin"`。
- 超管：`isAdmin` 为真才调 `getAllOrgs()` 取启用单位；非超管**不**调（避免无 `orgs:view` 时 403 弹错），值恒取 `appStore.userInfo.org_id`，名称取 `orgName` 兜底为「本单位」。
- 编辑时若原单位已停用，追加「<单位名>（已停用）」不可选项占位。
- 提交：`org_id` 始终带上（后端对非超管忽略）。

**理由**：六期已把这三个取舍踩过一遍（403 弹错、双向绑定单一路径、停用值不回填），照抄即可，不重新论证。

**备选**：见六期 design D2/D3/D4 的否决理由，本期不重复。

### D12 购置日期默认当天只在新增态、只在前端

**决策**：`openCreate()` 里把 `form.purchase_date` 置为「当天 `YYYY-MM-DD`」（用本地时区，不用 `toISOString()` 以免 UTC 偏移一天）；`openEdit()` 不触碰该字段；后端不设默认值、不做必填校验。

**理由**：默认值是录入体验优化，不是数据约束。后端补默认值会让「导入空日期」与「接口调用方明确不传」两种语义混淆。既有的 `asset-entry`「精简模式只校验必填项」要求该字段留空不得阻断提交，保持非必填。

**实现提示**：`asset/list/index.vue` 里 `emptyForm()` 返回空串，`openCreate()` 在 `loadMemory()` 之前赋值；草稿恢复（`maybeRestoreDraft`）后若草稿里该字段有值，以草稿为准（草稿优先级高于默认值，避免用户填了一半的日期被重置）。

### D13 录入记忆改存 ID

**决策**：`MEMORY_KEY` 结构改为 `{ location_id, dept_id, org_id }`（去掉 `location`/`use_dept` 文本）。`loadMemory()` 只回填 ID，实际名称由下拉选项渲染；回填后若发现该 ID 不在当前选项列表里（已停用/跨单位），丢弃该项并 `memoryApplied` 重新计算。兼容处理：读到旧结构（含 `location`/`use_dept` 文本）时按「忽略文本、不报错」处理，不做名称反查。

**理由**：下拉的 v-model 必须绑 ID；若继续存文本，回填后需要「按名称反查 ID」，重名跨单位时必然错位。旧结构直接弃用最简单，用户损失仅是一次性的记忆回填。

### D14 保持 `ui-e2e` 与 guard 口径不变

**决策**：不新增 Playwright 用例、不新增权限码、不改 `Layout.vue`、保留 `【gen:routes】`/`【gen:migrate】` 锚点、新模型必须注册进 `AutoMigrate`、前端只用 `orgs:*` 既有权限码。

**理由**：`ui-e2e` 主规格把「恰为 6 条 spec」写成硬口径，加用例要先改主规格，收益不抵成本；guard 的四条硬约束见 Context。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| R1 双写不一致（`location_id` 与 `location` 快照分叉） | 列表显示与筛选结果矛盾、导出带错名 | 所有写入路径统一走服务端（D2/D8）；`UpdateAsset` 忽略前端文本、一律以记录名为准；重命名同步刷新快照 |
| R2 迁移在大表上耗时 | 首启动变慢 | 迁移只扫 `location_id IS NULL` 的行，按 `(org_id, text)` 分组后批量 `UPDATE`；`org_id`、`location_id` 上均有索引；失败不阻断启动（D3） |
| R3 仅有文本、无 ID 的资产不出现在地点/部门筛选结果里 | 用户以为漏数据 | 已在 `asset` 规格写成显式行为 + 页面筛选提示；引导用户手工「编辑一次即挂接」或重新导入 |
| R4 超管需先选单位才能按地点筛选 | 多一步操作 | D10 已定；列入开放问题，若反馈强烈可后续放开为「全部单位」 |
| R5 删除保护会让误建记录删不掉 | 用户困惑 | 提示文案直接给出出路（「可改为停用」），与 `DeleteOrg` 同构 |
| R6 `asset_admin` 等非 admin 角色无 `orgs:view`，如果实现时给下拉误挂该权限码 | 资产表单地点/部门下拉 403、录入不可用 | D4 明确 `all` 接口只要求登录；验收必须用无 `orgs:view` 的账号验证（见 `place-department` 规格第 1 条场景） |
| R7 前端 `orgs:view` 守卫漏写导致非超管弹 403 toast | 打开列表页即有红色错误提示 | 单位筛选仅 `isAdmin` 渲染且仅在渲染后才请求 `/orgs/all`；地点部门走 `all` 接口（无权限码），不受影响 |
| R8 `json.RawMessage` 判空逻辑写错，把「不传」当「清空」 | 编辑资产时地点被静默清空 | D6 明确判定条件；`tasks.md` 为该点单独一条任务并要求手工验证「不传字段 → 原值不变」 |
| R9 示例数据在空库首启缺 ID | 验收用示例数据筛地点全空 | D3 在 `main.go` seed 之后补调一次迁移，并有对应场景 |
| R10 `Asset` 加字段触发 SQLite `AutoMigrate` 重建表 | 迁移期间短暂锁库 | SQLite 下 `Init()` 已先 `PRAGMA foreign_keys=OFF` 再 `AutoMigrate`、完成后恢复（`database.go:70-103`），沿用既有机制，不需额外处理 |

## 文件边界（实现者必读）

**需要新建**

- `backend/models/place.go`
- `backend/services/place_service.go`
- `backend/controllers/place.go`
- `frontend/src/views/system/place/index.vue`

**需要修改（仅这些）**

- `backend/models/asset_pool.go`
- `backend/database/database.go`
- `backend/main.go`
- `backend/services/asset_service.go`
- `backend/controllers/asset.go`
- `backend/router/router.go`
- `frontend/src/api/index.js`
- `frontend/src/router/index.js`
- `frontend/src/views/asset/list/index.vue`

**明确不要动**

- `frontend/src/layout/Layout.vue`（guard `Test_LayoutMustNotHardcodeMenu` 会红）
- `frontend/e2e/**`（新增用例会违反 `ui-e2e` 的「恰为 6 条」口径）
- `backend/database/database.go` 的权限种子与角色种子（不新增权限码；`syncPermissions`/`rolePermissionSeeds` 不得改动）
- `backend/services/org_service.go`、`backend/controllers/org.go`、`backend/views/system/org`（单位主数据本身不扩字段）
- `backend/services/report_service.go`、`backend/services/inventory_service.go`、`backend/services/transfer_service.go`（继续读字符串快照，D2）
- `frontend/src/views/public/AssetPublic.vue`、`frontend/src/views/report/dashboard/index.vue`、`frontend/src/views/pool/**`、`frontend/src/views/asset/inventory/index.vue`（同上，继续读 `location`/`use_dept`）
- `internal/demoseed/seed.go`（示例数据仍写地点/部门文本，由迁移补 ID）
- `deps.yaml`、`go.mod`、`frontend/package.json`（不新增依赖）
- `openspec/specs/**`（主规格由归档流程合并，不手工编辑）
- `.codebuddy/skills/openspec-*`（上游工具生成，`openspec update --force` 会覆盖）
- `openspec/changes/archive/**`（已归档变更不回改）

**不新增依赖**：`el-tabs`、`el-select`、`el-date-picker`、`el-tag`、`ElMessageBox`、`getAllOrgs` 全部已在用。

## 开放问题（不阻塞实现，按保守默认处理）

1. **超管筛选时是否必须先选单位**：本期取「必须」（D10）。若用户反馈繁琐，后续可让 `/places/*/all` 支持「超管不传 `org_id` 返回全部单位记录」，并在选项 label 前拼单位名。属体验优化，不影响数据模型。
2. **地点/部门是否需要「排序」字段**：本期无 `sort`，列表按 `id ASC` 返回。部门在实际使用中可能希望按组织序列排，后续可加 `sort`（加列即可，不改结构）。
3. **历史文本归一**：「3楼301」与「三楼301」在迁移后仍是两条记录。归一需要人工判断，本期提供维护页由管理员合并（无法合并引用，只能改名后改选），不提供自动归一。
4. **列表是否需要展示「所属单位」列**：本期不加列（超管已有单位筛选项，详情抽屉已显示单位名）。若超管需要横向比对，后续加列即可。
5. **停用记录的 `status` 是否允许资产新引用**：规格取「允许保留原有引用、允许保存」，即后端只校验归属不校验启停。若产品要求「停用后不可再选」，只需前后端各加一处 `status=1` 校验（前端下拉已天然过滤，后端补一条即可）。
6. **导入时是否按名称匹配已停用记录**：本期按 `(org_id, name)` 匹配、不区分启停（历史 Excel 里的名字更可能与停用记录对应）。若要收紧为仅匹配启用记录，一行条件即可。
