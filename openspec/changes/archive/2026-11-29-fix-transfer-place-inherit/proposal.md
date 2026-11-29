## Why

**调剂签收产生的新资产，在「按存放地点 / 按使用部门」筛选时永远查不到**，即使列表里看到它的地点、部门文本完全正确。

七期（`enhance-asset-location-and-filters`）给资产加了 `location_id` / `dept_id` 外键，并把列表与导出的地点/部门筛选改成 **按 ID 等值匹配、MUST NOT 按名称模糊匹配**（见主规格 `asset` 的「资产列表关联字段筛选」）。但签收新建资产这段代码（`backend/services/transfer_service.go` 的 `SignTransfer`）没有跟上：

```go
newAsset := &models.Asset{
    ...
    Location: original.Location,   // 只复制了字符串快照
    UseDept:  original.UseDept,    // 没有写 LocationID / DeptID
    OrgID:    transfer.ToOrgID,
}
```

于是每个通过调剂调入的资产，`location_id` / `dept_id` 都是 `NULL`。后果与七期对「未回填 `*_id` 的存量/导入资产」的描述完全一致：**列表能看到、关键字能搜到，但选地点或部门筛选时查不到**。本条主规格同时写了「对于尚未回填 `*_id` 的存量资产，按地点或部门筛选 MUST 不命中」，但对**新产生**的资产没有任何理由继续制造这种数据。

这不是体验优化，而是**新数据持续产生脏值**：调剂是资产跨单位流转的唯一通道，每签收一次就多一条筛选不到的资产，人工无法察觉、事后只能靠批量回填补救。

**为什么不能简单地补两行 `LocationID: original.LocationID`：**

新资产的 `OrgID` 是 `transfer.ToOrgID`（调入方单位），而原资产的 `location_id` 指向的是**调出方单位**的主数据记录。直接复制构成跨单位引用，与七期已确立的硬约束正面冲突——`asset` 主规格「资产档案录入与编号唯一」明确要求：`location_id` / `dept_id` 的 `org_id` 必须等于资产 `org_id`，否则返回业务码 `400` 并拒绝保存。用 ID 复制会让每一条调入资产都成为「按当前校验口径本来就不允许存在」的数据，一旦该资产被编辑保存就会被 `resolveAssetPlaceRefs` 打回。

## What Changes

签收新建资产时，**按名称在调入方单位内匹配**地点与部门主数据，命中则挂 ID，未命中则置空 ID 并保留文本。全部改动落在 `SignTransfer` 内新建资产之前的一小段解析逻辑上。

1. **匹配口径**：以原资产的 `location` / `use_dept` 文本（`TRIM` 后）为关键字，在 `storage_locations` / `departments` 中按 `(org_id = 调剂单调入方单位, name = 该文本)` 精确查找，其中调入方单位即 `transfer.ToOrgID`。
2. **命中**：新资产写入该记录的 `id`；`location` / `use_dept` 快照取**命中记录的名称**（与七期「保存时以记录名称为准，不以前端/来源文本为准」一致）。
3. **未命中（含原文本为空）**：`location_id` / `dept_id` 保持 `NULL`，`location` / `use_dept` **原样复制**原资产文本，签收照常成功。
4. **MUST NOT 自动创建** `storage_locations` / `departments` 记录（与七期导入「按名称匹配、不创建」同口径）。
5. **MUST NOT 复制原资产的 `location_id` / `dept_id`**（跨单位引用）。
6. **匹配不校验 `status`**：命中停用记录同样挂 ID（与 `resolveAssetPlaceRefs` 刻意不校验停用、允许资产沿用的既有口径一致）。
7. **匹配失败不得阻断签收**：不新增错误码，不返回 `400`，签收事务其余步骤（状态流转、`new_asset_id`、`active_lock`、上架单 `closed`、双记录）行为完全不变。

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

- `asset-transfer`：既有「调入方签收与资产变更」定义了签收要为调入单位新建资产、并逐项列了新资产的 `status` / `org_id` / `source_asset_id` / `origin_asset_no` / `asset_no` / `qr_token`，**唯独没写存放地点与使用部门该怎么落**。本次为该能力补一条需求，定义签收新建资产的 `location_id` / `dept_id` 与 `location` / `use_dept` 快照的来源与匹配规则。

> 为何在 `asset-transfer` 下新增而不是改 `asset` 能力：这是**签收动作**的行为，不是资产档案录入/编辑的行为；`asset` 主规格里「`location_id` 必须属于资产所属单位」的校验规则本次不改，新行为恰好是去满足它。

## Impact

**改动文件（唯一）**

- `backend/services/transfer_service.go`：`SignTransfer` 内，构造 `newAsset` 之前新增地点/部门的按名称解析；`newAsset` 构造补 `LocationID` / `DeptID` 两个字段，`Location` / `UseDept` 改为「命中取记录名、未命中取原文」。

**明确不改动**

- `backend/services/place_service.go`：不新增公共函数（只有一处调用方；且现有 `loadPlaceNameIndex` 绑 `database.DB`，无法在事务内复用，理由见 design D3）。
- `backend/services/asset_service.go`：`resolveAssetPlaceRefs` / `ImportAssets` 的既有实现与口径不动（只作为写法参照）。
- 前端（`frontend/**`、`mobile/**`、`miniapp/**`）：列表筛选、详情、导出均已就绪，本次不涉及。
- 数据模型（`backend/models/**`）、路由（`backend/router/**`）、权限码、`deps.yaml`：零改动。
- 不改接口契约：`POST /api/transfers/:id/sign` 入参出参不变。

**数据影响**

- 仅影响**变更上线之后**发生的签收；已签收的历史资产 `location_id` / `dept_id` 仍为 `NULL`，不在本次范围（回填需另行评估，见 design 开放问题 1）。
- 不写主数据表，无迁移、无种子数据变更。

**影响面**

- 调剂全链路（提交 → 确认 → 审批 → 签收 → 留痕）中只有签收一步的产物字段变化，其余节点零影响。
- 资产列表/导出的地点、部门筛选，对**新调入资产**由「查不到」变为「能查到」；对存量数据无影响。
