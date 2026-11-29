# 任务清单：引导条层级重构、可操作与入口收敛

> 分组按「文件优先」：每组一个主文件，组内按依赖顺序编号。三批实现批次在组标题里标注，每批 ≤12 条。
> **文案、字数、路由以 `design.md` D4（8 页引导表）与 D6（`ROLE_TASKS` 表）为准，实施时照抄，不要自行改写或"优化"用词**——字数断言按表里的字符数卡死。
> 铁律：`localStorage` 键一律用模板字符串拼接，源码中不得出现 `'guide:done'` 这类引号包裹的字面量（否则 `make test` 的前端 RBAC 护栏会把它当权限码判红）。

## 1. 引导数据改写 — `frontend/src/config/guides.js`（批次 1）

- [x] 1.1 `PAGE_GUIDES` 由「数组」改为「对象 `{ title, reason, steps }`」，`title`/`reason` 照 D4 表逐字填写（8 页全填）；`steps` 数组内保留四期四要素字段 `page`/`action`/`input`/`result` 与 `need` 原值不动。验收：`node -e "import('./frontend/src/config/guides.js').then(m=>console.log(Object.keys(m.PAGE_GUIDES).length))"` 输出 8；8 个键的 `title` 均以「下一步：」开头且 `reason` 非空；每页 `steps.length >= 2`；`grep -c "'/asset" frontend/src/config/guides.js` 的命中都只出现在四要素 `page` 字段里（不在 `title`/`reason`）。
- [x] 1.2 为每条步骤新增 `title`（L3，≤18 字，动词开头）、`doText`（≤10 字）、`to`（跨页步骤填目标路由，本页填 `''`），逐条照 D4 步骤表；三个新增跨页/前置步骤（`AssetList` 第 4 步、`PoolListing` 第 1 步、`NoticeCenter` 第 3 步）的四要素字段同样写全、`need` 选已注册权限码。验收：`node -e` 遍历 8 页断言「每步 `title`/`doText` 非空、`title.length<=18`、`doText.length<=10`、`to` 为 `''` 或以 `/` 开头」全部为 true；`to` 的取值集合只含 `/pools/listings`、`/asset/list`、`/transfer/workbench`。
- [x] 1.3 新增导出 `ROLE_TASKS`（5 个 `roleKey` × 恰好 3 项，字段 `title`/`reason`/`doText`/`to`），内容照 D6 表逐字；`ROLE_GUIDES`、`EMPTY_GUIDES`、`DEMO_ACCOUNTS`、`resolveRoleKey` 一律不动。验收：`node -e` 断言 `Object.keys(ROLE_TASKS).length === 5`、每个角色 `length === 3`、15 张卡 `title`≤14 字且 `reason`≤24 字且 `to` 都在 `/report`、`/system/user`、`/guide`、`/asset/list`、`/pools/listings`、`/transfer/workbench`、`/pools`、`/transfer`、`/notice` 之内；`grep -n "ROLE_GUIDES\|EMPTY_GUIDES\|DEMO_ACCOUNTS" frontend/src/config/guides.js` 的改动仅限新增 `ROLE_TASKS`（无删除行）。

## 2. 字数与禁用元素校验 — `frontend/src/utils/guide-budget.js`（新建，批次 1）

- [x] 2.1 新建纯函数模块（零依赖，不 import Vue、不碰 DOM）：导出 `LIMITS = { title: 14, reason: 24, step: 18, focused: 60, action: 10 }`、`charCount(text)`（去空白后 `[...text].length`）、`focusedChars(pageGuide)`（L1 + L2 + 首步 L3 + `doText` + `1/N` 进度文本）、`checkGuideBudget(PAGE_GUIDES, ROLE_TASKS)`（返回 `[{scope, route, index, field, text, len, limit}]`，无违规返回空数组）。验收：`node -e` 里 `charCount('下一步：看')` 返回 6、`charCount(' 去 A ')` 返回 2（去空白）；对当前 `guides.js` 调用 `checkGuideBudget` 返回空数组；人为把某页 `title` 改成 15 字后返回 1 条含 `route`/`field`/`len` 的违规项。
- [x] 2.2 同文件导出 `checkGuideHygiene(PAGE_GUIDES, ROLE_TASKS)`：检出 ① 文本中出现以 `/` 开头的路径片段；② 出现「页面」「按钮」「填写」「结果」四个标签词（作为独立词或前缀判定，允许「按钮文案」这类业务表述出现在 `action` 字段里，故**只扫** `title`/`reason`/`doText`）；③ 出现 `→`、`->`、`⇒` 箭头字符；④ 出现 `AssetList`/`PoolBrowse` 这类路由名与 `assets`/`pools`/`transfers` 英文资源名。验收：对当前配置返回空数组；把某步 `title` 改成 `点【新增资产】→保存` 返回含箭头违规项；把某页 `reason` 改成 `去 /asset/list 看` 返回含路径违规项。

