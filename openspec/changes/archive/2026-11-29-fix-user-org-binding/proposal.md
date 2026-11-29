## Why

用户管理页**当前无法创建任何用户**，是功能性阻断（用户已实测截图确认）。

根因是一条前后端字段断层：

- 后端自「账号归属唯一单位」起就要求账号必须归属一个启用单位：`CreateUser`（`backend/controllers/user.go`）接收 `org_id`，`services.CreateUser` 先调 `EnsureOrgEnabled(user.OrgID)`，`orgID == 0` 直接返回「请选择有效单位」。
- 前端 `frontend/src/views/system/user/index.vue` 的表单至今没有「单位」字段，`form` 里只有 `id/username/password/real_name/email/phone/status/role_ids`，提交 payload 也不含 `org_id`。

于是前端永远发 `org_id = 0`（Go `uint` 零值），后端必判无效 → 新增用户 100% 失败。同时用户列表虽然后端已 `Preload("Org")` 返回了 `org` 对象，前端却没有展示列，管理员看不出账号归属单位，也无从判断该给谁改。

这是一个**前端补齐缺口**的修复，不是新能力建设：后端接口、权限码、数据结构都已就绪。

## What Changes

1. **用户表单新增「单位」字段**（`org_id`，位置在「角色」之前），必填；提交前在前端拦截未选单位，避免白跑一趟后端才报错。
2. **单位下拉只列启用单位**（`status=1`），与后端 `EnsureOrgEnabled` 的判定口径一致。
3. **按身份区分可选范围**：
   - 超级管理员（`is_admin=1`）可选全部启用单位；
   - 非超管单位字段不可编辑，恒为当前登录账号所属单位（`userInfo.org_id`），防止从界面越权把账号建到别的单位。
4. **编辑用户回填并允许改单位**（仅超管可改到任意单位），不改单位直接保存时不得把 `org_id` 写成 0。
5. **用户列表新增「单位」列**，取接口已有的 `row.org.name`，空值显示占位「—」。

不改后端代码、不改权限码、不新增接口。后端仍为最终判定者，前端校验只是体验优化。

## Capabilities

### New Capabilities

无。本次不引入新能力。

### Modified Capabilities

- `org-and-user`：既有「账号归属唯一单位」只定义了服务端口径（必须在建号/改号时校验 `org_id` 指向启用单位），未定义**管理界面如何让操作者指定这个单位**。本次为该能力补充界面层需求：表单的单位必填选择、按身份限定可选范围、编辑回填与变更、列表单位展示，以及前后端校验职责的边界。

## Impact

**改动文件**

- `frontend/src/views/system/user/index.vue`（唯一代码改动文件）：表单新增单位字段、列表新增单位列、`openCreate`/`openEdit` 回填、`handleSubmit` 校验与 payload。

**复用、不改动**

- `frontend/src/api/index.js`：`getAllOrgs()`（`GET /orgs/all`）、`getUserInfo()`（`GET /auth/info`）、`createUser`/`updateUser` 签名已够用，payload 由页面直接透传。
- `frontend/src/stores/app.js`：`userInfo.org_id`、`isAdmin` getter、`hasPermission` 已够用。
- 后端 `controllers/user.go`、`services/user_service.go`、`services/org_service.go`、`router/router.go`、`database/database.go`：零改动。

**接口契约**

- `GET /api/orgs/all` 返回 `{code, message, data: {list: Org[], regions: string[]}}`，`list` 仅含 `status=1`，按 `sort asc, id asc` 排序。要求权限码 `orgs:view`（`is_admin` 直通）。前端取 `data.list`。
- `POST /api/users` 新增入参 `org_id`（uint）；`PUT /api/users/:id` 入参 `org_id` 为 `*uint`（不传即不改）。字段名统一为 `org_id`，与后端 JSON tag 一致。
- `GET /api/users` 列表每行含 `org_id` 与 `org: {id, name, ...}`（已 `Preload("Org")`，`omitempty`）。

**受影响角色**

- 超级管理员：正常建号/改号。
- 非超管但持有 `users:view`/`users:create`/`users:edit` 的自定义角色：可在本单位内建号，不能跨单位。

**影响面**

- 无数据库变更、无迁移、无新增依赖、无版本兼容问题。
- 移动端 / 小程序不涉及（用户管理仅 Web 端）。
