<template>
  <PageShell title="待办工作台">
    <div v-loading="loading" class="workbench">
      <div class="wb-head">
        <div class="wb-head-left">
          <span class="wb-title">待办工作台</span>
          <span class="wb-sub">按权限与所属单位聚合，处理完自动刷新</span>
        </div>
        <el-badge :value="badgeCount" :hidden="!badgeCount" type="danger" class="wb-badge">
          <span class="wb-badge-label">待处理</span>
        </el-badge>
      </div>

      <section v-for="group in shownGroups" :key="group.key" class="wb-group">
        <header class="wb-group-head">
          <span class="wb-group-title">{{ group.title }}</span>
          <el-badge :value="group.total" :hidden="!group.total" :type="group.badgeType" />
        </header>

        <div v-if="group.list.length" class="wb-cards">
          <el-card v-for="row in group.list" :key="row.id" class="wb-card" shadow="hover">
            <div class="wb-card-head">
              <span class="wb-asset" :title="row.asset_name">{{ row.asset_name || '-' }}</span>
              <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
            </div>
            <div class="wb-card-no">{{ row.asset_no || '-' }} · {{ row.transfer_no || '-' }}</div>
            <div class="wb-card-line">申请人：{{ row.applicant_name || '-' }}</div>
            <div class="wb-card-line">单位：{{ row.from_org_name || '-' }} → {{ row.to_org_name || '-' }}</div>
            <div class="wb-card-line">提交：{{ formatTime(row.created_at) }}</div>
            <div class="wb-card-actions">
              <el-button size="small" link type="primary" @click="openDetail(row)">详情</el-button>
              <el-button
                v-if="canConfirm(row)"
                v-permission="'transfers:confirm'"
                size="small"
                link
                type="primary"
                @click="handleConfirm(row)"
              >
                确认调出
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
                @click="openSignDialog(row)"
              >
                签收
              </el-button>
              <el-button v-if="row.order_no" size="small" link type="primary" @click="openPrint(row)">打印</el-button>
            </div>
          </el-card>
        </div>
        <el-empty v-else description="暂无待办" :image-size="60" />
      </section>

      <!-- 整体为空：给一条「下一步做什么」的引导（不逐组重复 4 次「暂无待办」） -->
      <GuideEmpty
        v-if="!loading && isEmpty"
        :hint="emptyGuide.hint"
        :action-text="emptyGuide.actionText"
        :to="emptyGuide.to"
      />

      <!-- 驳回：固定模板 + 补充说明（与调剂单页行为一致） -->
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

      <!-- 签收：可选上传 1 张照片（与调剂单页行为一致） -->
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
import { ref, reactive, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import PageShell from '@/components/PageShell.vue'
import GuideEmpty from '@/components/GuideEmpty.vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { EMPTY_GUIDES } from '@/config/guides'
import {
  getTransferWorkbench,
  getNoticeUnreadCount,
  confirmTransfer,
  auditTransfer,
  signTransfer,
  uploadTransferSignPhoto,
} from '@/api'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const router = useRouter()

const REJECT_TEMPLATES = ['资产已被其他单位申领', '资产故障待维修', '本单位内部优先使用']
const STATUS_OPTIONS = [
  { value: 'pending_from', label: '待调出确认', tag: 'warning' },
  { value: 'pending_audit', label: '待审核', tag: 'warning' },
  { value: 'approved', label: '待签收', tag: 'success' },
  { value: 'signed', label: '已签收', tag: 'success' },
  { value: 'rejected', label: '已驳回', tag: 'danger' },
  { value: 'cancelled', label: '已撤回', tag: 'info' },
]
const statusLabel = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.label || status || '-'
const statusTagType = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.tag || 'info'

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

const workbench = ref(null)
const loading = ref(false)
const unreadCount = ref(0)

// 角标优先用工作台待处理总数（已按权限+单位聚合，处理完即减少）；
// counts 不可用时回退消息未读（待处理口径 scope=pending）。
const badgeCount = computed(() => {
  const pending = workbench.value?.counts?.pending
  return typeof pending === 'number' ? pending : unreadCount.value
})

const GROUP_DEFS = [
  { key: 'pending', title: '待我处理', badgeType: 'danger' },
  { key: 'auditing', title: '审核中', badgeType: 'warning' },
  { key: 'done', title: '已完成', badgeType: 'success' },
  { key: 'rejected', title: '已驳回', badgeType: 'info' },
]

// counts 为各组总数（不受 limit 截断），list 为前 limit 条卡片
const groups = computed(() =>
  GROUP_DEFS.map((definition) => {
    const group = workbench.value?.groups?.[definition.key]
    const total = workbench.value?.counts?.[definition.key] ?? group?.total ?? 0
    return {
      ...definition,
      total,
      list: group?.list || [],
    }
  })
)

// 空态指引：文案与按钮统一取 config/guides.js
const emptyGuide = EMPTY_GUIDES.TransferWorkbench

// 四个分组全空时只渲染一条整体引导，避免「暂无待办」重复四次
const isEmpty = computed(() => groups.value.every((group) => !group.total))
const shownGroups = computed(() => (isEmpty.value ? [] : groups.value))

const myOrgID = computed(() => appStore.userInfo?.org_id || 0)

const canConfirm = (row) =>
  row.status === 'pending_from' &&
  appStore.hasPermission('transfers:confirm') &&
  (appStore.isAdmin || row.from_org_id === myOrgID.value)
const canAudit = (row) => row.status === 'pending_audit' && appStore.hasPermission('transfers:audit')
const canSign = (row) =>
  row.status === 'approved' &&
  appStore.hasPermission('transfers:sign') &&
  (appStore.isAdmin || row.to_org_id === myOrgID.value)

async function fetchWorkbench() {
  loading.value = true
  try {
    const res = await getTransferWorkbench({ limit: 5 })
    workbench.value = res.data || null
  } catch (e) {
    workbench.value = null
  } finally {
    loading.value = false
  }
}

async function fetchUnread() {
  try {
    // 仅统计待处理口径（todo + sign），result 类审批结果不计入角标
    const res = await getNoticeUnreadCount({ scope: 'pending' })
    unreadCount.value = res.data?.unread_count || 0
  } catch (e) {
    unreadCount.value = workbench.value?.counts?.pending || 0
  }
}

async function refreshAll() {
  await Promise.all([fetchWorkbench(), fetchUnread()])
}

function applyTitle() {
  const systemName = appStore.systemName || '管理系统'
  document.title = badgeCount.value > 0 ? `(${badgeCount.value}) ${systemName}` : systemName
}

watch([badgeCount, () => appStore.systemName], applyTitle, { immediate: true })

// 离开页面还原标题，避免把「(n) 系统名」带到其他页面
onBeforeUnmount(() => {
  const current = router.currentRoute.value
  const systemName = appStore.systemName || '管理系统'
  const prefix = current.meta?.title ? `${current.meta.title} - ` : ''
  document.title = `${prefix}${systemName}`
})

function openDetail(row) {
  router.push({ path: '/transfer', query: { highlight: row.id } })
}

function openPrint(row) {
  router.push(`/print/transfer/${row.id}`)
}

function handleConfirm(row) {
  ElMessageBox.confirm(`确定确认调出「${row.asset_name}」？确认后进入审核环节。`, '提示', {
    type: 'info',
    confirmButtonText: '确认调出',
    cancelButtonText: '取消',
  })
    .then(async () => {
      await confirmTransfer(row.id, { action: 'confirm', remark: '' })
      ElMessage.success('已确认调出')
      refreshAll()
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
      ElMessage.success('审批通过，已生成调拨单')
      refreshAll()
    } catch (e) {
      // 业务错误由拦截器 toast
    }
    return
  }

  openRejectDialog(row)
}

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
    ElMessage.success('已驳回，已通知申请人')
    refreshAll()
  } catch (e) {
    // 业务错误由拦截器 toast
  } finally {
    rejectSubmitting.value = false
  }
}

