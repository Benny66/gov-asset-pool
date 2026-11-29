# guide-hierarchy Specification

## Purpose

TBD - created by archiving change improve-guide-hierarchy. Update Purpose after archive.

## Requirements

### Requirement: 引导条四层信息层级

页内引导条 MUST 按下列四层呈现信息，四层 MUST 同时存在且不得合并、不得增加第五层：

| 层 | 内容 | 句式 | 字数上限 |
|---|---|---|---|
| L1 | 目标标题 | `下一步：<动词短语>`（**必须**以「下一步：」开头） | ≤14 字 |
| L2 | 一句原因（为什么值得做） | 陈述句，说清收益或后果 | ≤24 字 |
| L3 | 当前一步动作 | 动词开头的祈使句 | ≤18 字 |
| L4 | 单一行动 | 恰好 1 个主按钮 | 按钮文案 ≤10 字 |

- L1 MUST 描述「本页紧接着要做的那件事」，MUST NOT 使用「<角色名> · <页面名>这一页这样做」这类只说明页面身份、不说明行动目标的句式。
- L2 MUST 说明「为什么现在做这一步」（收益或后果），MUST NOT 复述 L1 或列举操作步骤。
- L3 MUST 以动词开头（如「点」「选」「填」「切」「导」），MUST 是单句，MUST NOT 用「页面」「按钮」「填写」「结果」这四个词作为标签前缀。
- 四层文字 MUST 来自 `frontend/src/config/guides.js` 的静态配置（`PAGE_GUIDES[routeName]` 的 `title` / `reason`，以及每个步骤的 `title` / `doText`），组件内 MUST NOT 硬编码任何引导文案。
- 计数口径（供断言使用）：去掉所有空白字符后按 Unicode 字符计数，中文与全角标点各计 1 个字符，`el-icon` 等图形元素不计入。

#### Scenario: 八个页面的 L1 标题句式与字数

- **WHEN** 以 `admin` 依次进入资产看板、资产档案、资产盘点、共享池、上架管理、待办工作台、调剂单、站内消息 8 个页面
- **THEN** 每个页面引导条的 L1 文本均以「下一步：」开头，且去掉「下一步：」前缀后为动词短语
- **AND** 每页 L1 全文（含「下一步：」四字与冒号）字符数 ≤14

#### Scenario: L2 与单步文案的句式与字数

- **WHEN** 检查 8 个页面引导条的 L2 文本与每一个步骤文案（L3）
- **THEN** 每页 L2 字符数 ≤24，且为陈述句（不以「点」「选」「填」等动词开头的祈使句）
- **AND** 每条步骤文案字符数 ≤18、首字为动词（点 / 选 / 填 / 切 / 导 / 在 / 按 / 逐 之一），且没有一条以「页面」「按钮」「填写」「结果」开头

### Requirement: 单步聚焦与查看全部

引导条 MUST 默认处于单步聚焦态：只渲染当前一步，MUST NOT 一次性渲染全部步骤。

- **当前步定义**：权限过滤后，按配置顺序第一个未被标记完成的步骤；当前步 MUST 用该页步骤列表中的序号参与进度计算。
- **进度 MUST 渲染为 `k/N`**：`N` = 该页权限过滤后的步骤总数，`k` = 当前步在过滤后列表中的 1-based 序号（例：第 2 步未完成时显示 `2/3`）。
- 单步聚焦态 MUST 提供「查看全部」按钮；点击后 MUST 展开显示该页全部（权限过滤后）步骤，展开态每步仍为「序号 + 一句话 + 完成勾」的精简形态，MUST NOT 恢复四要素标签、MUST NOT 显示 URL 文本、MUST NOT 出现箭头分隔符。
- 展开态 MUST 可再次折叠回单步聚焦态。
- 全部步骤已完成时 MUST NOT 渲染步骤列表与进度（转为完成态，见 `guide-action` 能力域）。

#### Scenario: 默认只显示当前一步，点查看全部才列出全部

- **WHEN** 以 `asset_admin_demo` 进入资产档案页（引导未标记任何步骤）
- **THEN** 引导条只渲染 1 条步骤文案（第 1 步），显示进度文本 `1/4`，并出现「查看全部」按钮，此时不渲染第 2～4 步的文案
- **AND** 点击「查看全部」后显示该页全部 4 条步骤（每步仍是精简形态：序号 + 一句话），且展开态 DOM 中仍不出现四要素标签、不出现 URL 文本、不出现箭头分隔符

#### Scenario: 进度随当前步前移

