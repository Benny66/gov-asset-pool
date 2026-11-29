import { computed, onBeforeUnmount, ref, unref, watch } from 'vue'

// 草稿键统一以 asset_draft_ 开头，退出登录时按该前缀清理（见 stores/app.js）。
// 键内不使用冒号（避免被权限码护栏误判），模块与实体用下划线分隔。
export const DRAFT_PREFIX = 'asset_draft_'

const DEBOUNCE_MS = 500

function buildStorageKey(key) {
  const value = String(key || '').trim()
  if (!value) return `${DRAFT_PREFIX}unknown:new`
  return value.startsWith(DRAFT_PREFIX) ? value : `${DRAFT_PREFIX}${value}`
}

function readJSON(storageKey) {
  try {
    const raw = localStorage.getItem(storageKey)
    if (!raw) return null
    const parsed = JSON.parse(raw)
    return parsed && typeof parsed === 'object' ? parsed : null
  } catch (e) {
    // 损坏 JSON / 存储被禁用：降级为无草稿，不阻断页面（design 兼容与回滚）
    return null
  }
}

/**
 * 表单本地草稿：输入后 500ms 防抖写 localStorage，刷新后可恢复。
 *
 * 键规范：`asset_draft_<模块>_<实体id 或 new>`；传不带前缀的短键时会自动补前缀。
 * key 支持字符串或 ref/computed（编辑时按资产 id 动态切换）。
 *
 * 调用顺序约定：
 *   1. 打开表单并回填初始值后调用 resetBaseline()，避免「只是打开表单」就写草稿；
 *   2. 检测 hasDraft 时先刷新：refresh()，再决定恢复或清除；
 *   3. 提交成功后 clearDraft()；提交失败不要调用，草稿保留供重试。
 *
 * @param {string|import('vue').Ref<string>} key 草稿键（短键或完整键均可）
 * @param {Object|import('vue').Ref<Object>} form 表单对象或包裹表单的 ref
 */
export function useFormDraft(key, form) {
  const storageKey = computed(() => buildStorageKey(unref(key)))
  const hasDraft = ref(!!readJSON(storageKey.value))

  let timer = null
  let resumeTimer = null
  let suspended = false
  let lastSerialized = ''

  function writeDraft() {
    if (suspended) return
    try {
      const serialized = JSON.stringify(unref(form))
      if (!serialized || serialized === lastSerialized) return
      lastSerialized = serialized
      localStorage.setItem(storageKey.value, serialized)
    } catch (e) {
      // 循环引用 / 配额满：吞掉错误，不影响用户输入
    }
  }

  function scheduleWrite() {
    clearTimeout(timer)
    timer = setTimeout(writeDraft, DEBOUNCE_MS)
  }

  watch(form, scheduleWrite, { deep: true })

  // 键变化（新增 → 编辑某条）：重算是否有草稿，并清掉旧基线
  watch(storageKey, () => {
    lastSerialized = ''
    refresh()
  })

  function refresh() {
    hasDraft.value = !!readJSON(storageKey.value)
    return hasDraft.value
  }

  function resetBaseline() {
    try {
      lastSerialized = JSON.stringify(unref(form))
    } catch (e) {
      lastSerialized = ''
    }
  }

  function restoreDraft() {
    const draft = readJSON(storageKey.value)
    if (!draft) {
      hasDraft.value = false
      return false
    }
    Object.assign(unref(form), draft)
    resetBaseline()
    hasDraft.value = false
    return true
  }

  function clearDraft() {
    clearTimeout(timer)
    try {
      localStorage.removeItem(storageKey.value)
    } catch (e) {
      // 存储被禁用：忽略
    }
    lastSerialized = ''
    hasDraft.value = false
    // 提交成功后页面通常会紧接着重置表单，重置会触发一次 watch 把空表单写回。
    // 这里短暂挂起，忽略本轮（同一 tick 内）的写入，避免清完又被空草稿覆盖。
    suspended = true
    clearTimeout(resumeTimer)
    resumeTimer = setTimeout(() => {
      suspended = false
    }, 0)
  }

  onBeforeUnmount(() => {
    clearTimeout(timer)
    clearTimeout(resumeTimer)
  })

  return { hasDraft, restoreDraft, clearDraft, resetBaseline, refresh, storageKey }
}