// 签收弹窗
const signVisible = ref(false)
const signSubmitting = ref(false)
const signUploading = ref(false)
const signRow = ref(null)
const signPhotoUrl = ref('')

function openSignDialog(row) {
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
    ElMessage.success('签收成功，已生成调入资产')
    refreshAll()
  } catch (e) {
    // 业务错误由拦截器 toast
  } finally {
    signSubmitting.value = false
  }
}

onMounted(() => {
  fetchWorkbench()
  fetchUnread()
})
</script>

<style scoped>
.workbench {
  min-height: 240px;
}
.wb-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.wb-head-left {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.wb-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}
.wb-sub {
  font-size: 12px;
  color: #909399;
}
.wb-badge-label {
  font-size: 13px;
  color: #606266;
}
.wb-group {
  margin-bottom: 20px;
  padding: 14px 16px;
  background: #fff;
  border-radius: 6px;
}
.wb-group-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
  padding-left: 8px;
  border-left: 3px solid #409eff;
}
.wb-group-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}
.wb-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}
.wb-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.wb-asset {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.wb-card-no {
  margin: 4px 0 8px;
  font-size: 12px;
  color: #909399;
}
.wb-card-line {
  font-size: 13px;
  line-height: 22px;
  color: #606266;
}
.wb-card-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 4px;
  margin-top: 10px;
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
.sign-tip {
  margin-bottom: 14px;
}
.sign-photo-row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sign-photo-thumb {
  width: 88px;
  height: 88px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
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
</style>
