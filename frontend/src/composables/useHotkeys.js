import { onBeforeUnmount, onMounted } from 'vue'

const EVENT_MAP = {
  save: 'app-save',
  search: 'app-search',
  escape: 'app-escape',
}

function resolveEventName(action) {
  if (EVENT_MAP[action]) return EVENT_MAP[action]
  // 也允许直接传完整事件名（app- 前缀）
  return typeof action === 'string' && action.startsWith('app-') ? action : ''
}

/**
 * 订阅全局快捷键事件。支持两种写法：
 *   useHotkeys({ save, search, escape })
 *   useHotkeys(事件名，如 app-save, handler)
 *
 * 处理函数返回 false 表示「未实际处理」，此时不阻止浏览器默认行为；
 * 其余情况（含返回 undefined / Promise）均 preventDefault（如 Ctrl+S 不弹保存网页）。
 *
 * @returns {{ stop: Function, start: Function }} stop 可手动注销（例如弹窗关闭后立即解绑），
 *   组件卸载时也会自动注销，避免重复触发。
 */
export function useHotkeys(handlersOrEvent, maybeHandler) {
  let entries = []
  if (typeof handlersOrEvent === 'string') {
    entries = [[handlersOrEvent, maybeHandler]]
  } else if (handlersOrEvent && typeof handlersOrEvent === 'object') {
    entries = Object.entries(handlersOrEvent)
  }

  const listeners = []

  function stop() {
    while (listeners.length) {
      const [eventName, listener] = listeners.pop()
      window.removeEventListener(eventName, listener)
    }
  }

  function bind() {
    stop()
    entries.forEach(([action, handler]) => {
      const eventName = resolveEventName(action)
      if (!eventName || typeof handler !== 'function') return
      const listener = (event) => {
        const result = handler(event)
        if (result !== false) {
          event.preventDefault()
        }
      }
      window.addEventListener(eventName, listener)
      listeners.push([eventName, listener])
    })
  }

  onMounted(bind)
  onBeforeUnmount(stop)

  return { stop, start: bind }
}
