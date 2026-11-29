<template>
  <transition name="network-fade">
    <div
      v-if="visible"
      class="network-status-bar"
      :class="isOnline ? 'is-online' : 'is-offline'"
      role="status"
      aria-live="polite"
    >
      <el-icon class="network-status-bar__icon">
        <CircleCheckFilled v-if="isOnline" />
        <WarningFilled v-else />
      </el-icon>
      <span>{{ isOnline ? '网络已恢复' : '当前处于离线状态' }}</span>
    </div>
  </transition>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { CircleCheckFilled, WarningFilled } from '@element-plus/icons-vue'

const HIDE_DELAY = 3000

const isOnline = ref(navigator.onLine)
// 离线时挂载即常驻；在线时初始隐藏，只有收到恢复事件才短暂展示
const visible = ref(!navigator.onLine)
let hideTimer = null

function handleOffline() {
  clearTimeout(hideTimer)
  isOnline.value = false
  visible.value = true
}

function handleOnline() {
  isOnline.value = true
  visible.value = true
  clearTimeout(hideTimer)
  hideTimer = setTimeout(() => {
    visible.value = false
  }, HIDE_DELAY)
}

onMounted(() => {
  window.addEventListener('online', handleOnline)
  window.addEventListener('offline', handleOffline)
})

onBeforeUnmount(() => {
  clearTimeout(hideTimer)
  window.removeEventListener('online', handleOnline)
  window.removeEventListener('offline', handleOffline)
})
</script>

<style scoped>
.network-status-bar {
  position: fixed;
  top: 0;
  left: 50%;
  transform: translateX(-50%);
  z-index: 3000;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 18px;
  font-size: 13px;
  line-height: 1;
  color: #fff;
  border-radius: 0 0 6px 6px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
}

.network-status-bar.is-offline {
  background-color: #f56c6c;
}

.network-status-bar.is-online {
  background-color: #67c23a;
}

.network-status-bar__icon {
  font-size: 16px;
}

.network-fade-enter-active,
.network-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.network-fade-enter-from,
.network-fade-leave-to {
  opacity: 0;
  transform: translate(-50%, -100%);
}
</style>
