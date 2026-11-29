# 任务清单：示例数据、角色引导与新手不迷路

> 任务按「文件优先」分组：每组一个主文件，组内按依赖顺序编号，每组可作为一次独立实现批次（均 ≤12 条）。
> 合计 **30 条**（L 档上限 30）。示例数据清单、引导文案、字典项以 `design.md` D5 / D9 / D12 为准，实施时照抄，不要自行发挥。

## 1. 示例数据种子 — `backend/internal/demoseed/`（新建包，入口 `seed.go`）

- [x] 1.1 实现 `Seed()` 总入口（`package demoseed`，**先门禁后写入**）：① 解析 `GOV_ASSET_POOL_DEMO_SEED`，`off`/`false`/`0`（忽略大小写）时记日志并 `return`；② 门禁判定——依次 `Count` `assets`、`pool_listings`、`transfers`，任一 `> 0` 即记「已有业务数据，跳过示例数据」并 `return`（整批短路，不写一行）；③ 三表皆空才按依赖顺序调用 1.2～1.5 并打出「示例数据写入完成」。任一条 `Create` 失败只记日志、不返回错误、不 panic。验收：空库启动后三表各为 15 / 6 / 4 且 `orgs` 有 `DEMO1`/`DEMO2`；手工插入 1 条真实资产后重启，日志为「已有业务数据，跳过示例数据」且 `orgs` 无 `DEMO*`、`users` 无 `*_demo`；`GOV_ASSET_POOL_DEMO_SEED=off` 启动空库后三表仍为空但 5 个角色与 42 个权限码齐全。
- [x] 1.2 实现 `seedDemoOrgs()` 与 `seedDemoUsers()`：按 `design.md` D5 写入 `DEMO1`/`DEMO2` 与 4 个账号（`bcrypt.GenerateFromPassword("123456")`，`OrgID` 取示例单位真实 ID，`Status:1`），并按 D5 表格绑定 `user_roles`。按 D2 做行级防御：`orgs.code` / `users.username` 已存在时**复用既有行、不写字段**（仅补角色绑定），`(user_id, role_id)` 已存在即 `continue`；**不得出现任何 Update/Save 调用**。验收：空库启动后 4 个账号均可用 `123456` 登录；`user_roles` 中 `applicant_demo` 绑定 `applicant` 角色；清空 `assets`/`pool_listings`/`transfers` 后重启（门禁放行）不产生重复 `DEMO1` 单位与重复账号。
- [x] 1.3 实现 `seedDemoAssets()`：按 D5 的 15 条资产表逐条写入（含第 14 条 `办公椅`：DEMO1 / `furniture` / `idle`，供 L5 `approved` 上架；第 15 条 `扫描仪`：DEMO1 / `office_equipment` / `transferring`，供 L6/T4 `pending_from` 演示；`#3 实木办公桌` 为 `idle`，供 L1 `pending` 上架；`#5 阅览室书架` 保持 `in_use`）；`AssetNo` 调 `services.GenerateAssetNo(orgID, categoryCode)` 生成（失败仅记日志并跳过该条），`QRToken` 写死 `demoseed01`…`demoseed15`，`Status`/`CategoryCode` 照表；行级防御键 `(org_id, name)`，未命中再查 `qr_token` 兜底。验收：空库启动后示例资产 15 条、`COUNT(DISTINCT category_code)=5`、`COUNT(DISTINCT status)=5`、状态分布为 `in_use`×6 / `idle`×4 / `transferring`×3 / `transferred_out`×1 / `scrapped`×1、类别分布为 `electronic`×4 / `furniture`×4 / `office_equipment`×4 / `other`×2 / `vehicle`×1；每条 `asset_no` 匹配 `^DEMO[12]-[a-z_]+-[0-9]{6}-[0-9]{4}$`；有真实资产的库启动后不新增任何示例资产。
- [x] 1.4 实现 `seedDemoListings()`、`seedDemoTransfers()`、`seedDemoFlows()`：按 D5 写入 L1～L6、T1～T4、10 条流转节点，并补 1 个盘点任务（`2026 年第四季度资产盘点`，DEMO1，`ongoing`，`total_count=5`、`checked_count=0`、5 条 `pending` 盘点项）（**L5 为 `approved` 且 `audited_by`/`audited_at` 非空，是共享池唯一可申请卡片（资产 `办公椅`）；L1 为 `pending`（资产 `实木办公桌`）承载「待审核」演示；L6 为 `locked` + T4 `pending_from`（资产 `扫描仪`）承载「确认调出」演示**），严格遵守 D4 的状态自洽表与两条唯一索引约束（`pending/approved/locked` 行 `active_asset_id` 非 NULL、`closed` 行 NULL；`active_lock` 仅进行中单据有值，终态 NULL；`public_token` 仅 `approved`/`signed` 有值）。T3 需先建 `#13` 新资产（`status=idle`、`source_asset_id=#8`、`origin_asset_no=#8 的 asset_no`）再回写 `new_asset_id`。验收：`GET /api/pools/items` 返回 `total ≥ 1`，且该卡片所属单位不是 `applicant_demo` 所在单位（`DEMO2`），否则「不能申请本单位资产」会让经办人无法提交；`pool_listings` 中 `status=approved` 的行 ≥1 条且 `active_asset_id` 非 NULL、`demoseed14` 未被 T4/L6 占用；`transfers` 含 1 条 `pending_from`（T4，`active_lock` 非空、`from_confirm_at` 为 NULL）；`transfer_flows` 合计 10 条；`inventory_tasks` 1 条 `ongoing`（`total_count=5`、`checked_count=0`）且明细 5 条；`DEMO-TR-0001` 的 `status=pending_audit`、资产 `transferring`、上架单 `locked`；`DEMO-TR-0002` 的 `status=approved` 且 `audit_at`/`public_token` 非空；`DEMO-TR-0003` 的 `status=signed`、`active_lock IS NULL`、新资产存在；启动日志无 `UNIQUE constraint` 报错。
- [x] 1.5 实现 `seedDemoNotices()`：按 D5 消息表写入 4 条，`Category` 用 `noticecat.ByType(type)` 求值而非硬编码；判重键 `(user_id, type, related_type, related_id)`。验收：`notices` 中示例行 4 条且 `category` 去重含 `todo`/`sign`/`result`，无空 `category`；`related_id` 均指向存在的示例调剂单。

