## Context

一期 `add-asset-pool-mvp`、二期 `optimize-asset-pool-ux` 均已归档：Go/Gin/GORM/SQLite 三层后端、Vue3 + Element Plus + Pinia 前端，13 个能力域主规格在 `openspec/specs/`。三期是 **L 级**变更，只做四件事：品牌视觉、导航次序、资产编码自动生成、Playwright UI 冒烟，**不扩业务功能**。

已确认可复用的基座事实（本期不重造）：

- 品牌色链路已存在：`frontend/src/utils/colorExtract.js` 用 Canvas 取 logo 主色 → `deriveThemeVars` 派生 `--el-color-primary*` / `--brand-from` / `--brand-to` / `--brand-scrim-*` → 注入 `:root`；`stores/app.js` 的 `applyBrandTheme` 在 `fetchSystemInfo` 拿到 logo 后调用。样式里以 `var(--brand-*, 兜底)` 消费。**本期只换资源与默认文案，不动这条链路。**
- `GET /api/system/info` 下发 `name/subtitle/logo/favicon/footer/login_bg/login_bg_mobile`，favicon 缺省回退 logo，前端运行时注入 `<link rel="icon">`。
- 菜单顺序由 `router/index.js` 根路由 `children` 数组次序唯一决定，`Layout.vue` 的 `menus` computed 派生渲染（两级分组、按 `meta.permission` 过滤、空组丢弃）。
- 资产编号目前前端必填手填（`views/asset/list/index.vue:170-171`、rules:545），后端 `controllers/asset.go` 的 `binding:"required"`，服务层只做非空 + 唯一校验，**无任何生成逻辑**。
- 字典 `DictType{Code uniqueIndex}` + `DictItem{Label, Value size:100, Remark size:500}` 已承载结构化配置（二期用 `asset_category_fields` 的 `Remark` 存 JSON），本期沿用同一模式。

## Goals / Non-Goals

**Goals**

- 删除基座痕迹：品牌资源、默认文案、侧边栏/页脚气质统一为「公物仓」。
- 导航按使用频次重排，登录第一屏是资产看板；系统管理沉底。
- 资产编号默认自动生成、可手改、导入可留空；规则可在界面配置。
- 建立可重复执行的前端 5 条关键路径冒烟，日期文件名/二维码/审批这类「点得通」成为可验证事实。
- 全部落在既有表与字典里，零新表、零新业务实体。

**Non-Goals**

- 暗色主题、多租户 logo 上传、多套编码规则并存、跨端统一 VI、移动端/小程序适配。
- 重塑 `Layout.vue`、重写颜色派生算法、改资产/上架/调剂状态机。
- 除 `@playwright/test`（devDependency）外新增依赖。

## Decisions

### D1 品牌资源清单

| 源文件 | 目标路径 | 目标尺寸 | 说明 |
|---|---|---|---|
| `docs/brand/logo-512.png`（由 `docs/brand/make_logo.py` 生成） | `backend/static/logo.png` | 512×512 PNG | 覆盖基座占位图；正方形，侧边栏 `height:36px` 与登录页 `height:64px` 均按 contain 展示 |
| `docs/brand/favicon-64.png`（同脚本生成） | `backend/static/favicon.png` | 64×64 PNG | 深藏青实底，避免浏览器标签栏上透明底发飘 |

**为什么不用 AI 原始候选图直接缩放**：候选图线宽约占画布 1.7%，缩到侧边栏 36px 时线条宽度不足 1 像素，实测完全消失、退化成一块模糊深色方块（已用 36px 渲染对比验证）。`docs/brand/make_logo.py` 按同一设计语言（深藏青圆角方 + 白色屋檐 + 三层货架线）用 2048 超采样重绘，线宽提到 34/512（36px 时约 2.4px）、三层间距 62 大于线宽，保证小尺寸下仍有间隙。脚本可重跑，改色改比例只需改常量。

`backend/static/` 下 `logo.png` 为覆盖写入，`favicon.png` 为新增。`docs/brand/candidates/` 保留三张候选与最终稿，作设计过程留档。

