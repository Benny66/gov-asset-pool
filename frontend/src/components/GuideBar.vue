<!-- GuideBar 页内引导条（design D1 / D5 / D8 / D10，guide-hierarchy + guide-action + guide-entry spec）。
     由 PageShell.vue 统一挂载一次，按当前路由 name 从 config/guides.js 取内容，按权限码过滤。
     四层结构（不可合并、不得增加第五层）：
       L1 pageGuide.title   下一步做什么（对象结构：PAGE_GUIDES[route.name].title）
       L2 pageGuide.reason  为什么值得做
       L3 当前步 title       这一句怎么做（默认只渲染当前一步）
       L4 单一主按钮        跨页步跳转（图标暗示方向，不用箭头字符）/ 本页步标记已完成
     形态由 useGuideProgress.resolveInitialMode 决定：hidden / finished / collapsed / focused。
     本组件是只读提示：不调用任何接口，也不改变页面查询条件；localStorage 只经 useGuideProgress 读写。 -->
<template>
  <section v-if="mode !== 'hidden'" class="guide-bar" role="region" aria-label="页面引导">
    <!-- 完成态：只留一行提示 + 重新查看 -->
    <div v-if="mode === 'finished'" class="guide-bar__finished">
      <el-icon class="guide-bar__icon"><CircleCheck /></el-icon>
      <span class="guide-bar__finished-text">本页引导已完成</span>
      <el-button link type="primary" @click="restart">重新查看</el-button>
    </div>

    <!-- 收起态：只留一行「查看引导」入口 -->
    <div v-else-if="mode === 'collapsed'" class="guide-bar__collapsed">
      <el-button link type="primary" class="guide-bar__expand" @click="expand">
        <el-icon><InfoFilled /></el-icon>
        <span>查看引导</span>
      </el-button>
      <router-link class="guide-bar__more" to="/guide">查看完整指引</router-link>
    </div>

    <!-- 展开态（单步聚焦 / 查看全部） -->
    <template v-else>
      <header class="guide-bar__head">
        <el-icon class="guide-bar__icon"><InfoFilled /></el-icon>
        <span class="guide-bar__title">{{ pageGuide.title }}</span>
        <el-button link type="primary" class="guide-bar__collapse" @click="collapseGuide">收起</el-button>
      </header>

      <p class="guide-bar__reason">{{ pageGuide.reason }}</p>

      <!-- 单步聚焦：只渲染当前一步 + 进度 -->
      <div v-if="!showAll" class="guide-bar__focus">
        <span class="guide-bar__no">{{ currentIndex + 1 }}</span>
        <span class="guide-bar__text">{{ currentStep.title }}</span>
        <span class="guide-bar__progress">{{ currentIndex + 1 }}/{{ visibleSteps.length }}</span>
      </div>

      <!-- 查看全部：每步一行，已完成置灰并打勾 -->
      <ol v-else class="guide-bar__steps">
        <li
          v-for="(step, index) in visibleSteps"
          :key="step.stepIndex"
          class="guide-bar__step"
          :class="{ 'guide-bar__step--done': doneSet.has(step.stepIndex) }"
        >
          <el-icon v-if="doneSet.has(step.stepIndex)" class="guide-bar__check"><CircleCheck /></el-icon>
          <span v-else class="guide-bar__no">{{ index + 1 }}</span>
          <span class="guide-bar__text">{{ step.title }}</span>
          <el-button
            v-if="!doneSet.has(step.stepIndex)"
            class="guide-bar__mark"
            size="small"
            link
            type="primary"
            @click="markStepDone(step.stepIndex)"
          >
            标记完成
          </el-button>
        </li>
      </ol>

      <footer class="guide-bar__foot">
        <el-button v-if="!showAll" class="guide-bar__primary" size="small" type="primary" @click="handlePrimary">
          <span>{{ currentStep.doText }}</span>
          <el-icon v-if="currentStep.to"><ArrowRight /></el-icon>
        </el-button>
        <el-button
          v-if="!showAll && currentStep.to"
          class="guide-bar__mark"
          size="small"
          link
          type="primary"
          @click="markStepDone(currentStep.stepIndex)"
        >
          标记已完成
        </el-button>
        <el-button v-if="!showAll" class="guide-bar__show-all" size="small" link type="primary" @click="showAll = true">
          查看全部
        </el-button>
        <el-button v-else class="guide-bar__focus-one" size="small" link type="primary" @click="showAll = false">
          只看这一步
        </el-button>
        <router-link class="guide-bar__more" to="/guide">查看完整指引</router-link>
      </footer>
    </template>
  </section>
</template>

<script>
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { resolveRoleKey } from '@/config/guides'

// useRoleKey 角色键的唯一解析入口（design D8）：引导条与 /guide 页共用，
// 避免两处各写一份优先级判断而漂移。内部只读 appStore，不发请求。
export function useRoleKey() {
  const appStore = useAppStore()
  return computed(() => resolveRoleKey(appStore.userInfo, appStore.permissions))
}
</script>

