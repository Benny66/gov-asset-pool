// guides.js 新手引导的静态内容源（design D7 / D8 / D9）。
//
// 本文件刻意保持「零依赖」：不 import store、不 import 路由、不发请求，
// 只导出纯数据与纯函数。理由：
//   1. 引导页与引导条共用同一份文案，单一数据源才不会两处漂移；
//   2. 纯函数可在 node 里直接 import 做断言（验收要求 resolveRoleKey 可被单测）；
//   3. 引导 MUST 只读——本文件任何导出都不含接口调用（page-guide spec）。
//
// 四要素字段名固定为 page / action / input / result：
//   page   在哪个页面（路由路径 + 页面标题，路径可复制粘贴）
//   action 点什么按钮（页面源码里真实存在的按钮文案，禁用「相应按钮」这类泛指）
//   input  填什么/选什么（字段名 + 示例值）
//   result 完成后看到什么（肉眼可观察的结果）
//
// 五期（improve-guide-hierarchy）在四要素之上加了四层呈现字段（design D1 / D3）：
//   PAGE_GUIDES[routeName].title  L1 目标标题（以「下一步：」开头，≤14 字）
//   PAGE_GUIDES[routeName].reason L2 一句原因（≤24 字）
//   steps[i].title                L3 当前一步（动词开头，≤18 字）
//   steps[i].doText               L4 主按钮文案（≤10 字）
//   steps[i].to                   跨页目标路由；本页步骤留空字符串
// 四要素字段原值一律保留（/guide 的折叠清单仍按四要素渲染），只做「加字段」不做「删字段」。

// ROLE_KEYS 五个角色键的枚举（顺序即展示顺序）。
export const ROLE_KEYS = ['admin', 'asset_admin', 'transfer_auditor', 'applicant', 'viewer']

// resolveRoleKey 由登录态解析角色键（role-onboarding spec）。
//
// 优先级严格短路，不得并行判断、不得依赖角色中文名（改名即失效）：
//   is_admin -> admin
//   含 transfers:audit -> transfer_auditor
//   含 pools:list -> asset_admin
//   含 transfers:create -> applicant
//   其余 -> viewer（只读兜底，MUST 有内容，不得出现空白引导）
//
// 不读 userInfo.roles：services.Login 没有预加载角色关联，userInfo 里没有 roles 字段。
export function resolveRoleKey(userInfo, permissions) {
  if (userInfo && userInfo.is_admin === true) return 'admin'
  const codes = Array.isArray(permissions) ? permissions : []
  if (codes.includes('transfers:audit')) return 'transfer_auditor'
  if (codes.includes('pools:list')) return 'asset_admin'
  if (codes.includes('transfers:create')) return 'applicant'
  return 'viewer'
}

