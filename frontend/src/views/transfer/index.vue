<template>
  <PageShell title="调剂单">
    <div>
      <el-card shadow="never">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="我的申请" name="mine" />
          <el-tab-pane label="待办处理" name="todo" />
          <el-tab-pane label="全部记录" name="all" />
        </el-tabs>

        <div class="toolbar">
          <template v-if="activeTab === 'todo'">
            <el-radio-group v-model="todoScope" size="small" @change="handleTodoScopeChange">
              <el-radio-button value="todo_from">待调出确认</el-radio-button>
              <el-radio-button value="todo_audit">待审核</el-radio-button>
              <el-radio-button value="todo_sign">待签收</el-radio-button>
            </el-radio-group>
          </template>
          <template v-if="activeTab === 'all'">
            <el-select v-model="statusFilter" placeholder="全部状态" clearable style="width: 150px" @change="handleSearch">
              <el-option v-for="s in STATUS_OPTIONS" :key="s.value" :label="s.label" :value="s.value" />
            </el-select>
          </template>
          <el-button @click="fetchList">刷新</el-button>
        </div>

        <el-table :data="list" v-loading="loading" border stripe>
          <el-table-column prop="transfer_no" label="调剂单号" width="150" show-overflow-tooltip />
          <el-table-column label="资产" min-width="160" show-overflow-tooltip>
            <template #default="{ row }">{{ row.asset_name }}（{{ row.asset_no }}）</template>
          </el-table-column>
          <el-table-column label="调出 → 调入" min-width="200" show-overflow-tooltip>
            <template #default="{ row }">{{ row.from_org_name || '-' }} → {{ row.to_org_name || '-' }}</template>
          </el-table-column>
          <el-table-column prop="applicant_name" label="申请人" width="100" />
          <el-table-column prop="purpose" label="用途" min-width="150" show-overflow-tooltip />
          <el-table-column prop="receive_dept" label="领用部门" width="110" show-overflow-tooltip />
          <el-table-column label="状态" width="110">
            <template #default="{ row }">
              <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="提交时间" width="170">
            <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column label="操作" width="230" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="openDetail(row)">详情</el-button>
              <el-button
                v-if="canCancel(row)"
                v-permission="'transfers:create'"
                size="small"
                link
                type="info"
                @click="handleCancel(row)"
              >
                撤回
              </el-button>
              <el-button
                v-if="canConfirm(row)"
                v-permission="'transfers:confirm'"
                size="small"
                link
                type="primary"
                @click="handleConfirm(row)"
              >
                确认
              </el-button>
              <el-button
                v-if="canAudit(row)"
                v-permission="'transfers:audit'"
                size="small"
                link
                type="success"
                @click="handleAudit(row)"
              >
                审批
              </el-button>
              <el-button
                v-if="canSign(row)"
                v-permission="'transfers:sign'"
                size="small"
                link
                type="success"
                @click="handleSign(row)"
              >
                签收
              </el-button>
              <el-button v-if="row.order_no" size="small" link type="primary" @click="openPrint(row)">打印</el-button>
            </template>
          </el-table-column>
          <!-- 空状态：用下一步指引替换 Element Plus 默认「暂无数据」（design D9） -->
          <template #empty>
            <GuideEmpty :hint="emptyGuide.hint" :action-text="emptyGuide.actionText" :to="emptyGuide.to" :need="emptyGuide.need" />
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

      <!-- 调剂单详情 -->
      <el-drawer v-model="detailVisible" title="调剂单详情" size="680px">
        <div v-loading="detailLoading">
          <template v-if="detail">
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="调剂单号">{{ detail.transfer.transfer_no }}</el-descriptions-item>
              <el-descriptions-item label="状态">
                <el-tag :type="statusTagType(detail.transfer.status)" size="small">
                  {{ statusLabel(detail.transfer.status) }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="资产名称">{{ detail.asset.name }}</el-descriptions-item>
              <el-descriptions-item label="资产编号">{{ detail.asset.asset_no }}</el-descriptions-item>
              <el-descriptions-item label="规格">{{ detail.asset.spec || '-' }}</el-descriptions-item>
              <el-descriptions-item label="类别">{{ categoryLabel(detail.asset.category_code) }}</el-descriptions-item>
              <el-descriptions-item label="调出单位">{{ detail.from_org_name || '-' }}</el-descriptions-item>
              <el-descriptions-item label="调入单位">{{ detail.to_org_name || '-' }}</el-descriptions-item>
              <el-descriptions-item label="申请人">{{ detail.applicant_name || '-' }}</el-descriptions-item>
              <el-descriptions-item label="领用部门">{{ detail.transfer.receive_dept || '-' }}</el-descriptions-item>
              <el-descriptions-item label="交付方式">{{ deliveryLabel(detail.transfer.delivery_method) }}</el-descriptions-item>
              <el-descriptions-item label="期望交付">{{ detail.transfer.expected_at || '-' }}</el-descriptions-item>
              <el-descriptions-item label="用途" :span="2">{{ detail.transfer.purpose || '-' }}</el-descriptions-item>
              <el-descriptions-item v-if="detail.transfer.reject_reason" label="驳回理由" :span="2">
                <span class="reject-reason">{{ detail.transfer.reject_reason }}</span>
              </el-descriptions-item>
              <el-descriptions-item v-if="detail.transfer.order_no" label="调拨单号">
                {{ detail.transfer.order_no }}
              </el-descriptions-item>
              <el-descriptions-item label="提交时间">{{ formatTime(detail.transfer.created_at) }}</el-descriptions-item>
            </el-descriptions>

            <div v-if="detail.transfer.sign_photo_url" class="sign-photo-block">
              <span class="sign-photo-label">签收照片：</span>
              <el-image
                :src="detail.transfer.sign_photo_url"
                fit="cover"
                class="sign-photo-thumb"
                :preview-src-list="[detail.transfer.sign_photo_url]"
                preview-teleported
              />
            </div>

            <h4 class="section-title">流程进度</h4>
            <div class="progress-wrap" :class="{ 'is-cancelled': detail.transfer.status === 'cancelled' }">
              <div class="progress-steps">
                <template v-for="(step, index) in progressSteps" :key="step.key">
                  <div class="progress-step" :class="step.state">
                    <div class="progress-dot">{{ index + 1 }}</div>
                    <div class="progress-label">{{ step.label }}</div>
                    <div v-if="step.flow" class="progress-meta">
                      <span>{{ step.flow.operator_name || '-' }}</span>
                      <span>{{ formatTime(step.flow.created_at) }}</span>
                    </div>
                    <div v-else class="progress-meta muted">未到达</div>
                  </div>
                  <div
                    v-if="index < progressSteps.length - 1"
                    class="progress-line"
                    :class="{ done: step.state === 'done' }"
                  />
                </template>
              </div>
              <p v-if="detail.transfer.status === 'cancelled'" class="progress-cancelled">该调剂单已撤回</p>
            </div>

            <h4 class="section-title">流转记录</h4>
            <el-timeline v-if="history.length">
              <el-timeline-item
                v-for="(flow, idx) in history"
                :key="idx"
                :timestamp="formatTime(flow.created_at)"
                placement="top"
              >
                <div class="history-node">
                  <span class="history-action">{{ nodeLabel(flow.node) }}</span>
                  <span class="history-operator">操作人：{{ flow.operator_name || '-' }}</span>
                  <p v-if="flow.remark" class="history-remark">{{ flow.remark }}</p>
                </div>
              </el-timeline-item>
            </el-timeline>
            <el-empty v-else description="暂无流转记录" :image-size="70" />

            <div v-if="detail.transfer.order_no" class="drawer-footer">
              <el-button type="primary" @click="openPrint(detail.transfer)">打印调拨单</el-button>
            </div>
          </template>
          <el-empty v-else-if="!detailLoading" description="调剂单不存在或无权查看" />
        </div>
      </el-drawer>

      <!-- 驳回：固定模板 + 补充说明 -->
      <el-dialog v-model="rejectVisible" title="驳回调剂申请" width="560px">
        <el-form label-width="90px">
          <el-form-item label="驳回模板">
            <el-radio-group v-model="rejectForm.template" class="reject-templates">
              <el-radio v-for="tpl in REJECT_TEMPLATES" :key="tpl" :value="tpl" border class="reject-radio">
                {{ tpl }}
              </el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="补充说明">
            <el-input
              v-model="rejectForm.extra"
              type="textarea"
              :rows="3"
              maxlength="200"
              show-word-limit
              placeholder="选填，将拼接在模板之后"
            />
          </el-form-item>
        </el-form>
        <p class="reject-preview">最终理由：{{ rejectPreview || '（请选择模板或填写补充说明）' }}</p>
        <template #footer>
          <el-button @click="rejectVisible = false">取消</el-button>
          <el-button type="danger" :loading="rejectSubmitting" @click="confirmReject">确认驳回</el-button>
        </template>
      </el-dialog>

      <!-- 签收：可选上传 1 张照片 -->
      <el-dialog v-model="signVisible" title="调拨签收" width="480px">
        <el-alert
          type="warning"
          :closable="false"
          show-icon
          title="签收后原资产出库，并在本单位新建资产记录"
          class="sign-tip"
        />
        <div class="sign-photo-row">
          <el-image
            v-if="signPhotoUrl"
            :src="signPhotoUrl"
            fit="cover"
            class="sign-photo-thumb"
            :preview-src-list="[signPhotoUrl]"
            preview-teleported
          />
          <label v-else class="sign-upload">
            <input type="file" accept="image/*" capture="environment" class="hidden-input" @change="handleSignPhotoPick" />
            <span>{{ signUploading ? '上传中…' : '+ 上传签收照片' }}</span>
          </label>
          <el-button v-if="signPhotoUrl" link type="danger" @click="signPhotoUrl = ''">移除</el-button>
        </div>
        <p class="sign-hint">签收照片可选，最多 1 张</p>
        <template #footer>
          <el-button @click="signVisible = false">取消</el-button>
          <el-button type="primary" :loading="signSubmitting" @click="confirmSign">确认签收</el-button>
        </template>
      </el-dialog>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getTransferList,
  getTransferDetail,
  confirmTransfer,
  auditTransfer,
  signTransfer,
  cancelTransfer,
  uploadTransferSignPhoto,
  getDictItemsByCode,
} from '@/api'
import { useAppStore } from '@/stores/app'
import { EMPTY_GUIDES } from '@/config/guides'
import GuideEmpty from '@/components/GuideEmpty.vue'

