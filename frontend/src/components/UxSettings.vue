<template>
  <div class="ux-settings">
    <el-tooltip :content="contrast ? '切换到标准浅色' : '开启高对比模式'" placement="left">
      <button
        type="button"
        class="ux-settings__btn"
        :class="{ 'is-active': contrast }"
        :aria-pressed="contrast"
        @click="toggleContrast"
      >
        <el-icon><View /></el-icon>
        <span class="ux-settings__text">{{ contrast ? '高对比' : '标准' }}</span>
      </button>
    </el-tooltip>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { View } from '@element-plus/icons-vue'

const STORAGE_KEY = 'ux_contrast'
const CONTRAST_CLASS = 'contrast-high'

function readContrast() {
  try {
    return localStorage.getItem(STORAGE_KEY) === '1'
  } catch (e) {
    return false
  }
}

const contrast = ref(readContrast())

watch(
  contrast,
  (value) => {
    document.body.classList.toggle(CONTRAST_CLASS, value)
    try {
      localStorage.setItem(STORAGE_KEY, value ? '1' : '0')
    } catch (e) {
      // 存储被禁用：仅本次会话生效
    }
  },
  { immediate: true }
)

function toggleContrast() {
  contrast.value = !contrast.value
}
</script>

<style scoped>
.ux-settings {
  position: fixed;
  right: 20px;
  bottom: 24px;
  z-index: 2000;
}

.ux-settings__btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  font-size: 13px;
  color: var(--el-text-color-regular, #606266);
  cursor: pointer;
  background: var(--el-bg-color, #fff);
  border: 1px solid var(--el-border-color, #dcdfe6);
  border-radius: 18px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.12);
  transition: all 0.2s;
}

.ux-settings__btn:hover {
  color: var(--el-color-primary, #409eff);
  border-color: var(--el-color-primary, #409eff);
}

.ux-settings__btn.is-active {
  color: #fff;
  background: var(--el-color-primary, #409eff);
  border-color: var(--el-color-primary, #409eff);
}

/* 打印页（调拨单等）不显示浮动设置按钮 */
@media print {
  .ux-settings {
    display: none;
  }
}
</style>
