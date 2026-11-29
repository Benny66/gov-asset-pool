# ui-e2e Specification

## Purpose

TBD - created by archiving change add-branding-and-asset-code. Update Purpose after archive.

## Requirements

### Requirement: Playwright 接入与依赖边界

前端 MUST 以 `@playwright/test` 作为**唯一**新增依赖，且 MUST 写入 `frontend/package.json` 的 `devDependencies` 而非 `dependencies`。`deps.yaml` MUST NOT 登记该依赖：登记表口径只覆盖 `go.mod` 主 require 块与 `package.json` 的 `dependencies`（显式跳过 devDependencies），登记反而会被 guard 的「僵尸条目」检查判红——验收 MUST NOT 把「`deps.yaml` 无该条目」误判为漏登记。除 Playwright 外 MUST NOT 新增任何测试库、断言库或运行器。配置 MUST 落在 `frontend/playwright.config.js`，用例 MUST 落在 `frontend/e2e/`。

#### Scenario: 依赖检查通过

- **WHEN** 执行 `make test` 与 `cd frontend && npm ci`
- **THEN** 依赖护栏测试通过（`deps.yaml` 未被改动），`npx playwright --version` 可正常输出版本号

### Requirement: 五条关键路径冒烟

`frontend/e2e/` MUST 覆盖 **5 条业务关键路径 + 1 条引导层级呈现回归**，共 6 条 spec，用例之间 MUST 互不依赖执行顺序，每条用例使用独立登录态（不复用浏览器上下文）。

**5 条业务关键路径**（跨角色端到端业务链路，涉及真实数据流转与写操作）：

1. 登录 → 落到 `/report` 看板：断言 URL 为 `/report` 且看板标题可见；
2. 新建资产 → 保存后弹出二维码：断言弹窗可见且资产编号非空；
3. 公物仓共享池 → 卡片「快速申请」→ 提交：断言成功提示或列表刷新；
4. 待办工作台 → 审核员审批（同意或驳回模板）：断言卡片消失或分组计数变化；
5. 报表 → 导出：断言触发下载事件且文件名含 `YYYY-MM-DD` 形式日期。

**第 6 条 `frontend/e2e/guide-hierarchy.spec.js`（引导层级呈现回归）** MUST 单独一条，其性质与前 5 条不同，故允许并存：

- 前 5 条是**跨角色端到端业务链路**（登录落看板、建资产出码、共享池申请、工作台审批、报表导出），每条都推进真实业务状态、依赖 API 造数；
- 第 6 条是**单一 UI 组件的呈现约束回归**（L1 标题句式、字数上限、禁用元素、单步聚焦与进度、可点跳转、完成态），MUST NOT 涉及业务状态流转、MUST NOT 依赖造数、MUST NOT 断言后端数据；
- 因此两者不在同一维度，6 条并存不构成「业务路径扩张」；
- MUST NOT 再新增第 7 条同类呈现回归用例：后续同类呈现断言 MUST 并入 `guide-hierarchy.spec.js`，不得另起文件。

路径 2–5 所需的资产、上架单、调剂单 MUST 通过 `request` 上下文调用既有 API 造数（管理员账号为主，必要时创建第二单位用户以满足「不能申请本单位资产」「仅闲置资产可上架」的既有业务规则），MUST NOT 依赖开发者本地库中的既有数据，MUST NOT 在用例里插入直接操作 SQLite 的代码。

`frontend/e2e/` 下 MUST NOT 保留临时探针用例（形如 `_verify-*.spec.js`、只 `console.log` 不写断言的用例）：一期验收遗留的 `_verify-r5.spec.js` MUST 在本期删除，使目录内容与本节口径一致。

#### Scenario: 登录落看板

- **WHEN** 用例用 `admin/admin123` 登录
- **THEN** 页面 URL 为 `/report`，出现看板标题，侧边栏第一项为「统计报表」

#### Scenario: 新建资产弹二维码

- **WHEN** 用例在资产档案页新增一条资产并保存
- **THEN** 保存成功提示出现，二维码弹窗可见，弹窗内资产编号非空

#### Scenario: 共享池快速申请

- **WHEN** 用例在共享池对一张已审核上架卡片点击「快速申请」并提交
- **THEN** 出现提交成功提示，列表刷新且该卡片状态变化

#### Scenario: 工作台审批后卡片消失

- **WHEN** 用例在工作台对待审核调剂单执行「同意」（或驳回模板）
- **THEN** 该卡片从「待审核」分组消失，或对应分组计数减一

#### Scenario: 报表导出文件名含日期

- **WHEN** 用例在资产看板点击「导出资产台账」
- **THEN** 捕获到 `download` 事件，文件名匹配 `\d{4}-\d{2}-\d{2}`

#### Scenario: 引导呈现回归与业务路径并存

- **WHEN** 统计 `frontend/e2e/` 下的用例
- **THEN** 恰为 6 条：5 条业务关键路径 + `guide-hierarchy.spec.js` 一条呈现回归，不存在 `_verify-*.spec.js` 等临时探针
- **AND** `guide-hierarchy.spec.js` 内不出现业务写操作（不调用造数 API、不点提交类按钮），只断言引导条呈现与本地完成态

### Requirement: 临时数据库隔离与清理

E2E MUST 使用临时 SQLite 库：`playwright.config.js` 在系统临时目录生成唯一路径（含进程号或时间戳），通过 `GOV_ASSET_POOL_DB_DSN` 与 `GOV_ASSET_POOL_SERVER_PORT` 环境变量启动后端 `go run main.go`（工作目录为 `backend/`，以保证 `/static` 与种子数据可用）。测试 MUST NOT 读写 `backend/*.db` 或仓库内任何数据库文件；运行结束 MUST 通过 `globalTeardown` 删除临时库文件与残留目录。前端以 `vite dev` 起在独立端口，并通过 `VITE_API_BASE` 指向同一次启动的后端端口，避免与开发者本地的 8080/5173 冲突。

#### Scenario: 不污染本地库

- **WHEN** 执行 `make e2e`，随后检查 `backend/` 目录
- **THEN** 目录内无新增 `.db` 文件，运行前的本地库内容未被修改；即使本地 8080/5173 已被 `make dev` 占用，E2E 仍因独立端口而正常通过

### Requirement: 一键执行入口与首次安装说明

`Makefile` MUST 新增 `e2e` target，内容为 `cd frontend && npx playwright test`，并加入 `.PHONY`。`docs/map.md` 的「验证入口」代码块 MUST 补一行 `make e2e` 与首次需执行 `cd frontend && npx playwright install chromium` 的提示，使新环境无需猜测浏览器二进制安装步骤。

#### Scenario: make e2e 可执行

- **WHEN** 开发者在仓库根目录执行 `make e2e`
- **THEN** 自动拉起前后端并输出 **6 条**用例的通过/失败摘要（5 条业务关键路径 + 1 条引导层级呈现回归），退出码与用例结果一致
- **AND** 其中 `guide-hierarchy` 一条覆盖全部引导层级断言（标题句式与字数、禁用元素、单步聚焦与进度、可点跳转、完成态），不需要额外单独运行的命令