const appStore = useAppStore()
const router = useRouter()
const route = useRoute()

// 空状态文案取自 guides.js 单一数据源（design D9）
const emptyGuide = EMPTY_GUIDES.TransferList

const STATUS_OPTIONS = [
  { value: 'pending_from', label: '待调出确认', tag: 'warning' },
  { value: 'pending_audit', label: '待审核', tag: 'warning' },
  { value: 'approved', label: '待签收', tag: 'success' },
  { value: 'signed', label: '已签收', tag: 'success' },
  { value: 'rejected', label: '已驳回', tag: 'danger' },
  { value: 'cancelled', label: '已撤回', tag: 'info' },
]
const NODE_LABELS = {
  submit: '提交调剂申请',
  from_confirm: '调出单位确认',
  audit_pass: '审批通过',
  audit_reject: '审批驳回',
  sign: '调入方签收',
  cancel: '申请人撤回',
}
const statusLabel = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.label || status || '-'
const statusTagType = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.tag || 'info'
const nodeLabel = (node) => NODE_LABELS[node] || node || '-'

// 驳回内置模板（transfer-workbench spec）
const REJECT_TEMPLATES = ['资产已被其他单位申领', '资产故障待维修', '本单位内部优先使用']
// 交付方式文案回退常量：字典停用/接口失败/为空时用它，保证不出现空白或 undefined
const DELIVERY_FALLBACK = { self_pickup: '自取', delivery: '配送' }
const deliveryDict = ref([])
// DELIVERY_LABELS：优先读 delivery_method 字典的 label，缺失项回退原常量（design D12）
const DELIVERY_LABELS = computed(() => {
  const map = { ...DELIVERY_FALLBACK }
  for (const item of deliveryDict.value || []) {
    if (item && item.value) map[item.value] = item.label || map[item.value] || item.value
  }
  return map
})
const deliveryLabel = (value) => DELIVERY_LABELS.value[value] || '自取'

