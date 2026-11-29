# menu-navigation Specification

## ADDED Requirements

### Requirement: 登录后默认落地为菜单首个可见页

根路由 `/` 的落地目标 MUST 由 `resolveLanding()` 按**菜单声明顺序**动态解析，而非硬编码某一页面。解析规则：按根路由 `children` 的数组次序（即本期新菜单顺序：统计报表 → 资产管理 → 公物仓 → 调剂管理 → 消息中心 → 系统管理）深度遍历叶子，返回**第一个 `meta.permission` 为空或当前用户具备该权限码**的叶子完整路径；全部不通过时返回 `/403`。因此「有 `reports:view` 的用户落资产看板」是排序的自然结果，MUST NOT 写成对 `/report` 的特判。

`resolveLanding()` MUST 只依据 `localStorage` 中的 `permissions` 与路由 `meta.permission` 计算，MUST NOT 读取 `is_admin`、角色名或用户名。`router.beforeEach` MUST 保持既有职责（未登录转 `/login`、声明了权限码但无权限转 `/403`），MUST NOT 新增「从 `/report` 跳某页」之类的固定降级分支——落地兜底由 `resolveLanding()` 遍历统一承担。

#### Scenario: 有报表权限的用户落看板

- **WHEN** 具备 `reports:view` 的用户登录
- **THEN** 浏览器地址为 `/report`，页面标题为「资产看板 - 公物仓」，看板卡片与图表完成渲染

#### Scenario: 无报表权限的用户落到自己第一个可见页

- **WHEN** 不具备 `reports:view`、但具备 `assets:view` 的用户登录
- **THEN** 落地为 `/asset/list`，既不出现 403，也不跳到工作台

#### Scenario: 无任何可见菜单权限

- **WHEN** 用户的权限集合不满足任何叶子的 `meta.permission`
- **THEN** 落地为 `/403`，且不产生重定向循环

### Requirement: 菜单分组顺序

`frontend/src/router/index.js` 根路由 `children` 的分组次序 MUST 为：统计报表 → 资产管理 → 公物仓 → 调剂管理 → 消息中心 → 系统管理。系统管理 MUST 位于末位。侧边栏由 `Layout.vue` 依据该数组次序派生，MUST NOT 通过 CSS `order` 或前端二次排序伪造顺序。组内叶子次序 MUST 为：统计报表（资产看板）；资产管理（资产档案、资产盘点）；公物仓（共享池、上架管理）；调剂管理（待办工作台、调剂单）；消息中心（站内消息）；系统管理（用户管理、角色管理、单位管理、权限管理、字典管理、编码规则、操作日志）。

#### Scenario: 侧边栏自上而下顺序

- **WHEN** 管理员登录并展开全部菜单分组
- **THEN** 侧边栏依次显示「统计报表、资产管理、公物仓、调剂管理、消息中心、系统管理」，系统管理在最后一项

#### Scenario: 调剂组内工作台优先

- **WHEN** 用户展开「调剂管理」分组
- **THEN** 第一项为「待办工作台」（`/transfer/workbench`），第二项为「调剂单」（`/transfer`）

### Requirement: 分组结构合法且可达

调整顺序与新增叶子 MUST 保持两级分组结构：每个分组有非空 `meta.title` 与 `meta.icon`、`children` 非空、且满足「存在 `path: ''` 的叶子」或「分组自身声明 `redirect`」之一。调剂管理把「待办工作台」提到首位后，仍 MUST 由 `path: ''` 的「调剂单」叶子承担分组可达性，MUST NOT 依赖新增 `redirect`。叶子 MUST 声明 `meta.title`、`meta.icon`、`meta.permission`。`make lint` 的 `eslint-rules/menu-group.js` MUST 通过。

#### Scenario: 分组 URL 不 404

- **WHEN** 用户直接访问 `/transfer` 或 `/system`
- **THEN** 分别落到「调剂单」列表与「用户管理」，不出现 404 页面

#### Scenario: 空分组不留壳

- **WHEN** 某业务角色的权限集合使其个分组内叶子全部被过滤
- **THEN** 该分组标题整体不渲染，侧边栏不出现可展开的空壳分组

### Requirement: 编码规则菜单入口

系统管理分组内 MUST 新增叶子「编码规则」，路径为 `/system/asset-no-rule`（`path: 'asset-no-rule'`），位置 MUST 在「字典管理」之后、「操作日志」之前，`meta.permission` MUST 为新增权限码 `assets:rule`，`meta.icon` MUST 使用 Element Plus 图标集中已存在的图标名。

#### Scenario: 有权限可见、无权限隐藏

- **WHEN** 拥有 `assets:rule` 的用户与仅有 `assets:view` 的用户分别登录
- **THEN** 前者在系统管理组内看到「编码规则」，后者看不到该项且直接访问该 URL 进入 403
