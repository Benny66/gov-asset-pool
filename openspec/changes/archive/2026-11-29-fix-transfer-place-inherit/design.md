## Context

**缺陷（已定位，不需要重新排查）**

七期 `enhance-asset-location-and-filters` 给 `assets` 加了 `location_id` / `dept_id` 两个外键（`backend/models/asset_pool.go:16-19`），并把资产列表与导出的地点/部门筛选改为**按 ID 等值匹配**（主规格 `asset`「资产列表关联字段筛选」：MUST 按 `location_id` / `dept_id` 等值匹配，MUST NOT 按名称模糊匹配）。

但调剂签收新建资产的那段代码没跟上。`backend/services/transfer_service.go` 的 `SignTransfer`（约 500-580 行）在事务内构造 `newAsset` 时：

```go
Location: original.Location,   // 只复制字符串快照
UseDept:  original.UseDept,    // 没有 LocationID / DeptID
OrgID:    transfer.ToOrgID,
```

`LocationID` / `DeptID` 保持零值 `nil`。结果：**每签收一次就产生一条 `location_id` / `dept_id` 为 `NULL` 的资产**，列表能看到、关键字能搜到，但按地点或部门筛选永远查不到。

**为什么不能补两行 `LocationID: original.LocationID`**

新资产 `org_id = transfer.ToOrgID`（调入方），原资产的 `location_id` 指向**调出方**的主数据记录。直接复制会构成跨单位引用，与七期硬约束冲突：`asset` 主规格要求非空 `location_id` / `dept_id` 的 `org_id` 必须等于资产 `org_id`，否则业务码 `400`；`resolveAssetPlaceRefs`（`backend/services/asset_service.go:605-648`）就是这条校验的实现，它按 id 取出记录后比对 `OrgID`。用 ID 复制出来的新资产，一旦被编辑保存就会被自己的校验打回——即使不打回，也是把「调出方的地点」当成「调入方的地点」在展示。

**可参照的既有实现**

- `resolveAssetPlaceRefs`（同文件 605 行起）：校验 + 取名称供写快照，**刻意不校验 `status`**（注释写明是为了让停用记录仍可被沿用）；取名称用 `spec.Table` + `placeSpecOf(kind)` 映射表名。
- `ImportAssets`（同文件 1174-1211 行）：七期导入就是「按名称匹配、命中回填 `*_id`、未命中只留文本、`MUST NOT` 创建主数据」；配套 `loadPlaceNameIndex`（704 行）/ `lookupPlaceID`（731 行）。
- `place_service.go`：`placeSpecOf(kind)` 给出 `Table`（`storage_locations` / `departments`）与 `RefColumn`，常量 `PlaceKindLocation` / `PlaceKindDepartment` 与 `transfer_service.go` 同属 `services` 包，可直接用。

**关键约束**

- 只改 `backend/services/transfer_service.go` 一个文件。
- 不改前端、不改模型、不新增接口、不新增权限码、不改 `deps.yaml`、不改 `asset_service.go` / `place_service.go`。
- 匹配查询必须限制在调入方单位内（防跨单位的核心）。
- 签收的既有行为（状态机、并发抢占、`new_asset_id`、`active_lock`、上架单 `closed`、双记录）一点都不能动。

## Goals / Non-Goals

**Goals**

1. 签收新建资产的 `location_id` / `dept_id` 在调入方单位内按名称正确挂接，使其可被地点/部门筛选命中。
2. 跨单位同名时**只**挂调入方的记录，既不复制原 ID，也不命中调出方同名记录。
3. 未命中/文本为空时优雅降级：`*_id = NULL`、文本保留、签收照常成功、不产生任何新错误码。
4. 不产生任何副作用数据：不创建、不修改地点/部门记录。
5. 快照语义与七期一致：命中以记录名为准；未命中保留原文本。

**Non-Goals**

1. 不回填存量已签收资产的 `location_id` / `dept_id`（历史数据，需单独评估；见开放问题 1）。
2. 不改变 `asset` 能力里「`location_id` 必须属于资产所属单位，否则 `400`」的校验规则，也不改 `resolveAssetPlaceRefs`。
3. 不改变导入的匹配口径，不把导入也改成"取记录名"（导入按 `TRIM` 后等值命中，文本与记录名等价，无需改）。
4. 不处理「调入方无同名记录时按模糊相似度猜测地点」——明确不做，见 D7。
5. 不改前端筛选下拉是否展示停用地点（七期遗留，见 R2）。
6. 不涉及移动端 / 小程序，不涉及调剂其他节点（提交、确认、审批、撤回）。

## Decisions

### D1 按名称在调入方单位内匹配（用户已拍板的方案，不再设其他路线）

**决策**：以原资产 `location` / `use_dept` 文本 `TRIM` 后为关键字，在 `(org_id = transfer.ToOrgID, name = 文本)` 上精确查找；命中挂 ID 并把快照改为记录名，未命中置空 ID 保留文本。

**备选与否决理由**

