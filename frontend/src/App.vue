<template>
  <router-view />
  <!-- 全局体验层：不修改 Layout.vue，直接挂在根节点（design D14） -->
  <NetworkStatusBar />
  <UxSettings />
</template>

<script setup>
import { onBeforeUnmount, onMounted } from 'vue'
import NetworkStatusBar from '@/components/NetworkStatusBar.vue'
import UxSettings from '@/components/UxSettings.vue'

// 全局快捷键（design D16 / ux-platform spec）：
// App.vue 只负责把 keydown 翻译成 window 自定义事件，是否真正处理由页面决定。
// 页面通过 useHotkeys 订阅并调用 event.preventDefault() 表示「已处理」；
// 没有页面处理器时事件不会被 preventDefault，浏览器默认行为（如 Ctrl+F 查找）照常。
function isEditableTarget(target) {
  if (!target || !target.tagName) return false
  const tag = target.tagName.toLowerCase()
  return tag === 'input' || tag === 'textarea' || tag === 'select' || target.isContentEditable === true
}

// 全局快捷键事件名
const APP_EVENTS = {
  save: 'app-save',
  search: 'app-search',
  escape: 'app-escape',
}

function dispatchAppEvent(type) {
  const event = new CustomEvent(type, { cancelable: true })
  window.dispatchEvent(event)
  return event.defaultPrevented
}

function handleKeydown(event) {
  // 中文输入法组合期间不响应，避免候选词操作被误判为快捷键
  if (event.isComposing) return

  const withModifier = event.ctrlKey || event.metaKey
  const plainModifier = withModifier && !event.altKey && !event.shiftKey
  const key = event.key

  if (plainModifier && (key === 's' || key === 'S')) {
    // 保存是明确意图：焦点在输入框内同样派发；是否拦截浏览器「保存网页」由页面处理器决定
    dispatchAppEvent(APP_EVENTS.save)
    return
  }

  if (plainModifier && (key === 'f' || key === 'F')) {
    if (isEditableTarget(event.target)) return
    if (dispatchAppEvent(APP_EVENTS.search)) event.preventDefault()
    return
  }

  if (key === 'Escape') {
    if (dispatchAppEvent(APP_EVENTS.escape)) event.preventDefault()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>
