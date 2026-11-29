# 实现任务 · fix-user-org-binding

> 唯一代码改动文件：`frontend/src/views/system/user/index.vue`。
> 本变更只有 **1 个实现批次**（第 1–3 组，同一文件）＋ **1 个验证批次**（第 4 组）。
> 下文所有行号基于改动前的当前文件，仅作定位提示，以内容匹配为准。

## 1. 数据与状态准备（frontend/src/views/system/user/index.vue）

- [x] 1.1 补依赖与状态骨架

  在 `<script setup>` 的 `@/api` 导入中追加 `getAllOrgs, getUserInfo`；`import { useAppStore } from '@/stores/app'` 并 `const appStore = useAppStore()`。新增状态：`const orgOptions = ref([])`、`const myOrgName = ref('')`、`const orgIsDisabledOriginal = ref(false)`。
  **验证**：`npm run lint` 通过；文件内无未使用导入。

- [x] 1.2 `form` 增加 `org_id` 并在重置分支清空

  在 `form` 的 `reactive({...})` 中加入 `org_id: null`；`openCreate()` 里 `Object.assign(form, {...})` 补 `org_id` 初始值（超管置 `null` 留空待选；非超管置 `appStore.userInfo?.org_id || null`）。
  **验证**：连续打开「新增用户」两次，第二次表单不再残留上一次选中的单位。

- [x] 1.3 按身份加载单位数据（`onMounted`）

  保留既有 `fetchList()`；`getAllRoles()` 改为**带 `appStore.hasPermission('roles:view')` 守卫**并 `try/catch`，无该权限时不发请求（`GET /api/roles/all` 要求 `roles:view`，非超管误调会 403；`getAllRoles` 的 API 签名没有 `skipGlobalError`、本期禁改 `api/index.js`，403 会弹全局 toast 并中断 `onMounted`）；`loadOrgOptions()` 必须在该守卫之前执行，确保非超管会话也能加载单位。追加：
  - `appStore.isAdmin` 为真 → `const res = await getAllOrgs(); orgOptions.value = (res.data?.list || []).filter((o) => o.status === 1)`，异常时 `orgOptions.value = []` 且不抛错；
  - 非超管 → 不调用 `getAllOrgs()`；用 `getUserInfo({ skipGlobalError: true })` 取 `res.data?.user?.org?.name` 写入 `myOrgName`，失败则留空；把唯一候选 `[{ id: appStore.userInfo?.org_id, name: myOrgName.value || '本单位' }]` 注入 `orgOptions`。
  **验证**：超管账号登录，网络面板可见一次 `GET /api/orgs/all` 且响应 `data.list` 里无 `status=0` 项；非超管账号登录（无 `orgs:view`、无 `roles:view`），网络面板**无** `GET /api/orgs/all`、**无** `GET /api/roles/all`，无 403 报错或全局错误 toast，且单位下拉/单位只读值仍正常加载。

## 2. 表单与列表 UI（frontend/src/views/system/user/index.vue）

- [x] 2.1 表单在「角色」之前插入「单位」字段

  在「手机号」与「角色」两个 `el-form-item` 之间插入「单位」项（`label="单位"`、`required`）。控件为单个 `el-select`：`v-model="form.org_id"`、`filterable`、`placeholder="请选择单位"`、`style="width: 100%"`、`:disabled="!appStore.isAdmin"`；选项 `v-for="o in orgOptions"`、`:key="o.id"`、`:label="o.name"`、`:value="o.id"`、`:disabled="!!o.disabled"`。非超管且 `!appStore.userInfo?.org_id` 时，在同一 `el-form-item` 内显示提示文案「未归属单位，请联系管理员」。
  **验证**：超管可见可搜索下拉；非超管该字段灰化不可点、显示本单位名；`userInfo.org_id` 为 0 的非超管（可临时改 localStorage 的 `userInfo` 模拟）看到提示文案。

- [x] 2.2 列表在「角色」之前插入「单位」列

  在 `prop="phone"` 列与「角色」列之间插入 `<el-table-column label="单位" width="160">`，模板内 `{{ row.org?.name || '—' }}`。
  **验证**：`org` 有值的行显示单位名；把某用户 `org_id` 置 0（或 mock 一条 `org: null`）后该列显示「—」，同行其他列与分页正常。

## 3. 编辑回填与提交（frontend/src/views/system/user/index.vue）

- [x] 3.1 `openEdit` 回填 `org_id` 并处理停用单位

  在 `openEdit(row)` 的 `Object.assign(form, {...})` 中补 `org_id: row.org_id`。随后：若非超管，`form.org_id` 强制为 `appStore.userInfo?.org_id`；若超管且 `row.org_id` 不在 `orgOptions` 中（该单位已停用），把 `{ id: row.org_id, name: `${row.org?.name || '原单位'}（已停用）`, disabled: true }` 追加进 `orgOptions`，并置 `orgIsDisabledOriginal.value = true`；否则置 `false`。`openCreate` 与每次打开弹窗前重置该标记。
  **验证**：编辑 `org_id=2` 的用户，下拉回填「市财政局」；编辑一个单位已停用的用户，下拉显示「XX（已停用）」且该项点击无效。

