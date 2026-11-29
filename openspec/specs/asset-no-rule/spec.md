# asset-no-rule Specification

## Purpose

TBD - created by archiving change add-branding-and-asset-code. Update Purpose after archive.

## Requirements

### Requirement: 编码规则存储于字典

编码规则 MUST 存储在既有字典中，类型 `code` 为 `asset_no_rule`（名称「资产编码规则」，描述说明其为单条规则），MUST NOT 新建数据表、MUST NOT 新增模型。该类型下 MUST 只有一条启用项：`DictItem.Value` 保存模板字符串（长度 ≤100，受 `size:100` 约束），`DictItem.Remark` 保存参数 JSON（长度 ≤500，受 `size:500` 约束）。种子 MUST 幂等写入（按 `(dict_type_id, value)` 判重），已有数据库启动后自动补齐，MUST NOT 覆盖管理员已改写的规则。选择复用字典的理由 MUST 在 `design.md` 中写明。

#### Scenario: 首次启动写入默认规则

- **WHEN** 空库启动后端
- **THEN** 字典 `asset_no_rule` 下存在一条规则，模板为 `{ORG}-{CAT}-{YYYYMM}-{SEQ:4}`，参数为 `{"seq_scope":"org_category","reset":"month","start":1}`

#### Scenario: 重启不覆盖已改规则

- **WHEN** 管理员把模板改为其他形式后重启后端
- **THEN** 字典中仍是管理员改后的模板与参数，种子逻辑跳过写入

### Requirement: 模板变量与参数校验

模板 MUST 只允许以下变量：`{ORG}`（单位编码，取 `orgs.code`，为空回退 `O<org_id>`）、`{CAT}`（类别编码，取 `category_code`）、`{YYYY}`（四位年）、`{MM}`（两位月）、`{DD}`（两位日）、`{YYYYMM}`（六位年月，等同 `{YYYY}{MM}` 的原子写法，默认模板需要）、`{SEQ:N}`（流水号，N 为 1–8 的整数位宽）。模板 MUST 至少包含一个 `{SEQ:N}`；其余字面字符 MUST 为非空的可见 ASCII 分隔串。参数 JSON MUST 为对象且字段取值限定为 `seq_scope ∈ {global, org, org_category}`、`reset ∈ {never, year, month}`、`start` 为 ≥1 的整数。模板渲染结果 MUST ≤64 个字符（`assets.asset_no` 列宽上限），超长 MUST 判非法。**`reset` 与模板 MUST 自洽**：`reset=month` 时模板 MUST 含 `{MM}` 或 `{YYYYMM}`，`reset=year` 时 MUST 含 `{YYYY}`，`reset=never` 不校验；不满足 MUST 返回 `400` 与「月/年重置要求模板包含对应日期变量，否则编号不会按期重置」。校验失败 MUST 返回业务码 `400` 与中文提示（指明是模板非法、缺少流水号、参数枚举越界、起始值非法、渲染超长还是 reset 不自洽），MUST NOT 静默保存非法规则。

#### Scenario: 非法模板被拒

- **WHEN** 提交模板 `{ORG}-{CAT}-{FOO}-{SEQ:4}` 或 `{ORG}-{CAT}`（无流水号）
- **THEN** 接口返回 `code=400`，提示含「不支持的变量」或「模板必须包含 {SEQ:N}」，字典内容保持不变

#### Scenario: 参数越界被拒

- **WHEN** 提交 `{"seq_scope":"dept","reset":"week","start":0}`
- **THEN** 接口返回 `code=400` 并逐项指出非法字段，规则不被写入

### Requirement: 编码生成算法与并发安全

生成 MUST 在单个数据库事务内完成：按 `seq_scope` 过滤范围（`global` 不限单位；`org` 限当前单位；`org_category` 限当前单位且 `category_code` 等于入参类别），再把模板渲染出的**日期变量片段**用 `asset_no LIKE '%<日期段>%'` 限定周期（如 `%-202611-%`；模板无日期变量时等同 `never` 不加该条件），查询已用 `asset_no` 并解析尾部位宽为 N 的数字取最大值，流水号取 `max(start, 最大尾号+1)`；无法解析尾号的行 MUST 跳过而不报错。**`reset` MUST NOT 直接生成时段 SQL 条件**——它只承担配置校验与 UI 引导，实际周期由模板里的日期变量物理决定，否则会出现「配置选了月重置、取号却不按月过滤」的语义分裂。`asset_no` 的既有唯一索引冲突时 MUST 在事务外重试，最多 5 次，每次重新统计最大值；5 次仍冲突 MUST 返回业务码 `400` 与「编码生成冲突，请重试或手动填写」。规则缺失或模板渲染所需信息缺失时 MUST 降级为「必须手填」，返回 `400` 并提示「未配置编码规则，请手动填写资产编号」。

#### Scenario: 同月连续新增递增

- **WHEN** 当前单位同类别在本月已有编号以 `0007` 结尾，用户新增资产且使用默认规则
- **THEN** 生成流水号为 `0008` 的编码，格式化为 4 位

#### Scenario: 跨月重置

- **WHEN** 规则 `reset=month`，上月最后一条为 `...-202610-0012`，本月首次新增
- **THEN** 生成编码的流水号为 `0001`，上月编号不影响本月起始值

#### Scenario: 并发提交不产生重复

