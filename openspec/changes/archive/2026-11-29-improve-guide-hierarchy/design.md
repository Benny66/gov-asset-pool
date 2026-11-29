## Context

`gov-asset-pool` 已完成四期。四期 `add-onboarding-and-demo-data` 交付了「示例数据 + 角色引导 + 逐页引导 + 字典与菜单入口」，其中引导相关实现现状（已逐文件读码确认）：

| 文件 | 现状要点 |
|---|---|
| `frontend/src/components/GuideBar.vue`（147 行） | 标题为 `{{ roleLabel }} · {{ pageTitle }}这一页这样做`（第 18 行）；`v-for` 一次性渲染全部 `visibleSteps`（第 22 行）；每条步骤由 4 个 `el-tag`（页面/按钮/填写/结果）+ 3 个 `→` + `<code>{{ step.page }}</code>` 拼成（第 25～35 行）；`localStorage` 只存 `guide:collapsed:<role>:<route>`；无进度、无完成态 |
| `frontend/src/config/guides.js` | `PAGE_GUIDES` 8 页 × 2～4 条，每条含 `page`/`action`/`input`/`result`（+ 可选 `need`）；`ROLE_GUIDES` 5 角色、`EMPTY_GUIDES` 7 键、`DEMO_ACCOUNTS` 5 行；纯数据 + 纯函数，零依赖（可被 Node 直接 import 断言） |
| `frontend/src/views/guide/index.vue` | 三段：角色四要素清单（`el-tag` 三行标签）+ `el-steps` 8 步流程 + 示例账号表（含「复制」） |
| `frontend/src/components/GuideEmpty.vue` | `el-empty` 包一层，props `hint`/`actionText`/`to`/`need`；被 7 个列表页通过 `el-table` 的 `#empty` 插槽渲染（`/transfer/workbench` 只在四分组全空时渲染一条） |
| `frontend/src/components/PageShell.vue` | `<h2>` 标题后、`<slot />` 前挂载 `<GuideBar />`，一处挂载覆盖 8 页；本期**不动** |
| `frontend/src/router/index.js` | 8 个业务页 + `GuideHome`；`meta.title` 即中文菜单名；`resolveLanding()` 本期**不动** |

必须遵守的既有护栏（写错就会红）：