`backend/config/config.go` 默认值段改成：

```go
App: AppConfig{
    Name:     "公物仓",
    Subtitle: "国有资产业务管理平台",
    Footer:   "公物仓 · 国有资产业务管理平台",
    Logo:     "logo.png",
    Favicon:  "favicon.png",
    LoginBg:  "", // 留空 → 登录页回退品牌色渐变
    LoginBgMobile: "",
},
```

`loadYAMLConfig` 只在非空时覆盖，因此部署侧 `config.yaml` 的自定义品牌仍优先，默认值改动不会覆盖既有部署（决策细节：这是「默认值」而非「强制值」）。

前端 `stores/app.js` 的 `systemName` 兜底文案 `'Base Admin'` 一并改为 `'公物仓'`（后端下发失败时不再露出基座名）。

登录页只做微调（`Login.vue` 的 `<style scoped>`）：`.brand-logo` 由 56px 提到 64px 并加 `border-radius: 12px`（与圆角方标识呼应），窄屏 48px；**不重写** `.login-brand` 的 `linear-gradient(var(--brand-from), var(--brand-to))` 与 `.brand-scrim`。`AppFooter.vue` 零改动——文案由后端下发，组件已按 `appStore.footer` 纯文本渲染，空值不渲染。

**看板图表配色跟随品牌**：`views/report/dashboard/index.vue` 第 225 行把「在用」写死为 `#409eff`（Element 默认蓝），换品牌后会与新主色脱节。改为 `var(--el-color-primary)`（`conic-gradient` 分段与 legend 的 `style="background"` 都支持 `var()`）。另两色 `#e6a23c`（闲置橙）、`#909399`（已调出灰）是**语义色不是品牌色**，保持不动。

### D2 侧边栏覆盖策略（不改 Layout.vue 的合规做法）

硬约束：`frontend/src/layout/Layout.vue` **一行都不能改**（`docs/map.md:50` 明令禁止；`backend/internal/guard/frontend_rbac_test.go` 的 `Test_LayoutMustNotHardcodeMenu` 把「菜单必须从路由派生」编译成会红的检查）。因此定制只能落在 `frontend/src/assets/styles/global.css`（全局、无 scoped 属性）。

需要覆盖的两个来源：

1. `<el-menu background-color="#001529" text-color="#a6adb4" active-text-color="#ffffff">` —— Element Plus 会把这些 prop 渲染成**行内样式/CSS 变量**，行内声明优先级高于任何选择器（除非 `!important`）。
2. `.aside { background-color:#001529 }` 写在 Layout 的 `<style scoped>` 里，编译后选择器是 `.aside[data-v-xxxxxxx]`，特异性 `(0,2,0)`。

选用的选择器与理由：

```css
/* 1) 侧边栏容器：scoped .aside[data-v-x] 是 (0,2,0)，
      用同权重会被样式加载顺序左右，故叠加一个类名到 (0,3,0) 稳定取胜，不必 !important。 */
.layout-container .aside.aside {
  background-color: var(--brand-to, #0d3b8c);
}

/* 2) 菜单根：background-color 是行内样式，唯一可靠覆盖手段是 !important。
      同时改 EP 的 CSS 变量，让子菜单标题/悬停态跟随（否则只有根节点变色）。 */
.layout-container .menu {
  --el-menu-bg-color: transparent;
  --el-menu-text-color: #c3cbd6;
  --el-menu-hover-bg-color: rgba(255, 255, 255, 0.08);
  --el-menu-active-color: #ffffff;
  background-color: transparent !important;
}

/* 3) 选中项高亮条：用伪元素避免 padding 抖动；颜色取品牌派生变量，不写死。 */
.layout-container .menu .el-menu-item,
.layout-container .menu .el-sub-menu__title { position: relative; }
.layout-container .menu .el-menu-item.is-active::before {
  content: '';
  position: absolute;
  left: 0; top: 0; bottom: 0;
  width: 3px;
  background: var(--brand-from, #1f6feb);
}
.layout-container .menu .el-menu-item.is-active {
  background-color: rgba(255, 255, 255, 0.10) !important;
}
```

