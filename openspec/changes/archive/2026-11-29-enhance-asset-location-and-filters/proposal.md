## Why

资产档案里的「存放地点」与「使用部门」目前是自由文本（`backend/models/asset_pool.go:14-15`：`Location string size:200`、`UseDept string size:100`），这带来三个已可观测的问题：

1. **无法可靠查询**：同一地点存在「3楼301」「三楼301」「3F301」等多种写法，按地点/部门检索只能靠关键字模糊匹配，命中不全；`AssetListFilter`（`backend/services/asset_service.go:57-62`）只有 `Keyword / Status / CategoryCode / OrgID` 四个条件，列表页筛选区也只有 3 项（`frontend/src/views/asset/list/index.vue:7-28`）。
2. **无法归属单位**：地点与部门没有任何「属于哪个单位」的概念，跨单位的同名部门（如两个单位都有「综合科」）在数据上不可区分，用户无法回答「某单位下面有哪些地点/部门」。
3. **录入成本与错填**：编辑表单两处都是 `el-input` 自由文本（`index.vue:298-306`），靠「录入记忆」回填上次填写值（`index.vue:771-812`），既不能保证一致性，也不能防止把一个单位的地点填到另一个单位的资产上。购置日期（`index.vue:288-290`）也没有默认值，绝大多数场景就是当天购置/当天登记，用户每次都要手选。

用户明确要求：地点归属单位、支持列表查询、在资产编辑页按所选单位联动下拉，使用部门同样处理；购置日期默认当天且可改；列表筛选梳理用户查询场景，覆盖单位、存放地点、使用部门等关联字段。

## What Changes

1. **新增两张主数据表**：`StorageLocation`（存放地点）与 `Department`（使用部门），各自归属一个单位（`org_id`），同单位内名称唯一、跨单位可同名，带启停状态。
2. **资产档案改为引用主数据**：`Asset` 追加可空外键 `location_id` / `dept_id`；**保留** `location` / `use_dept` 字符串字段作为兼容快照（保存时同步为所选记录的名称），使导入导出、公开详情页、打印页、盘点表、报表台账、调剂新建资产全部无需改造。
3. **存量数据迁移**：在数据库初始化流程内做幂等一次性迁移，按 `(org_id, 地点文本)` / `(org_id, 部门文本)` 去重创建记录并回填 `location_id` / `dept_id`，空文本跳过、重复启动不重复创建、失败只记日志不阻断启动。
4. **新增维护入口**：系统管理分组新增叶子「地点与部门」（`/system/place`），页面内 tab 切换两类主数据；权限码**复用** `orgs:view / orgs:create / orgs:edit / orgs:delete`，不新增权限码。
5. **资产表单增强**：新增「所属单位」字段（超管可选全部启用单位、非超管锁定本单位，沿用六期 `fix-user-org-binding` 模式）；存放地点、使用部门改为下拉，按当前所选单位加载启用项，切换单位时清空已选并重新加载；购置日期新增时默认当天、可自由改选、编辑不覆盖、为空仍允许保存。
6. **列表筛选增强**：`AssetListFilter` 增加 `LocationID` / `DeptID`，前端筛选区补齐「单位（仅超管可见）/ 存放地点 / 使用部门」，与既有关键字/类别/状态条件可组合，导出复用同一筛选口径。

不新增权限码、不新增第三方依赖、不改 `deps.yaml`、不改 `frontend/src/layout/Layout.vue`。

## Capabilities

### New Capabilities

- `place-department`：单位下属的「存放地点」与「使用部门」主数据能力——记录归属单位、同单位名称唯一、启停与删除保护、维护接口与权限边界、系统管理入口、以及存量自由文本的一次性幂等迁移回填。

### Modified Capabilities

- `asset`：既有「资产档案录入与编号唯一」只定义了自由文本的存放地点/使用部门与「org_id 取自登录态、不接受前端传入」。本次改为：资产可显式归属单位（超管可指定启用单位）、存放地点/使用部门改为引用主数据记录且必须属于资产所属单位、字符串字段降级为快照；同时新增「资产列表关联字段筛选」需求（按单位/地点/部门筛选与组合、清空、空结果，导出同口径）。
- `asset-entry`：既有「录入记忆填充」记录的是自由文本；地点/部门改为下拉后，记忆必须改为记录已选主数据记录，本需求随之调整。同时新增「资产表单的单位归属与地点部门联动」需求（单位字段按身份区分、地点部门按单位联动并可清空、停用值补只读占位、购置日期默认当天且可改）。
- `menu-navigation`：既有「菜单分组顺序」逐条列明了系统管理组内的叶子次序，本次在该组新增「地点与部门」叶子，必须同步该需求，否则两处口径冲突。

