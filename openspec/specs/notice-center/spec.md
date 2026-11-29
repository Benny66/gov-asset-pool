# notice-center Specification

## Purpose

TBD - created by archiving change optimize-asset-pool-ux. Update Purpose after archive.

## Requirements

### Requirement: 消息三类分类

消息中心 MUST 将站内消息归为「待办通知（todo）」「审批结果（result）」「签收提醒（sign）」三类，并支持按类别筛选。分类 MUST 由消息类型映射产生并持久化到 `notices.category`；历史消息在系统启动时 MUST 按既有 `type` 幂等回填，未知类型 MUST 归为 `result` 且不报错。

#### Scenario: 按三类筛选消息

- **WHEN** 用户选择「待办通知」筛选
- **THEN** 列表仅返回 `category=todo` 的消息；选择「审批结果」仅返回 `category=result`；历史 `transfer_submitted` 消息被回填为 `todo`

### Requirement: 消息快捷跳转

每条关联业务消息 MUST 提供「查看详情」快捷入口，跳转 MUST 直达对应单据：`related_type=transfer` 跳转调剂单并打开对应详情，`related_type=pool_listing` 跳转上架单并定位记录。跳转前若消息未读 MUST 自动标记已读，标记失败 MUST NOT 阻断跳转。

#### Scenario: 从消息直达调剂单详情

- **WHEN** 用户点击一条 `related_type=transfer`、`related_id=12` 的未读消息的「查看详情」
- **THEN** 系统先将该消息标记已读，随后跳转 `/transfer` 并自动打开 12 号调剂单详情

### Requirement: 未处理角标只统计待处理

系统 MUST 在待办工作台页头展示红色数字角标，角标数值 MUST 仅统计当前账号「未读且类别为 `todo` 或 `sign`」的消息数，`result` 类消息 MUST NOT 计入。角标 MUST 同步体现在浏览器标签标题前缀（如 `(3) 公物仓`）。MUST NOT 修改 `Layout.vue` 顶栏。

#### Scenario: 审批结果不计入角标

- **WHEN** 账号有 2 条未读 `todo`、1 条未读 `sign`、5 条未读 `result`
- **THEN** 工作台角标显示 `3`，`document.title` 前缀为 `(3)`，消息中心仍可看到全部 8 条未读

#### Scenario: 已读后角标消失

- **WHEN** 用户处理完全部 `todo` 与 `sign` 消息并标记已读
- **THEN** 角标隐藏，`document.title` 恢复为无数字前缀的标题