要点：

- 深色底只用 `--brand-to`（logo 主色的深色端，等于「与 logo 同色系」）；不写死 `#001529`，也**不新增任何品牌 hex**。文字色 `#c3cbd6`、悬停 `rgba(255,255,255,.08)` 属中性可读性色，不是品牌色。
- 折叠态（64px）下高亮条为 3px 绝对定位，`el-menu--collapse` 的 popup 子菜单不受影响（它们挂在 body 下，不继承侧边栏变量，保持 EP 默认浅色——本期不处理，属可接受的既有行为）。
- 这是 **accepted 的耦合**：组件内联样式 + scoped 样式 + 全局覆盖三者叠加，比「改 Layout 引入 class 钩子」脆弱（EP 升级改内联方式即失效）。但它换来 `Layout.vue` 零改动与护栏通过，成本更低，且在 e2e 里用「侧边栏第一项文案 + 高亮条颜色」做视觉回归兜底（见 D6 用例 1）。

### D3 菜单最终顺序

`router/index.js` 根路由 `children` 顺序（系统管理必须最后）：

| # | 分组 path | 分组 title / icon | 组内叶子（顺序） | 可达性 |
|---|---|---|---|---|
| 1 | `report` | 统计报表 / `DataAnalysis` | 资产看板 `''`（`reports:view`） | `path:''` 叶子 |
| 2 | `asset` | 资产管理 / `Box` | 资产档案 `list`、资产盘点 `inventory` | `redirect: /asset/list` |
| 3 | `pools` | 公物仓 / `Shop` | 共享池 `''`、上架管理 `listings` | `path:''` 叶子 |
| 4 | `transfer` | 调剂管理 / `Switch` | **待办工作台 `workbench`**、调剂单 `''` | `path:''` 叶子（调剂单在其后，规则要求「存在」而非「首个」） |
| 5 | `notice` | 消息中心 / `Bell` | 站内消息 `''` | `path:''` 叶子 |
| 6 | `system` | 系统管理 / `Setting` | 用户管理 `user`、角色管理 `role`、单位管理 `org`、权限管理 `permission`、字典管理 `dict`、**编码规则 `asset-no-rule`**、操作日志 `log` | `redirect: /system/user` |

- 调剂组把「待办工作台」放首位后，`path:''` 仍在「调剂单」上，`eslint-rules/menu-group.js` 的可达性判断是 `groupChildren.some(path === '') || groupRedirect`，**不要求首个叶子**，故无需新增 `redirect`，`/transfer` 语义不变（仍是调剂单列表）。
- 「编码规则」叶子 `meta: { title: '编码规则', icon: 'Postcard', permission: 'assets:rule' }`。菜单以 `assets:rule` 过滤可见性（能改的人才需要看到）；页面读取接口用 `assets:view`，保存按钮再以 `v-permission="'assets:rule'"` 兜一层。

### D4 登录落地：按菜单顺序解析首个可见页

- 保留 `resolveLanding()`，但**语义从「按角色分流」改为「按菜单顺序遍历」**：读取 `routes` 根 `children`（即新的菜单顺序）深度遍历叶子，返回第一个「`meta.permission` 为空 或 `localStorage.permissions` 中包含该码」的叶子完整路径；全部不通过返回 `/403`。删除 `readStorageJSON()` 之外的旧分流逻辑（`is_admin` / `transfers:audit`+`reports:view` 组合判断）。
- 根路由写 `redirect: () => resolveLanding()`。登录页仍 `router.push('/')`，由重定向生效。
- **为什么不用「`redirect:'/report'` + 守卫降级到工作台」**：那是只降一级，`/transfer/workbench` 同样要求 `transfers:view`。只有 `assets:view` 的纯录入员会 `/report → /workbench → /403` 连撞两次。遍历式一次性解决所有权限组合，且**不需要维护降级链**。
- **为什么不需要新增守卫分支**：落地目标本身已经是「用户能进的第一页」，`beforeEach` 保持原职责即可（未登录转 `/login`、访问声明了权限码但无权限的 URL 转 `/403`）。
- **同源好处**：落地页与菜单顺序读同一个 `routes` 数组，以后调菜单次序，落地页自动跟随，不存在两处维护。
- `permissions` 从 `localStorage` 读（守卫与 `redirect` 函数都早于 store 初始化）；解析失败按空数组处理，走 `/403` 兜底，不抛错。

