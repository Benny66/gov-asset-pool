## ADDED Requirements

### Requirement: 八页逐页引导条

系统 MUST 在下列 8 个页面的内容区顶部提供页内引导条，且每页 MUST ≥2 条指引：

| 路由 | 页面标题 | 组件 |
|---|---|---|
| `/report` | 资产看板 | `views/report/dashboard/index.vue` |
| `/asset/list` | 资产档案 | `views/asset/list/index.vue` |
| `/asset/inventory` | 资产盘点 | `views/asset/inventory/index.vue` |
| `/pools` | 共享池 | `views/pool/browse/index.vue` |
| `/pools/listings` | 上架管理 | `views/pool/listing/index.vue` |
| `/transfer/workbench` | 待办工作台 | `views/transfer/workbench/index.vue` |
| `/transfer` | 调剂单 | `views/transfer/index.vue` |
| `/notice` | 站内消息 | `views/notice/index.vue` |

每条指引 MUST 写全四要素：**在哪个页面（路径 + 页面标题）→ 点什么按钮（页面上真实存在的按钮/页签/行内操作文案）→ 填什么/选什么（字段名 + 示例值）→ 完成后看到什么（可见结果）**。

- 引导条 MUST 由 `frontend/src/components/PageShell.vue` 统一挂载一次（8 个页面均已使用 `PageShell`），按当前路由名从 `frontend/src/config/guides.js` 取内容；MUST NOT 逐页复制粘贴同一段模板。
- 引导条内容 MUST 按权限码过滤：用户不具备某步骤所需权限码时 MUST NOT 显示该步骤（例如经办人看不到「上架资产」步骤），过滤 MUST 复用 `appStore.hasPermission`。
- 权限过滤后 MUST 保证每页至少剩 1 条：每页 MUST 至少有一条指引只依赖只读权限（`assets:view` / `pools:view` / `transfers:view` / `reports:view`），例如 `/transfer/workbench` 除「确认调出」「审批」「签收」外 MUST 另有一条行内「详情」指引（`need: 'transfers:view'`），否则经办人与只读角色在该页过滤后剩 0 条、整条引导条不渲染。
- 引导内容 MUST 与页面真实文案一致；按钮文案 MUST 能在对应页面源码中找到同名字面量（如「新增资产」「标记闲置」「上架资产」「快速申请」「确认调出」「审批」「签收」「全部标记已读」「新建盘点任务」「导出调剂记录」）。
- 引导条 MUST 为**只读提示**：MUST NOT 触发任何接口写操作，MUST NOT 改变页面查询条件或数据。

#### Scenario: 八个页面都有引导条

- **WHEN** 以 `admin` 依次访问上表 8 个路由
- **THEN** 每个页面内容区顶部均出现引导条，且每页可见指引条数 ≥2
- **AND** 每页引导条首条指引含页面路径与页面标题两个要素

#### Scenario: 指引四要素齐全且按钮文案真实存在

- **WHEN** 检查 `/asset/list` 与 `/pools` 两页的引导条文本
- **THEN** `/asset/list` 的指引同时出现「新增资产」按钮文案、填写项「名称」与「类别」、结果描述「弹出二维码弹窗」
- **AND** `/pools` 的指引同时出现「快速申请」按钮文案、填写项「领用部门」与「用途」、结果描述「单号」

#### Scenario: 工作台对经办人仍有指引

- **WHEN** 以 `applicant_demo`（仅持有 `transfers:view`）进入 `/transfer/workbench`
- **THEN** 引导条仍渲染，且可见指引中至少有 1 条是行内「详情」（其余需 `transfers:confirm`/`audit`/`sign` 的步骤被隐藏）
- **AND** 引导条不为空、不出现空白占位

### Requirement: 引导条可收起并记忆

引导条 MUST 可收起/展开，收起状态 MUST 持久化到 `localStorage`，键 MUST 形如 `guide:collapsed:<roleKey>:<routeName>`，取值 `'1'` 表示已收起（键不存在或其它值表示展开）。

- 收起 MUST 只影响引导条自身，MUST NOT 影响页面其他区域；
- 收起状态 MUST 按「角色 + 页面」隔离：同一角色同一页面记住收起，同一角色其他页面仍展开；换角色/换账号登录后 MUST 重新展开一次（避免上一个账号收起后新用户看不到引导）；
- `localStorage` 读写 MUST 用 `try/catch` 包裹（无痕模式下 `localStorage` 会抛错），失败时 MUST 退化为「不记忆、始终展开」，MUST NOT 白屏。

#### Scenario: 收起后刷新仍收起

- **WHEN** 以 `admin` 在 `/report` 点击引导条「收起」，然后刷新页面
- **THEN** `/report` 的引导条默认处于收起态（仅显示一行「显示引导」入口）
- **AND** 切到 `/asset/list` 时该页引导条仍为展开态

#### Scenario: 换角色登录后重新展开