## Impact

**后端（新增）**

- `backend/models/place.go`（新）：`StorageLocation`、`Department` 两个模型。
- `backend/services/place_service.go`（新）：主数据查询/CRUD/启停/删除保护。
- `backend/controllers/place.go`（新）：HTTP 层入参解析与状态码口径。

**后端（修改）**

- `backend/models/asset_pool.go`：`Asset` 追加 `LocationID *uint`、`DeptID *uint`。
- `backend/database/database.go`：`AutoMigrate` 注册两张新表；新增幂等迁移函数并在 `Init()` 内调用。
- `backend/main.go`：示例数据写入后补调一次同一迁移函数（示例资产同样带地点/部门文本）。
- `backend/services/asset_service.go`：`AssetListFilter` 与 `buildAssetListQuery` 增加地点/部门条件；新增挂载归属校验与快照同步；`CreateAsset` 支持超管指定单位；`UpdateAsset` 支持清空地点/部门；`ImportAssets` 按名称挂接已有记录。
- `backend/controllers/asset.go`：列表/导出解析 `location_id`、`dept_id`；新增/编辑透传 `org_id`、`location_id`、`dept_id`。
- `backend/router/router.go`：新增 `/api/places` 路由组，权限码复用 `orgs:*`。

**前端（新增）**

- `frontend/src/views/system/place/index.vue`（新）：地点与部门维护页（两 tab）。

**前端（修改）**

- `frontend/src/api/index.js`：新增地点/部门接口封装。
- `frontend/src/router/index.js`：系统管理组新增 `place` 叶子。
- `frontend/src/views/asset/list/index.vue`：筛选区补三项、编辑表单补所属单位、地点部门改联动下拉、购置日期默认当天、录入记忆改存记录 ID、提交 payload 调整。

**接口契约变化**

- `GET /api/assets`、`GET /api/assets/export` 新增可选查询参数 `location_id`、`dept_id`（uint，`>0` 生效）；`org_id` 行为不变（仅超管可指定）。
- `POST /api/assets` 新增可选入参 `org_id`（超管生效，非超管传他单位返回 HTTP 403）、`location_id`、`dept_id`（uint，可空）。
- `PUT /api/assets/:id` 的 `location_id`、`dept_id`、`location`、`use_dept` 支持「传 `null` 即清空、不传即不改」。
- 新增 `GET /api/places/locations|departments`（分页，`orgs:view`）、`GET /api/places/{locations|departments}/all`（启用项下拉，仅需登录）、`POST/PUT/DELETE /api/places/{locations|departments}[/:id]`、`PUT /api/places/{locations|departments}/:id/status`（`orgs:create/edit/delete`）。

**受影响的既有功能（靠字符串快照保证不破，实现时不得改这些处的读取方式）**

- 资产导入模板与导出（`ExportAssets`，列头 `AssetImportHeaders` 含「存放地点」「使用部门」）
- 公开扫码详情页 `GET /api/public/assets/:token` 与 `frontend/src/views/public/AssetPublic.vue`
- 二维码打印页、盘点表（`inventory_service.go` 视图与导出）、报表台账（`report_service.go`）
- 调剂签收后新建资产（`transfer_service.go:546-547` 复制原资产的 `Location`/`UseDept`）
- 公物仓共享池卡片与详情、资产列表列与详情抽屉（均读 `row.location` / `row.use_dept`）
- 示例数据种子（`internal/demoseed/seed.go` 写入的是地点/部门文本，迁移会为它们补 ID）

**不影响**

- 权限码表、角色种子、权限矩阵（不新增权限码）
- 移动端（`mobile/`）与小程序（`miniapp/`）：不涉及资产表单与这两个字段
- E2E 用例数量口径（`openspec/specs/ui-e2e/spec.md` 规定恰为 6 条，本期不新增用例）
