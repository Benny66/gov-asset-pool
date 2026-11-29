// guide-budget.js 引导文案的「字数」与「禁用元素」校验（design D9，guide-hierarchy spec）。
//
// 本文件刻意保持「零依赖、纯函数」：不 import Vue、不碰 DOM、不发请求、不读 localStorage，
// 因此可被 Node 直接 import（frontend/e2e/guide-hierarchy.spec.js 的纯函数用例）做断言。
//
// 计数口径（与 spec 逐字一致）：去掉全部空白字符后按 Unicode 字符计，
// 中文与全角标点各计 1 个；`el-icon` 等图形元素不计入。
//
// 校验对象只含「呈现层文本」：L1 title / L2 reason / 每步 L3 title / L4 doText，
// 以及单步聚焦态合计字数。四要素 page/action/input/result 是 /guide 折叠清单的原始数据
// （其中 page 字段本就带路由路径），不参与本文件的禁用元素检查。

// LIMITS 各层字数上限（design D1 四层表）。
export const LIMITS = { title: 14, reason: 24, step: 18, focused: 60, action: 10 }

// LABEL_WORDS 四期用作要素标签的四个词（引导条里不得再以标签形式出现）。
const LABEL_WORDS = ['页面', '按钮', '填写', '结果']

// ARROW_TOKENS 文本箭头字符（方向提示改用 el-icon，见 design D10）。
const ARROW_TOKENS = ['→', '->', '⇒']

// ROUTE_NAMES 路由名（AppRouter 的 name），引导文案里一律用中文菜单名代替（design D2）。
const ROUTE_NAMES = [
  'ReportDashboard',
  'AssetList',
  'AssetInventory',
  'PoolBrowse',
  'PoolListing',
  'TransferWorkbench',
  'TransferList',
  'NoticeCenter',
  'GuideHome',
  'SystemUser',
  'SystemRole',
]

// RESOURCE_NAMES 英文资源名（接口路径片段），引导文案里同样不得出现。
const RESOURCE_NAMES = ['assets', 'pools', 'transfers', 'inventories', 'notices']

// CJK_IDEOGRAPH 汉字判定：只有两侧都不是汉字时，标签词才算「独立词」。
const CJK_IDEOGRAPH = /[\u4e00-\u9fff]/

