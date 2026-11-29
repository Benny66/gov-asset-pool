# role-onboarding Specification

## Purpose

TBD - created by archiving change add-onboarding-and-demo-data. Update Purpose after archive.

## Requirements

### Requirement: 角色识别规则（前端静态、确定性优先级）

前端 MUST 由 `frontend/src/config/guides.js` 导出的纯函数 `resolveRoleKey(userInfo, permissions)` 解析当前用户的角色键，且解析结果 MUST 是以下之一：`admin`、`asset_admin`、`transfer_auditor`、`applicant`、`viewer`。

匹配优先级 MUST 严格按下列顺序短路，不得并行判断、不得依赖角色名文案：

1. `userInfo.is_admin === true` → `admin`
2. `permissions` 含 `transfers:audit` → `transfer_auditor`
3. `permissions` 含 `pools:list` → `asset_admin`
4. `permissions` 含 `transfers:create` → `applicant`
5. 其余 → `viewer`（只读巡检兜底，MUST 有内容，MUST NOT 出现空白引导）

识别 MUST NOT 依赖后端新增接口，MUST NOT 依赖 `userInfo.roles`（`services.Login` 未预加载角色关联，`userInfo` 中无 `roles` 字段）；`permissions` MUST 取自 `appStore.permissions`（登录时由 `permissions` 接口返回并落地 `localStorage`）。

#### Scenario: 管理员识别为 admin

- **WHEN** 以 `admin` 登录（`userInfo.is_admin` 为 true）
- **THEN** `resolveRoleKey` 返回 `admin`
- **AND** 引导条与 `/guide` 展示管理员清单

#### Scenario: 审核员优先于资产管理员

- **WHEN** 某账号的 `permissions` 同时含 `transfers:audit` 与 `pools:audit`（`transfer_auditor` 角色的真实权限组合）
- **THEN** `resolveRoleKey` 返回 `transfer_auditor`，不返回 `asset_admin`

#### Scenario: 无匹配权限时落到只读兜底

- **WHEN** 某账号的 `permissions` 只有 `assets:view`、`reports:view` 等 `:view` 码（对应 `user` 角色）
- **THEN** `resolveRoleKey` 返回 `viewer`
- **AND** 引导条仍渲染 ≥2 条指引，不出现空引导

### Requirement: 四类角色的任务清单（四要素强制）

每类角色 MUST 定义 ≥3 步任务清单，且每一步 MUST 同时写全四个要素，缺一不可：

1. **在哪个页面**：可复制粘贴的路由路径（如 `/asset/list`）与页面标题（如「资产档案」）；
2. **点什么按钮**：页面上真实存在的按钮/页签/行内操作文案（如「新增资产」「标记闲置」「快速申请」「确认调出」「审批」「签收」），MUST NOT 使用「相应按钮」「按提示操作」等泛指；
3. **填什么/选什么**：必填字段名与示例值（如「名称」「类别」；「领用部门 = 综合科」）；
4. **完成后看到什么**：可被肉眼观察到的结果（弹窗标题、状态标签文案、列表新增一行、消息角标数字变化、提示文案）。

清单 MUST 以「先做什么 → 再做什么 → 做完能看到什么」的次序表达，MUST NOT 只列功能名（如「资产管理」）而不给操作次序。

清单中的示例账号（`applicant_demo` 等）以 `demo-seed-data` 的空库写入为前提；在已有业务数据、没有示例账号的环境中，同一份清单按「角色 → 权限码」等价适用（把示例账号替换为该角色的真实账号即可）。

四个角色各自的清单 MUST 为（内容以此为准，实施时写入 `config/guides.js`）：