- `frontend/src/layout/Layout.vue` 一行都不能改（`docs/map.md` 明令禁止，`Test_LayoutMustNotHardcodeMenu`）。
- 前端 RBAC 护栏 `backend/internal/guard/frontend_rbac_test.go` 用正则 `['\"`]([a-z_][a-z0-9_]*:[a-z_][a-z0-9_]*)['\"`]` 扫 `frontend/src` 下 `.vue`/`.js`，把**引号包裹的双词冒号字面量**当权限码校验 → 因此 `localStorage` 键必须用模板字符串拼接，源码里不能出现 `'guide:done'`、`"guide:collapsed"` 这类写法。
- 权限码总数 42，本期不新增（`Test_PermissionCodesRegisteredInBaseData`、`Test_FrontendPermissionCodesRegisteredInBackend`）。
- 不引第三方依赖：`deps.yaml` 不新增/修改条目（既有 `qrcode` 两行属一期历史登记，不计入本期）。
- 前端**没有**单测框架（`frontend/package.json` 只有 `dev/build/preview/lint`，devDependencies 无 vitest/jest），只有 Playwright（`@playwright/test` 1.63.0 + `playwright.config.js`）。因此字数断言只能落在 Playwright 里，**不能**为了断言引入新框架。

## Goals / Non-Goals

**Goals**

1. 引导条从「四要素标签拼装的说明书」变成「一次一步的执行提示」：L1 目标标题 → L2 一句原因 → L3 当前一步 → L4 单一行动按钮，默认只显示 1 步 + `k/N` 进度 + 「查看全部」。
2. 引导条内**不出现** URL 文本、不出现四要素标签、不出现箭头分隔符；页面一律用中文菜单名。
3. 跨页步骤可点跳转；本页步骤用 `【】` 标注页面真实按钮；用户可「标记已完成」，完成态持久化、可撤销，全部完成时整条收起为「本页引导已完成」。
4. `/guide` 页首屏变成 3 张角色任务卡（标题 + 原因 + 去做按钮），四要素清单折叠保留。
5. 引导条只在「该页空状态」或「用户从未标记过任何步骤」时展开；老用户只看到一行「查看引导」，不被噪音打扰。
6. 字数与禁用元素由**可执行断言**保护（`make e2e` 里跑），不靠人工核对。

**Non-Goals**

- 不做埋点（需后端接口与数据表，独立变更）；不做元素高亮/遮罩/Tour（不引入 driver.js 或任何等价库）；不做自动点击/自动滚动定位。
- 不改后端、不改 `guides.js` 的四要素字段（`page`/`action`/`input`/`result` 全部保留，只加字段）；不改空状态指引的文案与按钮口径（四期结论照旧）。
- 不改 `Layout.vue`、不改 `PageShell.vue`、不改 `router/index.js`、不改 `resolveLanding()`、不改登录落地结果、不改菜单结构与权限码。
- 不改移动端 `mobile/`、小程序 `miniapp/`；不新增 E2E 之外的测试框架。

## Decisions

### D1 四层信息模型：用「层级」换「标签」

**决定**：引导条固定四层，每层有明确的句式与字数上限：

| 层 | 内容 | 句式 | 上限 | 数据字段 |
|---|---|---|---|---|
| L1 | 目标标题 | `下一步：<动词短语>` | 14 字 | `PAGE_GUIDES[name].title` |
| L2 | 一句原因 | 陈述句（收益/后果） | 24 字 | `PAGE_GUIDES[name].reason` |
| L3 | 当前一步 | 动词开头祈使句 | 18 字 | `PAGE_GUIDES[name][i].title` |
| L4 | 单一行动 | 恰好 1 个主按钮 | 10 字 | `PAGE_GUIDES[name][i].doText` |

**为什么**：用户的批评是「缺少明确标题与层级」。层级的作用是让眼睛有落点——先看「要干什么」（L1），再看「值不值得」（L2），然后只读「这一句怎么做」（L3），最后点「一个按钮」（L4）。四期把四要素做成 4 个彩色 `el-tag`，等于把一句话切成 4 段并给每段加标签，读者要把「标签含义」也解析一遍，认知成本反而更高。

**否决的备选**：

- **保留四要素、只把标签换成小标题**（如「在哪做 / 点什么 / 填什么 / 会怎样」四行）：仍是 4 行文字，首屏字数不减，用户「文案过多」的批评未解决。
- **把四要素合并成一句自然语言**（如「在资产档案点新增资产，填名称和类别，保存后会弹二维码」）：即四期语义，但没有层级和字数约束，实测一条就 30+ 字；且无法突出「现在这一步」。
- **用 `el-collapse` 折叠四要素**：默认收起时用户仍不知道要做什么（缺 L1/L2/L3 的引导作用），展开后又是四段标签。

**为什么 L4 本页步骤的主按钮是「标记已完成」**：L4 要求「单一行动：一个可点按钮」。跨页步骤的单一行动自然是「去某页」；本页步骤的动作必须由用户自己在页面上点（我们不做自动点击），因此引导条能给的最有价值的单一行动就是「这一步我做完了」。页面上的真实按钮通过 L3 的 `【】` 标注传达。**否决**「本页步骤不放按钮」：L4 会空缺，且用户没有完成反馈的入口，`guide-action` 的完成态无从触发。

### D2 页面名称术语表（唯一真相）

引导文案**不许出现路由路径**，页面一律用下表中的中文菜单名，且必须与 `router/index.js` 的 `meta.title` 逐字一致：

| 中文菜单名 | 路由 | 路由名（`PAGE_GUIDES` 键） | 组件 |
|---|---|---|---|
| 资产看板 | `/report` | `ReportDashboard` | `views/report/dashboard/index.vue` |
| 资产档案 | `/asset/list` | `AssetList` | `views/asset/list/index.vue` |
| 资产盘点 | `/asset/inventory` | `AssetInventory` | `views/asset/inventory/index.vue` |
| 共享池 | `/pools` | `PoolBrowse` | `views/pool/browse/index.vue` |
| 上架管理 | `/pools/listings` | `PoolListing` | `views/pool/listing/index.vue` |
| 待办工作台 | `/transfer/workbench` | `TransferWorkbench` | `views/transfer/workbench/index.vue` |
| 调剂单 | `/transfer` | `TransferList` | `views/transfer/index.vue` |
| 站内消息 | `/notice` | `NoticeCenter` | `views/notice/index.vue` |
| 新手引导 | `/guide` | `GuideHome` | `views/guide/index.vue` |
| 用户管理 | `/system/user` | `SystemUser` | `views/system/user/index.vue` |
| 角色管理 | `/system/role` | `SystemRole` | `views/system/role/index.vue` |

约束：文案中 MUST NOT 出现 `assets`/`pools`/`transfers` 等英文资源名，MUST NOT 出现 `AssetList` 等路由名，MUST NOT 出现以 `/` 开头的路径片段。**唯一例外**：`/guide` 页的示例账号表与 `viewer` 提示块里既有的 `/system/user` 文案——它属于四期已固化的 `role-onboarding` 内容，本期不动（不动即不引入新的路径文本问题）。

### D3 数据结构扩展：只加字段，不删字段

`frontend/src/config/guides.js` 的改动（纯数据，保持零依赖）：

```js
// PAGE_GUIDES[name]：页面级
{ title: '下一步：登记一条闲置资产',   // L1，≤14
  reason: '先有闲置资产，才能上架让别人申请', // L2，≤24
  steps: [ /* 步骤，见下 */ ] }

// PAGE_GUIDES[name].steps[i]：步骤级（新增 title / doText / to）
{ page: '/asset/list 资产档案',        // 四期字段，保留（/guide 折叠清单用）
  action: '「新增资产」',               // 保留
  input: '只填名称 + 类别，编号留空',    // 保留
  result: '保存后弹出二维码弹窗',        // 保留
  title: '点【新增资产】只填名称类别',   // L3，≤18，动词开头
  doText: '标记已完成',                 // L4 主按钮文案，≤10
  to: '',                              // 跨页步骤填目标路由；本页留空字符串
  need: 'assets:create' }              // 四期字段，保留
```

```js
// ROLE_TASKS：本期新增（/guide 页 3 张任务卡的唯一数据源）
export const ROLE_TASKS = {
  admin: [
    { title: '看全局资产分布', reason: '先确认数据就绪，再对外报数', doText: '去资产看板', to: '/report' },
    // …每角色恰好 3 项
  ],
}
```

**为什么 `PAGE_GUIDES[name]` 从数组改成 `{ title, reason, steps }` 对象**：L1/L2 是**页面级**信息（一页一个目标），步骤是页面内的子项。四期把两者都塞在数组里，导致「这一页要干什么」只能由标题现拼。改结构会破坏外部读取方，因此**同步检查**：`PAGE_GUIDES` 只被 `GuideBar.vue` 与（本期的）`guide-budget.js`/e2e 读取——`views/guide/index.vue` 只读 `ROLE_GUIDES`/`DEMO_ACCOUNTS`，不读 `PAGE_GUIDES`。改动面因此可控（详见 tasks 的整改清单）。

**否决的备选**：

- **新增 `PAGE_TARGETS` 平行导出**（`{ ReportDashboard: { title, reason } }`），`PAGE_GUIDES` 保持数组：读一处要拼两个导出，容易漏；且「页面目标」与「页面步骤」分离后，删页面时容易只删一处。
- **把 `title`/`reason` 挂在数组的第 0 项上**：语义混乱，过滤与 `stepIndex` 计算会掺入非步骤项。

**关于「`done` 字段」的落地取舍**：口径清单提到新增 `title`/`reason`/`doText`/`to`/`done` 五个字段，前四个进 `guides.js`；**`done` 不进配置文件**，因为完成态是「用户 × 角色 × 页面 × 步骤」的本地运行时状态，写进静态配置文件会制造两份真相（配置文件被回滚/覆盖即丢失用户进度，且 `guides.js` 的定位是「静态内容源、零依赖、可被 Node 直接 import」，不能承载可变状态）。完成态的持久化位置唯一为 `localStorage`（见 D8），读取入口唯一为 `useGuideProgress`。**否决**「把 done 写进 `guides.js` 或 Pinia 内存态」：前者破坏静态性，后者刷新即丢，用户会认为「标记完成没生效」。

**`stepIndex` 口径**：完成记录的 `stepIndex` 是步骤在 **`PAGE_GUIDES[name].steps` 原始数组中的 0-based 下标**，不是权限过滤后的序号。理由：权限过滤结果会随角色变化（经办人在工作台过滤后只剩 1 条），若用过滤后序号，同一账号换角色/权限调整后完成记录会错位到别的步骤上。

### D4 八页引导内容（实施照抄，勿自行改写）

> 计数口径：去掉全部空白后按字符计（中文与全角标点各 1 个）。`doText` 为本页步骤时统一「标记已完成」；跨页步骤时「去<中文菜单名>」。

| 路由（路由名） | L1（≤14） | L2（≤24） |
|---|---|---|
| `/report`（`ReportDashboard`） | 下一步：看懂本期资产分布（12） | 先确认有数据，再决定导出哪份表（15） |
| `/asset/list`（`AssetList`） | 下一步：登记一条闲置资产（12） | 先有闲置资产，才能上架让别人申请（16） |
| `/asset/inventory`（`AssetInventory`） | 下一步：建一个盘点任务（11） | 逐条核台账，盈亏才看得见（12） |
| `/pools`（`PoolBrowse`） | 下一步：申请一件闲置资产（12） | 提交后调出方确认、审核员审批（14） |
| `/pools/listings`（`PoolListing`） | 下一步：把闲置资产上架（11） | 上架并通过审核，别人才能申请（14） |
| `/transfer/workbench`（`TransferWorkbench`） | 下一步：处理手上这张待办（12） | 调出方确认后，单子才流转到审核（15） |
| `/transfer`（`TransferList`） | 下一步：跟踪这张调剂单（11） | 看时间线就知道卡在谁那里（12） |
| `/notice`（`NoticeCenter`） | 下一步：清掉未读消息（10） | 审批和签收的进展都在这里提醒（14） |

步骤表（`title`＝L3，`doText`＝L4 主按钮，`to`＝跨页目标）：

| 路由 | # | `title`（≤18） | `doText` | `to` | `need`（沿用四期） | 来源 |
|---|---|---|---|---|---|---|
| `ReportDashboard` | 1 | 选【统计区间】为本年（10） | 标记已完成 | — | `reports:view` | 原第 1 条改写 |
| | 2 | 点【导出闲置清单】（9） | 标记已完成 | — | `reports:view` | 原第 2 条改写 |
| | 3 | 点【导出资产台账】（9） | 标记已完成 | — | `reports:view` | 原第 3 条改写 |
| `AssetList` | 1 | 点【新增资产】只填名称类别（13） | 标记已完成 | — | `assets:create` | 原第 1 条改写 |
| | 2 | 选一行点【标记闲置】（10） | 标记已完成 | — | `assets:edit` | 原第 2 条改写 |
| | 3 | 填编号或名称点【查询】（11） | 标记已完成 | — | `assets:view` | 原第 3 条改写 |
| | 4 | 去上架管理挂牌（7） | 去上架管理 | `/pools/listings` | `pools:list` | **新增跨页承接步** |
| `AssetInventory` | 1 | 点【新建盘点任务】填名称（12） | 标记已完成 | — | `inventories:create` | 原第 1 条改写 |
| | 2 | 逐条选盘点结果（7） | 标记已完成 | — | `inventories:view` | 原第 2 条改写 |
| | 3 | 点【结束盘点】定结果（10） | 标记已完成 | — | `inventories:edit` | 原第 3 条改写 |
| `PoolBrowse` | 1 | 点【快速申请】填领用部门（12） | 标记已完成 | — | `transfers:create` | 原第 1 条改写 |
| | 2 | 按类别成色筛选再申请（10） | 标记已完成 | — | `pools:view` | 原第 2 条改写 |
| `PoolListing` | 1 | 在资产档案标记闲置（8） | 去资产档案 | `/asset/list` | `assets:edit` | **新增前置步**（上架前提是闲置资产） |
| | 2 | 点【上架资产】选闲置资产（12） | 标记已完成 | — | `pools:list` | 原第 1 条改写 |
| | 3 | 在待审核页签点【通过】（11） | 标记已完成 | — | `pools:audit` | 原第 2 条改写 |
| `TransferWorkbench` | 1 | 点【确认调出】交下一环（11） | 标记已完成 | — | `transfers:confirm` | 原第 1 条改写 |
| | 2 | 点【审批】选通过或驳回（11） | 标记已完成 | — | `transfers:audit` | 原第 2 条改写 |
| | 3 | 点【签收】并传签收照片（11） | 标记已完成 | — | `transfers:sign` | 原第 3 条改写 |
| | 4 | 点【详情】看流转时间线（11） | 标记已完成 | — | `transfers:view` | 原第 4 条改写（权限兜底，勿删） |
| `TransferList` | 1 | 切待签收再点【确认签收】（12） | 标记已完成 | — | `transfers:sign` | 原第 1 条改写 |
| | 2 | 点【详情】看流转时间线（11） | 标记已完成 | — | `transfers:view` | 原第 2 条改写 |
| | 3 | 点【打印】出纸质调拨单（11） | 标记已完成 | — | `transfers:view` | 原第 3 条改写 |
| `NoticeCenter` | 1 | 在待办通知点【标记已读】（12） | 标记已完成 | — | `notices:view` | 原第 1 条改写 |
| | 2 | 点【全部标记已读】（9） | 标记已完成 | — | `notices:view` | 原第 2 条改写 |
| | 3 | 去待办工作台处理审批（10） | 去待办工作台 | `/transfer/workbench` | `transfers:view` | **新增跨页承接步** |

单步聚焦态合计字数（L1 + L2 + 第 1 步 L3 + `doText` + 进度文本 `1/N`）逐个核算，全部 ≤60：

| 路由 | 计算 | 合计 |
|---|---|---|
| `ReportDashboard` | 12 + 15 + 10 + 5 + 3 | 45 |
| `AssetList` | 12 + 16 + 13 + 5 + 3 | 49 |
| `AssetInventory` | 11 + 12 + 12 + 5 + 3 | 43 |
| `PoolBrowse` | 12 + 14 + 12 + 5 + 3 | 46 |
| `PoolListing` | 11 + 14 + 8 + 5 + 3 | 41 |
| `TransferWorkbench` | 12 + 15 + 11 + 5 + 3 | 46 |
| `TransferList` | 11 + 12 + 12 + 5 + 3 | 43 |
| `NoticeCenter` | 10 + 14 + 12 + 5 + 3 | 44 |

> 每页仍 ≥2 条（`page-guide` 口径不变）；「原第 N 条改写」指该步骤承接四期同位置的 `page`/`action`/`input`/`result` 四要素，只把**呈现文案**改写成 L3 形态，四要素字段原样保留在配置里（供 `/guide` 折叠清单）。三个「新增」步骤是新加的关联步骤，四要素字段同样要写全（`page`/`action`/`input`/`result` 都要非空）。

### D5 「查看全部」展开态与完成勾

- 展开态每行 = `序号 + L3 文案 + 完成勾`，不用 `el-tag`、不显示 `page`/`action`/`input`/`result`（四要素只在 `/guide` 折叠清单出现，不在引导条出现——否则用户批评的「一次性展示全部文案」又回来了）。
- 已有结论：引导条里**只**出现精简形态；需要细节的用户走 `/guide`。这是「文案过多」批评的直接回应。
- 完成勾用 `el-icon`（`CircleCheck`），置灰态加 `guide-bar__step--done` class（`opacity` + `color: var(--el-text-color-disabled)`），文案保留可读（不加删除线，避免读屏软件读到「删除」语义）。

### D6 `/guide` 页角色任务卡（`ROLE_TASKS`，实施照抄）

| `roleKey` | # | `title`（≤14） | `reason`（≤24） | `doText` | `to` |
|---|---|---|---|---|---|
| `admin` | 1 | 看全局资产分布（7） | 先确认数据就绪，再对外报数（13） | 去资产看板 | `/report` |
| | 2 | 配一个业务账号（7） | 把权限分给同事，不必共用管理员（15） | 去用户管理 | `/system/user` |
| | 3 | 发出演示账号（6） | 同事各用一角，五分钟看懂全流程（15） | 去新手引导 | `/guide` |
| `asset_admin` | 1 | 建第一条资产（6） | 有台账才能标记闲置、再上架（14） | 去资产档案 | `/asset/list` |
| | 2 | 上架一件闲置资产（8） | 挂牌后其他单位才申请得到（12） | 去上架管理 | `/pools/listings` |
| | 3 | 处理手头的调剂单（9） | 调出确认与签收都在一屏（11） | 去待办工作台 | `/transfer/workbench` |
| `transfer_auditor` | 1 | 审一张上架单（6） | 审核通过，资产才进共享池（12） | 去上架管理 | `/pools/listings` |
| | 2 | 批一张调剂申请（7） | 审批结果自动通知申请人（11） | 去待办工作台 | `/transfer/workbench` |
| | 3 | 导出调剂记录（6） | 导出文件可直接交审计或财务（13） | 去资产看板 | `/report` |
| `applicant` | 1 | 申请一件闲置资产（8） | 共享池里都是别单位的可调剂资产（15） | 去共享池 | `/pools` |
| | 2 | 跟踪申请进度（6） | 时间线显示当前卡在谁那里（12） | 去调剂单 | `/transfer` |
| | 3 | 清掉未读消息（6） | 审批和签收结果都在消息里（12） | 去站内消息 | `/notice` |
| `viewer` | 1 | 确认你能看的数据（8） | 只读角色也能看报表与全貌（12） | 去资产看板 | `/report` |
| | 2 | 看一张调剂单全貌（8） | 了解别人正在办的调拨进度（13） | 去调剂单 | `/transfer` |
| | 3 | 申请开通操作权限（8） | 需管理员分配角色才能操作（12） | 去新手引导 | `/guide` |

`/guide` 页布局：`el-alert`（演示账号提示）→ **任务卡区**（`el-row`/`el-col` 或 flex，3 张卡，`el-card`）→ 完整清单（`el-collapse`，默认收起，内容沿用四期四要素渲染）→ 业务全流程 `el-steps` 8 步 → 示例账号表。**保留**四期的 `copyAccount` 复制按钮（`role-onboarding` 的 admin 第 4 步引用它，删了会让既有清单描述落空）。

### D7 显示时机的信号来源：`GuideEmpty` 上报「本页为空」

**问题**：`GuideBar` 由 `PageShell` 统一挂载，它不知道页面有没有数据；而新口径第 5 条要求「空状态 → 展开」。

**决定**：让**已经在表达空状态**的组件上报。`GuideEmpty.vue` 在 `onMounted` 时调用 `reportPageEmpty()`，在 `onUnmounted` 时调用其返回的撤销函数；计数用模块级 `Set`（同一页面可能同时挂多个 `GuideEmpty`，如工作台的四分组场景），`isEmpty` 为「Set 非空」。

**为什么选它**：

- `GuideEmpty` 恰好在「列表没有数据」时渲染（7 个列表页的 `#empty` 插槽 + `/pools` 的替换 + 工作台的全空判定），语义与「该页无数据」精确对应，且是**已存在**的单一挂载点 → **7 个页面文件零改动**（降低回归面）。

**现状核对（不要误读成"组件也不用改"）**：`GuideEmpty.vue` 当前**没有任何空状态上报能力**——它只有 props `hint`/`actionText`/`to`/`need`、内部 `emit('action')`（页内弹窗场景）与 `router.push`，不向任何外部暴露「我在渲染 = 本页为空」。因此本组件 MUST 新增 `onMounted` 上报 / `onUnmounted` 撤销（走 `useGuideProgress` 的模块级计数，**不新增 emit、不改 props**），这是本组件唯一改动；其模板、props 契约、按钮行为与样式 MUST 保持不变，7 个使用方页面（`asset/list`、`asset/inventory`、`pool/browse`、`pool/listing`、`transfer/index`、`transfer/workbench`、`notice`）因此一行都不用改。
- 备选「8 个页面各上报一次 `hasData`」：要改 8 个文件、8 处 watch、8 处遗漏风险，任务量与回归面都大。
- 备选「引导条自己查接口判断列表长度」：引入额外请求，违反「引导条是只读提示、不发请求」的四期口径。
- 备选「用 DOM 探测表格行数」：脆弱，Element Plus 的虚拟/分页结构一变就失效。

**已知取舍**（写进风险）：因筛选条件导致「空表」也会被当作空状态 → 引导条展开。对新手无害（他确实没数据在手），对老用户是偶发噪音；不做额外区分，因为区分需要读各页查询状态，成本远高于收益。

### D8 显示时机状态机与 `localStorage` 键

判定顺序（短路）——与 `guide-entry` spec 逐条对应：

```
无配置 / 过滤后 0 条        → 不渲染
全部步骤已完成              → 完成态（「本页引导已完成」+「重新查看」）
collapsed === '1'          → 收起态（一行「查看引导」）
collapsed === '0'          → 展开态（单步聚焦）
collapsed 键不存在          → 页面空 或 本角色无任何 done 记录 → 展开；否则 收起
```

键设计（**全部用模板字符串拼接**，源码中不得出现引号包裹的字面量）：

| 键 | 值 | 语义 |
|---|---|---|
| `guide:collapsed:<roleKey>:<routeName>` | `'1'` / `'0'` | 手动收起 / 手动展开（沿用四期键名，扩展出 `'0'`） |
| `guide:done:<roleKey>:<routeName>:<stepIndex>` | `'1'` | 该步已完成（`stepIndex` 为原始数组 0-based 下标） |

- **为什么 `'0'` 而不是「删键表示手动展开」**：删键与「从未操作过」无法区分，会导致「用户手动展开后，下次进来又被默认规则收起」。`'0'` 让「手动意图」可持久化表达；且与四期主规格「键不存在或其它值表示展开」不冲突（本期已在 delta 中把三态写清）。
- **「本角色是否标记过任何步骤」**：遍历 `localStorage` 的键，前缀 `guide:done:<roleKey>:`。`localStorage` 抛错时按「从未标记」处理（宁多显示引导），与四期「存储不可用则始终展开」的降级方向一致。
- 读写全部集中在 `frontend/src/composables/useGuideProgress.js`（`readCollapsed`/`writeCollapsed`/`readDone`/`markDone`/`clearDone`/`hasAnyDone`），`GuideBar.vue` 与 `/guide` 页不得各自直连 `localStorage`——两处直连必然导致键格式漂移（四期 `GuideBar` 内联的担忧，本期落地为单点）。
- 所有读写 `try/catch`，抛错时退化为「不记忆、按默认判定」。

**三个入口文案的分工（实施不要混用）**：

| 文案 | 出现位置 | 作用 |
|---|---|---|
| 「查看引导」 | 收起态唯一一行 | 把本页引导条展开（写 `'0'`） |
| 「查看全部」 | 展开态（单步聚焦）内 | 把本页 2～4 步全部列出（不跳页、不写存储） |
| 「查看完整指引」 | 展开态与收起态都有 | 跳转 `/guide`（四期既有文案，不改） |

### D9 字数断言的实现与计数口径

**决定**：新增零依赖纯函数 `frontend/src/utils/guide-budget.js`：

```js
export const LIMITS = { title: 14, reason: 24, step: 18, focused: 60, action: 10 }
export function charCount(text)            // 去空白后按 [...text].length 计（中文/全角标点各 1）
export function focusedChars(page)          // L1 + L2 + 首步 L3 + doText + `1/N` 的长度
export function checkGuideBudget(PAGE_GUIDES, ROLE_TASKS)  // → [{ scope, route, index, field, text, len, limit }]
export function checkGuideHygiene(PAGE_GUIDES, ROLE_TASKS)// → 禁用词/箭头/路径样式的违规项
```

- **断言跑在哪**：`frontend/e2e/guide-hierarchy.spec.js`，由既有 `make e2e`（`npx playwright test`）运行。纯函数断言用例**不使用** `page` fixture（纯 Node 断言，秒出结果）；DOM 断言用例用既有 `loginAs(page, 'admin', 'admin123')`（`e2e/fixtures/seed.js`）。
- **为什么不引入 vitest**：`frontend/package.json` 无单测框架，加 vitest 要动 devDependencies 与 `deps.yaml`（本期明确「不新增依赖」），且 `make test` 只跑后端；Playwright 已装、已被 `make e2e` 调用，复用成本最低。
- **计数口径写清**：去空白后按字符计；`el-icon` 不计入；进度文本按实际渲染的 `k/N` 计；跨页步骤「标记已完成」次级链接**不计入** 60 字上限（因为它是可选操作，不是 L4 主行动）。
- 断言失败信息必须能定位（`scope` + `route` + `index` + `field` + 实际文本 + 实际字数 + 上限），否则文案微调时排查成本高。

### D10 跨页按钮的形态：文案纯文本 + 图标

**决定**：跨页主按钮 = `el-button` + `<span>去<中文菜单名></span>` + `<el-icon><ArrowRight /></el-icon>`。**按钮文案里不含 `→` 字符**。

**为什么**：用户批评之一是「展示 URL 但无法点击」，所以需要明确的方向暗示；但 `guide-hierarchy` 同时要求「DOM 中不出现箭头字符」。用图标满足视觉暗示、用 `textContent` 断言是否含 `→` 时又不会被图标干扰——两个约束同时满足。**否决**「文案里写 `→`」：会让「无箭头字符」断言失效，两者直接冲突。

### D11 明确不改动的文件（禁止顺手改）

| 文件 | 禁止理由 |
|---|---|
| `frontend/src/layout/Layout.vue` | `docs/map.md` 明令禁止；`Test_LayoutMustNotHardcodeMenu` 会红 |
| `frontend/src/components/PageShell.vue` | `GuideBar` 挂载点与 props 不变，不需要改；改了会扩大回归面（面包屑/标题/样式都在里面） |
| `frontend/src/router/index.js` | 本期无新路由、无权限码变化；改它会影响 `resolveLanding()` 与 `menu-group` 规则 |
| `backend/**` | 本期零后端改动 |
| `deps.yaml` | 不新增/修改依赖条目 |
| `openspec/specs/**`（主规格） | 只写 `changes/improve-guide-hierarchy/specs/` 下的 delta，归档时由 `wbspec archive` 合并 |
| 四期归档目录 `openspec/changes/archive/2026-11-29-add-onboarding-and-demo-data/` | 已归档，不得改动 |

**响应码口径**：本期零后端改动、零新增/变更接口，因此规格中不存在错误场景，也不需要区分 HTTP 状态码与业务码（既有接口的 `code === 200` 判定不变）。唯一涉及存储失败的场景是 `localStorage` 不可用，它由前端 `try/catch` 降级处理，MUST NOT 表现为 HTTP 错误或业务码，也 MUST NOT 弹后端错误提示。

### D12 e2e 目录口径：5 条业务路径 + 1 条呈现回归（`ui-e2e` delta）

三条主规格文义会与本期实现冲突，故必须同步 delta（否则「实现 6 条、规格写 5 条」，归档时被拦或把矛盾固化进主规格）：

| 主规格现有措辞 | 本期现实 | 处理 |
|---|---|---|
| `ui-e2e`「`frontend/e2e/` MUST 覆盖且仅覆盖 5 条关键路径」 | 新增 `e2e/guide-hierarchy.spec.js` → 6 条 | MODIFIED：改为「5 条业务关键路径 + 1 条引导层级呈现回归」 |
| `ui-e2e`「`make e2e` …输出 5 条用例的通过/失败摘要」 | 实际 6 条 | MODIFIED：摘要条数改 6，并注明第 6 条覆盖全部引导层级断言 |
| `frontend/e2e/` 现有 `_verify-r5.spec.js`（一期验官的临时探针，文件头自写「跑完即删」，含 3 个只 `console.log` 的用例） | 实际跑 8 条 | 本期删除该文件；并在 delta 里补「MUST NOT 保留 `_verify-*.spec.js` 等临时探针」 |

**为什么允许第 6 条，而不是把它塞进既有 5 条之一**：

- 5 条是**跨角色端到端业务链路**（登录落看板、建资产出码、共享池申请、工作台审批、报表导出），每条都推进真实业务状态、依赖 API 造数、断言列表/弹窗/下载；
- 第 6 条是**单一 UI 组件的呈现约束回归**（标题句式与字数、禁用元素、单步聚焦与进度、可点跳转、完成态），不推进业务状态、不造数、不碰后端数据；
- 两者维度不同：塞进业务用例会让「业务链路是否可跑」的信号被呈现断言污染（呈现文案一改，业务冒烟就红，掩盖真实回归），故独立成文件、并在规格里定义为**并列但不同性质**；
- 同时设上限：MUST NOT 再新增第 7 条同类呈现回归用例，后续同类断言一律并入 `guide-hierarchy.spec.js`——避免 e2e 目录随每个 UI 变更线性膨胀。

### D13 体量说明（M 档）

- 能力域 **6 个**：新增 3 个（`guide-hierarchy` 4 需求 / 8 场景、`guide-action` 4 需求 / 7 场景、`guide-entry` 4 需求 / 7 场景）+ 修改 3 个（`page-guide` 2 需求 / 5 场景、`role-onboarding` 2 需求 / 5 场景、`ui-e2e` 2 需求 / 7 场景）。
- 合计 **18 条需求 / 39 条场景**（M 档上限 40），**22 条任务**（M 档上限 24），分 **3 个实现批次**（M 档上限 3；批次 1 = 8 条、批次 2 = 8 条、批次 3 = 6 条，均 ≤12）。
- 文件：改 4 个（`guides.js`、`GuideBar.vue`、`GuideEmpty.vue`、`views/guide/index.vue`），新增 3 个（`utils/guide-budget.js`、`composables/useGuideProgress.js`、`e2e/guide-hierarchy.spec.js`），删除 1 个（`e2e/_verify-r5.spec.js` 残留探针）。未超 M 档体量。

## Risks / Trade-offs

| 风险 | 缓解 |
|---|---|
| `PAGE_GUIDES` 从数组改为 `{ title, reason, steps }` 对象，漏改读取方导致页面白屏 | 唯一读取方是 `GuideBar.vue`（本期重写）；已逐一确认 `views/guide/index.vue` 只读 `ROLE_GUIDES`/`DEMO_ACCOUNTS`/`EMPTY_GUIDES`，e2e 与 `guide-budget.js` 是新写的 → 全量 grep `PAGE_GUIDES` 后只剩 3 处，均在批次 1/2 内 |
| 完成记录按步骤下标存储，后续文案/步骤调整导致记录错位 | `stepIndex` 用原始数组下标（不用过滤后序号），且文案调整不改步骤数量；若未来增删步骤，需清 `guide:done:*`（记入开放问题，本期不写迁移逻辑） |
| 「空状态」由 `GuideEmpty` 上报，筛选导致的空表也会展开引导 | 记为已知取舍（D7）；对新手无害，老用户偶发噪音；后续若收到反馈，可在 `GuideEmpty` 增加 `silent` prop 由页面按需关闭上报 |
| 老用户升级后「完成记录为空 → 引导重新展开」，感觉被再次打扰 | 只有**从未标记过任何步骤**的账号才会展开；四期没有任何完成记录，因此升级后第一次进入会展开一次——这是有意的（引导形态已变，需要一次重新认识）。展开后用户收起即写 `'1'`，不再打扰 |
| 文案微调触发字数断言变红，被误判为缺陷 | 断言失败信息带 `route/index/field/实际字数/上限`，并按 design 表格直接改回；表格中的字数已在括号里标注，实施时照抄即过 |
| 引导条与页面真实按钮文案漂移（改了页面按钮名） | `【】` 内文案必须在页面源码可搜到（四期口径延续）；`checkGuideHygiene` 无法验证语义层，靠 code review + 批次 3 的 8 页手工核对 |
| `localStorage` 键字面量触发 RBAC 护栏 | 所有键用模板字符串拼接；`checkGuideHygiene` 额外断言源码里不出现引号包裹的 `guide:` 双词字面量（任务 8.2） |
| 新增 e2e 用例拖慢 `make e2e` | 纯函数用例不启浏览器（毫秒级）；DOM 用例只 2 条，复用既有 `loginAs` fixture，不额外造数 |
| e2e 目录「实现 6 条 / 规格写 5 条」冲突导致归档被拦 | 同期修改 `ui-e2e` 两条需求（5 → 「5+1」、摘要条数 5 → 6），并删除一期遗留的 `_verify-r5.spec.js` 临时探针（D12）；`tasks` 7.4 / 8.1 有对应验收 |
| 回滚 | 前端纯展示层：`git revert` 对应提交即可；无数据迁移、无后端改动、无依赖变化。`localStorage` 残留的 `guide:done:*` 不影响旧版本（旧版本不读该前缀） |

## Open Questions

1. **步骤增删后的完成记录迁移**：`guide:done:*` 以数组下标为准，若后续版本在某页中间插入一步，老记录会错位到别的步骤上。本期不改（步骤数量与顺序已冻结），是否需要在未来版本引入「步骤稳定 ID」（如 `stepKey`）未定。
2. **「空状态」的粒度**：当前把「因筛选而空」也算空状态（D7 的已知取舍）。是否要区分「真的没数据」与「筛选后没数据」，需产品判断，本期不实现。
3. **引导文案的维护责任方**：沿用四期开放问题——`config/guides.js` 是业务文案，后续文案调整是否走变更流程（而非直接改文件）尚未定；本期新增的字数断言至少能在「超字数」这一维度兜住。
4. **`/guide` 任务卡与四要素清单的关系**：本期是「3 张卡 + 折叠清单」并存。若后续确认用户只看卡、不看清单，可考虑把清单移出 `/guide`（放到帮助中心类页面），本期不做。
