<template>
  <section class="page-shell">
    <header class="page-shell__header">
      <el-breadcrumb v-if="breadcrumbs.length" separator="/" class="page-shell__crumbs">
        <el-breadcrumb-item
          v-for="(item, index) in breadcrumbs"
          :key="item.path || item.title"
          :to="index < breadcrumbs.length - 1 && item.path ? { path: item.path } : undefined"
        >
          {{ item.title }}
        </el-breadcrumb-item>
      </el-breadcrumb>
      <h2 class="page-shell__title">{{ pageTitle }}</h2>
    </header>
    <GuideBar />
    <div class="page-shell__body">
      <slot />
    </div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import GuideBar from '@/components/GuideBar.vue'

const props = defineProps({
  title: { type: String, default: '' },
})

const route = useRoute()

// 分组记录：根路由之后第一层带 title 且有 children 的路由（menu-grouping 的两级结构）。
// 不硬编码下标，避免公开页/打印页等非分组路由误判。
const groupRecord = computed(
  () =>
    route.matched.find(
      (record) => record.path !== '/' && record.meta?.title && Array.isArray(record.children) && record.children.length
    ) || null
)

const leafRecord = computed(() => route.matched[route.matched.length - 1] || null)

// 分组默认页：优先取 redirect（字符串或 { path }），否则首叶子 path 为空时用分组自身路径。
function resolveGroupPath(record) {
  if (!record) return ''
  const { redirect } = record
  if (typeof redirect === 'string') return redirect
  if (redirect && typeof redirect === 'object' && redirect.path) return redirect.path
  const base = (record.path || '').replace(/\/$/, '')
  const first = (record.children || [])[0]
  if (!first) return base
  const leafPath = (first.path || '').replace(/^\//, '')
  return [base, leafPath].filter(Boolean).join('/') || '/'
}

const pageTitle = computed(() => props.title || leafRecord.value?.meta?.title || '')

const breadcrumbs = computed(() => {
  const items = []
  if (groupRecord.value) {
    items.push({
      title: groupRecord.value.meta.title,
      path: resolveGroupPath(groupRecord.value),
    })
  }
  if (pageTitle.value) {
    items.push({ title: pageTitle.value, path: '' })
  }
  return items
})
</script>

<style scoped>
.page-shell__header {
  position: sticky;
  top: 0;
  z-index: 100;
  margin: -16px -16px 16px;
  padding: 12px 16px;
  background: var(--el-bg-color, #fff);
  border-bottom: 1px solid var(--el-border-color-lighter, #e4e7ed);
}

.page-shell__title {
  margin: 8px 0 0;
  font-size: 18px;
  font-weight: 600;
  line-height: 1.4;
  color: var(--el-text-color-primary, #303133);
}
</style>
