# 任务清单：品牌视觉、导航次序、资产编码自动生成与 UI 冒烟

> 任务按「文件优先」分组：每组一个主文件（绝对路径），组内任务按依赖顺序编号。
> 合计 **30 条**（L 档上限 30）。每组完成后即可独立验证，不必等全部写完。

## 1. 品牌默认值与资源 — `backend/config/config.go`

- [x] 1.1 修改 `backend/config/config.go` 的 `init()` 默认值：`AppConfig{Name:"公物仓", Subtitle:"国有资产业务管理平台", Footer:"公物仓 · 国有资产业务管理平台", Logo:"logo.png", Favicon:"favicon.png", LoginBg:"", LoginBgMobile:""}`；同步把 `frontend/src/stores/app.js` 的 `systemName` 兜底文案 `'Base Admin'` 改为 `'公物仓'`（后端下发失败时不露基座名）。验收：无 `config.yaml` 时 `GET /api/system/info` 返回四个品牌字段与 `/static/logo.png`、`/static/favicon.png`；`loadYAMLConfig` 的非空覆盖逻辑未被改动。
- [x] 1.2 落盘品牌资源：运行 `python3 docs/brand/make_logo.py`（脚本已存在，按 36px 最小尺寸反推线宽重绘方案 A），把 `docs/brand/logo-512.png` 覆盖写入 `backend/static/logo.png`、`docs/brand/favicon-64.png` 写入 `backend/static/favicon.png`（新增）。AI 原始候选图**不得**直接缩放使用（线宽 1.7%，36px 下消失）。验收：两个静态资源 HTTP 200；36px 渲染下屋檐与三层货架线仍可分辨；`docs/brand/make_logo.py` 可重跑。

## 2. 编码规则服务 — `backend/services/asset_no_service.go`（新增）

- [x] 2.1 新建 `backend/services/asset_no_service.go`：实现 `LoadAssetNoRule()`（读字典 `asset_no_rule`，JSON 非法/缺项返回 `configured=false`）、`SaveAssetNoRule(template, params)`（单条 upsert，写前校验）、`ValidateAssetNoRule()`（变量白名单含 `{YYYYMM}` 原子别名、`{SEQ:N}` 必存在且 N∈[1,8]、字面字符可见 ASCII、参数枚举、`start≥1`、渲染结果 ≤64 字符）、`PreviewAssetNo(template, params, orgID, categoryCode)`（纯计算，不写库）。**reset 与模板自洽校验**：`reset=month` 要求模板含 `{MM}` 或 `{YYYYMM}`，`reset=year` 要求含 `{YYYY}`，`never` 不校验；不满足返回中文 400 提示。验收：非法模板/参数/不自洽的 reset 均返回中文错误且不写库；规则缺失时读取返回零值规则且不 panic。
- [x] 2.2 在同文件实现渲染与范围过滤：变量表 `{ORG}`（取 `orgs.code`，空时回退 `O<org_id>`）/`{CAT}`/`{YYYY}`/`{MM}`/`{DD}`/`{YYYYMM}`/`{SEQ:N}`、`renderAssetNo()`（`{SEQ}` 左补零）、`periodLike()`（按模板切片段取日期变量渲染值，两侧补 `%`，如 `%-202611-%`；`never` 返回空串）、`parseSeqTail()`（取末 N 位解析，失败跳过）。**`reset` 不参与取号 SQL 条件计算**，只用于配置校验与 UI 引导；过滤靠模板渲染出的日期片段。验收：单测覆盖「尾号解析失败跳过」「跨月从 start 重来」「模板以 {ORG} 开头时周期过滤仍生效」「模板无日期变量时等同 never」。
- [x] 2.3 在同文件实现 `GenerateAssetNo(orgID, categoryCode)`：事务内按 `seq_scope` 过滤 `org_id`/`category_code`、按 `periodLike` 加日期片段 `LIKE` 条件、取最大尾号后 `max(start, max+1)`；候选被占用时逐个跳过；唯一索引冲突时**事务外**重试 ≤5 次，仍失败返回「编码生成冲突，请重试或手动填写」；规则缺失返回「未配置编码规则，请手动填写资产编号」。验收：并发 10 次新增同类别资产无重复编号，库内不出现重复 `asset_no`。

## 3. 资产创建与导入接入生成器 — `backend/services/asset_service.go`