## 2. 字典补充与调用接线 — `backend/database/database.go`（2.2 落在 `backend/main.go` 一行）

- [x] 2.1 在 `syncDictData()` 的 `seeds` 切片末尾追加 3 个字典类型与条目（`org_type`、`delivery_method`、`transfer_purpose`），label/value/sort 严格照 `design.md` D12。验收：`GET /api/dict/code/org_type` 返回 2 项、`/api/dict/code/delivery_method` 2 项、`/api/dict/code/transfer_purpose` 4 项（HTTP 200 + 业务码 200）；把 `delivery_method` 的 `delivery` 的 label 改成「送货上门」后重启不被覆盖、不新增重复项。
- [x] 2.2 在 `backend/main.go` 的 `database.Init()` 之后增加一行 `demoseed.Seed()` 接线（`database.go` 只承担 2.1 的字典补充，**不得**在 `database` 包内 import `services`，否则 import cycle 编译失败）。验收：`go build ./...` 通过；启动日志顺序为「权限 → 字典 → 编码规则 → 业务角色 → 角色权限 → 示例数据写入完成」；`make test` 中权限码注册类护栏仍通过（权限码总数 42 未变）；空库启动后 `main` 日志出现示例数据写入完成。

## 3. 引导数据 — `frontend/src/config/guides.js`（新增）