// ROLE_GUIDES 五类角色的任务清单（内容以 specs/role-onboarding 的角色清单表为准）。
// 每条都写全四要素，次序为「先做什么 -> 再做什么 -> 做完能看到什么」。
export const ROLE_GUIDES = {
  admin: {
    label: '超级管理员',
    summary: '先看全局数据，再配账号与权限，最后把演示账号发出去',
    steps: [
      {
        page: '/report 资产看板',
        action: '无（原地看「资产分布」图与「闲置资产清单」表），把「统计区间」选为本年',
        input: '统计区间 = 本年',
        result: '图表与闲置清单显示示例数据（非 0），能看到 市财政局（示例）、市档案馆（示例）的资产',
      },
      {
        page: '/system/user 用户管理',
        action: '「新增用户」',
        input: '用户名 zhangsan、姓名、单位 市财政局（示例）、角色勾选「资产管理员」',
        result: '列表新增一行；该账号用 123456 可登录且只看到资产类菜单',
      },
      {
        page: '/system/role 角色管理',
        action: '行内「编辑」',
        input: '勾选或取消一个权限码（如 pools:audit）',
        result: '该角色账号重新登录后侧边栏对应菜单出现或消失',
      },
      {
        page: '/guide 新手引导',
        action: '「示例账号」表中的复制按钮',
        input: '无',
        result: '拿到 4 个演示账号与密码，可发给同事分角色体验',
      },
    ],
  },
  asset_admin: {
    label: '资产管理员',
    summary: '建资产 -> 标闲置 -> 上架 -> 调出确认（调入方再签收）',
    steps: [
      {
        page: '/asset/list 资产档案',
        action: '「新增资产」',
        input: '名称 办公笔记本、类别「电子设备」；编号留空（自动生成）',
        result: '保存后弹出二维码弹窗，编号形如 DEMO1-electronic-202611-0014',
      },
      {
        page: '/asset/list 资产档案',
        action: '行内「标记闲置」',
        input: '确认弹窗点「确定」',
        result: '该行状态列变为「闲置」；只有闲置资产才能上架',
      },
      {
        page: '/pools/listings 上架管理',
        action: '「上架资产」',
        input: '选上一步的闲置资产、成色「良好」、上架说明 可正常使用',
        result: '「本单位上架单」页签出现一条状态为「待审核」的记录',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片上「确认调出」',
        input: '备注（可空）',
        result: '该卡片从「待我处理」消失，/notice 新增一条「待审批」消息',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片上「签收」',
        input: '签收照片（可选，最多 1 张）',
        result: '调入单位 /asset/list 新增一条「闲置」资产，原单状态变「已签收」',
      },
    ],
  },
  transfer_auditor: {
    label: '调剂审核员',
    summary: '先审上架单，再审调剂申请，最后看导出报表',
    steps: [
      {
        page: '/pools/listings 上架管理',
        action: '切「待审核」页签，行内「通过」',
        input: '审核备注（可空）',
        result: '该资产出现在 /pools 共享池卡片中，可被其他单位申请',
      },
      {
        page: '/pools/listings 上架管理',
        action: '切「待审核」页签，行内「驳回」',
        input: '审核备注 成色描述不清',
        result: '该条状态变「已驳回」，共享池中不出现该资产',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片上「审批」→ 弹窗点「通过」（或点「驳回」→ 驳回模板 + 补充说明）',
        input: '驳回模板 用途说明不充分',
        result: '卡片从「待我处理」移入「已完成」/「已驳回」，申请人 /notice 收到结果消息',
      },
      {
        page: '/report 资产看板',
        action: '「导出调剂记录」',
        input: '统计区间 = 本年',
        result: '浏览器下载 CSV，文件名含 YYYY-MM-DD 形式日期',
      },
    ],
  },
  applicant: {
    label: '经办人',
    summary: '在共享池挑资产发起申请，再跟踪进度、清理未读消息',
    steps: [
      {
        page: '/pools 共享池',
        action: '卡片上「快速申请」',
        input: '领用部门 综合科、用途（点「常用用途」快捷标签填入 新入职员工办公使用）、交付方式「自取」',
        result: '提示「调剂申请已提交，单号 DEMO-TR-…」，/transfer 出现状态为「待调出确认」的单据',
      },
      {
        page: '/transfer 调剂单',
        action: '左列切「待签收」，行内「详情」',
        input: '无',
        result: '详情抽屉显示流转时间线（提交 → 调出确认 → 审批通过），能看懂当前卡在谁那里',
      },
      {
        page: '/notice 站内消息',
        action: '顶部「全部标记已读」',
        input: '无',
        result: '未读角标清零，列表状态列全部变「已读」',
      },
    ],
  },
  viewer: {
    label: '只读巡检',
    summary: '先确认自己能看到哪些数据，再看调剂的流转情况；暂无操作权限',
    steps: [
      {
        page: '/report 资产看板',
        action: '无（原地看「资产分布」图）',
        input: '统计区间 = 本年',
        result: '能看到示例数据分布，确认自己有只读权限',
      },
      {
        page: '/transfer 调剂单',
        action: '行内「详情」',
        input: '无（只读查看）',
        result: '详情抽屉显示该单据的流转时间线，能看懂当前卡在谁那里',
      },
      {
        page: '/guide 新手引导',
        action: '「当前账号是只读角色」提示块',
        input: '无',
        result: '明白当前账号是只读角色，需管理员在 /system/user 分配角色',
      },
    ],
  },
}

