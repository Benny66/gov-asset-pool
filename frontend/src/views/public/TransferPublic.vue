<template>
  <div class="public-page">
    <div v-loading="loading" class="public-card">
      <template v-if="transfer">
        <div class="status-row">
          <el-tag :type="tagType" effect="dark">{{ transfer.status_label || statusLabel(transfer.status) }}</el-tag>
          <span class="order-no">{{ transfer.order_no || transfer.transfer_no || '-' }}</span>
        </div>

        <h1 class="asset-name">{{ transfer.asset_name || '未命名资产' }}</h1>
        <p class="transfer-no">调剂单号 {{ transfer.transfer_no || '-' }}</p>

        <div class="org-row">
          <span class="org">{{ transfer.from_org_name || '-' }}</span>
          <span class="arrow">→</span>
          <span class="org">{{ transfer.to_org_name || '-' }}</span>
        </div>

        <h2 class="section-title">处理进度</h2>
        <el-timeline v-if="nodes.length">
          <el-timeline-item
            v-for="(node, index) in nodes"
            :key="index"
            :timestamp="node.operated_at || ''"
            placement="top"
          >
            <span class="node-label">{{ node.label || '-' }}</span>
          </el-timeline-item>
        </el-timeline>
        <el-empty v-else description="暂无节点记录" :image-size="60" />
      </template>

      <el-empty v-else-if="!loading" description="单据不存在或链接已失效" />
    </div>
    <p class="footer">本页面仅展示调拨单公开信息</p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { getPublicTransfer } from '@/api'

// 免登录调拨单摘要：最小披露，不含原值/SN/手机号/用途/备注（design D12）
const route = useRoute()
const transfer = ref(null)
const loading = ref(true)

const STATUS_LABELS = {
  pending_from: '待调出确认',
  pending_audit: '待审核',
  approved: '待签收',
  signed: '已签收',
  rejected: '已驳回',
  cancelled: '已撤回',
}
const STATUS_TAG_TYPES = {
  pending_from: 'warning',
  pending_audit: 'warning',
  approved: 'success',
  signed: 'success',
  rejected: 'danger',
  cancelled: 'info',
}

const statusLabel = (status) => STATUS_LABELS[status] || status || '-'
const tagType = computed(() => STATUS_TAG_TYPES[transfer.value?.status] || 'info')
const nodes = computed(() => {
  const list = transfer.value?.nodes || []
  return [...list].sort((a, b) => String(a.operated_at || '').localeCompare(String(b.operated_at || '')))
})

async function load() {
  try {
    const res = await getPublicTransfer(route.params.token)
    // skipGlobalError 请求：interceptor 已 reject 非 200，这里再判一次 code 兜底
    transfer.value = res.code === 200 ? res.data : null
  } catch (e) {
    // 无效 token 返回 code=404：展示空态，不弹全局错误
    transfer.value = null
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.public-page {
  min-height: 100vh;
  padding: 16px;
  background: #f5f7fa;
  box-sizing: border-box;
}
.public-card {
  max-width: 560px;
  margin: 0 auto;
  padding: 20px 16px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  box-sizing: border-box;
}
.status-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
}
.order-no {
  font-size: 12px;
  color: #909399;
  word-break: break-all;
}
.asset-name {
  margin: 0 0 6px;
  font-size: 20px;
  line-height: 1.4;
  color: #303133;
  word-break: break-all;
}
.transfer-no {
  margin: 0 0 16px;
  font-size: 13px;
  color: #909399;
}
.org-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px;
  font-size: 14px;
  color: #303133;
  background: #f5f7fa;
  border-radius: 8px;
}
.org {
  flex: 1;
  word-break: break-all;
}
.arrow {
  color: #909399;
}
.section-title {
  margin: 22px 0 12px;
  font-size: 14px;
  color: #303133;
}
.node-label {
  font-size: 14px;
  color: #303133;
}
.footer {
  margin: 16px 0 0;
  text-align: center;
  font-size: 12px;
  color: #b1b3b8;
}
</style>