- [x] 3.1 导出 `resolveRoleKey(userInfo, permissions)`（优先级：`is_admin` → `transfers:audit` → `pools:list` → `transfers:create` → `viewer`）与 `ROLE_GUIDES`（5 个角色键的 `label` + ≥3 步四要素清单，内容照 `specs/role-onboarding` 的角色清单表逐字落地）。四要素字段名固定 `page`（路径 + 页面标题）/`action`（按钮文案）/`input`（填什么选什么）/`result`（完成后看到什么）。验收：`node -e` 或控制台调用 `resolveRoleKey({is_admin:true},[])` 返回 `admin`、`resolveRoleKey({},['assets:view'])` 返回 `viewer`；每个角色的 `steps.length >= 3` 且四字段均非空字符串。
- [x] 3.2 导出 `PAGE_GUIDES`：键为路由 `name`（`ReportDashboard`、`AssetList`、`AssetInventory`、`PoolBrowse`、`PoolListing`、`TransferWorkbench`、`TransferList`、`NoticeCenter`），值为 ≥2 条指引，内容照 `design.md` D9 表格逐字落地；每条可带 `need` 权限码用于过滤（如 `pools:list`、`assets:create`、`transfers:audit`、`transfers:confirm`、`transfers:sign`）。验收：8 个键齐全且每条指引四字段非空；`need` 取值全部是已注册的既有权限码（不得出现新造权限码）；文件内不出现形如 `'a:b'` 的非权限码字面量。
- [x] 3.3 导出 `EMPTY_GUIDES`（**7 条**空状态：`AssetList`、`AssetInventory`、`PoolBrowse`、`PoolListing`、`TransferWorkbench`、`TransferList`、`NoticeCenter`，含 `hint`/`actionText`/`to`/`need`；`TransferList` 取 `hint`「还没有调剂单。去共享池挑一件闲置资产，提交申请后这里就会出现记录。」/ `actionText`「去共享池」/ `to` `/pools` / `need` `pools:view`）与 `DEMO_ACCOUNTS`（`admin` 密码 `admin123` + 4 个示例账号密码 `123456`，含角色名与单位名）。验收：`EMPTY_GUIDES` **键数 7** 且 `asset/inventory/pool/transfer/notice` 五类页面全覆盖（`/transfer` 已含）；`DEMO_ACCOUNTS` 与 `design.md` D5 账号表一致。（补 `TransferList` 后需回到该任务复核一次实现）

## 4. 页内引导条 — `frontend/src/components/GuideBar.vue`（新增）

- [x] 4.1 组件骨架：`<script setup>` 内用 `useRoleKey()`（内部调 `resolveRoleKey(appStore.userInfo, appStore.permissions)`）与 `useRoute().name` 从 `PAGE_GUIDES` 取内容；按 `need` 用 `appStore.hasPermission` 过滤；过滤后为空或路由无配置时 `v-if` 不渲染任何 DOM（不留空壳）。验收：`/system/user` 等无配置页不出现引导条；`applicant_demo` 在 `/pools/listings` 看不到含 `pools:create`/`audit` 的步骤。
- [x] 4.2 收起/展开与记忆：收起后仅剩一行「显示引导」入口；状态写 `localStorage` 键 `guide:collapsed:<roleKey>:<routeName>`（值 `'1'`），读写用 `try/catch` 包裹，抛错时退化为始终展开。验收：`/report` 收起后刷新仍收起、切到 `/asset/list` 仍展开；清空 `localStorage` 或换角色登录后重新展开。
- [x] 4.3 步骤渲染与出口：每条步骤按「① 在 `/path` 页面 → 点「按钮」→ 填 `X` → 看到 `Y`」结构渲染（用 `el-tag` 区分四要素），末尾提供「查看完整指引」`router-link` 到 `/guide`。验收：8 个页面的按钮文案均与页面源码同名；点击「查看完整指引」落在 `/guide`；引导条内无任何写接口调用（`grep -c 'api/' GuideBar.vue` 为 0 或仅 import 无调用）。

## 5. 挂载引导条 — `frontend/src/components/PageShell.vue`

- [x] 5.1 在 `<h2 class="page-shell__title">` 之后、`<slot />` 之前插入 `<GuideBar />`，`script setup` 引入组件；**不改**面包屑、标题与样式段。验收：8 个业务页均出现引导条；`/public/**`、`/print/**` 等非 `PageShell` 页面不受影响；`make lint` 通过。

## 6. 新手引导页 — `frontend/src/views/guide/index.vue`（新增）

- [x] 6.1 页面骨架（`PageShell title="新手引导"`）+ 第一块「我的任务清单」：按 `useRoleKey()` 渲染角色名与 `ROLE_GUIDES[roleKey].steps`（每步四要素分行展示）；`viewer` 角色追加「联系管理员在 `/system/user` 分配角色」提示块。验收：`applicant_demo` 登录只见经办人清单，不出现审核员步骤；`admin` 见 4 步。
- [x] 6.2 第二块「业务全流程」`el-steps`（8 步，顺序：资产入库→标记闲置→上架申请→上架审核→共享池申请→调出确认→调剂审批→签收）+ 第三块「示例账号表」（4 列，`admin` 行 `admin123`；**每行带「复制」按钮**，点击把「用户名 密码」写入剪贴板并提示「已复制」，供 `role-onboarding` 里 admin 第 4 步引用）+ 顶部 `el-alert` 文案「演示账号，请勿用于生产环境」。验收：步骤条 8 节点顺序正确；账号表 5 行；每行「复制」按钮可点且剪贴板写入「用户名 密码」；页面不发任何接口请求（网络面板无新请求）。

