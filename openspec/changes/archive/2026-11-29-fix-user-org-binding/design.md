## Context

**现状（已核实，不需要重新排查）**

- 后端账号模型已强制归属单位：`models.User.OrgID uint json:"org_id"`、`Org *Org json:"org,omitempty"`；`services.CreateUser` 第一句即 `EnsureOrgEnabled(user.OrgID)`，`orgID == 0` 返回「请选择有效单位」；`services.UpdateUser` 在 `updates["org_id"]` 存在时同样校验。
- 后端接口已就绪：`GET /api/users` 已 `Preload("Org")`；`PUT /api/users/:id` 的 `OrgID *uint` 支持更新；`GET /api/orgs/all` 返回 `{list, regions}` 且 `list` 已按 `status=1` 过滤、按 `sort asc, id asc` 排序。
- 前端 API 封装已就绪：`api/index.js` 已有 `getAllOrgs()`、`getUserInfo()`、`createUser`、`updateUser`。
- 断点只在页面：`views/system/user/index.vue` 的 `form` 无 `org_id`，`payload` 无 `org_id`，列表无单位列。

**关键约束**

- 后端零改动（口径 4）：不新增接口、不动权限码、不动 `EnsureOrgEnabled`。
- 权限事实：`GET /orgs/all` 要求 `orgs:view`，`is_admin` 在 `middleware.PermissionRequired` 里直通；内置角色 `asset_admin` 的权限码清单**不含** `orgs:view`，也不含 `users:view`/`users:create`。
- 登录态 `userInfo` 含 `org_id`（`services.Login` 的 `ginUser.OrgID` 已下发）但**不含单位名称**；`GET /auth/info` 走 `services.GetUser`（`Preload("Org")`）会带出 `user.org.name`。
- 现有页面风格：表单没有 `ref`/`rules`，全靠 `handleSubmit` 里手写 `ElMessage.warning` + `return`（例如用户名为空）。

## Goals / Non-Goals

**Goals**

1. 让新增用户可用：表单有「单位」、能选中、能提交、建号成功。
2. 单位候选与后端判定同口径：只列 `status=1`。
3. 按身份收窄可选范围：超管任选启用单位，非超管锁死自己单位。
4. 编辑能回填、能改、不改不动（不写 0）。
5. 列表能看出账号归属单位。

**Non-Goals**

1. 不修改后端任何代码（`backend/controllers/`、`backend/services/`、`backend/router/`、`backend/models/`、`backend/database/`）。
2. 不做服务端跨单位越权强制：非超管的限制只落在 UI，直接构造请求仍可把账号建到别的单位；本期不动后端，列为已知缺口。
3. 不改 `frontend/src/api/index.js`（现有封装够用），不改 `stores/app.js`，不改权限体系与权限码。
4. 不在用户列表增加「按单位筛选」查询控件（后端 `GET /users?org_id=` 已支持，UI 留待后续）。
5. 不涉及移动端 / `miniapp`。
6. 不重启「用户表单草稿自动保存」等 ux-platform 既有能力，本页原本没有草稿机制。

## Decisions

### D1 单位候选复用 `GET /api/orgs/all`，不新增接口

**决策**：超管打开弹窗时调 `getAllOrgs()`，取 `res.data.list` 作为下拉选项。

**备选与否决理由**

- 新增 `GET /api/orgs/enabled`（仅需登录）：与口径 4「不新增接口」直接冲突，否决。
- 复用 `GET /api/orgs`（分页列表）：带分页与 `orgs:view`，需自行翻页聚合，且分页接口默认含停用单位，反而要多写过滤，否决。
- 前端硬编码单位列表：不可接受，单位随时可增删，否决。

`/orgs/all` 语义就是「启用单位下拉」，且 `asset/list/index.vue` 已在用同一封装与 `res.data.list` 结构，照抄即可。

### D2 非超管模式不调 `orgs/all`，单位取值走登录态

**决策**：`appStore.isAdmin` 为真才调 `getAllOrgs()`；非超管用 `appStore.userInfo.org_id` 作为固定值，单位名称通过既有 `getUserInfo()`（`GET /auth/info`，仅需登录）取 `data.user.org?.name`，取不到时退化为显示「本单位」。

**备选与否决理由**