- **直接复制原资产 `location_id` / `dept_id`**：构成跨单位引用，违反 `asset` 能力既有约束，且语义错误（把调出方地点显示成调入方地点）。否决。
- **只置空 ID、不尝试匹配（即维持现状）**：缺陷原样保留，筛选继续查不到，等于不修。否决。
- **匹配不到时清空文本**：丢失"资产在哪"这一业务信息，且与七期"未匹配只写文本"口径相反。否决。
- **匹配不到时自动创建地点/部门记录**：与七期导入「`MUST NOT` 自动创建」直接冲突，且会因错别字/脏数据批量制造主数据垃圾。否决。
- **按名称在调出方单位内匹配、再复制过来**：仍然是跨单位引用。否决。

### D2 `org_id` 条件必须写进 SQL 的 `WHERE`，不能靠查完再比对

**决策**：查询语句为 `WHERE org_id = ? AND name = ?`，两个条件同时下推到数据库。

**理由**：`resolveAssetPlaceRefs` 的模式是「按 id 取一条 → 在 Go 里比对 `OrgID`」，那是因为它手上只有 ID。这里手上只有名称，跨单位同名是**常态**（七期明文允许跨单位同名，`(org_id, name)` 才是唯一键）。若先按 `name` 查、再在内存里挑 `org_id` 匹配的那条，一旦按 `name` 只取了一条（`Take` / `First`），取到的极可能是调出方那条，**防跨单位就退化成了运气**。把 `org_id` 写进 `WHERE` 是这条修复唯一不能省的写法细节，也是验收点「跨单位同名必须挂调入方那条」的实现保障。

**同名多条的兜底**：`(org_id, name)` 唯一键本应排除同单位同名，但为免历史脏数据（唯一键建立前写入）导致结果不确定，查询用 `Order("id ASC")` + `Take`，取 `id` 最小的一条，行为可复现。

### D3 事务内查询用 `tx`，新增本文件私有函数，不抽到 `place_service.go`

**决策**：在 `transfer_service.go` 内新增一个未导出小函数（签名见下），用 `tx` 而非 `database.DB` 查询。

```go
// resolveTransferPlaceRef 按名称在指定单位内查地点/部门记录，返回 (记录ID, 记录名)。
// 未命中、文本为空或单位为空时返回 (nil, "")——调用方据此保留原文本、ID 置空。
func resolveTransferPlaceRef(tx *gorm.DB, kind string, orgID uint, name string) (*uint, string)
```

**为什么不复用 `loadPlaceNameIndex` / `lookupPlaceID`**：它们绑死 `database.DB`，在签收的写事务内部再开一条外部连接读，会绕开事务快照、并在 SQLite 上多一次与写锁的并发接触面（项目默认 SQLite + WAL，`backend/database/database.go:57-66`）。本次只需要 2 次点查，全表载入也没收益。

**为什么不放进 `place_service.go`**：只有一处调用方，抽公共函数只会把 S 级改动扩成跨文件改动，与「只改一个文件」的约束冲突。若将来导入/其他流程也要"事务内按名称解析"，再上移不迟（`placeSpecOf` 已经是公共零件，上移成本很低）。

### D4 命中取记录名、未命中保留原文本（不对称是刻意的）

**决策**：命中时快照写记录 `name`；未命中时快照写原资产文本（原样，不 `TRIM` 回写）。

**理由**：命中后 ID 与名称必须自洽——快照名必须等于被引用记录的名称，否则七期「重命名同步快照」的语义会被打破（记录改名时按 `location_id` 批量刷新快照，若初值就不同名也不会出错，但列表与详情会先显示一个与下拉选项不一致的名字，用户会误以为挂错）。未命中时后端没有权威名称可用，原文本就是唯一信息来源，且保持"不因未命中而改写用户数据"的既有口径（`ImportAssets` 同样保留原文）。

### D5 不校验 `status`，不新增错误路径

**决策**：命中的记录无论 `status=1` 还是 `0` 都挂；整个解析过程不返回 error，任何异常（`placeSpecOf` 失败、查询报错、无记录）一律降级为 `(nil, "")`。

**理由**：与 `resolveAssetPlaceRefs` 刻意不校验停用的注释理由一致（否则管理员停用一个地点后，引用它的资产就无法再保存）；更要紧的是——**签收是资产流程的关键节点，不能被主数据缺失阻断**。地点表少一条记录就导致调拨单卡死，业务代价远大于"地点筛不到"。

### D6 规格用 `ADDED` 而非 `MODIFIED` 既有「调入方签收与资产变更」

**决策**：`specs/asset-transfer/spec.md` 用 `## ADDED Requirements` 新增一条需求，不改既有需求块。

**理由**：既有需求块逐项列举了新资产的 `status` / `org_id` / `source_asset_id` / `origin_asset_no` / `asset_no` / `qr_token`，**完全没有涉及地点/部门字段**，因此不存在"与既有需求矛盾"或"需要原地重写"的情形。用 `MODIFIED` 必须整块复现原文 + 3 条既有场景，纯属把 20 行稳定文本重打一遍，任何笔误都会在归档合并时静默丢信息（协议规定 MODIFIED 是整块替换）。`ADDED` 零风险且语义准确：这是一条**新增的、正交的**约束。