## 7. 菜单入口 — `frontend/src/router/index.js`

- [x] 7.1 在「消息中心」分组之后、「系统管理」分组之前插入「新手入门」分组：`path: 'guide'`、`meta: { title: '新手入门', icon: 'Compass' }`、`children` 仅 1 个叶子（`path: ''`、`name: 'GuideHome'`、`component: () => import('@/views/guide/index.vue')`、`meta: { title: '新手引导', icon: 'Reading', permission: 'notices:view' }`）；**不改** `resolveLanding()` 与既有 6 组的次序。验收：`make lint` 的 `menu-group` 规则通过；侧边栏顺序为 统计报表→资产管理→公物仓→调剂管理→消息中心→新手入门→系统管理；`admin` 仍落 `/report`、`applicant_demo` 仍落 `/asset/list`；`make test` 的 `Test_FrontendPermissionCodesRegisteredInBackend` 通过（未引入新权限码）。

## 8. 空状态组件 — `frontend/src/components/GuideEmpty.vue`（新增）

- [x] 8.1 新建组件：props `hint`（文案）、`actionText`（按钮文案，可空）、`to`（跳转路由，可空）、`need`（权限码，可空）、`emit('action')`（页内弹窗场景）；无 `actionText` 只显示文案；`need` 不满足时隐藏按钮。基于 `el-empty` 包一层，保持既有视觉。验收：在 `/pools` 传入 `to="/pools/listings"` 时按钮可跳转；不传 `actionText` 时不出现按钮；`need` 不满足时按钮隐藏。

## 9. 资产档案空状态 — `frontend/src/views/asset/list/index.vue`

- [x] 9.1 给资产表格增加 `#empty` 插槽渲染 `<GuideEmpty :hint="..." action-text="新增第一条资产" @action="openCreate" />`（文案取 `EMPTY_GUIDES.AssetList`），替换 Element Plus 默认「暂无数据」；详情抽屉内既有 `el-empty` 不改。**按钮文案 MUST 是「新增第一条资产」而非「新增资产」**：工具栏已有同名按钮，同名会让 Playwright 严格模式命中 2 个元素、`make e2e` 红。验收：资产清空后显示「先新增一条资产…」+「新增第一条资产」按钮，点击打开新增弹窗；`make e2e` 的资产新建用例仍绿。

## 10. 资产盘点空状态 — `frontend/src/views/asset/inventory/index.vue`

- [x] 10.1 给任务表格增加 `#empty` 插槽渲染 `<GuideEmpty ... action-text="新建第一个盘点任务" @action="openCreate" />`，替换默认「暂无数据」（工具栏已有「新建盘点任务」，空态文案 MUST 与之区分）；详情抽屉内既有 `el-empty` 不改。验收：无数据时显示引导文案与「新建第一个盘点任务」按钮，点击打开新建任务弹窗。

## 11. 共享池 — `frontend/src/views/pool/browse/index.vue`

- [x] 11.1 卡片区空态替换为 `<GuideEmpty ... action-text="去上架管理" to="/pools/listings" need="pools:list" />`；无 `pools:list` 权限时只显示文案。验收：`applicant_demo` 看到文案但无按钮；`asset_admin_demo` 看到按钮且可跳到 `/pools/listings`。
- [x] 11.2 快速申请弹窗：交付方式单选项改为读 `delivery_method` 字典（失败回退原两项）；「用途」输入框上方新增「常用用途」`el-tag` 组（读 `transfer_purpose` 字典），点击把 `label` 填入 `purpose`，输入框仍可手改、必填校验不变。验收：字典正常时标签来自字典；停用字典后单选仍显示「自取/配送」且无空白；点标签后 `purpose` 被填入且可继续编辑。

## 12. 上架管理空状态 — `frontend/src/views/pool/listing/index.vue`