- **WHEN** `admin` 在 `/report` 收起引导条后退出，改用 `applicant_demo` 登录
- **THEN** `applicant_demo` 的落地页 `/asset/list` 引导条为展开态（`localStorage` 中不存在 `guide:collapsed:applicant:AssetList`）

### Requirement: 空状态指引

列表类页面在数据为空时 MUST 显示「下一步做什么 + 可直接点击的按钮」，MUST NOT 只显示「暂无数据」。

必须覆盖的空状态（≥7 处）：`/asset/list`（无资产）、`/asset/inventory`（无盘点任务）、`/pools`（共享池为空）、`/pools/listings`（无上架单）、`/transfer/workbench`（无待办）、`/transfer`（无调剂单）、`/notice`（无消息）。

- 空状态指引 MUST 由 `frontend/src/components/GuideEmpty.vue` 提供（props：`hint` 文案、`actionText` 按钮文案、`to` 目标路由、`need` 所需权限码）；列表页 MUST 通过 `el-table` 的 `#empty` 插槽渲染该组件；`/pools` 直接替换其既有 `el-empty`；`/transfer/workbench` 因有 4 个分组，MUST 只在**四个分组 total 全为 0** 时整页渲染**一条**引导（MUST NOT 逐组替换导致同一条引导重复 4 次），部分分组为空时 MUST 保留该分组原有的「暂无待办」提示，MUST NOT 只保留 Element Plus 默认的「暂无数据」；
- 「按钮」MUST 指向当前用户有权限的下一步动作：无权限时 MUST 隐藏按钮只留文案（避免点了跳转前端 `/403` 路由页）；
- 文案 MUST 与角色引导一致，例如资产档案空态为「先新增一条资产，或让管理员导入台账」。
- 空态按钮文案 MUST 在本页内唯一（MUST NOT 与工具栏同名按钮完全一致），否则同名按钮会让浏览器自动化（Playwright 严格模式）与读屏软件命中多个元素：`/asset/list` 用「新增第一条资产」（工具栏已占用「新增资产」），`/asset/inventory` 用「新建第一个盘点任务」（工具栏已占用「新建盘点任务」）；`/pools/listings` 用「上架第一个资产」（工具栏已占用「上架资产」）；`/pools` 的「去上架管理」本身与工具栏无同名冲突，但 MUST 保持现有文案。三处空态按钮 MUST 与工具栏按钮不同名，且每处 MUST 能在页面内唯一定位。

#### Scenario: 资产档案空态给出下一步

- **WHEN** 以 `asset_admin_demo` 登录，且 `DEMO1` 单位下无任何资产
- **THEN** `/asset/list` 表格区域显示「先新增一条资产…」提示与按钮「新增第一条资产」（与工具栏「新增资产」不同名，可被唯一定位）
- **AND** 点击按钮打开新增资产弹窗（无需用户自己找按钮）

#### Scenario: 工作台空态不误导

- **WHEN** 以 `applicant_demo` 访问 `/transfer/workbench`，且四个分组（待我处理 / 审核中 / 已完成 / 已驳回）的待办 total 全为 0
- **THEN** 页面只渲染**一条**空状态引导：「去共享池挑一件闲置资产发起申请」+ 按钮「去共享池」（不出现 4 份重复文案）
- **AND** 不显示需要 `transfers:audit` 才能用的按钮；若只有部分分组为空，则这些分组仍显示原有的「暂无待办」提示，不被引导替代

### Requirement: 引导与既有口径的边界

引导功能 MUST NOT 破坏三/二期已定口径：

- MUST NOT 修改 `frontend/src/layout/Layout.vue`（`docs/map.md` 明令禁止，`Test_LayoutMustNotHardcodeMenu` 会红）；
- MUST NOT 改动 `router/index.js` 的 `resolveLanding()` 遍历逻辑与登录落 `/report` 的结果；
- MUST NOT 新增第三方依赖；`deps.yaml` MUST NOT 出现本期新增或修改的条目（本期唯一可能引入依赖的地方是 Playwright，且口径已定为「不进 `deps.yaml`」）。判定方式：`git diff deps.yaml | grep -i playwright` 为空，或 `git log --oneline -1 -- deps.yaml` 与本期变更无关；`deps.yaml` 中既有的 `qrcode` 两行属一期未提交的历史登记，**不计入本期**，MUST NOT 据此判红；
- 引导数据 MUST 为前端静态配置，MUST NOT 新增后端接口或数据表。

#### Scenario: 护栏仍绿

- **WHEN** 执行 `make test` 与 `make lint`
- **THEN** `Test_LayoutMustNotHardcodeMenu`、权限码注册类护栏、`eslint-rules/menu-group.js` 全部通过
- **AND** `git diff --stat frontend/src/layout/Layout.vue` 为空
- **AND** `deps.yaml` 未出现本期新增或修改的条目：`git diff deps.yaml | grep -i playwright` 无输出（既有 `qrcode` 两行属一期历史登记，不计入本期）