- [x] 3.1 修改 `CreateAsset`：删除「资产编号不能为空」的硬校验，`strings.TrimSpace(asset.AssetNo)==""` 时调 `GenerateAssetNo`，非空时保持既有唯一校验；生成失败原样返回中文错误。验收：空编号新增成功且编号符合默认规则；编号重复仍返回「资产编号已存在」。
- [x] 3.2 修改 `ImportAssets` 与 `validateAssetImportRow`：空编号不再判错；写入前对空编号行调 `GenerateAssetNo`（失败则该行计入错误并给原因），`seen` 与库内唯一校验保持。验收：编号列留空的导入行成功入库且不重复；文件内/库内重复编号仍判失败；导入模板表头不变。

## 4. 接口层 — `backend/controllers/asset.go`

- [x] 4.1 修改 `CreateAsset` handler：`AssetNo` 的 `binding:"required"` 去掉，空串透传给 service 生成。验收：`POST /api/assets` 不带 `asset_no` 返回 `code=200` 且 `data.asset_no` 非空；带编号行为与现状一致。
- [x] 4.2 新增 `GetAssetNoRule`、`UpdateAssetNoRule`、`PreviewAssetNoRule`、`GetNextAssetNo` 四个 handler：解析入参、调 service、`utils.Success`/`utils.Fail(c,400,...)` 返回；`GET` 无类别时取 `asset` 字典首项；`POST /no-rule/preview` 接收**未保存的草稿**模板与参数，纯计算不写库。验收：非法模板返回 `code=400` + 中文原因；`next-no` 缺 `category_code` 返回 400；规则缺失时 `GET /no-rule` 返回 `configured=false` 且 `code=200`；草稿预览与已保存规则不同时返回草稿结果。

## 5. 权限码与字典种子 — `backend/database/database.go`

- [x] 5.1 在 `initBaseData` 的 `// 【gen:permissions】` 锚点块内（紧跟 `assets:export`）追加 `{Name:"配置编码规则", Code:"assets:rule", Type:"api", Sort:0, Status:1}`（`Sort` 由 `syncPermissions` 运行时覆盖），并在 `asset_admin` 角色种子 `Codes` 中追加 `"assets:rule"`；在 `syncDictData` 的 `seeds` 中新增 `asset_no_rule` 类型与单条默认规则（`Value={ORG}-{CAT}-{YYYYMM}-{SEQ:4}`，`Remark={"seq_scope":"org_category","reset":"month","start":1}`）。验收：`make test` 的 `Test_PermissionCodesRegisteredInBaseData` 通过；旧库启动后权限与字典被幂等补齐；管理员改过规则后重启不被覆盖。

## 6. 路由接线 — `backend/router/router.go`

- [x] 6.1 在 `assetGroup` 内、`assetGroup.GET("/:id")` **之前**注册四条：`GET /no-rule`（`assets:view`）、`PUT /no-rule`（`assets:rule`）、`POST /no-rule/preview`（`assets:view`）、`GET /next-no`（`assets:view`）。验收：四条路由可达；`PUT /assets/no-rule` 用无 `assets:rule` 的账号请求返回 403；`/assets/123` 仍命中详情而非规则接口。

## 7. 全局样式（侧边栏与看板配色）— `frontend/src/assets/styles/global.css`

- [x] 7.1 追加侧边栏底色覆盖：`.layout-container .aside.aside { background-color: var(--brand-to, #0d3b8c); }` 与 `.layout-container .menu { --el-menu-bg-color: transparent; --el-menu-text-color: #c3cbd6; --el-menu-hover-bg-color: rgba(255,255,255,.08); --el-menu-active-color:#fff; background-color: transparent !important; }`（`!important` 因 `el-menu` 的 `background-color` 是行内样式）。另把 `frontend/src/views/report/dashboard/index.vue` 第 225 行「在用」色值 `#409eff` 改为 `var(--el-color-primary)`（conic-gradient 与 legend 的 `style="background"` 都支持 var），`#e6a23c`/`#909399` 两个语义色保持不动。验收：登录后侧边栏为品牌深色端、看板饼图在用色跟随品牌主色、无硬编码品牌 hex；`Layout.vue` 未被改动（`git diff` 为空）。
- [x] 7.2 追加选中项高亮条与折叠态兜底：`.el-menu-item`/`.el-sub-menu__title` 加 `position: relative`，`.el-menu-item.is-active::before` 画 3px 左侧条并取 `var(--brand-from, #1f6feb)`，`.is-active` 加 `rgba(255,255,255,.10)` 底色（必要时 `!important`）。验收：`/report` 下「资产看板」左侧有品牌色条；折叠到 64px 后不破版、无横向滚动；`make lint` 通过。

