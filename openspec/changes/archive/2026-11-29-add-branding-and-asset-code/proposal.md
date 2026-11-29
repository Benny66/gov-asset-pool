# 提案：品牌视觉、导航次序、资产编码自动生成与 UI 冒烟

## Why

三期把一期「功能可用」、二期「交互好用」之后剩下的**基座默认痕迹**清掉，软件才能作为「公物仓」交付给客户，而不是交付一个叫 Base Admin 的脚手架。

具体四个缺口：

1. **品牌仍是基座默认**。`config.go` 的 `Name/Subtitle/Footer` 为空、`Logo: "logo.png"` 是通用占位图，登录后浏览器标签与登录页文案都落在 `Base Admin` 回退文案上；侧边栏还是基座蓝黑 `#001529`，与业务系统气质不符。
2. **菜单顺序不合用**。`router/index.js` 的 `children` 次序是一期/二期功能追加的自然结果：系统管理排在资产、公物仓之前，用户登录后第一屏看到的是「用户管理」。二期已把统计看板做出来，却没有把它放在首要位置；调剂组内「待办工作台」排在「调剂单」之后，而日常使用频次恰好相反。
3. **资产编号必须手填**，且全局唯一。用户要靠记忆或外部台账编号，录错、撞号、格式不统一是高频问题；导入时漏一列编号就整行失败。系统已经有单位编码、类别编码、时间与流水号这四类信息，完全具备自动生成条件。
4. **前端零 E2E**。二期做了大量交互增强（快捷键、草稿、二维码、工作台、导出），但验证只有后端 `make smoke`，前端关键路径完全靠人工点。三期要有一个可重复执行的浏览器级冒烟，把「点得通」变成事实。

## What Changes

- **品牌视觉（brand-identity）**：换专属 logo 与 favicon（深藏青圆角方 + 白色屋檐与三层货架线），默认品牌文案改为 `公物仓` / `国有资产业务管理平台` / `公物仓 · 国有资产业务管理平台`；沿用基座已有的「从 logo 提取主色 → 注入 `--brand-*` → 全站主题与登录页渐变跟随」机制，**不重写**颜色派生算法；侧边栏底色改为品牌深色端、选中项加品牌色高亮条；页脚展示新文案。
- **导航（menu-navigation）**：登录后**默认落地统计看板**——把 `resolveLanding()` 从「按角色分流」改为「按菜单声明顺序取第一个有权限的叶子」，看板排首位即有报表权限者自然落 `/report`，无报表权限者自动落到自己第一个可见页（不会撞 403）；菜单分组重排为 统计报表 → 资产管理 → 公物仓 → 调剂管理 → 消息中心 → 系统管理（系统管理必须最后），调剂组内「待办工作台」提到首位，系统管理组内新增「编码规则」叶子。
- **资产编码规则（asset-no-rule）**：新增字典类型 `asset_no_rule`（单条 item：`value`=模板，`remark`=参数 JSON），新增 `GET/PUT /api/assets/no-rule`、`POST /api/assets/no-rule/preview`（草稿预览）、`GET /api/assets/next-no` 四个接口；新建资产默认自动生成、可切手动改写，编辑仍不可改；批量导入编号留空则自动生成，填写则沿用并做唯一校验；新增配置页 `views/system/asset-no-rule/index.vue`。新增权限码 `assets:rule` 一枚。
- **UI 冒烟（ui-e2e）**：接入 `@playwright/test`（devDependency），`frontend/e2e/` 覆盖 5 条关键路径，`make e2e` 一键执行；测试跑在临时 SQLite 库上，不触碰 `backend/*.db`。

## Impact

- **后端**：`config/config.go`（品牌默认值）、`database/database.go`（字典种子 + 权限码注册）、`controllers/asset.go` 与 `controllers/system.go`（编号可空、规则接口）、`services/asset_service.go`（生成算法、导入留空生成）、`router/router.go`（3 条新路由）、`models/dict.go` 无需改结构（复用既有列）。
- **前端**：`assets/styles/global.css`（侧边栏覆盖与品牌变量消费）、`views/Login.vue`（style 段微调）、`router/index.js`（顺序 + 落地 + 新叶子）、`api/index.js`（3 个新接口）、`views/asset/list/index.vue`（自动/手动切换）、新增 `views/system/asset-no-rule/index.vue`、`package.json`（devDependency）、新增 `playwright.config.js` 与 `e2e/`。
- **不动**：`frontend/src/layout/Layout.vue`（`docs/map.md` 第 50 行 + `Test_LayoutMustNotHardcodeMenu` 硬禁）、`utils/colorExtract.js` 与 `stores/app.js` 的品牌派生链路、移动端/小程序、既有资产编号数据、响应协议与分页结构。
- **体量**：4 个能力域、21 条需求、40 条场景、30 条任务（L 档上限 40 场景 / 30 任务）。
- **风险**：唯一索引冲突重试是本期唯一并发敏感点；降级路径（规则缺失）已定义，存量资产编号完全不受影响。

## Non-Goals

- **不做暗色主题**。侧边栏变深不等于主题切换，不引入 `prefers-color-scheme` 或主题开关。
- **不做多租户 logo 上传**。品牌资源仍由部署侧放 `backend/static/` + 配置文件名，不提供后台上传与租户级覆盖。
- **不做编码规则多套并存**。全局只有一条规则，不按单位/类别配置多规则、不做规则版本与灰度。
- **不做跨端统一 VI**。移动端 `mobile/` 与小程序 `miniapp/` 的品牌、菜单、编码规则均不在本期范围，桌面 Web 端独立演进。
- **不扩业务功能**。不改资产/上架/调剂状态机，不新增业务实体、审批节点、报表指标；不修改 `Layout.vue`；除 Playwright（devDependency）外不新增依赖。