### D5 资产编码规则

#### D5.1 为什么复用字典而不建新表

- 规则是**全局单条**配置（模板 + 3 个参数），没有列表、没有历史版本、没有多租户。建表意味着新增 model、AutoMigrate、repository、CRUD 五个接口、权限码、前端列表页，收益只是「一条记录」的存储。
- 字典已有 `Code uniqueIndex` + `Value size:100` + `Remark size:500`，恰好覆盖「模板 ≤100 + JSON ≤500」；二期已用 `asset_category_fields` 的 `Remark` 存 JSON 数组并被生产验证，模式一致、维护面一致（管理员在字典页也能看到原始值）。
- 代价：模板与参数是「字符串里的 JSON」，没有数据库级约束。用服务层 `ValidateAssetNoRule()` 单点校验 + 配置页实时预览兜住，写入前必过校验；读取时 JSON 非法则降级为「未配置」。

#### D5.2 字典结构

| 字段 | 值 |
|---|---|
| `DictType.Code` | `asset_no_rule` |
| `DictType.Name` | 资产编码规则 |
| `DictType.Description` | 资产编号自动生成规则（单条：value=模板，remark=参数 JSON） |
| `DictItem.Label` | 资产编码规则 |
| `DictItem.Value` | 模板字符串，默认 `{ORG}-{CAT}-{YYYYMM}-{SEQ:4}`（≤100） |
| `DictItem.Remark` | 参数 JSON，默认 `{"seq_scope":"org_category","reset":"month","start":1}`（≤500） |
| `DictItem.Sort/Status` | 1 / 1 |

只允许一条 item：保存时若存在多条（历史误操作），取 `Sort ASC, ID ASC` 第一条为生效规则并在日志中告警；保存统一走「找到则更新、找不到则创建」。

#### D5.3 模板变量表

| 变量 | 含义 | 数据来源 | 说明 |
|---|---|---|---|
| `{ORG}` | 单位编码 | `orgs.code`（登录用户所属单位） | 缺失时渲染失败 |
| `{CAT}` | 类别编码 | 资产 `category_code` | 缺失时渲染失败（新增资产类别必填） |
| `{YYYY}` | 四位年 | 服务器当前时间 | `2006` 布局 |
| `{MM}` | 两位月 | 服务器当前时间 | `01`–`12` |
| `{DD}` | 两位日 | 服务器当前时间 | `01`–`31` |
| `{YYYYMM}` | 六位年月 | 服务器当前时间 | **口径补充**：默认模板使用 `{YYYYMM}`，而原变量表只列了 `{YYYY}`/`{MM}`；为使固定默认模板可解析，把 `{YYYYMM}` 作为 `{YYYY}{MM}` 的原子别名纳入合法变量集（只增不改，`{YYYY}`/`{MM}` 语义不变） |
| `{SEQ:N}` | 流水号，N ∈ [1,8] | 生成算法 | 必须存在且仅出现一次；补零到 N 位 |

模板中除变量外的字符只允许可见 ASCII（`A-Z a-z 0-9 - _ / .`），用于分隔；中文、空格、`{`/`}` 裸字符一律判非法（避免导入 Excel 与 URL 场景的歧义）。另有一条硬约束：`assets.asset_no` 列为 `size:64`，故 **渲染结果长度 MUST ≤64**，校验阶段用固定样例（单位码取 `SYS`、类别取 `electronic`、时间取当前月、流水取 `start`）预渲染并检查长度，超长直接报 400「模板过长，渲染结果超过 64 个字符」。

#### D5.4 参数 JSON schema

```json
{
  "seq_scope": "global | org | org_category",
  "reset": "never | year | month",
  "start": 1
}
```

