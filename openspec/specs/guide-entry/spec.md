# guide-entry Specification

## Purpose

TBD - created by archiving change improve-guide-hierarchy. Update Purpose after archive.

## Requirements

### Requirement: 引导条的显示时机

引导条 MUST 按「新手才展开、老用户不打扰」的规则决定初始形态，判定 MUST 按下列顺序短路执行（先命中先生效）：

1. 该路由无引导配置，或权限过滤后步骤数为 0 → **整条不渲染**（不留空壳）；
2. 该页全部（权限过滤后）步骤已完成 → 渲染**完成提示行**（「本页引导已完成」）；
3. `localStorage` 的 `guide:collapsed:<roleKey>:<routeName>` 值为 `'1'` → **收起态**（只留一行「查看引导」入口）；
4. 该键值为 `'0'` → **展开态**（单步聚焦）；
5. 该键不存在 → 若「该页当前处于空状态」**或**「该角色在本地从未标记过任何步骤」→ 展开态；否则 → 收起态。

- **「该页当前处于空状态」** MUST 以该页是否渲染空状态指引组件（`GuideEmpty`）为准：`GuideEmpty` 挂载时上报「本页无数据」、卸载时撤销上报，引导条读该信号；MUST NOT 由引导条自己去请求接口或判断列表长度。
- **「从未标记过任何步骤」** MUST 判定为该角色下不存在任何 `guide:done:<roleKey>:` 前缀的键；`localStorage` 不可读时 MUST 视为「从未标记」（宁可多显示引导）。
- 判定 MUST NOT 依赖角色名文案、MUST NOT 依赖后端返回的引导配置，MUST NOT 新增任何接口调用。

#### Scenario: 空状态页面展开引导

- **WHEN** 以 `asset_admin_demo` 进入资产档案页且该页处于空状态（表格内渲染空状态指引，例如该单位尚无资产或筛选后无结果）
- **THEN** 引导条为展开态，显示单步聚焦的第 1 步与 `1/4` 进度
- **AND** 同一页面下方同时可见空状态指引文案与「新增第一条资产」按钮

#### Scenario: 新手展开、老用户收起

- **WHEN** 以 `admin` 首次进入资产看板（页面有数据，`localStorage` 中不存在任何 `guide:done:admin:` 记录）
- **THEN** 引导条为展开态，显示单步聚焦态（1 条步骤 + `1/3` 进度），不因页面有数据而直接收起
- **AND** 当该账号在任意页面标记过步骤完成、再次进入资产看板（有数据、非空状态）时，引导条默认收起，只显示一行「查看引导」入口；但进入「空状态」的页面时仍为展开态（空状态优先于「有完成记录」）

### Requirement: 查看引导入口与手动优先

收起态 MUST 提供「查看引导」入口，用户的显式操作 MUST 优先于默认判定。

- 收起态 MUST 只渲染一行入口（图标 + 「查看引导」文字链接），MUST NOT 渲染步骤文案、进度、主按钮；
- 点击「查看引导」MUST 展开为单步聚焦态，并把 `guide:collapsed:<roleKey>:<routeName>` 写为 `'0'`（表示「用户手动展开」）；
- 展开态 MUST 提供「收起」，点击后把同一键写为 `'1'`；
- 键值 `'0'` 与 `'1'` MUST 覆盖默认判定（即用户手动展开过的页面，即使「有数据且有完成记录」也不再自动收起）；
- 键 MUST 沿用四期形式 `guide:collapsed:<roleKey>:<routeName>`（按角色 + 页面隔离），源码中 MUST 用模板字符串拼接，MUST NOT 出现被引号包裹的键字面量；
- `localStorage` 读写 MUST 用 `try/catch` 包裹，失败时 MUST 退化为「不记忆、按默认判定」，MUST NOT 白屏。

#### Scenario: 点查看引导即展开并记住

- **WHEN** 在收起态点击「查看引导」
- **THEN** 引导条展开为单步聚焦态，`guide:collapsed:admin:ReportDashboard` 值为 `'0'`
- **AND** 刷新后仍为展开态（不被「有数据且有完成记录」的默认规则再次收起）；另在展开态点「收起」后刷新仍为收起态（键值 `'1'`），切到其他页面时该键不生效