- **WHEN** 两个请求在同一单位、同一类别上同时新增资产
- **THEN** 两条资产获得不同编码；发生唯一索引冲突的一方重试后成功，或返回可读的冲突提示，数据库中不出现重复编码

### Requirement: 新建资产默认自动生成且可手改

新增资产弹窗 MUST 提供「自动生成 / 手动输入」切换，默认选中「自动生成」；自动模式下编号输入框只读展示由 `GET /api/assets/next-no` 取得的样例编码并标注「保存时生成」，提交时 MUST 传空 `asset_no` 交由后端生成，成功后以接口返回的 `asset_no` 展示并生成二维码。切到手动模式后编号 MUST 变为可编辑且必填。编辑资产时编号 MUST 继续不可修改（既有 `UpdateAsset` 拒绝 `asset_no`）。后端 `POST /api/assets` 的 `asset_no` MUST 由 `binding:"required"` 改为可选，为空时由服务层生成，非空时沿用并做唯一校验。

#### Scenario: 自动模式保存成功

- **WHEN** 用户选择资产类别后直接保存，未填写编号
- **THEN** 保存成功，返回的资产编号符合当前规则格式，且唯一

#### Scenario: 手动模式沿用输入值

- **WHEN** 用户切到手动输入并填写 `ZC-001`
- **THEN** 保存后资产编号为 `ZC-001`；若该编号已存在，返回 `400` 与「资产编号已存在」，不写入资产

### Requirement: 批量导入编号留空自动生成

批量导入时「资产编号」列 MUST 允许为空：为空行在写入时按当前规则自动生成，填写行 MUST 沿用原值并做「文件内重复 + 库内重复」双重唯一校验。行级校验 MUST NOT 再把空编号判为错误；仅当规则缺失且该行编号为空时，该行 MUST 判为失败并给出「未配置编码规则，请手动填写资产编号」的原因。导入模板的表头不变。

#### Scenario: 编号列留空导入成功

- **WHEN** 导入文件中某行资产编号为空、其余必填项齐全
- **THEN** 该行导入成功，生成的编号符合规则且不与文件内其他行冲突

#### Scenario: 填写重复编号导入失败

- **WHEN** 导入文件中两行填写了相同编号，或填写的编号在库中已存在
- **THEN** 对应行计入失败并返回「资产编号已存在」，其余合法行正常导入

### Requirement: 规则读取与保存接口

系统 MUST 提供四个接口并返回统一协议 `{code,message,data}`：`GET /api/assets/no-rule`（权限 `assets:view`，返回 `template`、`params`、`preview`、`configured`）、`PUT /api/assets/no-rule`（权限 `assets:rule`，保存模板与参数并回写 `preview`）、`POST /api/assets/no-rule/preview`（权限 `assets:view`，请求体 `{template, params, category_code}`，对**未保存的草稿**纯计算预览，不写库、无副作用）、`GET /api/assets/next-no?category_code=xx`（权限 `assets:view`，返回 `{asset_no}`）。`preview` MUST 以当前登录用户单位渲染一个示例编码，取号用「当前最大尾号 +1」的只读估算、不预占，故展示值可能与最终值不同，前端 MUST 标注「保存时生成」。渲染失败或规则缺失 MUST 返回空串并置 `configured=false`，MUST NOT 返回 500。四条路由 MUST 在 `router/router.go` 中注册于 `/:id` 之前（静态段先于参数路由）。

配置页 MUST 使用 `POST /api/assets/no-rule/preview` 做草稿预览，MUST NOT 用 `GET /api/assets/no-rule` 代替——后者只读已保存规则，用户改了模板尚未保存时预览不会变化。预览接口 MUST 与保存校验复用同一个渲染器，MUST NOT 出现前后端两套渲染逻辑。

#### Scenario: 保存后立即可预览

- **WHEN** 管理员把模板改为 `{ORG}/{YYYY}/{SEQ:3}` 并保存
- **THEN** 保存响应与随后的 `GET /api/assets/no-rule` 均返回新模板及可渲染的 `preview`；若规则被清空，同一接口返回 `configured=false` 与空模板而非 500

### Requirement: 编码规则配置页

前端 MUST 新增 `views/system/asset-no-rule/index.vue`，包含模板输入框、可点击插入的变量按钮（`{ORG}`/`{CAT}`/`{YYYY}`/`{MM}`/`{DD}`/`{YYYYMM}`/`{SEQ:N}`）、序列维度与重置周期选择器、起始值输入、三个一键模板按钮（月重置/年重置/连续编号，点击填入模板并同步 `reset`）、实时预览区（不自洽时给黄色提示但不阻断输入）与保存按钮。点击变量按钮 MUST 在光标处插入变量；输入变化 MUST 防抖调用 `POST /api/assets/no-rule/preview` 刷新**草稿**预览；保存 MUST 调用 `PUT` 并在校验失败时以中文提示展示后端消息，MUST NOT 静默失败或吞掉错误。页面中出现的非权限码标识 MUST 使用连字符或下划线，避免被前端权限码护栏误判。

#### Scenario: 插入变量并看到预览

- **WHEN** 管理员在模板框中点击「{SEQ:N}」按钮
- **THEN** 光标处插入 `{SEQ:4}`，预览区在防抖后显示形如 `SYS-electronic-202611-0001` 的示例

#### Scenario: 保存非法规则给出提示

- **WHEN** 管理员删除模板中的 `{SEQ:4}` 后点击保存
- **THEN** 页面弹出中文错误提示且不跳转，已填写内容保留以便修改
