import { computed, reactive } from 'vue'

// useGuideProgress.js 引导条运行态的唯一读写点（design D8，guide-entry spec）。
//
// 职责三件，全部集中在此，GuideBar.vue / /guide 页 MUST NOT 各自直连 localStorage
// （两处直连必然导致键格式漂移）：
//   1. 完成记录：guide:done:<roleKey>:<routeName>:<stepIndex>，值 '1'。
//      stepIndex 是步骤在 PAGE_GUIDES[route].steps 原始数组中的 0-based 下标，
//      NOT 权限过滤后的序号——过滤结果随角色变化，用过滤后序号会让记录错位。
//   2. 收起记忆三态：guide:collapsed:<roleKey>:<routeName>，值 '1'（收起）/ '0'（手动展开）/ 键不存在。
//   3. 页空信号：GuideEmpty 挂载上报、卸载撤销（模块级 Set 计数，同一页可能挂多个）。
//
// 所有 localStorage 读写 MUST try/catch：异常时退化为「本次会话内内存记录」，
// MUST NOT 抛错、MUST NOT 白屏（design D8）。
//
// 键全部用模板字符串拼接——源码中不得出现被引号包裹的 `guide:` 双词字面量，
// 否则后端 guard 的前端 RBAC 护栏会把它当成权限码校验并判红。

// 内存兜底：localStorage 不可写时仍能在本次会话内记住（键 -> 完成下标集合 / 收起值）。
const memoryDone = new Map()
const memoryCollapsed = new Map()

// 页空计数：reactive(Set) 让 computed 能跟踪 size 变化（普通 Set 不会触发更新）。
const pageEmptyTokens = reactive(new Set())

// EMPTY_REPORT_DELAY 空页上报的延迟窗口（毫秒）。见 reportPageEmpty 的注释：
// 用来吃掉「列表首屏数据未到 → 空状态组件短暂挂载」造成的误判与引导条闪烁。
const EMPTY_REPORT_DELAY = 400

// isPageEmpty 「当前页是否处于空状态」的只读信号，供 deriveMode 判定使用。
export const isPageEmpty = computed(() => pageEmptyTokens.size > 0)

// getStorage 取 localStorage；不可用（SSR/隐私模式/被禁用）时返回 null。
function getStorage() {
  try {
    const storage = globalThis.localStorage
    return storage && typeof storage.getItem === 'function' ? storage : null
  } catch (e) {
    return null
  }
}

function doneKey(roleKey, routeName, index) {
  return `guide:done:${roleKey}:${routeName}:${index}`
}

function donePrefix(roleKey, routeName) {
  return `guide:done:${roleKey}:${routeName}:`
}

function roleDonePrefix(roleKey) {
  return `guide:done:${roleKey}:`
}

function collapsedKey(roleKey, routeName) {
  return `guide:collapsed:${roleKey}:${routeName}`
}

// listKeys 返回 localStorage 的全部键名快照；不可读时返回空数组。
function listKeys() {
  const storage = getStorage()
  if (!storage) return []
  const keys = []
  try {
    for (let i = 0; i < storage.length; i += 1) {
      const key = storage.key(i)
      if (typeof key === 'string') keys.push(key)
    }
  } catch (e) {
    return []
  }
  return keys
}

// readDone 返回该角色在该页已完成的步骤下标集合（原始数组 0-based）。
// localStorage 不可读时退化为本次会话的内存记录。
export function readDone(roleKey, routeName) {
  const prefix = donePrefix(roleKey, routeName)
  const done = new Set()

  for (const key of listKeys()) {
    if (!key.startsWith(prefix)) continue
    const index = Number(key.slice(prefix.length))
    if (Number.isInteger(index) && index >= 0) done.add(index)
  }

  const memory = memoryDone.get(prefix)
  if (memory) memory.forEach((index) => done.add(index))

  return done
}

// isDone 该步是否已标记完成。
export function isDone(roleKey, routeName, index) {
  return readDone(roleKey, routeName).has(index)
}

// markDone 标记某步已完成；写失败（存储禁用/超配额）时仍写入内存记录，不抛错。
export function markDone(roleKey, routeName, index) {
  if (!Number.isInteger(index) || index < 0) return false
  const prefix = donePrefix(roleKey, routeName)
  const memory = memoryDone.get(prefix) || new Set()
  memory.add(index)
  memoryDone.set(prefix, memory)

  const storage = getStorage()
  if (!storage) return false
  try {
    storage.setItem(doneKey(roleKey, routeName, index), '1')
    return true
  } catch (e) {
    return false
  }
}