| 字段 | 枚举/约束 | 语义 |
|---|---|---|
| `seq_scope` | `global` / `org` / `org_category` | 流水号去重范围：全库 / 本单位 / 本单位+本类别 |
| `reset` | `never` / `year` / `month` | 流水号归零周期 |
| `start` | 整数 ≥1，≤99999999 | 每个周期内的起始流水号 |

缺字段按默认值补齐（`org_category` / `month` / `1`），多余字段忽略；枚举外取值报 400。

**`reset` 与模板的自洽校验**（否则配置会「撒谎」）：重置周期是由模板里的日期变量**物理决定**的——模板没有 `{YYYYMM}` 就不可能按月重置。因此保存时强校验：

| `reset` | 模板必须包含 | 不满足时的提示 |
|---|---|---|
| `month` | `{MM}` 或 `{YYYYMM}` | 月重置要求模板包含 {YYYYMM} 或 {MM}，否则编号不会按月重置 |
| `year` | `{YYYY}`（或 `{YYYYMM}`） | 年重置要求模板包含 {YYYY} |
| `never` | 无要求 | — |

职责划分要在实现里写死：**`reset` 不参与取号 SQL 的过滤条件计算**（过滤靠模板渲染出的日期片段 LIKE），它只承担「配置校验 + UI 引导」两个职责。这样就不会出现「配置选了月重置、取号却不按月过滤」的语义分裂。

配置页对应交互：切换「重置周期」或编辑模板后，若两者不自洽，在预览区下方给黄色提示（不阻断输入），保存时才由后端返回 400；同时提供三个一键模板按钮——月重置 `{ORG}-{CAT}-{YYYYMM}-{SEQ:4}`、年重置 `{ORG}-{CAT}-{YYYY}-{SEQ:4}`、连续编号 `{ORG}-{CAT}-{SEQ:5}`，点击即填入模板并同步 `reset`。

#### D5.5 生成算法（含并发与重试）

实现落在 `services/asset_no_service.go`。取号用**正则精确提取流水号**，不用 SQL LIKE 匹配模板字面（模板允许 `_`，而 `_` 在 LIKE 里是单字符通配符，会误匹配）：

```
estimateAssetNo(tmpl, params, orgID, categoryCode) (string, error):
  width := ValidateAssetNoRule(tmpl, params)       // 变量白名单 / SEQ 唯一 / reset 自洽 / 长度 ≤64
  orgCode := assetNoOrgCode(orgID)                 // orgs.code，空则回退 O<org_id>
  now := time.Now()

  // 1) 范围过滤：单位/类别走列（不用编码字符串前缀，避免单位码变更导致历史编号失配）
  q := DB.Model(&Asset{})
  if params.SeqScope in {org, org_category}: q = q.Where("org_id = ?", orgID)
  if params.SeqScope == org_category:         q = q.Where("category_code = ?", categoryCode)
  nos := q.Pluck("asset_no")

  // 2) 把模板编译成「提取流水号」的正则：变量替换为当前值并 QuoteMeta 转义，
  //    {SEQ:N} 替换为捕获组 (\d+)。日期变量（{YYYYMM}/{YYYY}…）自然成为模式的一部分，
  //    因此跨月/跨年重置由模板物理决定，不需要额外的时段 SQL 条件。
  pattern := buildSeqPattern(tmpl, orgCode, categoryCode, now)
  maxTail := 0
  for no in nos:
      tail := pattern.Match(no)[1]              // 格式不符的历史行直接跳过，不报错
      maxTail = max(maxTail, Atoi(tail))

  // 3) 渲染候选并跳过已占用值（只读估算，不占号）
  seq := max(maxTail+1, params.Start)
  for i := 0; i < 1000; i++:
      candidate := render(tmpl, orgCode, categoryCode, now, seq+i, width)
      if len(candidate) > 64: return 模板过长
      if !DB.Where("asset_no = ?", candidate).Exists(): return candidate
  return ErrAssetNoConflict
```

