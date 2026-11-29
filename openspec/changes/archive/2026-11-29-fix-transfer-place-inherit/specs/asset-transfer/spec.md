# asset-transfer Delta

## ADDED Requirements

### Requirement: 签收新建资产的地点与部门按名称继承

`SignTransfer` 为调入单位新建资产时，MUST 解析并写入 `location_id` / `dept_id`，规则如下。

**匹配来源与范围**：以原资产的 `location`（存放地点文本）与 `use_dept`（使用部门文本）为关键字，分别到 `storage_locations` 与 `departments` 中查找。关键字 MUST 先做 `TRIM`（去掉首尾空白）；查询条件 MUST 为「`org_id` 等于调剂单调入方单位（`to_org_id`）**且** `name` 等于 `TRIM` 后的文本」，即**匹配范围 MUST 限定在调入方单位内**，MUST NOT 跨单位查找、MUST NOT 用原资产的归属单位作为匹配范围。若同一单位内存在多条同名记录（应被 `(org_id, name)` 唯一键排除，属异常数据），MUST 取 `id` 最小的一条。

**命中时**：新资产的 `location_id` / `dept_id` MUST 写入命中记录的 `id`；对应快照字段 `location` / `use_dept` MUST 写入**命中记录的 `name`**，即 MUST 以记录名称为准，MUST NOT 沿用原资产文本（与七期「保存时快照以主数据记录名为准」同口径）。

**未命中时**：原文本经 `TRIM` 后为空，或该单位下不存在同名记录，则 `location_id` / `dept_id` MUST 保持 `NULL`，`location` / `use_dept` MUST 原样复制原资产文本（保持既有行为：不改写、不清空、不 `TRIM` 后回写），且签收 MUST 照常成功。

**禁止项**：

- MUST NOT 复制原资产的 `location_id` / `dept_id` 到新资产（原记录属调出方单位，构成跨单位引用，违反 `asset` 能力「`location_id` / `dept_id` 的 `org_id` 必须等于资产 `org_id`」的约束）。
- MUST NOT 因未命中而在 `storage_locations` / `departments` 中创建记录，也 MUST NOT 修改现有记录（与七期导入「按名称匹配、不创建」同口径）。
- MUST NOT 校验命中记录的 `status`：命中 `status=0`（停用）的记录同样 MUST 写入其 `id`（与 `resolveAssetPlaceRefs` 刻意不校验停用、允许资产沿用停用记录的既有口径一致）。

**不引入新错误**：匹配失败 MUST NOT 使签收返回错误。本行为不新增 HTTP 状态码，也不新增业务码，且 MUST NOT 改动任何既有提示文案；签收的既有响应与错误口径 MUST 保持不变——非调入单位签收返回 `HTTP 403`；重复或并发签收返回业务码 `400`（HTTP 状态码仍为 200，提示文案沿用既有实现）。

**与签收主流程的关系**：地点/部门解析 MUST 在签收的同一个数据库事务内、创建新资产之前完成；其成功与否 MUST NOT 影响签收其余步骤。签收成功时调剂单 MUST 仍为 `status=signed` 且 `sign_by` / `sign_at` 非空、`new_asset_id` MUST 指向新资产、`active_lock` MUST 为 `NULL`、上架单 MUST 为 `closed`；原资产 MUST 仍为 `transferred_out` 且 `org_id` 保持调出单位，新资产 MUST `org_id = to_org_id`、`status=in_use`、`source_asset_id` 指向原资产；双方台账各有一条记录（不得重复创建）。

#### Scenario: 调入方单位存在同名地点时挂接该记录

- **WHEN** 调剂单 `to_org_id` 为 B 单位，原资产 `location` 为「三楼301」，B 单位的 `storage_locations` 中存在 `name="三楼301"` 的记录（`id=9`）
- **THEN** 签收返回 HTTP 200 且响应体 `code=200`；新建资产 `location_id=9`、`location="三楼301"`，且库中该资产可按 `location_id=9` 被资产列表筛选命中

#### Scenario: 调入方单位无同名地点时只保留文本

- **WHEN** 调剂单 `to_org_id` 为 B 单位，原资产 `location` 为「临时仓库」，B 单位的 `storage_locations` 中不存在名称为「临时仓库」的记录
- **THEN** 签收返回 `code=200`；新建资产 `location_id` 为 `NULL`、`location="临时仓库"`，`storage_locations` 表行数不变，该资产在按地点筛选时不被命中但关键字可检索到

#### Scenario: 原资产地点与部门文本为空

- **WHEN** 原资产 `location` 与 `use_dept` 均为空字符串，调入方单位下无对应空名记录
- **THEN** 签收返回 `code=200` 且不报错；新建资产 `location_id` 与 `dept_id` 均为 `NULL`、`location` 与 `use_dept` 均为空字符串，不创建任何空名记录

#### Scenario: 跨单位同名地点不会误挂调出方记录

- **WHEN** 调出方 A 单位有 `storage_locations` 记录「三楼301」（`id=5`），调入方 B 单位也有同名记录「三楼301」（`id=9`），原资产 `org_id` 为 A、`location="三楼301"`
- **THEN** 签收后新建资产 `org_id` 为 B、`location_id=9`（B 单位记录），MUST NOT 为 `5`；`location` 为「三楼301」

#### Scenario: 命中停用记录照常挂接

- **WHEN** 调入方 B 单位存在名称为「三楼301」的记录但 `status=0`（已停用），原资产 `location="三楼301"`
- **THEN** 签收返回 `code=200`；新建资产 `location_id` 指向该停用记录、`location="三楼301"`，签收不因记录停用而失败，也不因此把 `location_id` 置空

#### Scenario: 使用部门按同一规则解析

- **WHEN** 原资产 `use_dept="综合科"`，调入方 B 单位存在 `departments` 记录 `name="综合科"`（`id=3`）；同一单据中原资产 `location` 为「临时仓库」而 B 单位无此地点
- **THEN** 新建资产 `dept_id=3`、`use_dept="综合科"`，同时 `location_id` 为 `NULL`、`location="临时仓库"`；两个字段各自独立匹配、互不影响

#### Scenario: 文本首尾空白不影响匹配

- **WHEN** 原资产 `location` 为「" 三楼301 "」（首尾含空格），调入方 B 单位存在 `name="三楼301"` 的记录（`id=9`）
- **THEN** 匹配成功，新建资产 `location_id=9` 且 `location="三楼301"`（取记录名，去掉了首尾空白）

#### Scenario: 签收主流程不受影响

- **WHEN** 调入方单位持有 `transfers:sign` 的账号对 `approved` 单据签收，且地点与部门均未命中同名记录
- **THEN** 返回 `code=200`；调剂单 `status=signed`、`sign_by` / `sign_at` 非空、`new_asset_id` 指向新资产、`active_lock` 为 `NULL`；上架单 `status=closed`；原资产 `status=transferred_out` 且 `org_id` 仍为调出单位；新资产 `org_id` 为调入单位、`status=in_use`、`source_asset_id` 等于原资产 ID、`asset_no` 为 `{原编号}-T{transfer_id}`、`qr_token` 非空且不等于原资产 `qr_token`；双方台账各有且仅有一条对应记录
