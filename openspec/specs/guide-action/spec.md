# guide-action Specification

## Purpose

TBD - created by archiving change improve-guide-hierarchy. Update Purpose after archive.

## Requirements

### Requirement: 跨页步骤渲染为可点跳转

当某步骤的定位在另一个页面时，配置 MUST 用 `to` 字段声明目标路由，引导条 MUST 把该字段渲染成可点击的主按钮，MUST NOT 把路由路径作为文本展示。

- 主按钮文案 MUST 为「去<中文菜单名>」（如「去上架管理」），MUST 使用该页面在 `router/index.js` 的 `meta.title`；MUST NOT 出现 `/asset/list` 这类路径文本。
- 点击主按钮 MUST 通过 `vue-router` 的 `router.push(to)` 跳转（不整页刷新），跳转后目标页 `location.pathname` MUST 等于 `to`。
- 主按钮方向装饰 MUST 用 `el-icon`（`ArrowRight`），MUST NOT 在按钮文案里写 `→` 字符（与 `guide-hierarchy` 的「不出现箭头字符」断言保持一致）。
- 跨页步骤的「标记已完成」MUST 以次级文字链接形式提供（与主按钮并列但视觉次要），保证用户既能跳转、也能就地确认完成。

#### Scenario: 跨页步骤可点并跳转成功

- **WHEN** 在资产档案页把引导条切到「查看全部」并点击第 4 步「去上架管理」按钮
- **THEN** 浏览器路由跳转到 `/pools/listings`，页面标题变为「上架管理」
- **AND** 跳转过程中不出现整页刷新，且引导条内始终没有出现 `/pools/listings` 这样的路径文本

#### Scenario: 本页与跨页步骤的按钮形态区分

- **WHEN** 以 `asset_admin_demo` 查看资产档案页引导条
- **THEN** 第 1～3 步（本页执行）的主按钮为「标记已完成」，不提供跳转
- **AND** 第 4 步（跨页执行）的主按钮为「去上架管理」并带右向图标，另有「标记已完成」文字链接

### Requirement: 本页步骤用【】标注页面按钮且不做自动点击

本页步骤中需要用户点击页面已有按钮时，步骤文案 MUST 用 `【】` 包裹该按钮的真实文案（例：`点【新增资产】只填名称类别`），MUST NOT 使用「相应按钮」「按提示操作」等泛指表述。

- `【】` 内的文案 MUST 能在对应页面源码中找到同名字面量（如「新增资产」「标记闲置」「查询」「统计区间」「上架资产」「确认调出」「审批」「签收」「全部标记已读」「新建盘点任务」等），延续四期「按钮文案真实存在」的口径。
- MUST NOT 实现元素高亮、遮罩、聚焦框、自动点击或自动滚动定位；MUST NOT 引入 `driver.js` 等第三方引导库（`deps.yaml` 不得新增条目）。
- 用户点击引导条按钮 MUST NOT 触发页面业务动作（不弹窗、不提交、不改查询条件），引导条仍是只读提示。

#### Scenario: 本页步骤注明真实按钮名且不自动点击

- **WHEN** 以 `asset_admin_demo` 进入资产档案页，读取单步聚焦态第 1 步文案并停留观察
- **THEN** 文案形如「点【新增资产】只填名称类别」，`【】` 内为页面上真实存在的按钮文案，不出现「相应按钮」「按提示操作」这类泛指表述
- **AND** 新增资产弹窗不会被自动打开、表格数据与查询条件不变，DOM 中不出现引导遮罩层与元素高亮描边

### Requirement: 标记已完成与本地完成记录

引导条 MUST 提供「标记已完成」，把该步骤的完成状态写入 `localStorage`，并在刷新后保持。

- 存储键 MUST 形如 `guide:done:<roleKey>:<routeName>:<stepIndex>`，取值 `'1'` 表示已完成；`stepIndex` 为步骤在该页 `PAGE_GUIDES` 数组中的 0-based 下标（**不是**权限过滤后的序号）。
- 源码中该键 MUST 用模板字符串拼接（如 `` `${KEY_PREFIX}:done:${role}:${name}:${index}` ``），MUST NOT 出现被引号包裹的键字面量——前端 RBAC 护栏的正则 `['\"`](word:word)['\"`]` 会把 `'guide:done'` 当成权限码，导致 `make test` 红。
- `localStorage` 读写 MUST 用 `try/catch` 包裹；不可用（无痕模式、配额满）时 MUST 退化为「本次会话内可标记」，MUST NOT 抛错、MUST NOT 白屏。
- 完成记录 MUST 按「角色 + 页面 + 步骤下标」三者隔离：换角色、换页面 MUST NOT 继承彼此的完成态。
- 完成记录 MUST 由 `frontend/src/composables/useGuideProgress.js` 统一读写，`GuideBar.vue` 与 `/guide` 页 MUST NOT 各自直连 `localStorage`（避免两处键格式漂移）。

#### Scenario: 标记完成后刷新仍为已完成

- **WHEN** 在资产档案页引导条点击「标记已完成」，随后刷新页面
- **THEN** 该步骤仍显示为已完成（`localStorage` 中存在 `guide:done:asset_admin:AssetList:<stepIndex>` 且值为 `'1'`）
- **AND** 单步聚焦态已前移到下一个未完成步骤，进度随之更新

#### Scenario: 完成态按角色与页面隔离

- **WHEN** 以 `asset_admin_demo` 在资产档案页标记第 1 步完成后，退出改用 `applicant_demo` 登录并进入资产档案页
- **THEN** `applicant_demo` 的资产档案页引导条从第 1 步开始（`1/N`），不显示 `asset_admin` 的完成记录
- **AND** 在另一页面（如共享池）的引导条也不受资产档案页完成记录影响

### Requirement: 完成态呈现与全部完成收起

已完成的步骤与「全部完成」两种情况 MUST 有明确、可观察的呈现。

- **单步完成**：该步骤在「查看全部」列表中 MUST 打勾（`el-icon` 的 `CircleCheck`/`Select` 等）并置灰（`is-disabled` 或等价视觉），文案 MUST 保持可读（可加删除线但 MUST NOT 隐藏）。
- **全部完成**：该页所有（权限过滤后）步骤均已完成时，引导条 MUST 收起为一行完成提示，文案 MUST 为「本页引导已完成」，MUST NOT 再渲染步骤列表、进度与主按钮。
- 完成态 MUST NOT 影响页面其他区域，MUST NOT 触发任何接口请求。
- 用户 MUST 可以撤销：完成提示行提供「重新查看」文字链接，点击后清除本页完成记录并回到单步聚焦态（第 1 步）。

#### Scenario: 已完成步骤打勾置灰

- **WHEN** 在资产档案页标记第 1 步完成，然后点「查看全部」
- **THEN** 第 1 步显示勾选图标且呈置灰态，文案仍可读
- **AND** 第 2～4 步保持可点击的未完成态

#### Scenario: 全部完成后整条收起且可重新查看

- **WHEN** 在资产档案页依次把 4 步全部标记完成，随后刷新页面
- **THEN** 引导条只显示一行「本页引导已完成」，不再出现步骤文案、`k/N` 进度与主按钮，刷新后保持
- **AND** 点击该行的「重新查看」后本页 4 条完成记录被清除，引导条回到单步聚焦态并显示第 1 步与 `1/4`，页面其他区域与查询条件不变