### D7 「调入方无同名记录」时不做模糊/相似度猜测

**决策**：只做 `TRIM` 后等值匹配，`LIKE` / 前缀 / 编辑距离一律不做。

**理由**：调剂是跨单位流转，调入方主数据由调入单位自己维护，名称不一致是正常情况；模糊匹配会把「临仓」挂到「临时仓库」、把「综合科」挂到「综合科（旧）」，制造比空 ID 更难发现的数据错误。宁可降级为 `NULL`（用户可编辑修正），也不猜。

### D8 解析在事务内、在 `newAsset` 创建之前完成

**决策**：两次解析紧接在 `newAsset := &models.Asset{...}` 之前，`newAsset` 直接带上 `LocationID` / `DeptID` 与解析后的快照值，随 `tx.Create` 一次写入。

**理由**：不新增 `UPDATE`，不改变写入条数（仍是一次 `Create`），事务失败时不会残留半成品。先解析再插入也便于把解析结果放进同一结构体字面量，代码改动量最小。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| R1 同名不同义：调入方 B 单位的「综合科」与原资产 A 单位的「综合科」其实是不同科室 | 新资产挂到 B 单位的同名记录上，部门语义可能有偏差 | 这是用户拍板方案的固有取舍（按名称继承）；资产可正常编辑修正，且文本与 ID 自洽不产生脏引用。MUST NOT 为规避它改成不匹配或复制原 ID |
| R2 命中 `status=0` 的停用记录后，前端地点/部门筛选下拉只列 `status=1`（`GET /api/places/{kind}/all`），用户在界面上选不到这一项 | 挂到停用地点的资产在 UI 上无法按该地点筛选（只能靠关键字搜到） | 接口层 `?location_id=<id>` 支持任意 ID，数据是正确的；下拉是否展示停用项是七期遗留的全局问题（对所有资产一致），不在本次范围。已列入开放问题 3 |
| R3 存量已签收资产仍为 `NULL` | 修复上线前调入的资产继续筛不到 | 本次显式不做回填（Non-Goals 1）。影响面与新数据无关，需另行评估（开放问题 1） |
| R4 名称含全角空格 / 内部连续空格 / 大小写差异时 `TRIM` 后仍不等 | 该字段降级为 `NULL`，筛选不命中 | 保守降级优于错误挂接（D7）；文本仍在列表与关键字检索中可见，用户可通过编辑保存修正（编辑时 `resolveAssetPlaceRefs` 按 ID 校验，属正常路径） |
| R5 事务内多 2 次点查 | SQLite 写事务持锁时间略增；签收是低频操作 | 查询走 `tx`（同连接），`(org_id, name)` 上有唯一索引可走索引点查，开销可忽略 |
| R6 实现者顺手把「未命中改写成空文本」或「自动创建记录」 | 违反 spec 与七期口径 | spec 用 MUST NOT 显式禁止（三条），tasks 中列为验收项 |
| R7 仅按签名收照片等既有分支被动改坏 | 签收主流程回归 | spec 最后一条场景专列主流程断言；tasks 2.2 要求逐条回归 |

## 文件边界（实现者必读）

**只改这一个文件**

- `backend/services/transfer_service.go`：`SignTransfer` 内新增一个未导出解析函数 + 在 `newAsset` 字面量中补 `LocationID` / `DeptID` 并把 `Location` / `UseDept` 改为解析后的值。

**明确不要动**

- `backend/services/place_service.go`、`backend/services/asset_service.go`（`resolveAssetPlaceRefs`、`ImportAssets`、`loadPlaceNameIndex`、`lookupPlaceID` 保持原样）
- `backend/models/**`、`backend/controllers/**`、`backend/router/**`、`backend/middleware/**`、`backend/database/**`
- `frontend/**`、`mobile/**`、`miniapp/**`
- `deps.yaml`、任何权限码定义、任何角色/字典种子
- `openspec/specs/**`（主规格由归档流程合并，不要手工编辑）

**不新增依赖**：只用 `gorm.io/gorm`、`strings`、既有 `placeSpecOf` 与 `PlaceKind*` 常量（同包）。

## 开放问题（不影响骨架，按保守默认处理）

1. **存量已签收资产是否回填**：修复上线前通过调剂调入的资产 `location_id` / `dept_id` 仍为 `NULL`（有 `source_asset_id` 可回溯到原资产文本）。是否做一次性回填（按同样规则在 `org_id` 内匹配）需产品决定；本次不做。若要做，注意与七期「存量地点文本一次性迁移」的口径不要重复执行。
2. **调入方主数据缺失时的运营提示**：当前未命中的处理是静默降级，签收人/调入方管理员不会收到"你的单位没有这个地点"的提示。是否需要站内消息或前端提示，属产品口径，本次不引入（避免超出单文件范围并触及通知中心）。
3. **停用记录的筛选可见性**：R2 提到的问题对所有资产一致（不止调入资产），修它要改前端下拉或接口口径，属七期遗留的独立问题，需单独变更。
