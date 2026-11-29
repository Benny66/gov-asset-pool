# 实现任务 · fix-transfer-place-inherit

> 唯一代码改动文件：`backend/services/transfer_service.go`。
> 共 **2 个批次**：批次 1 = 第 1 组（实现，同一文件）；批次 2 = 第 2 组（验证）。
> 所有行号基于改动前的当前文件，仅作定位提示，以内容匹配为准。后端无单元测试文件（`backend/services/` 下无 `*_test.go`），验证走 `make test` 架构护栏 + 接口级手工验收。

## 1. 实现（backend/services/transfer_service.go）

- [x] 1.1 新增未导出函数 `resolveTransferPlaceRef`

  在 `transfer_service.go` 内（建议放在 `SignTransfer` 之前、同文件的辅助函数区）新增：

  ```go
  // resolveTransferPlaceRef 按名称在指定单位内查地点/部门主数据，返回 (记录ID, 记录名)。
  // 文本为空、单位为空、无同名记录或查询报错时一律返回 (nil, "")——调用方据此保留原文、ID 置空。
  // 查询限定在 orgID 内是防跨单位误挂的关键：跨单位同名是同名唯一键 (org_id, name) 之下允许的常态。
  // 刻意不校验 status：停用记录仍可被沿用（与 resolveAssetPlaceRefs 的既有口径一致）。
  func resolveTransferPlaceRef(tx *gorm.DB, kind string, orgID uint, name string) (*uint, string)
  ```

  实现要点：
  1. `name = strings.TrimSpace(name)`；`name == "" || orgID == 0` 时直接 `return nil, ""`。
  2. `spec, err := placeSpecOf(kind)`；`err != nil` 时 `return nil, ""`（不 panic、不上抛）。
  3. 查询：`tx.Table(spec.Table).Select("id, name").Where("org_id = ? AND name = ?", orgID, name).Order("id ASC").Take(&row)`，`row` 为匿名结构体 `{ID uint; Name string}`。
  4. 查询失败（含 `gorm.ErrRecordNotFound`）→ `return nil, ""`；命中 → `id := row.ID; return &id, row.Name`（返回**记录名**，不是入参文本）。
  **验证**：`cd backend && go build ./...` 退出码 0；函数体内无 `database.DB` 引用（必须走 `tx`）；无新增 import（`strings`、`gorm`、`placeSpecOf`、`PlaceKind*` 均已在同包可用）。

- [x] 1.2 `SignTransfer` 中接入解析结果并写入 `newAsset`

  在 `newAsset := &models.Asset{...}` 之前插入两行解析 + 两行快照兜底：

  ```go
  locID, locName := resolveTransferPlaceRef(tx, PlaceKindLocation, transfer.ToOrgID, original.Location)
  deptID, deptName := resolveTransferPlaceRef(tx, PlaceKindDepartment, transfer.ToOrgID, original.UseDept)
  locationSnapshot, deptSnapshot := original.Location, original.UseDept
  if locID != nil {
      locationSnapshot = locName
  }
  if deptID != nil {
      deptSnapshot = deptName
  }
  ```

  随后把 `newAsset` 字面量中的 `Location: original.Location` 改为 `Location: locationSnapshot`、`UseDept: original.UseDept` 改为 `UseDept: deptSnapshot`，并新增两个字段 `LocationID: locID`、`DeptID: deptID`。
  **不要做的事**：MUST NOT 写 `LocationID: original.LocationID` / `DeptID: original.DeptID`；MUST NOT 在此插入任何 `tx.Create` 到 `storage_locations` / `departments`；MUST NOT 把未命中的 `locationSnapshot` 改写成 `""`；MUST NOT 新增 `return err` 分支（解析失败必须静默降级，签收不能被主数据缺失阻断）；MUST NOT 改动 `newAsset` 的其他字段、改动位置不得晚于 `tx.Create(newAsset)`。
  **验证**：`cd backend && go build ./...` 与 `cd backend && go vet ./...` 均退出码 0；`git diff backend/services/transfer_service.go` 中新增代码全部落在 `SignTransfer` 内、`newAsset` 创建之前，且未删除任何既有行（只改 2 行、增 2 行 + 一个函数）。

## 2. 验证

- [x] 2.1 全量静态检查与架构护栏

  执行 `make test`（= `cd backend && go test ./...`，含 `internal/guard` 架构护栏）与 `make build`。
  **验证**：两条命令退出码均为 0；特别确认 `Test_ServiceLayerMustNotImportGin` 仍通过（本次不引入 gin 依赖）。

