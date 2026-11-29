<template>
  <PageShell title="上架管理">
    <div>
      <el-card shadow="never">
        <div class="toolbar">
          <el-button v-permission="'pools:list'" type="primary" @click="openCreate">上架资产</el-button>
          <el-button @click="fetchList">刷新</el-button>
        </div>

        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="本单位上架单" name="mine" />
          <el-tab-pane label="待审核" name="pending" />
        </el-tabs>

        <el-table :data="list" v-loading="loading" border stripe :row-class-name="rowClassName">
          <el-table-column prop="asset_no" label="资产编号" width="150" show-overflow-tooltip />
          <el-table-column prop="asset_name" label="资产名称" min-width="150" show-overflow-tooltip />
          <el-table-column prop="org_name" label="所属单位" width="150" show-overflow-tooltip />
          <el-table-column label="成色" width="100">
            <template #default="{ row }">{{ conditionLabel(row.condition) || '-' }}</template>
          </el-table-column>
          <el-table-column prop="description" label="上架说明" min-width="160" show-overflow-tooltip />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="submitted_by_name" label="提交人" width="100" />
          <el-table-column label="提交时间" width="170">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="审核信息" min-width="180">
            <template #default="{ row }">
              <div v-if="row.audited_at" class="audit-info">
                <div>{{ row.audited_by_name || '-' }} · {{ formatTime(row.audited_at) }}</div>
                <div v-if="row.audit_remark" class="audit-remark">{{ row.audit_remark }}</div>
              </div>
              <span v-else class="muted">-</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="230" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="openRowDetail(row)">详情</el-button>
              <template v-if="row.status === 'pending'">
                <el-button
                  v-permission="'pools:audit'"
                  size="small"
                  link
                  type="success"
                  @click="handleAudit(row, 'approve')"
                >
                  通过
                </el-button>
                <el-button
                  v-permission="'pools:audit'"
                  size="small"
                  link
                  type="danger"
                  @click="handleAudit(row, 'reject')"
                >
                  驳回
                </el-button>
              </template>
              <el-button
                v-if="row.status === 'approved'"
                v-permission="'pools:edit'"
                size="small"
                link
                type="warning"
                @click="handleOff(row)"
              >
                下架
              </el-button>
            </template>
          </el-table-column>
          <!-- 空态指引：两个页签共用；无 pools:list 的审核员只看到文案、看不到「上架资产」按钮 -->
          <template #empty>
            <GuideEmpty
              :hint="emptyGuide.hint"
              :action-text="emptyGuide.actionText"
              :need="emptyGuide.need"
              @action="openCreate"
            />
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

      <!-- 上架单详情（消息中心跳转 / 行内查看） -->
      <el-dialog v-model="detailVisible" title="上架单详情" width="560px">
        <el-descriptions v-if="detailRow" :column="2" border size="small">
          <el-descriptions-item label="资产编号">{{ detailRow.asset_no }}</el-descriptions-item>
          <el-descriptions-item label="资产名称">{{ detailRow.asset_name }}</el-descriptions-item>
          <el-descriptions-item label="所属单位">{{ detailRow.org_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="成色">{{ conditionLabel(detailRow.condition) || '-' }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="statusTagType(detailRow.status)" size="small">{{ statusLabel(detailRow.status) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="提交人">{{ detailRow.submitted_by_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="提交时间">{{ formatTime(detailRow.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="审核人">{{ detailRow.audited_by_name || '-' }}</el-descriptions-item>
          <el-descriptions-item label="审核时间">{{ formatTime(detailRow.audited_at) }}</el-descriptions-item>
          <el-descriptions-item label="上架说明" :span="2">{{ detailRow.description || '-' }}</el-descriptions-item>
          <el-descriptions-item v-if="detailRow.audit_remark" label="审核备注" :span="2">
            {{ detailRow.audit_remark }}
          </el-descriptions-item>
        </el-descriptions>
        <template #footer>
          <el-button @click="detailVisible = false">关闭</el-button>
        </template>
      </el-dialog>

      <!-- 上架资产 -->
      <el-dialog v-model="createVisible" title="上架到公物仓" width="520px">
        <el-alert v-if="!idleAssets.length" type="warning" :closable="false" show-icon class="idle-tip">
          当前单位没有闲置资产。请先到
          <el-link type="primary" :underline="false" @click="goAssetList">资产档案</el-link>
          将资产标记为闲置后再上架。
        </el-alert>
        <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="90px">
          <el-form-item label="资产" prop="asset_id">
            <el-select v-model="createForm.asset_id" placeholder="选择本单位闲置资产" filterable style="width: 100%" no-data-text="暂无闲置资产">
              <el-option
                v-for="asset in idleAssets"
                :key="asset.id"
                :label="`${asset.name}（${asset.asset_no}）`"
                :value="asset.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="成色" prop="condition">
            <el-select v-model="createForm.condition" placeholder="请选择" style="width: 100%">
              <el-option v-for="item in conditionOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="上架说明" prop="description">
            <el-input v-model="createForm.description" type="textarea" :rows="3" maxlength="500" show-word-limit placeholder="如 外观良好，含电源" />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="createVisible = false">取消</el-button>
          <el-button type="primary" :loading="creating" :disabled="!idleAssets.length" @click="handleCreate">提交</el-button>
        </template>
      </el-dialog>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import GuideEmpty from '@/components/GuideEmpty.vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { EMPTY_GUIDES } from '@/config/guides'
import {
  getPoolListingList,
  createPoolListing,
  auditPoolListing,
  offPoolListing,
  getAssetList,
  getDictItemsByCode,
} from '@/api'

const router = useRouter()
const route = useRoute()

const STATUS_MAP = {
  pending: { label: '待审核', tag: 'warning' },
  approved: { label: '已入池', tag: 'success' },
  rejected: { label: '已驳回', tag: 'danger' },
  off: { label: '已下架', tag: 'info' },
  locked: { label: '调剂中', tag: 'warning' },
  closed: { label: '已调拨', tag: 'info' },
}
const statusLabel = (status) => STATUS_MAP[status]?.label || status || '-'
const statusTagType = (status) => STATUS_MAP[status]?.tag || 'info'

const activeTab = ref('mine')
const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10 })

const conditionOptions = ref([])
const conditionLabel = (code) => conditionOptions.value.find((c) => c.value === code)?.label || code || ''

// 空态指引：文案与按钮统一取 config/guides.js（两个页签共用同一份）
const emptyGuide = EMPTY_GUIDES.PoolListing

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

// 详情弹窗（行内查看 / 消息中心 highlight 跳转）
const detailVisible = ref(false)
const detailRow = ref(null)
// 消息中心定位命中的行，短暂高亮便于肉眼确认
const highlightRowId = ref(0)
const rowClassName = ({ row }) => (row.id === highlightRowId.value ? 'row-highlight' : '')

function openRowDetail(row) {
  detailRow.value = row
  detailVisible.value = true
}

function clearHighlightQuery() {
  if (!route.query.highlight) return
  const rest = { ...route.query }
  delete rest.highlight
  router.replace({ path: route.path, query: rest })
}

// 消息中心跳转：/pools/listings?highlight=<上架单ID>，先在本单位、再在待审核列表里定位
async function handleHighlight() {
  const id = Number(route.query.highlight)
  if (!id) return
  for (const tab of ['mine', 'pending']) {
    const params = { page: 1, page_size: 100 }
    if (tab === 'pending') params.scope = 'pending'
    let res
    try {
      res = await getPoolListingList(params)
    } catch (e) {
      continue
    }
    const rows = res.data?.list || []
    const found = rows.find((item) => item.id === id)
    if (found) {
      activeTab.value = tab
      query.page = 1
      list.value = rows
      total.value = res.data?.total || 0
      highlightRowId.value = id
      openRowDetail(found)
      clearHighlightQuery()
      return
    }
  }
  ElMessage.info('未在当前列表中定位到该记录')
  clearHighlightQuery()
}

watch(
  () => route.query.highlight,
  (val) => {
    if (val) handleHighlight()
  },
)
async function fetchList() {
  loading.value = true
  try {
    // 本单位：不传 scope（后端默认按本单位过滤）；待审核：scope=pending
    const params = { page: query.page, page_size: query.page_size }
    if (activeTab.value === 'pending') params.scope = 'pending'
    const res = await getPoolListingList(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function handleTabChange() {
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

async function handleAudit(row, action) {
  if (action === 'approve') {
    await ElMessageBox.confirm(`确定通过「${row.asset_name}」的上架申请？通过后该资产进入共享池。`, '提示', { type: 'info' })
      .then(async () => {
        await auditPoolListing(row.id, { action: 'approve', remark: '' })
        ElMessage.success('审核通过')
        fetchList()
      })
      .catch(() => {})
    return
  }

  // 驳回理由必填：拦截空提交（后端同样校验）
  await ElMessageBox.prompt('请填写驳回理由', '驳回上架申请', {
    confirmButtonText: '确定驳回',
    cancelButtonText: '取消',
    inputType: 'textarea',
    inputPlaceholder: '驳回理由将通知提交人',
    inputValidator: (value) => (value && value.trim() ? true : '请填写驳回理由'),
  })
    .then(async ({ value }) => {
      await auditPoolListing(row.id, { action: 'reject', remark: value.trim() })
      ElMessage.success('已驳回')
      fetchList()
    })
    .catch(() => {})
}

function handleOff(row) {
  ElMessageBox.confirm(`确定将「${row.asset_name}」下架？下架后共享池不再展示。`, '提示', { type: 'warning' })
    .then(async () => {
      await offPoolListing(row.id)
      ElMessage.success('已下架')
      fetchList()
    })
    .catch(() => {})
}

// 上架
const createVisible = ref(false)
const creating = ref(false)
const createFormRef = ref(null)
const idleAssets = ref([])
const createForm = reactive({ asset_id: null, condition: '', description: '' })
const createRules = {
  asset_id: [{ required: true, message: '请选择资产', trigger: 'change' }],
}

async function loadOptions() {
  try {
    const res = await getDictItemsByCode('asset_condition')
    conditionOptions.value = res.data || []
  } catch (e) {
    conditionOptions.value = []
  }
}

async function loadIdleAssets() {
  try {
    const res = await getAssetList({ page: 1, page_size: 100, status: 'idle' })
    idleAssets.value = res.data.list || []
  } catch (e) {
    idleAssets.value = []
  }
}

function goAssetList() {
  createVisible.value = false
  router.push('/asset/list')
}

async function openCreate() {
  Object.assign(createForm, { asset_id: null, condition: '', description: '' })
  createVisible.value = true
  createFormRef.value?.clearValidate()
  await loadIdleAssets()
}

async function handleCreate() {
  const valid = await createFormRef.value.validate().catch(() => false)
  if (!valid) return
  creating.value = true
  try {
    await createPoolListing({
      asset_id: createForm.asset_id,
      condition: createForm.condition,
      description: createForm.description,
    })
    ElMessage.success('已提交上架申请，等待审核')
    createVisible.value = false
    activeTab.value = 'mine'
    query.page = 1
    fetchList()
  } finally {
    creating.value = false
  }
}

onMounted(() => {
  loadOptions()
  fetchList()
  handleHighlight()
})
</script>

<style scoped>
.toolbar {
  margin-bottom: 8px;
  display: flex;
  gap: 8px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
.audit-info {
  font-size: 12px;
  color: #606266;
  line-height: 18px;
}
.audit-remark {
  color: #f56c6c;
}
.muted {
  color: #c0c4cc;
}
.idle-tip {
  margin-bottom: 12px;
}
:deep(.row-highlight) {
  background: var(--el-color-warning-light-8, #fdf6ec) !important;
}
</style>