## 8. 登录页视觉 — `frontend/src/views/Login.vue`

- [x] 8.1 只改 `<style scoped>`：`.brand-logo` 高 56→64px 加 `border-radius: 12px`，窄屏 44→48px；不改 `.login-brand` 的 `linear-gradient(var(--brand-from), var(--brand-to))`、不改 `.brand-scrim`、不改脚本逻辑。验收：登录页显示新标识与副标题「国有资产业务管理平台」；换 logo 后渐变随之变化；`git diff` 仅命中 style 段。

## 9. 路由与菜单 — `frontend/src/router/index.js`

- [x] 9.1 保留 `resolveLanding()` 并把语义改为**按菜单顺序遍历**：按根 `children` 声明顺序深度遍历叶子，返回第一个「`meta.permission` 为空或 `localStorage.permissions` 含该码」的完整路径，全不通过回 `/403`；删除 `is_admin` / `transfers:audit`+`reports:view` 的角色分流判断；根路由 `redirect: () => resolveLanding()`。`beforeEach` **不新增**任何「从 /report 跳某页」的固定降级分支。验收：admin 落 `/report`；只有 `assets:view` 的账号落 `/asset/list`（不是 403、不是工作台）；无权限账号落 `/403` 且不循环；落地页与菜单顺序同源。
- [x] 9.2 重排根路由 `children` 为「统计报表 → 资产管理 → 公物仓 → 调剂管理 → 消息中心 → 系统管理」，调剂组内「待办工作台」提到「调剂单」之前（保留 `path: ''` 在调剂单上）；系统管理组内按「用户、角色、单位、权限、字典、编码规则、操作日志」排序并新增叶子 `asset-no-rule`（`meta:{title:'编码规则', icon:'Postcard', permission:'assets:rule'}`）。验收：`make lint` 的 menu-grouping 规则通过；`/transfer` 仍落调剂单；系统管理为侧边栏最后一项。

## 10. 前端接口定义 — `frontend/src/api/index.js`

- [x] 10.1 追加 `getAssetNoRule()`、`updateAssetNoRule(data)`、`previewAssetNoRule(data)`、`getNextAssetNo(params)` 四个函数（对应 `GET/PUT /assets/no-rule`、`POST /assets/no-rule/preview`、`GET /assets/next-no`），走既有 `request` 实例。验收：配置页与资产表单可正常调用；无直接 `import axios`；无新增依赖。

## 11. 资产表单自动编码 — `frontend/src/views/asset/list/index.vue`

- [x] 11.1 新增态增加「自动生成 / 手动输入」切换（默认自动，`noMode`），自动模式编号输入框 `disabled` 并旁注「保存时生成」，手动模式可编辑；编辑态隐藏切换且编号仍 `disabled`。验收：弹窗默认自动；切手动后可输入；编辑资产时切换不出现。
- [x] 11.2 自动模式下按类别拉取 `GET /assets/next-no?category_code=xx` 填入 `noPreview`（类别变化/弹窗打开时触发），接口失败仅清空预览不报错；提交时自动模式传 `asset_no: ''`（由后端生成，避免预览值撞号），手动模式传输入值，成功后用响应 `asset_no` 打开二维码弹窗。验收：自动保存后编号非空且符合规则；二维码弹窗显示的是后端最终编号。
- [x] 11.3 `rules.asset_no` 改为条件必填（仅 `noMode==='manual'` 且非编辑态生效），校验文案「请填写资产编号」；提交前切模式时清空/回填编号避免残留。验收：自动模式不填编号可提交；手动模式空编号被前端拦截；提示为中文。

## 12. 编码规则配置页 — `frontend/src/views/system/asset-no-rule/index.vue`（新增）