// ROLE_TASKS /guide 页的「角色任务卡」（design D6，实施照抄）。
// 每个角色恰好 3 张卡：title（目标，≤14 字）/ reason（一句原因，≤24 字）/
// doText（按钮文案「去<中文菜单名>」）/ to（跳转路由）。
// 只用于任务卡，不承载四要素——四要素清单仍读 ROLE_GUIDES。
export const ROLE_TASKS = {
  admin: [
    {
      title: '看全局资产分布',
      reason: '先确认数据就绪，再对外报数',
      doText: '去资产看板',
      to: '/report',
    },
    {
      title: '配一个业务账号',
      reason: '把权限分给同事，不必共用管理员',
      doText: '去用户管理',
      to: '/system/user',
    },
    {
      title: '发出演示账号',
      reason: '同事各用一角，五分钟看懂全流程',
      doText: '去新手引导',
      to: '/guide',
    },
  ],
  asset_admin: [
    {
      title: '建第一条资产',
      reason: '有台账才能标记闲置、再上架',
      doText: '去资产档案',
      to: '/asset/list',
    },
    {
      title: '上架一件闲置资产',
      reason: '挂牌后其他单位才申请得到',
      doText: '去上架管理',
      to: '/pools/listings',
    },
    {
      title: '处理手头的调剂单',
      reason: '调出确认与签收都在一屏',
      doText: '去待办工作台',
      to: '/transfer/workbench',
    },
  ],
  transfer_auditor: [
    {
      title: '审一张上架单',
      reason: '审核通过，资产才进共享池',
      doText: '去上架管理',
      to: '/pools/listings',
    },
    {
      title: '批一张调剂申请',
      reason: '审批结果自动通知申请人',
      doText: '去待办工作台',
      to: '/transfer/workbench',
    },
    {
      title: '导出调剂记录',
      reason: '导出文件可直接交审计或财务',
      doText: '去资产看板',
      to: '/report',
    },
  ],
  applicant: [
    {
      title: '申请一件闲置资产',
      reason: '共享池里都是别单位的可调剂资产',
      doText: '去共享池',
      to: '/pools',
    },
    {
      title: '跟踪申请进度',
      reason: '时间线显示当前卡在谁那里',
      doText: '去调剂单',
      to: '/transfer',
    },
    {
      title: '清掉未读消息',
      reason: '审批和签收结果都在消息里',
      doText: '去站内消息',
      to: '/notice',
    },
  ],
  viewer: [
    {
      title: '确认你能看的数据',
      reason: '只读角色也能看报表与全貌',
      doText: '去资产看板',
      to: '/report',
    },
    {
      title: '看一张调剂单全貌',
      reason: '了解别人正在办的调拨进度',
      doText: '去调剂单',
      to: '/transfer',
    },
    {
      title: '申请开通操作权限',
      reason: '需管理员分配角色才能操作',
      doText: '去新手引导',
      to: '/guide',
    },
  ],
}

