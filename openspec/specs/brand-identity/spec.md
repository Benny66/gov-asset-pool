# brand-identity Specification

## Purpose

TBD - created by archiving change add-branding-and-asset-code. Update Purpose after archive.

## Requirements

### Requirement: 专属品牌资源

系统 MUST 以「深藏青圆角方底 + 白色屋檐与三层货架线」的专属标识替换基座占位图，产出两份静态资源：`backend/static/logo.png`（正方形，长边 256px）与 `backend/static/favicon.png`（正方形，长边 64px），均放在 `backend/static/` 下由既有的 `/static/<file>` 路由提供。资源 MUST 为 PNG 且带透明或纯色底，MUST NOT 引入 SVG 内联字符串或前端打包产物中的副本。favicon MUST 由运行时的 `GET /api/system/info` 下发后动态注入 `<link rel="icon">`，`index.html` MUST NOT 写死图标路径。

`GET /api/system/info` 下发的 `logo`/`favicon`/`login_bg` URL MUST 携带文件 mtime 指纹查询参数（`?v=<unix 秒>`，文件不存在时省略）。原因：前端品牌主题缓存键包含 logo URL，且浏览器对静态资源走 HTTP 缓存——若同名文件被覆盖而 URL 不变，两者都会持续命中旧值，表现为「换了 logo 却仍显示旧图、菜单仍是旧的品牌色」。带指纹后同名覆盖即可生效，无需改文件名。

#### Scenario: 新 logo 与 favicon 生效

- **WHEN** 部署侧用新资源覆盖 `backend/static/logo.png` 与 `backend/static/favicon.png`，并重启后端
- **THEN** 登录页与侧边栏显示新标识，浏览器标签显示新 favicon，且 `/static/logo.png` 返回 200；即使部署前后文件名相同、浏览器此前已缓存旧图与旧品牌色，也 MUST 显示新图与新品牌色（靠 URL 上的 mtime 指纹使缓存失效）

#### Scenario: 资源缺失不影响登录

- **WHEN** `backend/static/logo.png` 不存在导致图片加载失败
- **THEN** 登录页回落为文字标识，页面不白屏，主题回落基座默认色，控制台仅记录一条加载失败告警

### Requirement: 默认品牌文案

系统 MUST 在 `backend/config/config.go` 的 `AppConfig` 默认值中写入 `Name="公物仓"`、`Subtitle="国有资产业务管理平台"`、`Footer="公物仓 · 国有资产业务管理平台"`、`Favicon="favicon.png"`，并保持 `Logo="logo.png"`、`LoginBg`/`LoginBgMobile` 为空（空值回退品牌色渐变）。`config.yaml` 中显式配置的非空值 MUST 仍然优先，MUST NOT 因默认值改动而覆盖部署侧品牌定制。

#### Scenario: 零配置启动即品牌化

- **WHEN** 删除或不存在 `config.yaml`，后端以默认配置启动
- **THEN** `GET /api/system/info` 返回 `name=公物仓`、`subtitle=国有资产业务管理平台`、`footer=公物仓 · 国有资产业务管理平台`、`logo` 以 `/static/logo.png` 开头、`favicon` 以 `/static/favicon.png` 开头（两者可带 `?v=<mtime>` 指纹参数，断言按前缀匹配）

#### Scenario: 配置文件覆盖默认文案

- **WHEN** `config.yaml` 的 `app.name` 配置为其他值
- **THEN** 接口返回配置中的值，页面标题与登录页标题跟随该值，回退文案 `Base Admin` 不再出现

### Requirement: 品牌色派生沿用既有机制

全站主题色、登录页渐变与品牌区遮罩 MUST 继续由 `frontend/src/utils/colorExtract.js` 的「提取 logo 主色 → `deriveThemeVars` → 注入 `:root` 的 `--brand-from` / `--brand-to` / `--brand-scrim-from` / `--brand-scrim-to`」链路产出，由 `stores/app.js` 的 `applyBrandTheme` 在拿到 logo 后调用。本期 MUST NOT 修改该工具的算法、常量或导出接口，MUST NOT 在组件或样式表中新写品牌色十六进制值，新增样式 MUST 通过 `var(--brand-*, <兜底>)` 取色。

#### Scenario: 换 logo 自动换主题

- **WHEN** 部署侧替换 logo 为新主色的图片并刷新页面
- **THEN** Element Plus 主色按钮、侧边栏选中高亮条与登录页渐变同步变化，无需改任何 CSS

#### Scenario: 主色提取失败回退

- **WHEN** logo 为纯灰或全透明导致主色提取返回空
- **THEN** 主题变量被清除，全站回落各 CSS 的 `var()` 兜底色，页面功能不受影响

### Requirement: 侧边栏品牌化定制

侧边栏底色 MUST 改为品牌深色端（取自 logo 派生变量 `--brand-to`，兜底 `#0d3b8c`），菜单文字与悬停态 MUST 保持可读对比度，当前路由对应菜单项 MUST 在左侧显示 3px 宽的品牌色高亮条（取 `--brand-from`）。定制 MUST 全部写在 `frontend/src/assets/styles/global.css`，MUST NOT 修改 `frontend/src/layout/Layout.vue`（含其 `<style scoped>` 块）：`docs/map.md` 第 50 行禁止改该文件，且 guard 测试 `Test_LayoutMustNotHardcodeMenu` 会拦截菜单硬编码。该约束为 accepted 的耦合：组件内联的 `background-color="#001529"` 与 scoped 类名只能由全局样式覆盖，覆盖方式的取舍见 `design.md` 的「侧边栏覆盖策略」。

#### Scenario: 侧边栏底色与选中高亮

- **WHEN** 已登录用户停留在 `/report` 资产看板
- **THEN** 侧边栏底色为品牌深色端，「统计报表 → 资产看板」项左侧出现品牌色高亮条，其余项为中性浅灰文字

#### Scenario: 折叠态与悬停不破版

- **WHEN** 用户点击折叠按钮把侧边栏收至 64px，并在菜单项上悬停
- **THEN** 高亮条与悬停底色仍正确显示，不出现横向滚动条或文字溢出

### Requirement: 页脚品牌文案

页脚 MUST 展示接口下发的 `footer` 文案（默认 `公物仓 · 国有资产业务管理平台`），`footer` 为空时 MUST NOT 渲染占位或空容器。文案 MUST 以纯文本渲染，MUST NOT 解析 HTML。

#### Scenario: 页脚展示新品牌文案

- **WHEN** 用户登录后进入任一业务页
- **THEN** 内容区底部显示「公物仓 · 国有资产业务管理平台」，登录页右栏底部显示同一文案