- [x] 12.1 给表格增加 `#empty` 插槽渲染 `<GuideEmpty ... action-text="上架第一个资产" @action="openCreate" need="pools:list" />`，两个页签共用（工具栏已有「上架资产」，空态文案 MUST 与之不同名，否则 Playwright 严格模式命中 2 个元素）。验收：无上架单时显示引导与「上架第一个资产」按钮；审核员（无 `pools:list`）看不到上架按钮。

## 13. 待办工作台空状态 — `frontend/src/views/transfer/workbench/index.vue`

- [x] 13.1 空态改为**整页一条**：计算 4 个分组的待办 total，全为 0 时在分组区之上渲染 `<GuideEmpty ... action-text="去共享池" to="/pools" />`；部分分组为空时保留各分组原有的 `<el-empty description="暂无待办" />`（**MUST NOT** 逐组替换，否则同一条引导重复 4 次）。保留分组徽标与卡片逻辑。验收：四个分组全空时页面只出现 1 条引导文案 +「去共享池」按钮且可跳 `/pools`；仅部分分组为空时该分组仍显示「暂无待办」；有数据时行为不变。

## 14. 调剂单页 — `frontend/src/views/transfer/index.vue`

- [x] 14.1 给表格增加 `#empty` 插槽渲染 `<GuideEmpty ... />`（`TransferList` 文案），详情抽屉内既有 `el-empty` 不改。验收：清空条件后无数据时出现引导文案，不出现「暂无数据」原样文案。
- [x] 14.2 `DELIVERY_LABELS` 改为「优先读 `delivery_method` 字典，失败/为空回退原常量」的 computed 映射，展示处改用它。验收：字典正常时详情显示字典 `label`；停用字典后仍显示「自取/配送」。

## 15. 站内消息空状态 — `frontend/src/views/notice/index.vue`

- [x] 15.1 给表格增加 `#empty` 插槽渲染 `<GuideEmpty ... />`（`NoticeCenter` 文案，无按钮），替换默认「暂无数据」。验收：无消息时显示「有审批、签收进展时会在这里提醒你」，不显示按钮。

## 16. 单位管理字典消费 — `frontend/src/views/system/org/index.vue`

- [x] 16.1 把 `TYPE_LABELS` 与两处硬编码 `el-option`（`region`/`unit`）改为读 `org_type` 字典渲染，字典为空或接口失败时回退原常量。验收：字典正常时下拉来自字典；停用 `org_type` 后仍显示「单位」「区/镇」，表格类型列无 `undefined`、无空白。

## 17. 验证与文档

- [x] 17.1 后端与前端命令验证：`make test`（权限码注册、`Test_LayoutMustNotHardcodeMenu`、依赖护栏全绿）、`make smoke`（接口链路）、`make lint`（含 `menu-group`）；并核对 `git diff --stat frontend/src/layout/Layout.vue` 为空。**`deps.yaml` 判据改为「本期未新增/修改任何条目」**：本期唯一可能引入依赖的地方是 Playwright，且口径已定为「不进 `deps.yaml`」，故实操判据为 `git diff deps.yaml | grep -i playwright` 无输出（或 `git log --oneline -1 -- deps.yaml` 与本期变更无关）；`deps.yaml` 中既有的 `qrcode` 两行属一期未提交的历史登记，**不计入本期，MUST NOT 据此判红**。验收：三条命令退出码 0、输出无 FAIL；`Layout.vue` 的 `git diff --stat` 为空；`git diff deps.yaml | grep -i playwright` 无输出。
- [x] 17.2 门禁与引导手工核对：① 删除库文件启动一次 → 记录 `orgs/users/assets/pool_listings/transfers/transfer_flows/notices/inventory_tasks/inventory_items` 行数（实测应为 3/5/15/6/4/10/4/1/5）；再次启动 → 行数不变且日志为「已有业务数据，跳过示例数据」；② 在只有 1 条真实资产的库上启动 → 无 `DEMO*` 单位、无 `*_demo` 账号、资产数不变；③ 以 `GOV_ASSET_POOL_DEMO_SEED=off` 启动空库 → 三张业务表为空但角色/权限/字典齐全；④ 用 4 个示例账号分别登录，逐页核对 `design.md` D9 的按钮文案与页面实际按钮一致、四要素齐全，并核对 `/guide` 各角色清单与账号表。验收：四项均通过并把结论写入变更完成说明（含各表行数、日志原文、4 个账号落地页路径）。