<script setup>
// computed 与 useAppStore 由上方普通 <script> 块导入（同一模块作用域，不重复声明）
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowRight, CircleCheck, InfoFilled } from '@element-plus/icons-vue'
import { PAGE_GUIDES } from '@/config/guides'
import {
  clearDone,
  markDone,
  readDone,
  resolveInitialMode,
  writeCollapsed,
} from '@/composables/useGuideProgress'

const appStore = useAppStore()
const route = useRoute()
const router = useRouter()

const roleKey = useRoleKey()

const pageGuide = computed(() => PAGE_GUIDES[route.name] || null)

// 按 need 过滤：不具备该步骤所需权限码就不显示（如经办人看不到「上架资产」）。
// stepIndex 保留「原始数组下标」——完成记录按它存，换角色/调权限都不会错位（design D3）。
const visibleSteps = computed(() => {
  const steps = pageGuide.value?.steps || []
  return steps
    .map((step, stepIndex) => ({ ...step, stepIndex }))
    .filter((step) => !step.need || appStore.hasPermission(step.need))
})

const doneSet = ref(new Set())

function refreshDone() {
  doneSet.value = readDone(roleKey.value, route.name)
}

refreshDone()

// 进度按「过滤后」口径：k = 当前步在过滤后列表中的 1-based 序号，N = 过滤后步骤总数
const doneCount = computed(
  () => visibleSteps.value.filter((step) => doneSet.value.has(step.stepIndex)).length
)

const currentIndex = computed(() => {
  const index = visibleSteps.value.findIndex((step) => !doneSet.value.has(step.stepIndex))
  return index < 0 ? 0 : index
})

const currentStep = computed(() => visibleSteps.value[currentIndex.value] || {})

// 用户显式操作（展开/收起/重新查看）覆盖默认判定；全部完成与无配置时以状态机为准
const modeOverride = ref('')

const baseMode = computed(() =>
  resolveInitialMode({
    roleKey: roleKey.value,
    routeName: route.name,
    total: visibleSteps.value.length,
    doneCount: doneCount.value,
  })
)

const mode = computed(() => {
  if (baseMode.value === 'hidden' || baseMode.value === 'finished') return baseMode.value
  return modeOverride.value || baseMode.value
})

const showAll = ref(false)

function expand() {
  writeCollapsed(roleKey.value, route.name, '0')
  modeOverride.value = 'focused'
}

function collapseGuide() {
  writeCollapsed(roleKey.value, route.name, '1')
  modeOverride.value = 'collapsed'
}

function restart() {
  clearDone(roleKey.value, route.name)
  writeCollapsed(roleKey.value, route.name, '0')
  modeOverride.value = 'focused'
  showAll.value = false
  refreshDone()
}

function markStepDone(stepIndex) {
  markDone(roleKey.value, route.name, stepIndex)
  refreshDone()
  // 标记后保持在展开态：否则「本角色已有记录」会让默认判定立刻收起，用户看不到进度前移
  modeOverride.value = 'focused'
}

// L4 主按钮：跨页步跳转，本页步即「标记已完成」（design D1 / D10）
function handlePrimary() {
  if (currentStep.value.to) {
    router.push(currentStep.value.to)
    return
  }
  markStepDone(currentStep.value.stepIndex)
}

// 切换角色或切页面时重新判定形态，避免把上一页/上一账号的收起态与展开列表带过来
watch(
  () => [roleKey.value, route.name],
  () => {
    modeOverride.value = ''
    showAll.value = false
    refreshDone()
  }
)
</script>

<style scoped>
.guide-bar {
  margin-bottom: 16px;
  padding: 10px 14px;
  font-size: 13px;
  line-height: 1.7;
  color: var(--el-text-color-regular, #606266);
  background: var(--el-color-primary-light-9, #ecf5ff);
  border: 1px solid var(--el-color-primary-light-7, #c6e2ff);
  border-radius: 4px;
}

.guide-bar__head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.guide-bar__icon {
  color: var(--el-color-primary, #409eff);
}

.guide-bar__title {
  flex: 1;
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-bar__reason {
  margin: 2px 0 0;
  color: var(--el-text-color-regular, #606266);
}

.guide-bar__focus {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
}

.guide-bar__steps {
  margin: 6px 0 0;
  padding: 0;
  list-style: none;
}

.guide-bar__step {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding: 2px 0;
}

.guide-bar__no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  font-size: 12px;
  color: #fff;
  background: var(--el-color-primary, #409eff);
  border-radius: 50%;
}

.guide-bar__check {
  color: var(--el-color-success, #67c23a);
}

.guide-bar__step--done {
  opacity: 0.7;
  color: var(--el-text-color-disabled, #a8abb2);
}

.guide-bar__step--done .guide-bar__text {
  color: var(--el-text-color-disabled, #a8abb2);
}

.guide-bar__progress {
  margin-left: auto;
  color: var(--el-text-color-secondary, #909399);
}

.guide-bar__foot {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 8px;
}

.guide-bar__finished {
  display: flex;
  align-items: center;
  gap: 6px;
}

.guide-bar__finished-text {
  flex: 1;
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-bar__collapsed {
  display: flex;
  align-items: center;
  gap: 12px;
}

.guide-bar__more {
  color: var(--el-color-primary, #409eff);
  text-decoration: none;
}

.guide-bar__more:hover {
  text-decoration: underline;
}
</style>