- [x] 12.1 新建页面：模板输入框、变量按钮组（`{ORG}`/`{CAT}`/`{YYYY}`/`{MM}`/`{DD}`/`{YYYYMM}`/`{SEQ:N}`）、`seq_scope` 与 `reset` 选择器、`start` 数字输入、三个一键模板按钮（月重置/年重置/连续编号，点击填入模板并同步 reset）、预览区（含不自洽时的黄色提示）、保存按钮；`<template>/<script setup>/<style scoped>` 三段式。验收：页面可打开，`GET /api/assets/no-rule` 回填模板与参数，未配置时显示「尚未配置编码规则，资产编号需手动填写」；reset 与模板不自洽时给出提示但不阻断输入。
- [x] 12.2 变量按钮在光标处插入（`selectionStart` 逻辑）、插入 `{SEQ:N}` 时默认位宽 4；输入变化防抖 400ms 调 **`POST /assets/no-rule/preview`**（传草稿 `template`/`params`/`category_code`）刷新预览，展示形如 `SYS-electronic-202611-0008`；预览失败显示「模板暂不可预览」。**不得用 `GET /no-rule` 做草稿预览**（它只读已保存规则，改了没保存时预览不会变）。验收：点击按钮插入位置正确；改模板未保存时预览实时跟随；连续输入只发一次请求。
- [x] 12.3 保存调 `PUT /api/assets/no-rule`，成功 `ElMessage.success('规则已保存')` 并回填 `preview`；失败展示后端 `message`（如「模板必须包含 {SEQ:N}」），内容保留可改；保存按钮加 `v-permission="'assets:rule'"`。验收：非法模板被拒后表单内容不丢、无静默失败；非权限用户看不到保存按钮；页面内无引号包裹的 `词:词` 非权限码字面量。

## 13. Playwright 配置 — `frontend/playwright.config.js`（新增）

- [x] 13.1 新建 `frontend/playwright.config.js`：`webServer` 数组同时拉起后端（`go run main.go`，`cwd=../backend`，`GOV_ASSET_POOL_DB_DSN=<os.tmpdir() 唯一路径>`、`GOV_ASSET_POOL_SERVER_PORT=18080`）与前端（`npm run dev -- --port 15173 --strictPort`，`VITE_API_BASE` 指向 18080）；`use.baseURL`、`retries`（CI 2 / 本地 0）、`workers: 1`、`trace/screenshot` 失败留存、`globalTeardown: ./e2e/global-teardown.js`；新增 `frontend/e2e/global-teardown.js` 删除临时库及 `-wal/-shm`。验收：`npx playwright test --list` 可加载配置；运行后 `backend/` 无新增 `.db`；8080/5173 被占用时仍能启动。
- [x] 13.2 `frontend/package.json` 的 `devDependencies` 增加 `@playwright/test`（**不进 `dependencies`、不改 `deps.yaml`**），新增 `frontend/e2e/fixtures/seed.js`（登录取 token + 资产/上架审核/调剂确认的 API 造数）。验收：`make test` 依赖护栏通过（`deps.yaml` 未变更）；`npx playwright install chromium` 后 fixture 可造出可用数据。

## 14. E2E 用例 — `frontend/e2e/`（新增）

- [x] 14.1 新增 3 条用例：`auth-landing.spec.js`（登录 → `toHaveURL(/\/report$/)` + 看板标题 + 侧边栏首项「统计报表」）、`asset-create-qrcode.spec.js`（新增资产 → 二维码弹窗可见 + 编号非空）、`pool-quick-apply.spec.js`（造数后卡片「快速申请」→ 提交 → 成功提示/列表刷新）。验收：三条用例单独运行与连续运行均通过，互不依赖顺序。
- [x] 14.2 新增 2 条用例：`transfer-workbench.spec.js`（造数 → 审批同意或驳回模板 → 卡片消失/分组计数 -1）、`report-export.spec.js`（点击「导出资产台账」→ `waitForEvent('download')` → 文件名匹配 `/\d{4}-\d{2}-\d{2}/`）。验收：五条用例全绿，总耗时 < 5 分钟；失败时 trace/screenshot 落在 `frontend/test-results/`。

## 15. 入口与文档 — `Makefile`

- [x] 15.1 `Makefile` 新增 `e2e:` target（`cd frontend && npx playwright test`）并加入 `.PHONY`；`docs/map.md` 的「验证入口」代码块补 `make e2e` 一行与「首次需 `cd frontend && npx playwright install chromium`」提示。验收：`make e2e` 从仓库根目录可执行；`make help`/`.PHONY` 无遗漏；文档说明与实际命令一致。

## 16. 验证

- [x] 16.1 后端验证：`make test`（含 guard：Layout 未改、权限码注册、前端权限码 ⊆ 路由）与 `make smoke` 全绿；`make lint` 的 go vet 无告警。验收：三条命令退出码 0，输出无 FAIL。
- [x] 16.2 前端验证：`make lint` 的前端 ESLint（含 menu-grouping）通过；`make e2e` 五条用例通过；手工核对三查——4 条口径原样落地、`git diff frontend/src/layout/Layout.vue` 为空、任务数 ≤30 且分组为文件优先。验收：命令输出与 `git diff` 结果均可复核。