## 3. 引导状态层 — `frontend/src/composables/useGuideProgress.js`（新建，批次 1）

- [x] 3.1 完成记录读写：`readDone(roleKey, routeName)` 返回已完成下标集合、`isDone(roleKey, routeName, index)`、`markDone(...)`、`clearDone(roleKey, routeName)`。键 `guide:done:<roleKey>:<routeName>:<stepIndex>`（**模板字符串拼接**，值 `'1'`，`stepIndex` 为原始数组 0-based 下标）。全部 `localStorage` 操作 `try/catch`，异常时退化为「本次会话内内存记录」，不抛错。验收：手动调用 `markDone('admin','ReportDashboard',0)` 后再 `isDone(...)` 为 true 且 `localStorage` 中出现对应键；`clearDone` 后键全部消失；把 `localStorage.setItem` mock 成抛错时函数仍正常返回、不抛异常。
- [x] 3.2 收起记忆三态与「本角色是否标记过」：`readCollapsed(roleKey, routeName)` 返回 `'1'`/`'0'`/`null`，`writeCollapsed(roleKey, routeName, value)` 只接受 `'1'`/`'0'`；键沿用 `guide:collapsed:<roleKey>:<routeName>`；`hasAnyDone(roleKey)` 遍历 `localStorage` 判断是否存在 `guide:done:<roleKey>:` 前缀的键，读不到时返回 `false`。验收：`writeCollapsed('admin','ReportDashboard','1')` 后 `readCollapsed` 返回 `'1'`，未写过的页面返回 `null`；`hasAnyDone('admin')` 在无记录时为 false、标记任意一步后为 true；`hasAnyDone('applicant')` 在只有 admin 记录时仍为 false（角色隔离）。
- [x] 3.3 页空状态注册与默认形态判定：导出 `reportPageEmpty()`（返回撤销函数，内部用模块级 `Set` 计数）与 `isPageEmpty`（`computed(() => set.size > 0)`）；导出 `resolveInitialMode({ roleKey, routeName, total, doneCount })`，按 `guide-entry` 的五步短路返回 `'hidden' | 'finished' | 'collapsed' | 'focused'`。验收：连续调用两次 `reportPageEmpty()` 后 `isPageEmpty.value` 为 true，撤销一次仍为 true，撤销两次变 false；`resolveInitialMode` 在「无步骤」→`hidden`、「全完成」→`finished`、「collapsed='1'」→`collapsed`、「='0'`」→`focused`、「键空 + 页面空」→`focused`、「键空 + 有 done 记录 + 非空页」→`collapsed` 六种输入下返回值正确。

## 4. 引导条重写 — `frontend/src/components/GuideBar.vue`（批次 2）

- [x] 4.1 模板改成四层结构：L1（`guide-bar__title`，取 `pageGuide.title`）+ L2（`guide-bar__reason`，取 `pageGuide.reason`）+ 当前步 L3 + L4 主按钮；**删除**四要素 `el-tag`（`页面`/`按钮`/`填写`/`结果`）、`→` 箭头 `span`、`<code>` 包裹的 `step.page` 及其对应样式类；数据源改为 `PAGE_GUIDES[route.name]?.steps`（对象结构），权限过滤仍用 `appStore.hasPermission(need)`。验收：`grep -c "el-tag\|guide-bar__arrow\|guide-bar__path" frontend/src/components/GuideBar.vue` 为 0；页面上引导条 `textContent` 不含 `/asset`、`/pools`、`→`；引导条内 `el-tag` 元素数量为 0。
- [x] 4.2 单步聚焦 + 进度 + 查看全部：计算 `visibleSteps`（权限过滤后）、`doneSet`、`currentIndex`（第一个未完成步骤在**过滤后**列表中的位置）、进度文本 `k/N`；模板默认只渲染当前一步，提供「查看全部」按钮切换 `showAll`，展开后 `v-for` 全部步骤（序号 + L3 + 完成勾，仍为精简形态），可再次折叠。验收：进入资产档案页只出现 1 条步骤文案 + `1/4`；点「查看全部」后出现 4 条步骤且仍有「收起」入口；展开态 DOM 里仍无 `el-tag`、无 `/asset` 文本、无 `→`。
- [x] 4.3 L4 主按钮：`step.to` 非空时渲染「`去<doText 中的菜单名>` + `<el-icon><ArrowRight /></el-icon>`」的跳转按钮，点击 `router.push(step.to)`，并在旁提供「标记已完成」文字链接；`to` 为空时主按钮为「标记已完成」。**按钮文案里不得出现 `→` 字符**。验收：资产档案页第 4 步点主按钮后 URL 变为 `/pools/listings`、页面标题「上架管理」，且按钮 `textContent` 不含 `→`；第 1～3 步主按钮文案为「标记已完成」、无跳转。
- [x] 4.4 完成态：单步聚焦态点「标记已完成」与「查看全部」列表里每行的「标记完成」小按钮都调用 `markDone`，标记后当前步前移、进度更新；「查看全部」里已完成行加 `guide-bar__step--done`（置灰）+ `CircleCheck` 图标、文案保留可读、不再可点，未完成行保持可点；全部完成时只渲染一行「本页引导已完成」+「重新查看」链接，点击 `clearDone` 回到第 1 步。验收：标记第 1 步后刷新页面仍为已完成且进度为 `2/4`；从「查看全部」里标记第 2 步同样生效；4 步全标记后引导条只剩一行完成提示、无步骤与进度；点「重新查看」后回到 `1/4`。
- [x] 4.5 显示时机接线：用 `useGuideProgress` 的 `resolveInitialMode` 决定初始形态（不渲染 / 完成态 / 收起态 / 展开态）；收起态只渲染一行「查看引导」链接（点击展开并 `writeCollapsed('0')`）；展开态提供「收起」（`writeCollapsed('1')`）；保留 `watch` 在角色/路由变化时重新判定；保留「查看完整指引」→ `/guide` 链接（收起态与展开态都要有）。验收：空状态页（清空资产后进资产档案）展开；有数据 + 已有 done 记录（先标记一步再进资产看板）默认收起且只显示「查看引导」；点「查看引导」后展开并刷新仍展开；收起后刷新仍收起；收起态点「查看完整指引」能进 `/guide`。

## 5. 空状态上报 — `frontend/src/components/GuideEmpty.vue`（批次 2）

- [x] 5.1 **现状核对**：`GuideEmpty.vue` 目前没有任何空状态上报能力（只有 props `hint`/`actionText`/`to`/`need`、内部 `emit('action')` 与 `router.push`），因此本任务要给它**新增**上报：在 `script setup` 里 `onMounted` 调用 `reportPageEmpty()` 并保存撤销函数、`onUnmounted` 调用它（走 `useGuideProgress` 的模块级计数，**不新增 emit、不改 props**）；组件模板、props 契约、按钮行为与样式**一律不改**（7 个使用方页面因此零改动）。验收：清空资产后进资产档案，引导条为展开态；有数据时（不渲染 `GuideEmpty`）引导条按完成记录判定；`git diff` 显示 `GuideEmpty.vue` 只新增 import 与两处生命周期、模板零改动；7 个使用 `GuideEmpty` 的页面文件（`asset/list`、`asset/inventory`、`pool/browse`、`pool/listing`、`transfer/index`、`transfer/workbench`、`notice`）`git diff` 全为空。

## 6. 新手引导页 — `frontend/src/views/guide/index.vue`（批次 2）

- [x] 6.1 首屏新增「角色任务卡」区：读 `ROLE_TASKS[roleKey]`（`roleKey` 仍用 `useRoleKey()`，不另写角色判断），渲染 3 张 `el-card`（`title` + `reason` + 一个 `el-button` 文案取 `doText`，点击 `router.push(to)`），放在「我的任务清单」之前。验收：`applicant_demo` 看到 3 张卡「申请一件闲置资产 / 跟踪申请进度 / 清掉未读消息」，三张卡按钮依次跳到 `/pools`、`/transfer`、`/notice`；卡内文本无 `/` 开头路径、无「页面/按钮/填写/结果」四词。
- [x] 6.2 把原「我的任务清单」块改为 `el-collapse`（默认收起，内容与四期一致：角色名 + ≥3 步四要素）；**保留**业务全流程 `el-steps` 8 步、示例账号表与「复制」按钮、`el-alert` 演示账号提示、`viewer` 提示块。验收：`admin` 进 `/guide` 首屏是任务卡，折叠区默认收起、展开后可见 4 步四要素；8 步流程条顺序不变、账号表 5 行且「复制」可用；页面网络面板无新增请求。

## 7. 自动化断言 — `frontend/e2e/guide-hierarchy.spec.js`（新建，批次 3）

> 该文件是 `frontend/e2e/` 的**第 6 条**用例，性质与既有 5 条业务关键路径不同（单一 UI 组件呈现回归，不推进业务状态、不造数）；口径见 `specs/ui-e2e/spec.md`。本组同时负责删除一期遗留的临时探针，使目录内容与新口径一致。

- [x] 7.1 纯函数用例（不传 `page` fixture）：`import { PAGE_GUIDES, ROLE_TASKS } from '../src/config/guides.js'` 与 `checkGuideBudget`/`checkGuideHygiene`/`charCount`，断言两者返回空数组；逐页断言 L1≤14、L2≤24、`focusedChars≤60`、每步 `title≤18`、`doText≤10`；断言 `to` 非空的步骤数 ≥3。验收：`cd frontend && npx playwright test e2e/guide-hierarchy.spec.js` 该用例通过且不启动浏览器；人为改坏一处文案后该用例失败并打印 `route/field/len/limit`。
- [x] 7.2 引导条 DOM 用例：用 `loginAs(page, ADMIN.username, ADMIN.password)` 后 `page.goto('/asset/list')`，取引导条容器 `textContent`，断言不含 `/asset`、`/pools`、`→`；断言 `section[aria-label="页面引导"] .el-tag` 数量为 0；断言默认只渲染 1 条步骤文案且含 `1/4`；点「查看全部」后步骤文案变为 4 条。验收：该用例通过；把 `el-tag` 或路径文本加回模板后用例失败。
- [x] 7.3 跳转与完成态用例：`/asset/list` 点「查看全部」→ 点第 4 步主按钮 → 断言 URL 为 `/pools/listings` 且标题「上架管理」；回到 `/asset/list` 点「标记已完成」→ `page.reload()` → 断言该步仍为已完成、进度为 `2/4`；用 `page.addInitScript` 预置 4 个 `guide:done:` 键（模板字符串拼接生成，勿写成引号字面量）后 `goto('/asset/list')`，断言只出现「本页引导已完成」一行。验收：三条断言全部通过；在 `addInitScript` 里把完成记录的页面名改成别的路由时断言失败（证明键确实按「角色+页面+下标」隔离）。

- [x] 7.4 删除一期验官遗留的临时探针 `frontend/e2e/_verify-r5.spec.js`（文件头自写「跑完即删」，3 个用例只 `console.log` 无断言）；`e2e/fixtures/` 与 `global-teardown.js` 不动。验收：`ls frontend/e2e/*.spec.js` 恰为 6 个文件（`auth-landing`、`asset-create-qrcode`、`pool-quick-apply`、`transfer-workbench`、`report-export`、`guide-hierarchy`）；`grep -rn "_verify-" frontend/e2e` 无输出；`make e2e` 的用例总数为 6 且全绿。

## 8. 验证与边界核对（批次 3）

- [x] 8.1 命令验证：`make lint`（含 `menu-group` 与前端 ESLint）、`make test`（`Test_LayoutMustNotHardcodeMenu`、`Test_FrontendPermissionCodesRegisteredInBackend`、`Test_PermissionCodesRegisteredInBaseData` 全绿）、`make e2e`（**6 条**：5 条业务关键路径 + 1 条引导层级呈现回归，全绿）。验收：三条命令退出码 0，`make e2e` 摘要显示 6 条用例；`make test` 输出中前端权限码扫描无 `guide` 相关告警（说明键没用引号字面量）；失败时把完整输出落到 `/tmp/workbuddy-improve-guide-hierarchy-verify.log` 并在报告中只引用日志路径。
- [x] 8.2 边界与人工核对：① `git diff --stat frontend/src/layout/Layout.vue frontend/src/components/PageShell.vue frontend/src/router/index.js deps.yaml` 输出为空；② `git diff --stat frontend/src/views` 只含 `views/guide/index.vue`；③ 用 `admin`、`asset_admin_demo`、`transfer_auditor_demo`、`applicant_demo` 四个账号逐页核对 8 个页面的 L1/L2/当前步文案与 `design.md` D4 表逐字一致、`【】` 内按钮名在该页源码可搜到；④ 清空 `localStorage` 后首次进站为展开态，标记一步后收起记忆生效。验收：四项全部通过，核对表（页面 × 账号 × 是否一致）写入变更完成说明；出现不一致时按 D4 表改正并重跑 8.1。