| 角色 | 步骤 | 页面 | 按钮 | 填/选 | 结果 |
|---|---|---|---|---|---|
| `admin` | 1 | `/report` 资产看板 | 无（看「资产分布」图与「闲置资产清单」表），把「统计区间」选为本年 | 统计区间 | 图表与闲置清单显示示例数据（非 0），能看到 `DEMO1`/`DEMO2` 的资产 |
| `admin` | 2 | `/system/user` 用户管理 | 「新增用户」 | 用户名 `zhangsan`、姓名、单位 `市财政局（示例）`、角色勾选「资产管理员」 | 列表新增一行；该账号用 `123456` 可登录且只看到资产类菜单 |
| `admin` | 3 | `/system/role` 角色管理 | 行内「编辑」 | 勾选/取消一个权限码（如 `pools:audit`） | 该角色账号重新登录后侧边栏对应菜单出现或消失 |
| `admin` | 4 | `/guide` 新手引导 | 「示例账号」表中的复制按钮 | 无 | 拿到 4 个演示账号与密码，可发给同事分角色体验 |
| `asset_admin` | 1 | `/asset/list` 资产档案 | 「新增资产」 | 名称 `办公笔记本`、类别「电子设备」；编号留空（自动生成） | 保存后弹出二维码弹窗，编号形如 `DEMO1-electronic-202611-0014` |
| `asset_admin` | 2 | `/asset/list` 资产档案 | 行内「标记闲置」 | 确认弹窗点「确定」 | 该行状态列变为「闲置」；只有闲置资产才能上架 |
| `asset_admin` | 3 | `/pools/listings` 上架管理 | 「上架资产」 | 选上一步的闲置资产、成色「良好」、上架说明 `可正常使用` | 「本单位上架单」页签出现一条状态为「待审核」的记录 |
| `asset_admin` | 4 | `/transfer/workbench` 待办工作台 | 卡片上「确认调出」 | 备注（可空） | 该卡片从「待我处理」消失，`/notice` 新增一条「待审批」消息 |
| `asset_admin` | 5 | `/transfer/workbench` 待办工作台 | 卡片上「签收」 | 签收照片（可选，最多 1 张） | 调入单位 `/asset/list` 新增一条「闲置」资产，原单状态变「已签收」 |
| `transfer_auditor` | 1 | `/pools/listings` 上架管理 | 切「待审核」页签，行内「通过」 | 审核备注（可空） | 该资产出现在 `/pools` 共享池卡片中，可被其他单位申请 |
| `transfer_auditor` | 2 | `/pools/listings` 上架管理 | 切「待审核」页签，行内「驳回」 | 审核备注 `成色描述不清` | 该条状态变「已驳回」，共享池中不出现该资产 |
| `transfer_auditor` | 3 | `/transfer/workbench` 待办工作台 | 卡片上「审批」→ 弹窗点「通过」（或点「驳回」→ 驳回模板 + 补充说明） | 驳回模板 `用途说明不充分` | 卡片从「待我处理」移入「已完成」/「已驳回」，申请人 `/notice` 收到结果消息 |
| `transfer_auditor` | 4 | `/report` 资产看板 | 「导出调剂记录」 | 统计区间 | 浏览器下载 CSV，文件名含 `YYYY-MM-DD` 形式日期 |
| `applicant` | 1 | `/pools` 共享池 | 卡片上「快速申请」 | 领用部门 `综合科`、用途（点「常用用途」快捷标签填入 `新入职员工办公使用`）、交付方式「自取」 | 提示「调剂申请已提交，单号 DEMO-TR-…」，`/transfer` 出现状态为「待调出确认」的单据 |
| `applicant` | 2 | `/transfer` 调剂单 | 左列切「待签收」，行内「详情」 | 无 | 详情抽屉/弹窗显示流转时间线（提交 → 调出确认 → 审批通过），能看懂当前卡在谁那里 |
| `applicant` | 3 | `/notice` 站内消息 | 顶部「全部标记已读」 | 无 | 未读角标清零，列表状态列全部变「已读」 |
| `viewer` | 1 | `/report` 资产看板 | 无（看图表） | 统计区间 | 能看到示例数据分布，确认自己有只读权限 |
| `viewer` | 2 | `/guide` 新手引导 | 「联系管理员开通权限」提示块 | 无 | 明白当前账号是只读角色，需管理员在 `/system/user` 分配角色 |
| `viewer` | 3 | `/transfer` 调剂单 | 行内「详情」 | 无 | 详情弹窗显示一张单据的全貌（资产、调出 → 调入、用途、当前状态），能看懂别人正在办什么 |

#### Scenario: 管理员清单可执行

- **WHEN** 以 `admin` 登录并打开 `/guide`
- **THEN** 清单包含 ≥3 步，第 1 步同时含页面路径 `/report`、页面标题、可见结果描述（示例数据非 0）
- **AND** 清单中出现「新增用户」「编辑」两个真实按钮文案，且出现 `/system/user`、`/system/role` 两个真实路径

#### Scenario: 资产管理员清单可执行

- **WHEN** 以 `asset_admin_demo`（资产管理员）登录并打开 `/guide`
- **THEN** 清单包含 ≥3 步，且至少一步同时写明按钮「新增资产」、填写内容「名称 + 类别」、结果「弹出二维码弹窗」
- **AND** 至少一步写明「标记闲置」与其结果「状态列变为闲置」

#### Scenario: 审核员清单可执行

- **WHEN** 以 `transfer_auditor_demo`（调剂审核员）登录并打开 `/guide`
- **THEN** 清单包含 ≥3 步，且至少一步写明「待审核」页签 +「通过」/「驳回」与其结果
- **AND** 至少一步写明工作台「审批」+ 驳回模板的下拉选择与结果

#### Scenario: 经办人清单可执行

- **WHEN** 以 `applicant_demo`（经办人）登录并打开 `/guide`
- **THEN** 清单包含 ≥3 步，且至少一步写明「快速申请」+ 领用部门/用途的填法与提交后的单号提示
- **AND** 清单不含「签收」类要求经办人操作的步骤（该角色无 `transfers:sign`，按钮不会出现）

