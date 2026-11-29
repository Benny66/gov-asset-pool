# menu-navigation Specification

## Purpose

TBD - created by archiving change add-branding-and-asset-code. Update Purpose after archive.

## Requirements

### Requirement: 登录后默认落地为菜单首个可见页

根路由 `/` 的落地目标 MUST 仍由 `resolveLanding()` 按**菜单声明顺序**动态解析：按根路由 `children` 数组次序深度遍历叶子，返回第一个 `meta.permission` 为空或当前用户具备该权限码的叶子完整路径；全部不通过返回前端路由 `/403`（前端路由页，非 HTTP 状态码）。

- 新手入门分组位于消息中心之后，MUST NOT 改变任何既有角色的落地结果：`admin` / `asset_admin` / `transfer_auditor` 仍落 `/report`，`applicant` 仍落 `/asset/list`，`user` 角色仍落 `/report`。
- MUST NOT 为 `/report` 增加特判或降级链，MUST NOT 读取 `is_admin` / 角色名 / 用户名决定落地。
- `beforeEach` 的职责不变（未登录转 `/login`、无权限转 `/403`），MUST NOT 为引导新增守卫分支。

#### Scenario: 落地结果不变

- **WHEN** 分别以 `admin`、`applicant_demo` 登录
- **THEN** `admin` 落地 URL 为 `/report`
- **AND** `applicant_demo` 落地 URL 为 `/asset/list`（其无 `reports:view`，首个有权限叶子仍是资产档案）

### Requirement: 菜单分组顺序

`frontend/src/router/index.js` 根路由 `children` 的分组次序 MUST 为：统计报表 → 资产管理 → 公物仓 → 调剂管理 → 消息中心 → 新手入门 → 系统管理。系统管理 MUST 位于末位。

组内叶子次序 MUST 为：统计报表（资产看板）；资产管理（资产档案、资产盘点）；公物仓（共享池、上架管理）；调剂管理（待办工作台、调剂单）；消息中心（站内消息）；新手入门（新手引导）；系统管理（用户管理、角色管理、单位管理、权限管理、字典管理、**地点与部门**、编码规则、操作日志）。

- 系统管理组内「地点与部门」叶子 MUST 为 `path: 'place'`（完整路径 `/system/place`）、`meta.permission` 复用既有权限码 `orgs:view`（MUST NOT 新增权限码）、`meta.icon` MUST 使用 Element Plus 图标集中已存在的图标名，位置 MUST 在「字典管理」之后、「编码规则」之前。
- 除系统管理组新增该叶子外，既有 7 个分组的分组次序、各组内部叶子次序与权限码 MUST 保持不变；新手入门组 MUST 仍以 `path: ''` 的「新手引导」叶子满足可达性。
- 侧边栏 MUST 仍由 `Layout.vue` 依据该数组次序派生，MUST NOT 通过 CSS `order` 或前端二次排序伪造顺序。
- 两级分组结构约束不变：每个分组 MUST 有非空 `meta.title` 与 `meta.icon`、`children` 非空、且满足「存在 `path: ''` 的叶子」或「分组自身声明 `redirect`」之一；每个叶子 MUST 声明 `meta.title`、`meta.icon`、`meta.permission`。系统管理组 MUST 继续由分组自身的 `redirect: '/system/user'` 满足可达性。

#### Scenario: 侧边栏出现第七组且系统管理仍末位

- **WHEN** 以 `admin` 登录并查看侧边栏
- **THEN** 依次显示「统计报表、资产管理、公物仓、调剂管理、消息中心、新手入门、系统管理」
- **AND** 「新手入门」展开后仅有「新手引导」一项，「系统管理」仍为最后一项

#### Scenario: 系统管理组内新增地点与部门叶子

- **WHEN** 以 `admin` 登录并展开「系统管理」
- **THEN** 组内依次为「用户管理、角色管理、单位管理、权限管理、字典管理、地点与部门、编码规则、操作日志」，点击「地点与部门」进入 `/system/place`
- **AND** 以不持有 `orgs:view` 的账号登录时该叶子不出现，直接访问 `/system/place` 进入 `/403`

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