- [x] 3.2 `handleSubmit` 前置校验单位（必须在发起请求前 `return`）

  在既有「请输入用户名」校验之后、`submitting.value = true` 之前追加：
  1. 非超管且 `!appStore.userInfo?.org_id` → `ElMessage.warning('当前账号未归属单位，请联系管理员')`，`return`；
  2. `!form.org_id` → `ElMessage.warning('请选择单位')`，`return`；
  3. `orgIsDisabledOriginal.value` 且 `form.org_id === 原停用单位 id` → `ElMessage.warning('原单位已停用，请重新选择单位')`，`return`。
  **验证**：新增时不选单位点「确定」→ 出现「请选择单位」，网络面板无 `POST /api/users`。

- [x] 3.3 `payload` 带上 `org_id`（按新增/编辑区分取值来源）

  在 `handleSubmit` 的 `payload` 对象中加入 `org_id`，取值规则**按提交类型区分**：
  - **新增**：非超管取 `appStore.userInfo?.org_id`（防越权把账号建到其他单位）；超管取 `form.org_id`；
  - **编辑**：非超管取**被编辑用户的原始 `org_id`**（在 `openEdit` 时记入 `const editingOriginalOrgId = ref(null)`，不读 `form.org_id`，防 DevTools 篡改）；超管取 `form.org_id`。

  理由（实现者不要"简化"成一条规则）：防篡改的目的只是「不让非超管把账号**建到**别的单位」，不是「把别人的账号**搬到**自己单位」。编辑场景下被编辑用户的归属是既有事实，非超管无权改变，因此编辑分支必须回传原值而不是登录者单位——否则非超管编辑他单位用户并保存会把该用户静默挪到自己单位（实测 `org_id 6→8`），违反 spec「非超管 MUST 保持用户原单位不变」。

  不改 `createUser` / `updateUser` 的调用方式与 `api/index.js`。
  **验证**：编辑某用户不触碰单位直接保存，请求体 `org_id` 等于该用户原 `org_id`（非 0）；编辑改单位后请求体为新单位 `id`；用非超管账号编辑**他单位**用户并保存，请求体 `org_id` 等于该用户原单位（非编辑者单位），保存后该用户 `org_id` 不变。

## 4. 自检与验证

- [x] 4.1 静态检查与构建

  执行 `cd frontend && npm run lint`，再执行 `cd frontend && npm run build`。
  **验证**：两条命令退出码均为 0；若 lint 报错，只修本次新增代码引入的问题，不顺带改无关历史告警。

- [x] 4.2 手工回归验收场景（逐条对照 `specs/org-and-user/spec.md`）

  用超管账号跑：新增用户选单位成功且列表显示单位名；不选单位被拦且无请求；下拉无停用单位；编辑改单位后列表与详情同步；编辑不改单位直接保存单位不变；编辑归属停用单位的用户须改选才能保存。  用非超管账号（需先由超管建一个只含 `users:view`+`users:create`+`users:edit`、**不含** `orgs:view` 的角色并绑定）跑：单位锁定本单位、无 `orgs/all` 请求、建号后 `org_id` 为本单位；**并编辑一名他单位用户保存，确认该用户 `org_id` 保持原值（不被挪到编辑者单位）**。剩余 2 条服务端兜底场景（绕过前端直接提交无效 `org_id`、无 `users:create` 调建号接口）用 `curl` 直接打接口复验。
  **验证**：10 条 UI 场景全部符合、2 条接口场景返回的 HTTP 状态码与响应体 `code` 符合 spec；把结果写入 `/tmp/workbuddy-fix-user-org-binding-verify.log`（含执行的命令、账号与角色配置、每条场景的 `org_id` 与响应 `code`）。

  另：spec 中「非超管自身未归属单位时禁止建号」这条**无法构造运行用例**——`CreateUser`/`UpdateUser` 都被 `EnsureOrgEnabled` 拦住，没有接口能把非超管的 `org_id` 改成 0。该场景以**代码走查代替，不做运行验证**（确认 `handleSubmit` 在非超管且 `userInfo.org_id` 为空时于发请求前 `return` 并提示），验收时不计为漏测。

- [x] 4.3 边界与文件边界复核

  确认未改动 `backend/**`、`frontend/src/api/index.js`、`frontend/src/stores/app.js`、`frontend/src/router/index.js`、任何权限码；`git status` 中本次变更只应出现 `frontend/src/views/system/user/index.vue` 与 `openspec/changes/fix-user-org-binding/**`。
  **验证**：`git status --porcelain` 输出与上述预期一致，无多余文件。