- [x] 2.2 数据构造 + 接口级验收：命中 / 未命中 / 空文本 / 跨单位同名

  用独立临时库启动后端（`cd backend && go run main.go`，或用既有冒烟脚本的临时库方式）。构造两家单位 A（调出方）与 B（调入方），并各建等价主数据：
  - A 单位 `storage_locations`：「三楼301」（记下其 id，记为 `idA`）；B 单位同名「三楼301」（记下 `idB`，须 ≠ `idA`）。
  - B 单位不建「临时仓库」。
  走完整链路把 3 个资产从 A 调剂到 B（提交 → 调出确认 → 审批通过 → 签收），三个原资产的 `location` 分别为「三楼301」「临时仓库」、空字符串。签收后直接查库与调接口核对：
  1. 原「三楼301」→ 新资产 `location_id = idB`（**必须等于 B 单位那条，不等于 `idA`**）、`location = "三楼301"`；`GET /api/assets?location_id=idB` 的 `list` 含该资产。
  2. 原「临时仓库」→ `location_id IS NULL`、`location = "临时仓库"`；`SELECT COUNT(*) FROM storage_locations` 与构造后一致（未自动创建）；`GET /api/assets?location_id=` 任意值均不含它。
  3. 原空文本 → `location_id IS NULL`、`location = ""`，签收仍 `code=200`，未产生空名记录。
  验收数据与命令、每步响应写入 `/tmp/workbuddy-fix-transfer-place-inherit-verify.log`。
  **验证**：三条与 `specs/asset-transfer/spec.md` 前三个场景及「跨单位同名」场景逐条一致；`sqlite3`（或 `database/sql` 脚本）直接查 `assets` 的 `location_id` 断言不为空/为空符合预期。

- [x] 2.3 接口级验收：停用记录 / 部门独立匹配 / 首尾空白

  同一环境继续：
  1. 把 B 单位「三楼301」置 `status=0`（`PUT /api/places/locations/:id/status`），再造一单从 A 调入 `location="三楼301"` 的资产并签收 → 新资产 `location_id` **仍等于**该停用记录 id，签收 `code=200` 不失败。
  2. B 单位建部门「综合科」（记 id=`deptB`），原资产 `use_dept="综合科"`、`location="临时仓库"`（B 无此地点）→ 新资产 `dept_id=deptB`、`use_dept="综合科"`，同时 `location_id IS NULL`、`location="临时仓库"`（两字段互不影响）。
  3. 用普通建资产接口（`POST /api/assets`，**不传** `location_id`，`location` 填 `" 三楼301 "`，首尾各一空格）造一个 A 单位资产——`CreateAssetInOrg` 在未传 `location_id` 时不会 `TRIM` 文本，所以这条数据走接口即可造出，无需改库；把它调剂到 B 并签收 → 新资产 `location_id` 等于 B 单位记录 id、`location="三楼301"`（命中取记录名，首尾空白被去掉）。
  **验证**：三条结果写入同一验收日志；第 1 条确认「不校验 status」生效（不因停用而置空、也不因停用而失败）；第 3 条确认 `TRIM` 生效。

- [x] 2.4 签收主流程回归（不得被地点逻辑影响）

  对一单「地点与部门均未命中」的调剂执行签收，核对：`code=200`；调剂单 `status=signed`、`sign_by` / `sign_at` 非空、`new_asset_id` 指向新资产、`active_lock` 为 `NULL`；上架单 `status=closed`；原资产 `status=transferred_out` 且 `org_id` 仍为调出单位 A；新资产 `org_id` 为 B、`status=in_use`、`source_asset_id` 等于原资产 id、`asset_no = 原编号 + "-T" + transfer_id`、`qr_token` 非空且 ≠ 原资产 `qr_token`；A、B 台账各一条。再对已 `signed` 单据重复签收，确认仍返回业务码 `400`「该调拨单已签收，不可再修改」、资产不重复新建；用调出单位账号签收另一单，确认返回 HTTP `403`。
  **验证**：与 `specs/asset-transfer/spec.md` 最后一条场景及既有主规格「调入方签收与资产变更」的三个场景全部一致，结果写入验收日志。

- [x] 2.5 文件边界与产物复核

  执行 `git status --porcelain` 与 `git diff --stat`。
  **验证**：本次变更只应出现 `backend/services/transfer_service.go` 与 `openspec/changes/fix-transfer-place-inherit/**`；不出现 `backend/models/**`、`backend/controllers/**`、`backend/router/**`、`backend/services/place_service.go`、`backend/services/asset_service.go`、`frontend/**`、`mobile/**`、`miniapp/**`、`deps.yaml`、`openspec/specs/**` 的任何改动；无新增依赖。