// PAGE_GUIDES 八个业务页的页内引导（内容以 design D4 为准，按钮文案取自页面源码字面量）。
// 键为路由 name（与 router/index.js 一致）；每条步骤可带 need 权限码，渲染前按权限过滤。
// 结构：{ title（L1）, reason（L2）, steps: [{ 四要素 + title/doText/to/need }] }。
export const PAGE_GUIDES = {
  ReportDashboard: {
    title: '下一步：看懂本期资产分布',
    reason: '先确认有数据，再决定导出哪份表',
    steps: [
      {
        page: '/report 资产看板',
        action: '无（原地看「资产分布」图），把「统计区间」选为本年',
        input: '统计区间 = 本年',
        result: '「资产分布」图显示 5 种状态各自的资产数（示例数据非 0）',
        title: '选【统计区间】为本年',
        doText: '标记已完成',
        to: '',
        need: 'reports:view',
      },
      {
        page: '/report 资产看板',
        action: '「导出闲置清单」',
        input: '统计区间 = 本年',
        result: '浏览器下载 CSV，文件名含日期，可对外征集需求',
        title: '点【导出闲置清单】',
        doText: '标记已完成',
        to: '',
        need: 'reports:view',
      },
      {
        page: '/report 资产看板 → 资产总台账卡片',
        action: '「导出资产台账」',
        input: '关键词/状态/类别（可留空）',
        result: '下载全量台账 CSV，可直接给审计或财务使用',
        title: '点【导出资产台账】',
        doText: '标记已完成',
        to: '',
        need: 'reports:view',
      },
    ],
  },
  AssetList: {
    title: '下一步：登记一条闲置资产',
    reason: '先有闲置资产，才能上架让别人申请',
    steps: [
      {
        page: '/asset/list 资产档案',
        action: '「新增资产」',
        input: '只填名称 + 类别，编号留空（自动生成）',
        result: '保存后弹出二维码弹窗，编号形如 DEMO1-electronic-202611-0014',
        title: '点【新增资产】只填名称类别',
        doText: '标记已完成',
        to: '',
        need: 'assets:create',
      },
      {
        page: '/asset/list 资产档案',
        action: '选中一行点「标记闲置」',
        input: '确认弹窗点「确定」',
        result: '状态列变「闲置」，只有闲置资产能上架',
        title: '选一行点【标记闲置】',
        doText: '标记已完成',
        to: '',
        need: 'assets:edit',
      },
      {
        page: '/asset/list 资产档案',
        action: '顶部输入编号/名称 →「查询」',
        input: '资产编号或名称（如 打印机）',
        result: '列表只剩匹配行',
        title: '填编号或名称点【查询】',
        doText: '标记已完成',
        to: '',
        need: 'assets:view',
      },
      {
        page: '/pools/listings 上架管理',
        action: '「上架资产」',
        input: '选刚标记为闲置的资产 + 成色「良好」+ 上架说明 可正常使用',
        result: '「本单位上架单」页签出现一条状态为「待审核」的记录',
        title: '去上架管理挂牌',
        doText: '去上架管理',
        to: '/pools/listings',
        need: 'pools:list',
      },
    ],
  },
  AssetInventory: {
    title: '下一步：建一个盘点任务',
    reason: '逐条核台账，盈亏才看得见',
    steps: [
      {
        page: '/asset/inventory 资产盘点',
        action: '「新建盘点任务」',
        input: '任务名称（如 2026 年第一季度盘点）',
        result: '列表新增一行，进度 0/N',
        title: '点【新建盘点任务】填名称',
        doText: '标记已完成',
        to: '',
        need: 'inventories:create',
      },
      {
        page: '/asset/inventory 资产盘点',
        action: '行内「明细」',
        input: '逐条把「盘点结果」选为「在册 / 盘亏 / 损坏」',
        result: '进度条数字增长',
        title: '逐条选盘点结果',
        doText: '标记已完成',
        to: '',
        need: 'inventories:view',
      },
      {
        page: '/asset/inventory 资产盘点',
        action: '「结束盘点」',
        input: '确认弹窗点「确定」',
        result: '状态变「已完成」，可「导出清单」',
        title: '点【结束盘点】定结果',
        doText: '标记已完成',
        to: '',
        need: 'inventories:edit',
      },
    ],
  },
  PoolBrowse: {
    title: '下一步：申请一件闲置资产',
    reason: '提交后调出方确认、审核员审批',
    steps: [
      {
        page: '/pools 共享池',
        action: '卡片「快速申请」',
        input: '领用部门 = 综合科、用途（点「常用用途」快捷标签填入 新入职员工办公使用）、交付方式「自取」',
        result: '提交后提示「调剂申请已提交，单号 DEMO-TR-…」',
        title: '点【快速申请】填领用部门',
        doText: '标记已完成',
        to: '',
        need: 'transfers:create',
      },
      {
        page: '/pools 共享池',
        action: '顶部按类别/成色/地区筛选 →「查询」',
        input: '类别、成色、地区（可留空）',
        result: '只剩符合条件的卡片，可先看清再申请',
        title: '按类别成色筛选再申请',
        doText: '标记已完成',
        to: '',
        need: 'pools:view',
      },
    ],
  },
  PoolListing: {
    title: '下一步：把闲置资产上架',
    reason: '上架并通过审核，别人才能申请',
    steps: [
      {
        page: '/asset/list 资产档案',
        action: '选中一行点「标记闲置」',
        input: '确认弹窗点「确定」',
        result: '该行状态列变「闲置」，只有闲置资产才能上架',
        title: '在资产档案标记闲置',
        doText: '去资产档案',
        to: '/asset/list',
        need: 'assets:edit',
      },
      {
        page: '/pools/listings 上架管理',
        action: '「上架资产」',
        input: '选闲置资产 + 成色「良好」+ 填上架说明',
        result: '「本单位上架单」出现「待审核」',
        title: '点【上架资产】选闲置资产',
        doText: '标记已完成',
        to: '',
        need: 'pools:list',
      },
      {
        page: '/pools/listings 上架管理',
        action: '切「待审核」页签 → 行内「通过」（或「驳回」+ 审核备注）',
        input: '审核备注（可空）',
        result: '通过后资产出现在共享池；驳回后不出现',
        title: '在待审核页签点【通过】',
        doText: '标记已完成',
        to: '',
        need: 'pools:audit',
      },
    ],
  },
  TransferWorkbench: {
    title: '下一步：处理手上这张待办',
    reason: '调出方确认后，单子才流转到审核',
    steps: [
      {
        page: '/transfer/workbench 待办工作台',
        action: '「待我处理」卡片「确认调出」',
        input: '备注（可空）',
        result: '卡片离开「待我处理」，状态进「审核中」，申请人收到「待审批」消息',
        title: '点【确认调出】交下一环',
        doText: '标记已完成',
        to: '',
        need: 'transfers:confirm',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片「审批」→ 弹窗点「通过」（或点「驳回」→「驳回模板」+ 补充说明）',
        input: '驳回模板（如 用途说明不充分）',
        result: '卡片移入「已完成」/「已驳回」',
        title: '点【审批】选通过或驳回',
        doText: '标记已完成',
        to: '',
        need: 'transfers:audit',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片「签收」',
        input: '签收照片（可选）',
        result: '调入单位资产档案新增一条「闲置」资产',
        title: '点【签收】并传签收照片',
        doText: '标记已完成',
        to: '',
        need: 'transfers:sign',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片「详情」',
        input: '无（只读查看）',
        result: '抽屉显示流转时间线与当前所处节点',
        title: '点【详情】看流转时间线',
        doText: '标记已完成',
        to: '',
        need: 'transfers:view',
      },
    ],
  },
  TransferList: {
    title: '下一步：跟踪这张调剂单',
    reason: '看时间线就知道卡在谁那里',
    steps: [
      {
        page: '/transfer 调剂单',
        action: '切「待办处理」→ 选「待签收」→ 行内「确认签收」',
        input: '签收照片（可选）',
        result: '状态变「已签收」',
        title: '切待签收再点【确认签收】',
        doText: '标记已完成',
        to: '',
        need: 'transfers:sign',
      },
      {
        page: '/transfer 调剂单',
        action: '行内「详情」',
        input: '无（只读查看）',
        result: '看流转时间线，判断当前卡在谁那里',
        title: '点【详情】看流转时间线',
        doText: '标记已完成',
        to: '',
        need: 'transfers:view',
      },
      {
        page: '/transfer 调剂单',
        action: '行内「打印」',
        input: '无',
        result: '打开调拨单打印页，可直接打印或另存 PDF',
        title: '点【打印】出纸质调拨单',
        doText: '标记已完成',
        to: '',
        need: 'transfers:view',
      },
    ],
  },
  NoticeCenter: {
    title: '下一步：清掉未读消息',
    reason: '审批和签收的进展都在这里提醒',
    steps: [
      {
        page: '/notice 站内消息',
        action: '顶部选「待办通知」→ 行内「标记已读」',
        input: '无',
        result: '该行状态变「已读」，未读角标 -1',
        title: '在待办通知点【标记已读】',
        doText: '标记已完成',
        to: '',
        need: 'notices:view',
      },
      {
        page: '/notice 站内消息',
        action: '「全部标记已读」',
        input: '无',
        result: '角标清零，列表状态列全部变「已读」',
        title: '点【全部标记已读】',
        doText: '标记已完成',
        to: '',
        need: 'notices:view',
      },
      {
        page: '/transfer/workbench 待办工作台',
        action: '卡片上「确认调出」/「审批」/「签收」',
        input: '备注、驳回模板或签收照片（可空）',
        result: '卡片离开「待我处理」，单据状态前进一环',
        title: '去待办工作台处理审批',
        doText: '去待办工作台',
        to: '/transfer/workbench',
        need: 'transfers:view',
      },
    ],
  },
}