### Requirement: `/guide` 页角色任务卡

`/guide` 页（路由名 `GuideHome`）的第一块内容 MUST 为**当前角色的 3 张任务卡**，代替四期的「步骤罗列」。

- 卡片数据 MUST 来自 `frontend/src/config/guides.js` 导出的 `ROLE_TASKS[roleKey]`，`roleKey` MUST 复用 `resolveRoleKey` 的解析结果（与引导条同源，MUST NOT 另写一份角色判断）。
- 每个角色 MUST 恰好 3 张卡（5 个角色共 15 张），每张卡 MUST 含四个字段：`title`（目标标题，≤14 字）、`reason`（一句原因，≤24 字）、`doText`（按钮文案，形如「去<中文菜单名>」）、`to`（目标路由）。
- 卡片 MUST 以卡片式布局并列展示（`el-card` 或同构容器），MUST NOT 用表格或纯文字列表呈现。
- 每张卡 MUST 有且只有 1 个「去做」按钮（文案取 `doText`），点击 MUST 跳转到 `to` 对应页面；跳转 MUST 走 `vue-router`。
- 卡片 MUST NOT 显示路由路径文本（用中文菜单名代替），MUST NOT 显示 `page`/`action`/`input`/`result` 四要素标签。
- 四期已有的「四要素完整清单」MUST 保留在任务卡下方，默认折叠，供需要细节的用户展开查看（MUST NOT 删除该数据）。

#### Scenario: 经办人看到 3 张任务卡且跳转正确

- **WHEN** 以 `applicant_demo` 登录并进入 `/guide`
- **THEN** 页面首屏显示 3 张任务卡，标题分别为「申请一件闲置资产」「跟踪申请进度」「清掉未读消息」
- **AND** 三张卡的「去做」按钮依次跳转到 `/pools`、`/transfer`、`/notice`

#### Scenario: 任务卡字数与内容合规

- **WHEN** 检查 5 个角色共 15 张任务卡的 `title` 与 `reason`
- **THEN** 每张卡 `title` ≤14 字、`reason` ≤24 字、`doText` ≤10 字
- **AND** 卡片文本中不出现以 `/` 开头的路径片段、不出现「页面」「按钮」「填写」「结果」四个词

#### Scenario: 完整清单折叠保留

- **WHEN** 以 `admin` 进入 `/guide`
- **THEN** 任务卡下方的「完整清单」默认折叠，展开后可见管理员 4 步的四要素详情
- **AND** 业务全流程 8 步步骤条与示例账号表仍在页面上

### Requirement: 页面名称的中文术语口径

引导条与 `/guide` 页的任务卡在指代页面时 MUST 使用中文菜单名，MUST NOT 使用路由路径或英文路由名。

- 中文菜单名 MUST 与 `frontend/src/router/index.js` 中对应路由的 `meta.title` 逐字一致；完整术语表以 `design.md` 的术语表为唯一真相。
- 引导条 L1/L2/L3 与任务卡文本中出现页面时 MUST 用术语表中的名称（如「上架管理」而非 `/pools/listings`、「资产档案」而非 `/asset/list`）。
- 引导条与任务卡内 MUST NOT 出现 `assets`、`pools`、`transfers` 这类英文资源名或 `AssetList` 这类路由名。
- **范围豁免（唯一一处）**：`/guide` 页的「四要素完整清单」是给需要细节的用户看的原始数据，其 `page` 字段 MAY 同时显示路径与页面名（沿用四期渲染）；该豁免 MUST NOT 扩展到引导条与任务卡。

#### Scenario: 术语与菜单标题一致

- **WHEN** 检查 8 个页面引导条与 `/guide` 任务卡中出现的中文页面名
- **THEN** 每个名称都能在术语表中找到，且与 `meta.title` 完全相同（如「待办工作台」「调剂单」「站内消息」）
- **AND** 引导条与任务卡文本中不出现 `/asset`、`/pools`、`/transfer` 等路径片段与 `AssetList`、`PoolBrowse` 等路由名（`/guide` 折叠清单的 `page` 字段除外）