- **WHEN** 在资产档案页把第 1 步标记为已完成
- **THEN** 单步聚焦态自动前移到第 2 步，进度文本变为 `2/4`
- **AND** 折叠回单步聚焦态后仍只显示 1 条步骤文案

### Requirement: 引导条禁用元素

引导条 MUST NOT 出现下列三类元素（这是四期被用户明确指出的问题，属硬约束）：

1. **URL 路径文本**：MUST NOT 渲染 `/asset/list`、`/pools` 这类以 `/` 开头的路由路径字符串（路由只能出现在 `router.push` 的目标里，不能出现在可见文本里）；页面一律用中文菜单名表述；
2. **四要素标签**：MUST NOT 用 `el-tag`（或任何标签样式元素）承载「页面」「按钮」「填写」「结果」这四个词；
3. **箭头分隔符**：MUST NOT 在步骤文案或多步之间渲染 `→`、`->`、`⇒` 这类文本箭头作为要素分隔符；主按钮若需方向提示，MUST 用 `el-icon`（`ArrowRight` 等图形）而非箭头字符。

同时 MUST 保留四要素数据：`page`/`action`/`input`/`result` 字段 MUST 继续存在于 `PAGE_GUIDES` 与 `ROLE_GUIDES`（供 `/guide` 折叠清单使用），只是不在引导条里以标签形式呈现。

#### Scenario: 引导条 DOM 里没有路径、标签与箭头

- **WHEN** 以 `admin` 进入资产档案页并读取引导条的 `textContent`
- **THEN** 文本中不含 `/asset`、`/pools`、`/transfer` 这类以 `/` 开头的路径片段
- **AND** 文本中不含「→」字符，引导条内 `el-tag` 元素数量为 0，且不出现「页面」「按钮」「填写」「结果」这四个词

#### Scenario: 四要素数据仍在配置里

- **WHEN** 检查 `frontend/src/config/guides.js` 的 `PAGE_GUIDES`
- **THEN** 8 个路由键下的每条步骤仍含非空的 `page`、`action`、`input`、`result` 四个字段
- **AND** 每条步骤同时含非空的 `title` 与 `doText` 字段（新增字段，缺任一条即视为配置不完整）

### Requirement: 文案字数的自动化断言

字数与禁用元素的约束 MUST 由可执行的自动化断言保护，MUST NOT 只写在文档里靠人工核对。

- MUST 提供零依赖纯函数模块 `frontend/src/utils/guide-budget.js`，至少导出：`charCount(text)`（去空白按 Unicode 计数）、`LIMITS`（`{ title: 14, reason: 24, step: 18, focused: 60, action: 10 }`）、`checkGuideBudget(PAGE_GUIDES, ROLE_TASKS)`（返回违规项数组，无违规返回空数组）、`checkGuideHygiene(PAGE_GUIDES, ROLE_TASKS)`（检查禁用词「页面/按钮/填写/结果」与箭头字符、路径样式文本）。
- **单步聚焦态字数上限**：`charCount(L1) + charCount(L2) + charCount(当前步 L3) + charCount(主按钮文案) + charCount(进度文本)` MUST ≤60。
- 断言 MUST 覆盖 8 个页面的全部步骤与 `/guide` 页 5 个角色的 3 张任务卡，MUST 在违规时给出「哪个页面 / 哪个步骤 / 实际字数」的定位信息。
- 断言 MUST 可在项目既有命令下执行：写在 `frontend/e2e/guide-hierarchy.spec.js` 中，由 `make e2e`（`npx playwright test`）运行；MUST NOT 为此引入新的测试框架或第三方依赖（`deps.yaml` 不得新增条目）。

#### Scenario: 断言命令可执行且能拦住超字数

- **WHEN** 执行 `cd frontend && npx playwright test e2e/guide-hierarchy.spec.js`
- **THEN** 字数与禁用元素断言全部通过、退出码 0；断言文件直接 `import` 自 `src/config/guides.js` 与 `src/utils/guide-budget.js`，这两组断言不需要浏览器即可运行
- **AND** 人为把某页 L1 改成 15 个字符（或把某步 `title` 改成 19 个字符）后重跑，`checkGuideBudget` 返回含该页定位信息的违规项、用例失败并输出实际字数与实际文本；恢复原文案后重新通过

#### Scenario: 单步聚焦态合计字数不超限

- **WHEN** 对 8 个页面逐个计算「L1 + L2 + 当前步 L3 + 主按钮文案 + 进度文本」的去空白字符数
- **THEN** 每个页面的合计值 ≤60

<!-- 说明：`ROLE_TASKS` 的 5 角色 × 3 卡（title / reason / doText / to）内容表在 design.md D6，实施照抄。 -->