const activeTab = ref('mine')
const todoScope = ref('todo_from')
const statusFilter = ref('')
const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10 })

const categoryOptions = ref([])
const categoryLabel = (code) => categoryOptions.value.find((c) => c.value === code)?.label || code || '-'

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

const myOrgID = computed(() => appStore.userInfo?.org_id || 0)
const myUserID = computed(() => appStore.userInfo?.id || 0)

// 操作可见性：状态 + 权限 + 归属（后端仍会二次校验）
const canCancel = (row) =>
  row.status === 'pending_from' && row.applicant_id === myUserID.value && appStore.hasPermission('transfers:create')
const canConfirm = (row) =>
  row.status === 'pending_from' &&
  appStore.hasPermission('transfers:confirm') &&
  (appStore.isAdmin || row.from_org_id === myOrgID.value)
const canAudit = (row) => row.status === 'pending_audit' && appStore.hasPermission('transfers:audit')
const canSign = (row) =>
  row.status === 'approved' &&
  appStore.hasPermission('transfers:sign') &&
  (appStore.isAdmin || row.to_org_id === myOrgID.value)

function currentScope() {
  if (activeTab.value === 'mine') return 'mine'
  if (activeTab.value === 'all') return 'all'
  return todoScope.value
}

async function fetchList() {
  loading.value = true
  try {
    const params = { page: query.page, page_size: query.page_size, scope: currentScope() }
    if (activeTab.value === 'all' && statusFilter.value) params.status = statusFilter.value
    const res = await getTransferList(params)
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

function handleTodoScopeChange() {
  query.page = 1
  fetchList()
}

function handleSearch() {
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

// 详情
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref(null)
const history = computed(() => detail.value?.history || [])

// 节点进度：提交 → 调出确认 → 审核 → 签收；驳回在审核节点标红并终止，撤回整体标灰
const PROGRESS_STEPS = [
  { key: 'submit', label: '提交申请', nodes: ['submit'] },
  { key: 'from_confirm', label: '调出确认', nodes: ['from_confirm'] },
  { key: 'audit', label: '审核', nodes: ['audit_pass', 'audit_reject'] },
  { key: 'sign', label: '签收', nodes: ['sign'] },
]
const progressSteps = computed(() => {
  const transfer = detail.value?.transfer
  if (!transfer) return []
  const latest = {}
  ;(detail.value?.history || []).forEach((flow) => {
    latest[flow.node] = flow
  })
  const rejected = transfer.status === 'rejected'
  const cancelled = transfer.status === 'cancelled'
  return PROGRESS_STEPS.map((definition) => {
    const flow = definition.nodes.map((node) => latest[node]).find(Boolean)
    let state = flow ? 'done' : 'pending'
    let label = definition.label
    if (definition.key === 'audit' && rejected) {
      state = 'error'
      label = '审核驳回'
    }
    if (cancelled) state = 'cancelled'
    return {
      ...definition,
      label,
      flow,
      state,
      hidden: rejected && definition.key === 'sign',
    }
  }).filter((step) => !step.hidden)
})

// 驳回弹窗
const rejectVisible = ref(false)
const rejectSubmitting = ref(false)
const rejectRow = ref(null)
const rejectForm = reactive({ template: '', extra: '' })
const rejectPreview = computed(() => {
  const template = (rejectForm.template || '').trim()
  const extra = (rejectForm.extra || '').trim()
  if (template && extra) return `${template}：${extra}`
  return template || extra
})

// 签收弹窗
const signVisible = ref(false)
const signSubmitting = ref(false)
const signUploading = ref(false)
const signRow = ref(null)
const signPhotoUrl = ref('')

async function openDetail(row) {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  try {
    const res = await getTransferDetail(row.id)
    detail.value = res.data
  } catch (e) {
    detail.value = null
  } finally {
    detailLoading.value = false
  }
}

function openPrint(row) {
  router.push(`/print/transfer/${row.id}`)
}

// 消息中心跳转：/transfer?highlight=<调剂单ID> 直接打开详情抽屉
async function openHighlight() {
  const id = Number(route.query.highlight)
  if (!id) return
  await openDetail({ id })
}

watch(
  () => route.query.highlight,
  (val) => {
    if (val) openHighlight()
  },
)

async function afterAction(message) {
  ElMessage.success(message)
  fetchList()
  if (detailVisible.value && detail.value) await openDetail(detail.value.transfer)
}

function handleCancel(row) {
  ElMessageBox.confirm(`确定撤回调剂单「${row.transfer_no}」？撤回后资产将恢复为闲置。`, '提示', { type: 'warning' })
    .then(async () => {
      await cancelTransfer(row.id, {})
      await afterAction('已撤回')
    })
    .catch(() => {})
}

function handleConfirm(row) {
  ElMessageBox.confirm(`确定确认调出「${row.asset_name}」？确认后进入审核环节。`, '提示', { type: 'info' })
    .then(async () => {
      await confirmTransfer(row.id, { action: 'confirm', remark: '' })
      await afterAction('已确认调出')
    })
    .catch(() => {})
}

async function handleAudit(row) {
  const action = await ElMessageBox.confirm(`是否通过「${row.asset_name}」的调剂申请？`, '调剂审批', {
    confirmButtonText: '通过',
    cancelButtonText: '驳回',
    distinguishCancelAndClose: true,
    type: 'warning',
  })
    .then(() => 'approve')
    .catch((err) => (err === 'cancel' ? 'reject' : null))

  if (!action) return

  if (action === 'approve') {
    try {
      await auditTransfer(row.id, { action: 'approve', remark: '' })
      await afterAction('审批通过，已生成调拨单')
    } catch (e) {
      // 业务错误由拦截器 toast
    }
    return
  }

  openRejectDialog(row)
}

function openRejectDialog(row) {
  rejectRow.value = row
  Object.assign(rejectForm, { template: '', extra: '' })
  rejectVisible.value = true
}

async function confirmReject() {
  const reason = rejectPreview.value
  if (!reason) {
    ElMessage.warning('请选择驳回模板或填写补充说明')
    return
  }
  rejectSubmitting.value = true
  try {
    await auditTransfer(rejectRow.value.id, { action: 'reject', reason })
    rejectVisible.value = false
    await afterAction('已驳回，已通知申请人')
  } catch (e) {
    // 业务错误由拦截器 toast
  } finally {
    rejectSubmitting.value = false
  }
}

function handleSign(row) {
  signRow.value = row
  signPhotoUrl.value = ''
  signVisible.value = true
}

async function handleSignPhotoPick(event) {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return
  if (!file.type || !file.type.startsWith('image/')) {
    ElMessage.warning('仅支持图片文件')
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    ElMessage.warning('图片不能超过 5MB')
    return
  }
  signUploading.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await uploadTransferSignPhoto(formData)
    signPhotoUrl.value = res.data?.url || ''
  } catch (e) {
    // 上传失败由拦截器 toast
  } finally {
    signUploading.value = false
  }
}

async function confirmSign() {
  if (!signRow.value) return
  signSubmitting.value = true
  try {
    await signTransfer(signRow.value.id, { sign_photo_url: signPhotoUrl.value, remark: '' })
    signVisible.value = false
    await afterAction('签收成功，已生成调入资产')
  } catch (e) {
    // 业务错误由拦截器 toast
  } finally {
    signSubmitting.value = false
  }
}

onMounted(async () => {
  try {
    const res = await getDictItemsByCode('asset_category')
    categoryOptions.value = res.data || []
  } catch (e) {
    categoryOptions.value = []
  }
  try {
    const res = await getDictItemsByCode('delivery_method')
    deliveryDict.value = res.data || []
  } catch (e) {
    // 字典不可用：DELIVERY_LABELS 已回退到 DELIVERY_FALLBACK，页面不空白
    deliveryDict.value = []
  }
  fetchList()
  openHighlight()
})
</script>

<style scoped>
.toolbar {
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
.section-title {
  margin: 20px 0 12px;
  font-size: 14px;
  color: #303133;
}
.reject-reason {
  color: #f56c6c;
}
.history-action {
  font-weight: 600;
  margin-right: 8px;
}
.history-operator {
  font-size: 12px;
  color: #909399;
}
.history-remark {
  margin: 4px 0 0;
  font-size: 13px;
  color: #606266;
}
.drawer-footer {
  margin-top: 20px;
  text-align: right;
}
.progress-wrap {
  padding: 8px 4px 4px;
}
.progress-steps {
  display: flex;
  align-items: flex-start;
}
.progress-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 96px;
  text-align: center;
}
.progress-dot {
  width: 26px;
  height: 26px;
  line-height: 26px;
  font-size: 13px;
  color: #909399;
  background: #e4e7ed;
  border-radius: 50%;
}
.progress-step.done .progress-dot {
  color: #fff;
  background: #67c23a;
}
.progress-step.error .progress-dot {
  color: #fff;
  background: #f56c6c;
}
.progress-step.cancelled .progress-dot {
  color: #fff;
  background: #c0c4cc;
}
.progress-label {
  margin-top: 6px;
  font-size: 13px;
  color: #303133;
}
.progress-step.pending .progress-label {
  color: #c0c4cc;
}
.progress-step.error .progress-label {
  color: #f56c6c;
}
.progress-meta {
  font-size: 12px;
  line-height: 18px;
  color: #909399;
}
.progress-meta.muted {
  color: #c0c4cc;
}
.progress-line {
  flex: 1;
  height: 2px;
  margin: 13px 8px 0;
  background: #e4e7ed;
}
.progress-line.done {
  background: #67c23a;
}
.progress-wrap.is-cancelled .progress-dot {
  color: #fff;
  background: #c0c4cc;
}
.progress-wrap.is-cancelled .progress-label {
  color: #c0c4cc;
}
.progress-wrap.is-cancelled .progress-line {
  background: #e4e7ed;
}
.progress-cancelled {
  margin: 12px 0 0;
  font-size: 12px;
  color: #909399;
  text-align: center;
}
.sign-photo-block {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
}
.sign-photo-label {
  font-size: 13px;
  color: #606266;
}
.sign-photo-thumb {
  width: 88px;
  height: 88px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
}
.sign-tip {
  margin-bottom: 14px;
}
.sign-photo-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sign-upload {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 120px;
  height: 88px;
  font-size: 12px;
  color: #909399;
  cursor: pointer;
  border: 1px dashed #c0c4cc;
  border-radius: 6px;
}
.sign-upload:hover {
  color: #409eff;
  border-color: #409eff;
}
.hidden-input {
  display: none;
}
.sign-hint {
  margin: 10px 0 0;
  font-size: 12px;
  color: #909399;
}
.reject-templates {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.reject-radio {
  margin-right: 0;
  width: 100%;
}
.reject-preview {
  margin: 0;
  padding: 10px 12px;
  font-size: 13px;
  color: #606266;
  background: #f5f7fa;
  border-radius: 6px;
  word-break: break-all;
}
</style>
