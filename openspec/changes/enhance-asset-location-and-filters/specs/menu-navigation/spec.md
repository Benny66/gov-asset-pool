## MODIFIED Requirements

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
