## MODIFIED Requirements

### Requirement: 八页逐页引导条

系统 MUST 在下列 8 个页面的内容区顶部提供页内引导条，且每页 MUST ≥2 条指引：

| 路由 | 页面标题（中文菜单名） | 组件 |
|---|---|---|
| `/report` | 资产看板 | `views/report/dashboard/index.vue` |
| `/asset/list` | 资产档案 | `views/asset/list/index.vue` |
| `/asset/inventory` | 资产盘点 | `views/asset/inventory/index.vue` |
| `/pools` | 共享池 | `views/pool/browse/index.vue` |
| `/pools/listings` | 上架管理 | `views/pool/listing/index.vue` |
| `/transfer/workbench` | 待办工作台 | `views/transfer/workbench/index.vue` |
| `/transfer` | 调剂单 | `views/transfer/index.vue` |
| `/notice` | 站内消息 | `views/notice/index.vue` |

每条指引 MUST 在配置中写全四要素：**在哪个页面（路由 + 页面标题）→ 点什么按钮（页面上真实存在的按钮/页签/行内操作文案）→ 填什么/选什么（字段名 + 示例值）→ 完成后看到什么（可见结果）**；四要素 MUST 作为**数据字段**（`page`/`action`/`input`/`result`）保留，供 `/guide` 折叠清单使用。

- 引导条的**呈现形式** MUST 遵循 `guide-hierarchy`：四层信息层级（L1 目标标题 / L2 一句原因 / L3 当前一步 / L4 单一行动）、默认单步聚焦、字数上限；MUST NOT 用 `el-tag` 承载「页面/按钮/填写/结果」四个标签，MUST NOT 渲染以 `/` 开头的 URL 路径文本，MUST NOT 用 `→` 等文本箭头作分隔符。
- 引导条 MUST 由 `frontend/src/components/PageShell.vue` 统一挂载一次（8 个页面均已使用 `PageShell`），按当前路由名从 `frontend/src/config/guides.js` 取内容；MUST NOT 逐页复制粘贴同一段模板。
- 引导条内容 MUST 按权限码过滤：用户不具备某步骤所需权限码时 MUST NOT 显示该步骤（例如经办人看不到「上架资产」步骤），过滤 MUST 复用 `appStore.hasPermission`。
- 权限过滤后 MUST 保证每页至少剩 1 条：每页 MUST 至少有一条指引只依赖只读权限（`assets:view` / `pools:view` / `transfers:view` / `reports:view`），例如 `/transfer/workbench` 除「确认调出」「审批」「签收」外 MUST 另有一条行内「详情」指引（`need: 'transfers:view'`），否则经办人与只读角色在该页过滤后剩 0 条、整条引导条不渲染。
- 引导内容 MUST 与页面真实文案一致；`【】` 内的按钮文案 MUST 能在对应页面源码中找到同名字面量（如「新增资产」「标记闲置」「查询」「上架资产」「快速申请」「确认调出」「审批」「签收」「全部标记已读」「新建盘点任务」「导出调剂记录」）。
- 引导条 MUST 为**只读提示**：MUST NOT 触发任何接口写操作，MUST NOT 改变页面查询条件或数据，MUST NOT 自动点击页面按钮。
- 展开/收起的初始形态与显示时机 MUST 遵循 `guide-entry`（空状态或首次使用才展开）。

#### Scenario: 八个页面都有引导条

- **WHEN** 以 `admin`（持有全部权限）依次访问上表 8 个路由
- **THEN** 每个页面内容区顶部均出现引导条，且每页可见步骤数 ≥2（配置条数口径不变）
- **AND** 每页 L1 标题均为「下一步：…」句式，且引导条内不出现 URL 路径文本

#### Scenario: 指引四要素齐全且按钮文案真实存在

- **WHEN** 检查 `frontend/src/config/guides.js` 中 `/asset/list`（`AssetList`）与 `/pools`（`PoolBrowse`）两页的指引数据，并在页面上读取引导条文案
- **THEN** 配置数据中每条指引的 `page`、`action`、`input`、`result` 四字段均非空；`/asset/list` 的指引含按钮「新增资产」、填写项「名称」与「类别」、结果描述「二维码」；`/pools` 的指引含按钮「快速申请」、填写项「领用部门」与「用途」、结果描述「单号」
- **AND** 页面引导条上出现的 `【按钮名】` 与页面源码同名字面量一致（如 `【新增资产】`、`【快速申请】`）

#### Scenario: 工作台对经办人仍有指引

- **WHEN** 以 `applicant_demo`（仅持有 `transfers:view`）进入 `/transfer/workbench`
- **THEN** 引导条仍渲染，且可见步骤中至少有 1 条是行内「详情」（其余需 `transfers:confirm`/`audit`/`sign` 的步骤被隐藏）
- **AND** 引导条不为空、不出现空白占位，进度分母为该页过滤后的实际步骤数

### Requirement: 引导条可收起并记忆

引导条 MUST 可收起/展开，状态 MUST 持久化到 `localStorage`，键 MUST 形如 `guide:collapsed:<roleKey>:<routeName>`，采用**三态编码**：

| 键值 | 含义 |
|---|---|
| `'1'` | 用户手动收起 |
| `'0'` | 用户手动展开（显式优先于默认判定） |
| 键不存在 | 按 `guide-entry` 的显示时机默认判定（空状态或从未标记过步骤 → 展开；有数据且已有完成记录 → 收起） |

- 收起 MUST 只影响引导条自身，MUST NOT 影响页面其他区域；
- 收起状态 MUST 按「角色 + 页面」隔离：同一角色同一页面记住收起，同一角色其他页面仍按自身判定；换角色/换账号登录后 MUST 重新按默认判定（避免上一个账号的状态影响新用户）；
- 键值 MUST 用模板字符串拼接；源码中 MUST NOT 出现被引号包裹的键字面量（前端 RBAC 护栏会把 `'a:b'` 形态当成权限码，导致 `make test` 红）；
- `localStorage` 读写 MUST 用 `try/catch` 包裹（无痕模式下 `localStorage` 会抛错），失败时 MUST 退化为「不记忆、按默认判定」，MUST NOT 白屏。

#### Scenario: 收起与手动展开都被记住

- **WHEN** 以 `admin` 在 `/report` 点击引导条「收起」然后刷新页面
- **THEN** `/report` 的引导条保持收起态（仅显示一行「查看引导」入口），键 `guide:collapsed:admin:ReportDashboard` 值为 `'1'`
- **AND** 切到 `/asset/list` 时该页引导条按自己的判定渲染（不被 `/report` 的键影响）；在收起态点击「查看引导」后键值变为 `'0'`，刷新后仍保持展开（手动意图优先于默认判定）

#### Scenario: 换角色登录后重新判定

- **WHEN** `admin` 在 `/report` 收起引导条后退出，改用 `applicant_demo` 登录进入资产档案页
- **THEN** `localStorage` 中不存在 `guide:collapsed:applicant:AssetList`，该页按 `guide-entry` 的默认判定渲染（无完成记录 → 展开）
- **AND** 不出现「新用户看不到引导」的情况