### Requirement: 独立「新手引导」页

前端 MUST 提供独立页面 `/guide`（组件 `frontend/src/views/guide/index.vue`，路由名 `GuideHome`），不使用弹窗承载完整引导。

页面 MUST 包含四块内容，顺序固定：

1. **角色任务卡**（首屏第一块，本期新增形态）：3 张卡片，每张卡 = 目标标题（≤14 字）+ 一句原因（≤24 字）+ 一个「去做」按钮（跳转到对应页面），数据取自 `ROLE_TASKS[roleKey]`；MUST NOT 用四要素标签拼装卡片文案，MUST NOT 显示路由路径文本；
2. **我的完整清单**（折叠保留）：按 `resolveRoleKey` 结果渲染角色名与 ≥3 步四要素清单（`page`/`action`/`input`/`result`），默认折叠、可展开；该清单的 `page` 字段 MAY 同时显示路径与页面名（原始数据展示），但任务卡与引导条 MUST NOT 显示路径；
3. **业务全流程步骤条**：`资产入库 → 标记闲置 → 上架申请 → 上架审核 → 共享池申请 → 调出确认 → 调剂审批 → 签收`，8 步顺序 MUST 与既有状态机一致，不得改写状态机；
4. **示例账号表**：用户名 / 密码 / 角色 / 所属单位 四列，`admin` 一行密码显示 `admin123`，其余显示 `123456`，并 MUST 带「演示账号，请勿用于生产环境」提示。

页面 MUST 只读渲染，MUST NOT 调用任何新增后端接口（数据全部来自静态配置）。

#### Scenario: 引导页按角色渲染且任务卡可跳转

- **WHEN** 以 `applicant_demo` 登录并访问 `/guide`
- **THEN** 页面显示「经办人」角色名与 3 张经办人任务卡，不显示「调剂审核员」的任务卡与清单；示例账号表可见，`applicant_demo` 行密码显示 `123456`
- **AND** 改用 `asset_admin_demo` 访问时，首屏第一块为 3 张任务卡（分别对应资产档案、上架管理、待办工作台），点击第一张卡的「去做」按钮跳转到 `/asset/list` 且页面标题变为「资产档案」

#### Scenario: 流程步骤条顺序正确

- **WHEN** 任意角色访问 `/guide`
- **THEN** 流程步骤条依次显示「资产入库、标记闲置、上架申请、上架审核、共享池申请、调出确认、调剂审批、签收」8 个节点
- **AND** 页面同时出现「演示账号，请勿用于生产环境」提示

### Requirement: 登录后第一个引导入口

每个角色登录后的落地页顶部 MUST 提供引导入口（即「第一个引导入口」），且 MUST 提供「查看完整指引」链接跳到 `/guide`。侧边栏 MUST 提供常驻入口「新手入门 → 新手引导」（详见 `menu-and-dict` 与 `menu-navigation`）。引导 MUST NOT 采用登录后自动弹出的模态框。

- 落地页入口的**初始形态** MUST 遵循 `guide-entry` 的显示时机：该角色从未标记过任何步骤、或该页处于空状态时，以展开的单步聚焦态出现；有数据且已有完成记录时，收敛为一行「查看引导」入口，不主动展开。
- 「查看完整指引」链接 MUST 始终可达（展开态与收起态都要能进入 `/guide`），MUST NOT 依赖先展开引导条。
- 落地页由既有 `resolveLanding()` 决定，本期 MUST NOT 改动：`admin` / `asset_admin` / `transfer_auditor` 落 `/report`，`applicant` 落 `/asset/list`（其无 `reports:view`）。

#### Scenario: 经办人登录后第一屏就有入口

- **WHEN** 以 `applicant_demo` 首次登录（落地 `/asset/list`，本地无任何 `guide:done:` 记录）
- **THEN** 页面顶部可见展开的引导条，含经办人第一步指引、`k/N` 进度与「查看完整指引」链接
- **AND** 点击「查看完整指引」跳转到 `/guide`

#### Scenario: 老用户落地页只留一行入口

- **WHEN** 以曾在任意页面标记过步骤完成的 `asset_admin_demo` 登录（落地 `/report`，页面有数据）
- **THEN** 落地页顶部引导条为收起态，只有一行「查看引导」入口，不展开步骤
- **AND** 点击「查看引导」可展开，且落地页仍为 `/report`（未被引导入口改变）

#### Scenario: 侧边栏常驻入口可达

- **WHEN** 任意四类角色登录后展开侧边栏「新手入门」分组
- **THEN** 组内仅有「新手引导」一项，点击进入 `/guide`
- **AND** 该菜单项不因角色不同而消失（四类角色均持有 `notices:view`）
