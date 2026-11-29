<!-- GuideEmpty 列表空状态的下一步指引（design D9 空状态表 / page-guide spec）。
     基于 el-empty 包一层，保持列表页既有视觉；列表页通过 el-table 的 #empty 插槽渲染本组件，
     用「下一步做什么 + 可直接点的按钮」替代 Element Plus 默认的「暂无数据」。
     按钮权限判定复用 appStore.hasPermission：无权限时只留文案，避免点进 /403。 -->
<template>
  <el-empty class="guide-empty" :description="hint" :image-size="72">
    <el-button v-if="showAction" type="primary" @click="handleAction">{{ actionText }}</el-button>
  </el-empty>
</template>

<script setup>
import { computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { reportPageEmpty } from '@/composables/useGuideProgress'

const props = defineProps({
  // hint 空状态文案：说明「为什么空、下一步做什么」
  hint: { type: String, default: '' },
  // actionText 按钮文案；为空表示该空态只给文案、不给按钮（如站内消息）
  actionText: { type: String, default: '' },
  // to 跳转目标路由；为空表示按钮走页内弹窗（由父组件监听 action 事件打开）
  to: { type: String, default: '' },
  // need 所需权限码；用户不具备时隐藏按钮
  need: { type: String, default: '' },
})

const emit = defineEmits(['action'])

const appStore = useAppStore()
const router = useRouter()

const showAction = computed(() => !!props.actionText && (!props.need || appStore.hasPermission(props.need)))

// 本页是否为空：渲染即上报、卸载即撤销（design D7）。
// 引导条据此判断「空状态优先展开」，7 个使用方页面因此零改动。
let releasePageEmpty = null

onMounted(() => {
  releasePageEmpty = reportPageEmpty()
})

onUnmounted(() => {
  if (releasePageEmpty) releasePageEmpty()
  releasePageEmpty = null
})

function handleAction() {
  if (props.to) {
    router.push(props.to)
    return
  }
  emit('action')
}
</script>

<style scoped>
.guide-empty {
  padding: 8px 0;
}

.guide-empty :deep(.el-empty__description p) {
  max-width: 420px;
  line-height: 1.7;
  color: var(--el-text-color-regular, #606266);
}
</style>
