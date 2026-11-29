# ux-platform Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 全局快捷键

系统 MUST 提供全局快捷键：`Ctrl/Cmd+S` 保存当前资产表单，`Ctrl/Cmd+F` 聚焦当前页面搜索框（无搜索框时不拦截），`Esc` 关闭最上层弹窗或抽屉。快捷键 MUST 在输入框聚焦时仍正确处理 `Ctrl/Cmd+S` 与 `Esc`，MUST NOT 因快捷键重复触发提交。

#### Scenario: Ctrl+S 保存资产表单

- **WHEN** 用户在资产新增弹窗内按 `Ctrl+S`（macOS 为 `Cmd+S`）
- **THEN** 浏览器默认保存网页行为被阻止，触发与点击「确定」相同的表单校验与提交逻辑

#### Scenario: Ctrl+F 聚焦搜索框

- **WHEN** 用户在资产列表页按 `Ctrl+F`
- **THEN** 浏览器默认查找被阻止，焦点移动到页面关键字搜索输入框

#### Scenario: Esc 关闭最上层弹窗且不提交

- **WHEN** 用户在资产新增弹窗内按 `Esc`
- **THEN** 仅关闭该弹窗，表单不提交，列表数据不变

### Requirement: 防误操作二次确认

删除、驳回、撤销三类高风险操作 MUST 弹出二次确认，文案 MUST 说明操作后果（如「删除后不可恢复」「驳回后资产将退回共享池」）。确认按钮文案 MUST 使用具体动作（「删除」「确认驳回」），MUST NOT 仅用「确定」。

#### Scenario: 删除资产需二次确认

- **WHEN** 用户点击资产「删除」
- **THEN** 弹出包含资产名称与编号的确认框，说明删除后不可恢复；点击取消不发起请求，点击「删除」才调用删除接口

### Requirement: 已签收与已归档只读

已签收调剂单与已归档资产（`transferred_out`／`scrapped`）MUST 在界面隐藏编辑入口，后端 MUST 拒绝编辑、删除与状态变更。拒绝对既有数据 MUST NOT 产生变更，并返回业务码 `400` 与友好提示。

#### Scenario: 已归档资产不可编辑

- **WHEN** 用户对 `transferred_out` 资产调用编辑或删除接口
- **THEN** 系统返回业务码 `400` 与提示「已归档资产不可修改」，资产字段与状态保持不变

### Requirement: 离线状态提示

系统 MUST 监听浏览器在线/离线事件：离线时在页面顶部展示常驻网络状态条（含「当前处于离线状态」），恢复联网时展示「网络已恢复」并在 3 秒后自动隐藏。状态条 MUST 为独立全局组件，MUST NOT 修改 `Layout.vue`；离线期间 MUST NOT 尝试离线写入或自动同步队列。

#### Scenario: 断网展示离线状态条

- **WHEN** 浏览器网络断开
- **THEN** 页面顶部出现「当前处于离线状态」提示条；恢复网络后提示「网络已恢复」并在 3 秒后消失

### Requirement: 表单本地草稿

资产新增/编辑、调剂申请等业务表单 MUST 在用户输入后自动保存草稿到 localStorage（防抖），刷新或浏览器崩溃后重新进入 MUST 提示「检测到未提交草稿」并支持恢复或清除。提交成功后 MUST 清除草稿；提交失败 MUST 保留草稿并允许重试，MUST NOT 进入离线写入队列。

#### Scenario: 刷新后恢复未提交草稿

- **WHEN** 用户在新增资产表单填写名称与编号后刷新页面，再次打开新增弹窗并选择「恢复草稿」
- **THEN** 名称与编号被回填，其他字段保持草稿中的值；选择「清除草稿」后表单为空白

### Requirement: 高对比度模式

系统 MUST 提供「标准浅色」与「高对比浅色」两套主题切换，MUST NOT 提供暗色主题。切换入口 MUST 全局可达并持久化到 localStorage；高对比模式 MUST 提高文字与背景对比度、加深边框，且 MUST NOT 破坏表格、按钮、标签的可用性。

#### Scenario: 切换高对比模式并持久化

- **WHEN** 用户开启高对比模式后刷新页面
- **THEN** 页面仍保持高对比浅色样式，文字与边框对比度明显高于标准模式，表格与按钮可正常操作

### Requirement: 固定面包屑

业务页面 MUST 通过通用容器组件 `PageShell` 在内容区顶部固定展示面包屑与页面标题，面包屑 MUST 反映「分组 / 页面」层级并支持点击返回上一级。实现 MUST NOT 修改 `Layout.vue`；面包屑 MUST 在内容滚动时保持可见。

#### Scenario: 面包屑固定并可返回上级

- **WHEN** 用户在「资产管理 / 资产档案」页向下滚动内容
- **THEN** 面包屑与页标题固定在内容区顶部不随滚动消失，点击「资产管理」分组可返回该分组默认页
