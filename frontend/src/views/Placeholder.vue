<template>
  <el-card shadow="never">
    <el-empty :description="`「${title}」页面建设中`" />
  </el-card>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'

// 占位页：本批只做路由定位，真实页面由后续批次替换掉 component 指向。
const route = useRoute()
const title = computed(() => route.meta.title || '该功能')
</script>

<style scoped>
.el-card {
  min-height: 320px;
}
</style>