// PATH_LIKE 以 `/` 开头的路径片段（前面必须是字符串首/空白/中文标点，避免误伤 `http://` 之外的分母式文本）。
const PATH_LIKE = /(^|[\s（(【「：:，,、；;])\/[A-Za-z]/

// charCount 去空白后按 Unicode 字符数计（代理对按 1 个字符计）。
export function charCount(text) {
  if (typeof text !== 'string') return 0
  return [...text.replace(/\s+/g, '')].length
}

// progressText 进度文本 `1/N`：N 为当前页步骤总数（位数按实际 N 计）。
function progressText(stepCount) {
  const total = Number.isInteger(stepCount) && stepCount > 0 ? stepCount : 0
  return `1/${total}`
}

// focusedChars 单步聚焦态合计字数：L1 + L2 + 首步 L3 + 首步 doText + 进度文本。
// 首步即「未标记任何完成」时的当前步，是聚焦态字数的最大值（后续步骤文案不更长）。
export function focusedChars(pageGuide) {
  if (!pageGuide || typeof pageGuide !== 'object') return 0
  const steps = Array.isArray(pageGuide.steps) ? pageGuide.steps : []
  const first = steps[0] || {}
  return (
    charCount(pageGuide.title) +
    charCount(pageGuide.reason) +
    charCount(first.title) +
    charCount(first.doText) +
    charCount(progressText(steps.length))
  )
}

// overLimit 超限时产出可定位的违规项（route / index / field / 实际文本 / 实际字数 / 上限）。
function overLimit(scope, route, index, field, text, limit) {
  const len = charCount(text)
  if (len <= limit) return null
  return { scope, route, index, field, text, len, limit }
}

// checkGuideBudget 字数校验：8 页 L1/L2/每步 L3/每步 doText + 单步聚焦态合计 + 15 张任务卡。
// 无违规返回空数组。
export function checkGuideBudget(pageGuides = {}, roleTasks = {}) {
  const violations = []
  const pages = pageGuides && typeof pageGuides === 'object' ? pageGuides : {}
  const roles = roleTasks && typeof roleTasks === 'object' ? roleTasks : {}

  for (const [route, pageGuide] of Object.entries(pages)) {
    if (!pageGuide || typeof pageGuide !== 'object') continue
    const push = (item) => {
      if (item) violations.push(item)
    }
    push(overLimit('page', route, 0, 'title', pageGuide.title, LIMITS.title))
    push(overLimit('page', route, 0, 'reason', pageGuide.reason, LIMITS.reason))

    const steps = Array.isArray(pageGuide.steps) ? pageGuide.steps : []
    steps.forEach((step, index) => {
      const current = step && typeof step === 'object' ? step : {}
      push(overLimit('step', route, index, 'title', current.title, LIMITS.step))
      push(overLimit('step', route, index, 'doText', current.doText, LIMITS.action))
    })

    const focused = focusedChars(pageGuide)
    if (focused > LIMITS.focused) {
      violations.push({
        scope: 'page',
        route,
        index: 0,
        field: 'focused',
        text: `${pageGuide.title || ''}${pageGuide.reason || ''}${steps[0]?.title || ''}${
          steps[0]?.doText || ''
        }${progressText(steps.length)}`,
        len: focused,
        limit: LIMITS.focused,
      })
    }
  }

  for (const [roleKey, tasks] of Object.entries(roles)) {
    const list = Array.isArray(tasks) ? tasks : []
    list.forEach((task, index) => {
      const current = task && typeof task === 'object' ? task : {}
      const route = `${roleKey}`
      const push = (item) => {
        if (item) violations.push(item)
      }
      push(overLimit('roleTask', route, index, 'title', current.title, LIMITS.title))
      push(overLimit('roleTask', route, index, 'reason', current.reason, LIMITS.reason))
      push(overLimit('roleTask', route, index, 'doText', current.doText, LIMITS.action))
    })
  }

  return violations
}

// isStandaloneLabel 标签词判定：作为前缀出现，或作为「两侧都不是汉字」的独立词出现。
// 允许「逐条选盘点结果」这类业务表述（结果在句中作宾语），只拦「结果：xxx」这种标签用法。
function isStandaloneLabel(text, word) {
  const index = text.indexOf(word)
  if (index < 0) return false
  if (index === 0) return true
  const before = text[index - 1]
  const after = text[index + word.length] || ''
  const beforeIsIdeograph = CJK_IDEOGRAPH.test(before)
  const afterIsIdeograph = after ? CJK_IDEOGRAPH.test(after) : false
  return !beforeIsIdeograph && !afterIsIdeograph
}

// findHygieneIssues 单段文本的禁用元素检出，返回命中的规则名（未命中返回空串）。
function findHygieneIssues(text) {
  if (typeof text !== 'string' || !text) return ''
  if (PATH_LIKE.test(text)) return 'path'
  if (ARROW_TOKENS.some((token) => text.includes(token))) return 'arrow'
  if (LABEL_WORDS.some((word) => isStandaloneLabel(text, word))) return 'label'
  const routeHit = ROUTE_NAMES.find((name) => text.includes(name))
  if (routeHit) return 'routeName'
  const resourceHit = RESOURCE_NAMES.find((name) => text.toLowerCase().includes(name))
  if (resourceHit) return 'resourceName'
  return ''
}

// checkGuideHygiene 禁用元素校验（guide-hierarchy 禁用元素 spec）：
//   ① 以 `/` 开头的路径片段；② 「页面/按钮/填写/结果」标签词；
//   ③ `→`/`->`/`⇒` 箭头字符；④ 路由名（AssetList…）与英文资源名（assets/pools/transfers…）。
// 只扫呈现层文本（title / reason / doText），四要素 page/action/input/result 不扫。
// 无违规返回空数组。
export function checkGuideHygiene(pageGuides = {}, roleTasks = {}) {
  const violations = []
  const pages = pageGuides && typeof pageGuides === 'object' ? pageGuides : {}
  const roles = roleTasks && typeof roleTasks === 'object' ? roleTasks : {}

  const inspect = (scope, route, index, field, text) => {
    const rule = findHygieneIssues(text)
    if (!rule) return
    violations.push({ scope, route, index, field, text, rule, len: charCount(text) })
  }

  for (const [route, pageGuide] of Object.entries(pages)) {
    if (!pageGuide || typeof pageGuide !== 'object') continue
    inspect('page', route, 0, 'title', pageGuide.title)
    inspect('page', route, 0, 'reason', pageGuide.reason)
    const steps = Array.isArray(pageGuide.steps) ? pageGuide.steps : []
    steps.forEach((step, index) => {
      const current = step && typeof step === 'object' ? step : {}
      inspect('step', route, index, 'title', current.title)
      inspect('step', route, index, 'doText', current.doText)
    })
  }

  for (const [roleKey, tasks] of Object.entries(roles)) {
    const list = Array.isArray(tasks) ? tasks : []
    list.forEach((task, index) => {
      const current = task && typeof task === 'object' ? task : {}
      inspect('roleTask', roleKey, index, 'title', current.title)
      inspect('roleTask', roleKey, index, 'reason', current.reason)
      inspect('roleTask', roleKey, index, 'doText', current.doText)
    })
  }

  return violations
}