- `reset` **不参与取号计算**，只承担「配置校验 + UI 引导」：保存时强校验 month 要求模板含 `{MM}`/`{YYYYMM}`、year 要求含 `{YYYY}`，否则配置会「撒谎」。跨月重置在实测中体现为：模板含 `{YYYYMM}` 时正则模式里的 `202611` 自动把 10 月的 `...-202610-0012` 排除，本月从 `0001` 重来。
- 并发：生成器只读估算，**写入方**用 `createAssetWithNoRetry()` 统一落库。SQLite 单写者 + `assets.asset_no` 唯一索引是最终防线；`database.DB.Create` 返回唯一约束冲突时（识别 `UNIQUE constraint` / `Duplicate entry`），重新取号并重置 `asset.ID=0` 后重试，最多 5 次，仍失败返回 `编码生成冲突，请重试或手动填写`。`CreateAsset` 与 `ImportAssets` 共用这个 helper，行为一致。
- 生成器四处复用：`CreateAsset`（编号为空）、`ImportAssets`（该行编号为空）、`GET /assets/next-no`（只读预览、不占号）、`POST /assets/no-rule/preview`（草稿预览、纯计算）。
- 手填编号路径保持现状（非空走原有唯一校验），不进入生成逻辑。

#### D5.6 默认规则

```json
{
  "template": "{ORG}-{CAT}-{YYYYMM}-{SEQ:4}",
  "params": {"seq_scope": "org_category", "reset": "month", "start": 1}
}
```

示例（单位 `SYS`、类别 `electronic`、2026 年 11 月第 8 条）：`SYS-electronic-202611-0008`。

#### D5.7 API 清单

| 方法 | 路径 | 权限码 | 参数 | 响应 `data` |
|---|---|---|---|---|
| GET | `/api/assets/no-rule` | `assets:view` | 无 | `{template, params:{seq_scope,reset,start}, preview, configured}` |
| PUT | `/api/assets/no-rule` | `assets:rule` | `{template, params}` | 保存后的同上结构（含新 `preview`） |
| POST | `/api/assets/no-rule/preview` | `assets:view` | `{template, params, category_code}` | `{preview, error}` |
| GET | `/api/assets/next-no` | `assets:view` | `category_code`（query，必填） | `{asset_no}` |

- 四条都是静态段，MUST 注册在 `assetGroup.GET("/:id")` 之前（既有注释已多次强调该顺序问题）。
- **为什么必须有 `POST /no-rule/preview`**：配置页要先看到「正在编辑、尚未保存」的模板效果。若复用 `GET /no-rule`，它读的是**已保存**规则，用户改了模板还没保存时预览永远停留在旧规则上，等于预览失效。预览接口纯计算、不写库、无副作用，与保存校验共用同一个渲染器，避免前后端两套逻辑漂移。
- `preview` 用当前登录用户单位渲染，取号时用「当前最大尾号 +1」的**只读估算**，不占号，故展示值可能与最终值不同——前端文案必须写「保存时生成」。
- 校验失败统一 `utils.Fail(c, 400, <中文原因>)`；读取时字典缺失仍 `code=200` 且 `configured=false`。

#### D5.8 前端资产表单改动（`views/asset/list/index.vue`）

- 新增 `noMode`（`'auto' | 'manual'`，默认 `'auto'`）与 `noPreview`。
- 新增态：`auto` 时编号输入框 `disabled` 并显示 `noPreview`，旁注「保存时自动生成」；`manual` 时可编辑且 `rules.asset_no` 必填生效。
- 提交：`auto` 传 `asset_no: ''`（后端生成，彻底避免「预览值与实际值不一致/撞号」）；`manual` 传输入值。成功后用响应里的 `asset_no` 打开二维码弹窗。
- 编辑态：`noMode` 隐藏，编号仍 disabled，`UpdateAsset` 继续拒绝 `asset_no`。
- 类别变化时（新增态）重新调 `GET /assets/next-no?category_code=xx` 刷新预览；接口失败只清空预览，不阻断填写。

#### D5.9 权限码

新增且仅新增 `assets:rule`（读取复用 `assets:view`）：