- 无论身份都调 `getAllOrgs()`：非超管若没有 `orgs:view` 会拿到 HTTP 403（内置 `asset_admin` 正是这种情况），响应拦截器会弹错误 toast，用户会看到莫名报错；`asset/list/index.vue` 里已经用 `hasPermission('orgs:view')` 守卫规避过同一问题。否决。
- 用 `hasPermission('orgs:view')` 守卫，有权限才允许选单位：会把「能否选单位」的判据从身份变成权限，与口径 1（按 `is_admin` 区分）不一致，且持有 `orgs:view` 的非超管也会被放开，否决。
- 非超管单位名称也调 `getAllOrgs()`：同上 403 问题，否决。

这样非超管路径完全不依赖 `orgs:view`，场景可达性不靠权限配置碰运气。

**实现侧补充（同一原则延伸到 `roles:view`）**：`onMounted` 既有的 `getAllRoles()`（`GET /api/roles/all`，要求 `roles:view`）同样 MUST 加 `appStore.hasPermission('roles:view')` 守卫 + `try/catch`。原因同上：无 `roles:view` 的非超管会拿到 HTTP 403，而 `getAllRoles` 的签名没有 `skipGlobalError`（本期禁改 `api/index.js`），403 会弹全局错误 toast 并中断 `onMounted`，把后面的单位加载一起带走。**顺序要求**：`loadOrgOptions()` 必须先于该守卫执行，否则非超管会话的单位数据永远加载不到。

### D3 非超管用 `disabled` 的 `el-select`（单选项）而非只读文本

**决策**：模板保持一个 `el-select`，通过 `:disabled="!isAdmin"` 控制可编辑性；非超管时 `orgOptions` 只注入自己单位一项。

**理由**：`v-model="form.org_id"` 只有一条绑定路径，`payload` 组装与回填逻辑不必分两套；禁用态下 Element Plus 仍正常展示 label，视觉上清楚是「不可改」而不是「没填」。

**备选与否决理由**：`v-if` 切换 `span` 与 `el-select` 两套模板——多一个分支就多一处可能与回填逻辑不同步的地方，S 级变更不值得，否决。

### D4 停用单位的回填：追加一个不可选的回填项，并强制改选

**决策**：编辑时若 `row.org.status === 0`（或 `row.org` 存在但不在启用候选里），把 `{id: row.org_id, name: `${row.org.name}（已停用）`, disabled: true}` 追加进 `orgOptions`，令回填能显示原单位名。同时把 `orgDisabledOriginal` 置真，`handleSubmit` 在「仍为原停用单位」时拦截并提示「原单位已停用，请重新选择单位」，不发请求。

**理由**：若不追加该项，`el-select` 只能显示裸 `id`；若允许原值提交，后端 `EnsureOrgEnabled` 会返回业务码 400「请选择有效单位」，整次编辑失败且提示与本字段无关，用户难以理解。前端先拦住，把错误定位到单位字段。

**备选与否决理由**：允许提交原停用单位、把后端报错原样透出——体验差且会连带丢失本次其他字段的修改意图，否决。

### D5 校验沿用现有手写 `ElMessage` 风格，不引入 `el-form` `ref` + `rules`

**决策**：在 `handleSubmit` 开头按既有写法插入单位校验（`if (!form.org_id) { ElMessage.warning(...); return }`），并让该 `return` 发生在 `submitting.value = true` 之前。

**理由**：文件当前全部校验都是这个写法，引入 `ref` + `rules` 会把一处小改扩散成整个表单的改造，增加回归面。且「不发请求」这一验收点只要求 `return` 在 `await` 之前，手写即可满足。

**备选与否决理由**：改用 `el-form` `rules` 实现必填星号与红框——视觉更好，但要重排整个表单属性，超出 S 级范围，否决；必填星号用 `el-form-item required` 标记性价比更高（与「用户名」一致）。

### D6 不改 `api/index.js`

**决策**：`createUser(payload)` / `updateUser(id, payload)` 直接把含 `org_id` 的对象透传；`getAllOrgs()`、`getUserInfo()` 原样使用。

**理由**：三个函数都是无字段约束的透传，改签名只会引入无谓的跨文件改动。因此本次代码改动**只有一个文件**。

### D7 列表单位列取 `row.org.name`

**决策**：在「角色」列前插入 `<el-table-column label="单位" width="160">`，模板内 `row.org?.name || '—'`。

**理由**：接口已 `Preload("Org")` 并带 `omitempty`，`org_id=0` 的历史数据 `org` 为 `null`，必须给占位，否则出现空白列让人以为渲染失败。