// clearDone 清空该角色在该页的全部完成记录（「重新查看」用）。
export function clearDone(roleKey, routeName) {
  const prefix = donePrefix(roleKey, routeName)
  memoryDone.delete(prefix)

  const storage = getStorage()
  if (!storage) return false
  try {
    // 先收集再删除：边遍历边 removeItem 会漏键（下标前移）。
    const keys = listKeys().filter((key) => key.startsWith(prefix))
    keys.forEach((key) => storage.removeItem(key))
    return true
  } catch (e) {
    return false
  }
}

// readCollapsed 返回 '1'（手动收起）/ '0'（手动展开）/ null（从未操作过）。
export function readCollapsed(roleKey, routeName) {
  const key = collapsedKey(roleKey, routeName)
  const storage = getStorage()
  if (storage) {
    try {
      const value = storage.getItem(key)
      if (value === '1' || value === '0') return value
      return null
    } catch (e) {
      // 落到内存兜底
    }
  }
  const memory = memoryCollapsed.get(key)
  return memory === '1' || memory === '0' ? memory : null
}

// writeCollapsed 记住用户的显式意图；只接受 '1' / '0'，其它值忽略（不写脏数据）。
export function writeCollapsed(roleKey, routeName, value) {
  if (value !== '1' && value !== '0') return false
  const key = collapsedKey(roleKey, routeName)
  memoryCollapsed.set(key, value)

  const storage = getStorage()
  if (!storage) return false
  try {
    storage.setItem(key, value)
    return true
  } catch (e) {
    return false
  }
}

// hasAnyDone 该角色是否在本地标记过任何一步。
// 读不到 localStorage 时返回 false（按「从未标记」处理，宁可多显示引导）。
export function hasAnyDone(roleKey) {
  const prefix = roleDonePrefix(roleKey)
  return listKeys().some((key) => key.startsWith(prefix))
}

// reportPageEmpty 由 GuideEmpty 在 onMounted 调用，返回撤销函数（onUnmounted 调用）。
//
// 延迟上报（EMPTY_REPORT_DELAY）：列表页首屏「数据还没到 → 空状态组件短暂挂载 →
// 数据到达后卸载」会让 isPageEmpty 瞬间为 true，引导条据此先展开再收起（闪烁），
// 对有完成记录的老用户尤其明显。因此挂载后先等一个 400ms 窗口再真正计入空页集合：
//   - 真空页：GuideEmpty 一直挂着，到期后正常计入，引导条只是晚 0.4 秒展开（用户无感）；
//   - 数据在窗口内到达：GuideEmpty 卸载时清掉定时器、从不计入，不会误判为空页。
// 计数器用 Set 而非布尔：同一页面可能同时挂多个空状态组件（如工作台的分组卡片），
// 且每个实例的定时器句柄存在各自撤销函数的闭包里，互不覆盖。
export function reportPageEmpty() {
  const token = {}
  let timer = null
  let reported = false
  let released = false

  const commit = () => {
    timer = null
    if (released) return
    reported = true
    pageEmptyTokens.add(token)
  }

  timer = setTimeout(commit, EMPTY_REPORT_DELAY)

  return function releasePageEmpty() {
    if (released) return
    released = true
    // 未到期：取消定时器，本次挂载永不计入
    if (timer !== null) {
      clearTimeout(timer)
      timer = null
    }
    // 已到期已计入：把这一次计入撤回
    if (reported) {
      reported = false
      pageEmptyTokens.delete(token)
    }
  }
}

// resolveInitialMode 初始形态判定，按 guide-entry 的五步短路返回：
//   'hidden'    无配置 / 过滤后 0 条（整条不渲染）
//   'finished'  全部步骤已完成
//   'collapsed' 手动收起（'1'）或「有数据 + 本角色标记过 + 从未显式操作」
//   'focused'   手动展开（'0'）或空状态页 或 本角色从未标记过任何步骤
export function resolveInitialMode({ roleKey, routeName, total, doneCount } = {}) {
  const stepTotal = Number.isFinite(total) ? total : 0
  const done = Number.isFinite(doneCount) ? doneCount : 0

  if (stepTotal <= 0) return 'hidden'
  if (done >= stepTotal) return 'finished'

  const collapsed = readCollapsed(roleKey, routeName)
  if (collapsed === '1') return 'collapsed'
  if (collapsed === '0') return 'focused'

  if (isPageEmpty.value) return 'focused'
  return hasAnyDone(roleKey) ? 'collapsed' : 'focused'
}
