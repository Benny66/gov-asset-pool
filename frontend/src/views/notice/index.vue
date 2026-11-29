<template>
  <PageShell title="站内消息">
    <div>
      <el-card shadow="never">
        <div class="notice-head">
          <div class="head-left">
            <span class="head-title">站内消息</span>
            <el-badge :value="pendingCount" :hidden="!pendingCount" type="danger" class="head-badge">
              <span class="head-sub">未读 {{ unreadTotal }} 条 · 待处理 {{ pendingCount }} 条</span>
            </el-badge>
          </div>
          <div class="head-actions">
            <el-select v-model="readFilter" style="width: 130px" @change="handleFilterChange">
              <el-option label="全部消息" value="" />
              <el-option label="仅未读" value="false" />
              <el-option label="仅已读" value="true" />
            </el-select>
            <el-button v-permission="'notices:view'" type="primary" :disabled="!unreadTotal" @click="handleReadAll">
              全部标记已读
            </el-button>
          </div>
        </div>

        <el-radio-group v-model="category" class="category-tabs" @change="handleFilterChange">
          <el-radio-button v-for="item in CATEGORY_OPTIONS" :key="item.value" :value="item.value">
            {{ item.label }}
          </el-radio-button>
        </el-radio-group>

        <el-table
          :data="list"
          v-loading="loading"
          border
          stripe
          :row-class-name="rowClassName"
          @row-click="handleRowClick"
        >
          <el-table-column label="状态" width="80">
            <template #default="{ row }">
              <el-tag v-if="!row.is_read" type="danger" size="small">未读</el-tag>
              <el-tag v-else type="info" size="small">已读</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="消息" min-width="320">
            <template #default="{ row }">
              <div class="msg-title">{{ row.title }}</div>
              <div class="msg-content">{{ row.content }}</div>
            </template>
          </el-table-column>
          <el-table-column label="类型" width="130">
            <template #default="{ row }">
              <span class="msg-type">{{ typeLabel(row.type) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="时间" width="170">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="{ row }">
              <el-button v-if="!row.is_read" size="small" link type="primary" @click.stop="handleRead(row)">
                标记已读
              </el-button>
              <el-button v-if="canJump(row)" size="small" link type="primary" @click.stop="handleJump(row)">
                查看详情
              </el-button>
            </template>
          </el-table-column>
          <!-- 空态指引：站内消息没有可点的写操作，只给文案不给按钮 -->
          <template #empty>
            <GuideEmpty :hint="emptyGuide.hint" />
          </template>
        </el-table>

        <el-pagination
          class="pagination"
          :current-page="query.page"
          :page-size="query.page_size"
          :total="total"
          layout="total, prev, pager, next, sizes"
          :page-sizes="[10, 20, 50]"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </el-card>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import GuideEmpty from '@/components/GuideEmpty.vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { EMPTY_GUIDES } from '@/config/guides'
import {
  getNoticeList,
  getNoticeUnreadCount,
  markNoticeRead,
  markAllNoticesRead,
} from '@/api'

const router = useRouter()

const TYPE_LABELS = {
  transfer_submitted: '调剂申请',
  transfer_approved: '调剂通过',
  transfer_rejected: '调剂驳回',
  pending_sign: '待签收',
  transfer_signed: '调剂签收',
  pool_audited: '上架审核',
}
// related_type → 目标页（带 highlight 供目标页定位单据）
const RELATED_ROUTES = {
  transfer: '/transfer',
  pool_listing: '/pools/listings',
}
// 三类分类筛选（不传 = 全部）；与后端 notices.category 口径一致
const CATEGORY_OPTIONS = [
  { value: '', label: '全部' },
  { value: 'todo', label: '待办通知' },
  { value: 'result', label: '审批结果' },
  { value: 'sign', label: '签收提醒' },
]

const list = ref([])
const total = ref(0)
const loading = ref(false)
// 「待处理」口径：未读且 category ∈ todo|sign，与工作台角标一致
const pendingCount = ref(0)
// 全部未读数：页头展示与「全部标记已读」可用性（result 未读也能清）
const unreadTotal = ref(0)
const category = ref('')
const readFilter = ref('')
const query = reactive({ page: 1, page_size: 10 })

// 空态指引：文案取 config/guides.js 的 NoticeCenter（该空态没有下一步按钮）
const emptyGuide = EMPTY_GUIDES.NoticeCenter

const typeLabel = (type) => TYPE_LABELS[type] || type || '-'

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

const rowClassName = ({ row }) => (row.is_read ? '' : 'row-unread')

function canJump(row) {
  return !!RELATED_ROUTES[row.related_type] && !!row.related_id
}

async function fetchList() {
  loading.value = true
  try {
    const params = { page: query.page, page_size: query.page_size }
    if (category.value) params.category = category.value
    if (readFilter.value !== '') params.is_read = readFilter.value
    const res = await getNoticeList(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

async function fetchUnreadCounts() {
  try {
    // scope=pending 只统计 todo+sign（与工作台角标一致）；不带 scope 即全部未读
    const [pendingRes, allRes] = await Promise.all([
      getNoticeUnreadCount({ scope: 'pending' }),
      getNoticeUnreadCount(),
    ])
    pendingCount.value = pendingRes.data?.unread_count || 0
    unreadTotal.value = allRes.data?.unread_count || 0
  } catch (e) {
    pendingCount.value = 0
    unreadTotal.value = 0
  }
}

function handleFilterChange() {
  query.page = 1
  fetchList()
}

function handlePageChange(page) {
  query.page = page
  fetchList()
}

function handleSizeChange(size) {
  query.page_size = size
  query.page = 1
  fetchList()
}

async function handleRead(row) {
  await markNoticeRead(row.id)
  // 未读数与列表同步刷新：标记已读后立即减少
  await Promise.all([fetchUnreadCounts(), fetchList()])
}

async function handleReadAll() {
  await markAllNoticesRead()
  ElMessage.success('全部消息已标记为已读')
  await Promise.all([fetchUnreadCounts(), fetchList()])
}

async function handleJump(row) {
  if (!row.is_read) {
    try {
      await handleRead(row)
    } catch (e) {
      // 已读失败不阻断跳转
    }
  }
  const base = RELATED_ROUTES[row.related_type]
  if (!base) return
  router.push({ path: base, query: { highlight: row.related_id } })
}

function handleRowClick(row) {
  if (canJump(row)) handleJump(row)
}

onMounted(() => {
  fetchUnreadCounts()
  fetchList()
})
</script>

<style scoped>
.notice-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}
.head-left {
  display: flex;
  align-items: center;
  gap: 14px;
}
.head-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}
.head-sub {
  font-size: 13px;
  color: #909399;
}
.head-badge {
  display: inline-flex;
  align-items: center;
}
.head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
.category-tabs {
  margin-bottom: 12px;
}
.msg-title {
  font-weight: 600;
  color: #303133;
  line-height: 20px;
}
.msg-content {
  font-size: 13px;
  color: #606266;
  line-height: 20px;
  word-break: break-all;
}
.msg-type {
  font-size: 13px;
  color: #909399;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
:deep(.row-unread) {
  cursor: pointer;
}
:deep(.row-unread .msg-title) {
  color: #409eff;
}
</style>