// EMPTY_GUIDES 七处列表空状态的下一步指引（前六处以 design D9 空状态表为准，
// TransferList 为同构补全：调剂单空态同样要指路到共享池）。
// hint 文案 / actionText 按钮文案（空串表示不显示按钮）/ to 跳转路由（空串表示页内弹窗）/ need 所需权限码。
export const EMPTY_GUIDES = {
  AssetList: {
    hint: '先新增一条资产，或让管理员批量导入台账',
    actionText: '新增第一条资产',
    to: '',
    need: 'assets:create',
  },
  AssetInventory: {
    hint: '还没有盘点任务，先建一个把台账核一遍',
    actionText: '新建第一个盘点任务',
    to: '',
    need: 'inventories:create',
  },
  PoolBrowse: {
    hint: '共享池还空着：先去资产档案把闲置资产上架，别人才能申请',
    actionText: '去上架管理',
    to: '/pools/listings',
    need: 'pools:list',
  },
  PoolListing: {
    hint: '没有上架单：先挑一件闲置资产上架',
    actionText: '上架第一个资产',
    to: '',
    need: 'pools:list',
  },
  TransferWorkbench: {
    hint: '暂无待办：去共享池挑一件闲置资产发起申请',
    actionText: '去共享池',
    to: '/pools',
    need: 'pools:view',
  },
  NoticeCenter: {
    hint: '暂无消息：有审批、签收进展时会在这里提醒你',
    actionText: '',
    to: '',
    need: '',
  },
  TransferList: {
    hint: '还没有调剂单。去共享池挑一件闲置资产，提交申请后这里就会出现记录。',
    actionText: '去共享池',
    to: '/pools',
    need: 'pools:view',
  },
}

// DEMO_ACCOUNTS 演示账号表（与 design D5 账号表一致）：admin 为系统内置账号，其余 4 个由示例数据种子写入。
export const DEMO_ACCOUNTS = [
  {
    username: 'admin',
    password: 'admin123',
    role: '超级管理员',
    org: '系统管理单位',
    note: '系统内置管理员，拥有全部权限',
  },
  {
    username: 'asset_admin_demo',
    password: '123456',
    role: '资产管理员',
    org: '市财政局（示例）',
    note: '调出方资产管理员：建资产、上架、调出确认',
  },
  {
    username: 'transfer_auditor_demo',
    password: '123456',
    role: '调剂审核员',
    org: '市财政局（示例）',
    note: '上架审核、调剂审批',
  },
  {
    username: 'applicant_demo',
    password: '123456',
    role: '普通经办人',
    org: '市档案馆（示例）',
    note: '调入方经办人：共享池申请、跟踪',
  },
  {
    username: 'asset_admin2_demo',
    password: '123456',
    role: '资产管理员',
    org: '市档案馆（示例）',
    note: '调入方资产管理员：签收（该角色持有签收权限）',
  },
]