| 位置 | 动作 |
|---|---|
| `backend/database/database.go` 的 `initBaseData` 权限声明块（`// 【gen:permissions】` 锚点之后，紧跟 `assets:export`） | 追加 `{Name: "配置编码规则", Code: "assets:rule", Type: "api", Sort: 0, Status: 1}`；`Sort` 写 0 即可——`syncPermissions` 运行时以「当前最大 Sort 递增」覆盖，MUST NOT 依赖声明值 |
| `backend/router/router.go` | `assetGroup.PUT("/no-rule", middleware.PermissionRequired("assets:rule"), controllers.UpdateAssetNoRule)` |
| `initBaseData` 的角色种子 `asset_admin.Codes` | 追加 `"assets:rule"`（管理员角色由「分配全部权限」自动获得） |
| `frontend/src/router/index.js` 编码规则叶子 | `meta.permission: 'assets:rule'` |
| 配置页保存按钮 | `v-permission="'assets:rule'"` |

护栏联动：`Test_PermissionCodesRegisteredInBaseData`（router ⊆ initBaseData）与 `Test_FrontendPermissionCodesRegisteredInBackend`（frontend ⊆ router）都必须在 `make test` 通过；前端权限码扫描正则 `['"`]([a-z_][a-z0-9_]*:[a-z_][a-z0-9_]*)['"`]` 会把任何引号包裹的 `词:词` 当权限码，故配置页里**不得**出现 `'auto:manual'`、`'year:month'` 这类字面量，标识一律用连字符/下划线（`auto-manual`、`reset-month`）。

### D6 Playwright 设计

- 依赖：`frontend/package.json` 的 `devDependencies` 增加 `"@playwright/test": "^1.4x"`。**`deps.yaml` 不登记**：登记表口径只扫 `go.mod` 主 require 与 `package.json` 的 `dependencies`（跳过 devDependencies），若登记反会被「僵尸条目」判红。验收时以 `deps.yaml` 未变更为正确。
- 目录：`frontend/playwright.config.js`、`frontend/e2e/*.spec.js`、`frontend/e2e/fixtures/seed.js`（API 造数）、`frontend/e2e/global-teardown.js`（删临时库）。
- `webServer` 两个进程（数组形式）：

```js
const DB_FILE = path.join(os.tmpdir(), `gov-asset-e2e-${process.pid}.db`)
const BACKEND_PORT = 18080
const FRONTEND_PORT = 15173

webServer: [
  {
    command: 'go run main.go',
    cwd: path.resolve(__dirname, '../backend'),
    url: `http://127.0.0.1:${BACKEND_PORT}/api/system/info`,
    env: {
      GOV_ASSET_POOL_SERVER_PORT: String(BACKEND_PORT),
      GOV_ASSET_POOL_DB_DSN: DB_FILE,
      GOV_ASSET_POOL_GIN_MODE: 'release',
    },
    reuseExistingServer: false,
    timeout: 120000,
  },
  {
    command: `npm run dev -- --port ${FRONTEND_PORT} --strictPort`,
    url: `http://127.0.0.1:${FRONTEND_PORT}`,
    env: { VITE_API_BASE: `http://127.0.0.1:${BACKEND_PORT}` },
    reuseExistingServer: false,
    timeout: 120000,
  },
]
```

- `use: { baseURL: 'http://127.0.0.1:15173', trace: 'retain-on-failure', screenshot: 'only-on-failure' }`，`retries: process.env.CI ? 2 : 0`，`workers: 1`（共用同一个后端库，串行避免造数互相干扰），`reporter: [['list']]`。
- `globalTeardown: './e2e/global-teardown.js'`：unlink `DB_FILE` 及 `-wal`/`-shm`；`DB_FILE` 通过环境变量传给 teardown（`process.env.E2E_DB_FILE` 在 config 里先赋值）。
- 造数（`fixtures/seed.js`）：`request.post('/api/auth/login')` 取 token → 带 `Authorization` 调既有接口。**必须跨单位**，因为 `CreateTransfer` 拒绝「申请本单位资产」、`CreatePoolListing` 只接受 `idle` 资产：

  1. admin 登录 → `POST /api/orgs` 建第二单位（如 `code=E2E`）→ `GET /api/roles` 取 `applicant` 角色 ID → `POST /api/users` 建该单位用户（固定密码）→ `POST /api/assets`（空编号，走自动生成）→ `PUT /api/assets/:id/status` 置 `idle` → `POST /api/pools/listings` → `PUT /api/pools/listings/:id/audit` 通过；
  2. 用例 3 以前述第二单位用户登录，在共享池对 admin 单位的上架卡片点「快速申请」；
  3. 用例 4 由该用户 `POST /api/transfers`（listing_id）→ admin `PUT /api/transfers/:id/confirm` 进入 `pending_audit`，再由 admin 在工作台审批；
  4. 用例 5 只需 admin 登录（空台账导出同样合法，断言在文件名）。

  每条用例用自己的唯一后缀（时间戳）建数据，`workers: 1` 串行执行，互不踩踏。
- 5 条用例的断言点（与 `specs/ui-e2e` 一一对应）：

| 用例 | 文件 | 关键断言 |
|---|---|---|
| 登录落看板 | `auth-landing.spec.js` | `expect(page).toHaveURL(/\/report$/)`；看板标题可见；侧边栏第一项文案为「统计报表」 |
| 新建资产弹二维码 | `asset-create-qrcode.spec.js` | 保存后 `.el-dialog` 可见且标题含「二维码」；弹窗文本匹配 `/[A-Za-z0-9-]{4,}/` 的编号 |
| 共享池快速申请 | `pool-quick-apply.spec.js` | 点击卡片「快速申请」→ 提交 → `ElMessage` 成功文案出现，卡片按钮变为已申请/列表刷新 |
| 工作台审批 | `transfer-workbench.spec.js` | 审批前卡片存在；执行同意（或驳回模板）后卡片消失或分组计数 -1 |
| 报表导出 | `report-export.spec.js` | `page.waitForEvent('download')` 命中，`download.suggestedFilename()` 匹配 `/\d{4}-\d{2}-\d{2}/` |

- 首次安装：`cd frontend && npx playwright install chromium`（浏览器二进制不入库）；CI 若无缓存需先跑该命令。`Makefile` 增 `e2e: cd frontend && npx playwright test` 并加入 `.PHONY`；`docs/map.md` 「验证入口」代码块补 `make e2e` 一行与首次安装提示。

### D7 兼容与回滚

| 场景 | 行为 |
|---|---|
| 存量资产编号 | 完全不参与生成，不迁移、不改写；仅「取最大尾号」时被读取，解析失败跳过 |
| 规则缺失（字典被删/JSON 非法） | `GET /no-rule` 返回 `configured=false`（200）；新增资产若前端仍传空编号 → 400「未配置编码规则，请手动填写资产编号」；前端自动模式降级为手动并提示；导入空编号行判失败并给同一原因 |
| 规则改窄（如 `seq_scope` 从 `org_category` 改 `global`） | 只影响后续生成；历史编号格式不变，可能产生「与历史重复的最大值」→ 生成时逐个跳过已存在值 |
| 品牌回滚 | 恢复 `backend/static/logo.png` 与 `config.go` 默认文案即可；侧边栏样式随 `--brand-to` 变化，无需回滚 CSS |
| 菜单顺序回滚 | 单文件 `router/index.js` 数组次序调整，无数据依赖 |
| E2E 回滚 | 删除 `e2e/`、`playwright.config.js`、devDependency 与 `make e2e` target，不影响运行时代码 |

### D8 体量说明

- 能力域 4 个：`brand-identity`（5 需求 / 9 场景）、`menu-navigation`（5 / 9）、`asset-no-rule`（7 / 14）、`ui-e2e`（4 / 8）。
- 合计 **21 条需求 / 40 条场景**，压线 L 档上限（≤40 场景）。
- 任务 30 条（≤30），按「文件优先」分 16 组，每组一个主文件；新增 12 个文件（`backend/static/favicon.png`、`backend/services/asset_no_service.go`、`views/system/asset-no-rule/index.vue`、`playwright.config.js`、`e2e/global-teardown.js`、`e2e/fixtures/seed.js`、`e2e/` 下 5 个用例），其余均为既有文件改动。