### D8 提交的 `org_id` 来源按「新增 / 编辑」区分（不要合并成一条规则）

**决策**

- 新增：非超管取 `appStore.userInfo.org_id`（防越权把账号建到其他单位）；超管取 `form.org_id`。
- 编辑：非超管取**被编辑用户在打开弹窗时的原始 `org_id`**（`openEdit` 时存入独立 ref，不读 `form.org_id`，防 DevTools 篡改）；超管取 `form.org_id`。

**理由**：防篡改要防的是「非超管把账号**建到**别的单位」，不是「把别人的账号**搬到**自己单位」。编辑场景下被编辑用户的归属是既有事实，非超管无权改变。若编辑分支也强行取登录者单位，非超管保存他单位用户就会静默把该用户挪到自己单位（实测 `org_id 6→8`），直接违反规格「非超管 MUST 保持用户原单位不变」。

**备选与否决理由**：两个分支统一取 `userInfo.org_id`（原 tasks 写法）——实现最省事但语义错，已实测踩坑，否决；编辑时干脆不传 `org_id`——`UpdateUser` 的 `OrgID *uint` 仅在传值时更新，看似安全，但会让「单位停用需改选」的拦截与「不改单位回传原值」的验收点失去可观测性，否决。

## Risks / Trade-offs

| 风险 | 影响 | 缓解 |
|---|---|---|
| R1 非超管限制仅在 UI，直接构造 `POST /api/users` 仍可把账号建到其他单位 | 存在服务端越权缺口（既有问题，非本次引入） | 本期口径 4 禁止改后端；在 proposal/spec 显式记录，建议后续单独变更补后端校验。**不要**在本次顺手改后端 |
| R2 内置 `asset_admin` 无 `users:view`/`users:create`，非超管场景无法用现成角色复现 | 验收时「非超管」用例可能做不出来，误判为不通过 | 验收前由超管新建一个只授予 `users:view`+`users:create`+`users:edit`（**不给** `orgs:view`）的角色并绑定账号；恰好也验证了「无 `orgs:view` 也不 403」 |
| R3 历史用户 `org_id=0` | 列表显示「—」；若该用户是非超管，其自身无法建号；**非超管也无法编辑这类用户**（单位字段禁用、`org_id` 改不动，提交被「请选择单位」拦住） | 已定义为显式提示「未归属单位，请联系管理员」；非超管被封堵属预期（spec Req3 已写明，不得放宽为「省略 `org_id` 提交」）；数据回填不在本次范围，需人工或超管处理 |
| R4 当前单位已停用的用户必须改选单位才能保存 | 管理员做无关字段修改时被迫一并处理单位 | 仅影响极少数数据；相比「整次保存被后端 400 打回」，前置拦截体验更好 |
| R5 `/orgs/all` 返回 `data.list` 结构 | 若后端结构调整（改成纯数组）下拉会空 | 代码里对 `res.data?.list || []` 做空值兜底，不抛错；已有 `asset/list` 同构用法可参照 |
| R6 单位数量很多时下拉过长 | 选项难找 | `el-select` 开 `filterable`（可搜索），零额外成本 |

## 文件边界（实现者必读）

**只改这一个文件**

- `frontend/src/views/system/user/index.vue`

**明确不要动**

- `backend/**` 全部（含 `controllers/user.go`、`services/user_service.go`、`services/org_service.go`、`router/router.go`、`database/database.go`、`middleware/permission.go`）
- `frontend/src/api/index.js`
- `frontend/src/stores/app.js`
- `frontend/src/router/index.js`
- 任何权限码定义、角色种子
- `openspec/specs/**`（主规格由归档流程合并，不要手工编辑）
- `.codebuddy/skills/openspec-*`

**不新增依赖**：`el-select`、`ElMessage`、`getAllOrgs`、`getUserInfo` 均为既有能力。

## 开放问题（不影响骨架，实现时按保守默认处理）

1. **非超管能否看到/编辑其他单位的用户**：`GetUserList` 未按调用者单位过滤，非超管会看到全部单位用户，且 `UpdateUser` 服务端也不校验目标用户的单位归属。属既有问题，本次不改；若后续要收口，需单独变更（涉及后端）。
2. 非超管单位名称取 `getUserInfo()` 失败时的兜底文案「本单位（#<id>）」是否足够友好：暂按此实现，不阻塞交付。
3. 用户列表是否需要「按单位筛选」控件：后端已支持 `?org_id=`，本期不做，留待后续。
