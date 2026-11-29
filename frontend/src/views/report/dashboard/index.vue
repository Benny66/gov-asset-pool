<template>
  <PageShell title="资产看板">
    <div v-loading="loading">
      <el-card class="filter-card" shadow="never">
        <el-form inline>
          <el-form-item label="统计区间">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
              style="width: 260px"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="fetchDashboard">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
          <el-form-item class="export-group">
            <el-button v-permission="'reports:view'" :loading="exporting.assets" @click="handleExport('assets')">导出资产台账</el-button>
            <el-button v-permission="'reports:view'" :loading="exporting.transfers" @click="handleExport('transfers')">导出调剂记录</el-button>
            <el-button v-permission="'reports:view'" :loading="exporting.idle" @click="handleExport('idle')">导出闲置清单</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-row :gutter="16">
        <!-- 资产分布饼图 -->
        <el-col :xs="24" :md="10">
          <el-card shadow="never" class="chart-card">
            <template #header>
              <span class="card-title">资产分布</span>
            </template>
            <div class="pie-wrap">
              <div class="pie" :style="pieStyle">
                <div class="pie-hole">
                  <div class="pie-total">{{ total }}</div>
                  <div class="pie-total-label">资产总数</div>
                </div>
              </div>
              <ul class="legend">
                <li v-for="item in segments" :key="item.key" class="legend-item">
                  <span class="dot" :style="{ background: item.color }"></span>
                  <span class="legend-label">{{ item.label }}</span>
                  <span class="legend-value">{{ item.value }}</span>
                  <span class="legend-percent">{{ formatPercent(item.percent) }}</span>
                </li>
              </ul>
            </div>
            <p v-if="!total" class="empty-tip">暂无数据</p>
          </el-card>
        </el-col>

        <!-- 本期调剂汇总 -->
        <el-col :xs="24" :md="14">
          <el-card shadow="never" class="summary-card">
            <template #header>
              <span class="card-title">本期调剂汇总</span>
            </template>
            <div class="summary-period">
              统计区间：{{ summary.start || '-' }} 至 {{ summary.end || '-' }}
              <span class="summary-note">（仅统计已签收单据）</span>
            </div>
            <el-row :gutter="16" class="summary-row">
              <el-col :span="12">
                <div class="summary-box out">
                  <div class="summary-value">{{ summary.out_count || 0 }}</div>
                  <div class="summary-label">调出数量</div>
                </div>
              </el-col>
              <el-col :span="12">
                <div class="summary-box in">
                  <div class="summary-value">{{ summary.in_count || 0 }}</div>
                  <div class="summary-label">调入数量</div>
                </div>
              </el-col>
            </el-row>
          </el-card>
        </el-col>
      </el-row>

      <el-card shadow="never" class="idle-card">
        <template #header>
          <span class="card-title">闲置资产清单</span>
        </template>
        <el-table :data="idleAssets" border stripe>
          <el-table-column prop="asset_no" label="资产编号" width="150" show-overflow-tooltip />
          <el-table-column prop="name" label="资产名称" min-width="160" show-overflow-tooltip />
          <el-table-column label="类别" width="110">
            <template #default="{ row }">{{ categoryLabel(row.category_code) }}</template>
          </el-table-column>
          <el-table-column prop="spec" label="规格型号" min-width="130" show-overflow-tooltip />
          <el-table-column prop="location" label="存放地点" min-width="120" show-overflow-tooltip />
          <el-table-column label="原值(元)" width="120" align="right">
            <template #default="{ row }">{{ formatMoney(row.original_value) }}</template>
          </el-table-column>
        </el-table>
        <el-empty v-if="!idleAssets.length && !loading" description="本单位暂无闲置资产" :image-size="70" />
      </el-card>

      <el-card v-if="canViewAssets" shadow="never" class="ledger-card">
        <template #header>
          <div class="ledger-head">
            <span class="card-title">资产总台账</span>
            <span class="ledger-total">共 {{ ledgerTotal }} 条</span>
          </div>
        </template>

        <el-form inline class="ledger-filter">
          <el-form-item label="关键词">
            <el-input
              ref="ledgerSearchRef"
              v-model="ledgerQuery.keyword"
              placeholder="资产编号 / 名称 / 规格 / SN"
              clearable
              style="width: 220px"
              @keyup.enter="handleLedgerSearch"
              @clear="handleLedgerSearch"
            />
          </el-form-item>
          <el-form-item label="状态">
            <el-select
              v-model="ledgerQuery.status"
              placeholder="全部"
              clearable
              style="width: 120px"
              @change="handleLedgerSearch"
            >
              <el-option v-for="s in STATUS_OPTIONS" :key="s.value" :label="s.label" :value="s.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="类别">
            <el-select
              v-model="ledgerQuery.category_code"
              placeholder="全部"
              clearable
              style="width: 140px"
              @change="handleLedgerSearch"
            >
              <el-option v-for="c in categoryOptions" :key="c.value" :label="c.label" :value="c.value" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleLedgerSearch">查询</el-button>
            <el-button @click="handleLedgerReset">重置</el-button>
          </el-form-item>
        </el-form>

        <el-table :data="ledgerList" v-loading="ledgerLoading" border stripe>
          <el-table-column prop="asset_no" label="资产编号" width="150" fixed="left" show-overflow-tooltip />
          <el-table-column prop="name" label="资产名称" width="170" fixed="left" show-overflow-tooltip />
          <el-table-column label="状态" width="90" fixed="left">
            <template #default="{ row }">
              <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="类别" width="110">
            <template #default="{ row }">{{ categoryLabel(row.category_code) }}</template>
          </el-table-column>
          <el-table-column prop="spec" label="规格型号" min-width="130" show-overflow-tooltip />
          <el-table-column prop="location" label="存放地点" min-width="120" show-overflow-tooltip />
          <el-table-column prop="use_dept" label="使用部门" width="120" show-overflow-tooltip />
          <el-table-column label="原值(元)" width="120" align="right">
            <template #default="{ row }">{{ formatMoney(row.original_value) }}</template>
          </el-table-column>
          <el-table-column label="购置日期" width="120">
            <template #default="{ row }">{{ row.purchase_date || '-' }}</template>
          </el-table-column>
        </el-table>

        <el-empty v-if="!ledgerList.length && !ledgerLoading" description="暂无资产台账数据" :image-size="70" />

        <el-pagination
          class="pagination"
          :current-page="ledgerPage.page"
          :page-size="ledgerPage.page_size"
          :total="ledgerTotal"
          layout="total, prev, pager, next, sizes"
          :page-sizes="[10, 20, 50]"
          @current-change="handleLedgerPageChange"
          @size-change="handleLedgerSizeChange"
        />
      </el-card>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { ElMessage } from 'element-plus'
import { useHotkeys } from '@/composables/useHotkeys'
import { useAppStore } from '@/stores/app'
import {
  getReportDashboard,
  exportReportAssets,
  exportReportTransfers,
  exportReportIdleAssets,
  getAssetList,
  getDictItemsByCode,
} from '@/api'

const STATUS_OPTIONS = [
  { value: 'in_use', label: '在用', tag: 'success' },
  { value: 'idle', label: '闲置', tag: 'warning' },
  { value: 'transferring', label: '调剂中', tag: 'warning' },
  { value: 'transferred_out', label: '已调出', tag: 'info' },
  { value: 'scrapped', label: '已报废', tag: 'danger' },
]

const appStore = useAppStore()
// 无资产查看权限时只保留看板，隐藏台账表格（导出仍按报表权限可用）
const canViewAssets = computed(() => appStore.hasPermission('assets:view'))

const loading = ref(false)
const data = ref(null)
const dateRange = ref([])
const idleAssets = computed(() => data.value?.idle_assets || [])
const summary = computed(() => data.value?.transfer_summary || {})
const categoryOptions = ref([])

const DISTRIBUTION_META = [
  // 在用色跟随品牌主色（由 logo 提取后注入 :root），另两色是语义色保持不变
  { key: 'in_use', label: '在用', color: 'var(--el-color-primary)' },
  { key: 'idle', label: '闲置', color: '#e6a23c' },
  { key: 'transferred_out', label: '已调出', color: '#909399' },
]

// 三项计数之和即饼图总数（design D9：纯 CSS conic-gradient，不引图表库）
const segments = computed(() => {
  const distribution = data.value?.distribution || {}
  const items = DISTRIBUTION_META.map((meta) => ({
    ...meta,
    value: Number(distribution[meta.key] || 0),
  }))
  const sum = items.reduce((acc, item) => acc + item.value, 0)
  let cursor = 0
  return items.map((item) => {
    const percent = sum > 0 ? (item.value / sum) * 100 : 0
    const start = cursor
    cursor += percent
    return { ...item, percent, start }
  })
})

const total = computed(() => segments.value.reduce((sum, item) => sum + item.value, 0))

const pieStyle = computed(() => {
  if (!total.value) return { background: '#ebeef5' }
  const stops = segments.value.map(
    (item) => `${item.color} ${item.start.toFixed(3)}% ${(item.start + item.percent).toFixed(3)}%`,
  )
  return { background: `conic-gradient(${stops.join(', ')})` }
})

const formatPercent = (percent) => (total.value > 0 ? `${percent.toFixed(1)}%` : '0%')
const categoryLabel = (code) => categoryOptions.value.find((c) => c.value === code)?.label || code || '-'
const formatMoney = (value) => (value === null || value === undefined ? '-' : Number(value).toFixed(2))
const statusLabel = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.label || status || '-'
const statusTagType = (status) => STATUS_OPTIONS.find((s) => s.value === status)?.tag || 'info'

// 资产总台账：关键词/状态/类别筛选，与三个导出按钮共用同一份条件
const ledgerSearchRef = ref(null)
const ledgerList = ref([])
const ledgerTotal = ref(0)
const ledgerLoading = ref(false)
const ledgerQuery = reactive({ keyword: '', status: '', category_code: '' })
const ledgerPage = reactive({ page: 1, page_size: 10 })

async function fetchLedger() {
  ledgerLoading.value = true
  try {
    const params = { page: ledgerPage.page, page_size: ledgerPage.page_size }
    if (ledgerQuery.keyword) params.keyword = ledgerQuery.keyword.trim()
    if (ledgerQuery.status) params.status = ledgerQuery.status
    if (ledgerQuery.category_code) params.category_code = ledgerQuery.category_code
    const res = await getAssetList(params)
    ledgerList.value = res.data?.list || []
    ledgerTotal.value = res.data?.total || 0
  } catch (e) {
    ledgerList.value = []
    ledgerTotal.value = 0
  } finally {
    ledgerLoading.value = false
  }
}

function handleLedgerSearch() {
  ledgerPage.page = 1
  fetchLedger()
}

function handleLedgerReset() {
  ledgerQuery.keyword = ''
  ledgerQuery.status = ''
  ledgerQuery.category_code = ''
  handleLedgerSearch()
}

function handleLedgerPageChange(page) {
  ledgerPage.page = page
  fetchLedger()
}

function handleLedgerSizeChange(size) {
  ledgerPage.page_size = size
  ledgerPage.page = 1
  fetchLedger()
}

// Ctrl/Cmd+F 聚焦台账搜索框（页面未处理时由 App.vue 决定是否 preventDefault）
useHotkeys({
  search: () => {
    if (!canViewAssets.value) return false
    ledgerSearchRef.value?.focus()
    return true
  },
})

function buildPeriodParams() {
  const [start, end] = dateRange.value || []
  const params = {}
  if (start) params.start = start
  if (end) params.end = end
  return params
}

async function fetchDashboard() {
  loading.value = true
  try {
    const res = await getReportDashboard(buildPeriodParams())
    data.value = res.data || null
  } finally {
    loading.value = false
  }
}

function handleReset() {
  dateRange.value = []
  fetchDashboard()
}

async function loadCategoryDict() {
  try {
    const res = await getDictItemsByCode('asset_category')
    categoryOptions.value = res.data || []
  } catch (e) {
    categoryOptions.value = []
  }
}

// 导出：拦截器对 blob 直接返回 response，这里统一解析文件名并触发下载
const exporting = ref({ assets: false, transfers: false, idle: false })

function todayStr() {
  const now = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
}

// 资产台账：关键词/状态/类别 + 统计区间
function buildAssetExportParams() {
  const params = buildPeriodParams()
  if (ledgerQuery.keyword) params.keyword = ledgerQuery.keyword.trim()
  if (ledgerQuery.status) params.status = ledgerQuery.status
  if (ledgerQuery.category_code) params.category_code = ledgerQuery.category_code
  return params
}

// 调剂台账：关键词 + 统计区间（台账状态为资产状态，不传给调剂接口以免误过滤）
function buildTransferExportParams() {
  const params = buildPeriodParams()
  if (ledgerQuery.keyword) params.keyword = ledgerQuery.keyword.trim()
  return params
}

// 闲置清单：当前关键词/类别
function buildIdleExportParams() {
  const params = {}
  if (ledgerQuery.keyword) params.keyword = ledgerQuery.keyword.trim()
  if (ledgerQuery.category_code) params.category_code = ledgerQuery.category_code
  return params
}

// 统一文件名：去掉后端可能的 `_20261129-150405` 时间戳，缺少日期前缀时补当天日期
function withDatePrefix(name) {
  const base = String(name).replace(/_\d{8}-\d{6}(?=\.xlsx$)/i, '')
  return /^\d{4}-\d{2}-\d{2}_/.test(base) ? base : `${todayStr()}_${base}`
}

// 解析 Content-Disposition：优先 filename*=UTF-8''，其次 filename=，失败用日期前缀兜底
function resolveFilename(cd, fallbackBase) {
  const fallback = `${todayStr()}_${fallbackBase}`
  if (!cd) return fallback
  const utf8 = /filename\*=UTF-8''([^;]+)/.exec(cd)
  if (utf8 && utf8[1]) {
    try {
      return withDatePrefix(decodeURIComponent(utf8[1].replace(/"/g, '')))
    } catch (e) {
      return fallback
    }
  }
  const plain = /filename="?([^";]+)"?/.exec(cd)
  if (plain && plain[1]) {
    try {
      return withDatePrefix(decodeURIComponent(plain[1]))
    } catch (e) {
      return withDatePrefix(plain[1])
    }
  }
  return fallback
}

function downloadBlob(res, fallbackBase) {
  const blob = new Blob([res.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  const filename = resolveFilename(res.headers && res.headers['content-disposition'], fallbackBase)
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  return filename
}

async function handleExport(kind) {
  exporting.value[kind] = true
  try {
    let res
    let fallback = '资产总台账.xlsx'
    if (kind === 'assets') {
      res = await exportReportAssets(buildAssetExportParams())
    } else if (kind === 'transfers') {
      res = await exportReportTransfers(buildTransferExportParams())
      fallback = '调剂记录台账.xlsx'
    } else {
      res = await exportReportIdleAssets(buildIdleExportParams())
      fallback = '闲置资产清单.xlsx'
    }
    const filename = downloadBlob(res, fallback)
    ElMessage.success(`已导出：${filename}`)
  } finally {
    exporting.value[kind] = false
  }
}

onMounted(() => {
  loadCategoryDict()
  fetchDashboard()
  if (canViewAssets.value) fetchLedger()
})
</script>

<style scoped>
.filter-card {
  margin-bottom: 16px;
}
.card-title {
  font-weight: 600;
  color: #303133;
}
.chart-card,
.summary-card {
  margin-bottom: 16px;
}
.pie-wrap {
  display: flex;
  align-items: center;
  gap: 24px;
  flex-wrap: wrap;
}
.pie {
  position: relative;
  flex: 0 0 180px;
  width: 180px;
  height: 180px;
  border-radius: 50%;
}
.pie-hole {
  position: absolute;
  inset: 26%;
  border-radius: 50%;
  background: #fff;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}
.pie-total {
  font-size: 22px;
  font-weight: 600;
  color: #303133;
}
.pie-total-label {
  font-size: 12px;
  color: #909399;
}
.legend {
  flex: 1;
  min-width: 150px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.legend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
  font-size: 13px;
}
.dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}
.legend-label {
  flex: 1;
  color: #606266;
}
.legend-value {
  font-weight: 600;
  color: #303133;
}
.legend-percent {
  width: 52px;
  text-align: right;
  color: #909399;
}
.empty-tip {
  margin: 8px 0 0;
  text-align: center;
  font-size: 12px;
  color: #909399;
}
.summary-period {
  font-size: 13px;
  color: #606266;
  margin-bottom: 16px;
}
.summary-note {
  color: #909399;
}
.summary-row {
  margin-top: 8px;
}
.summary-box {
  border-radius: 8px;
  padding: 20px 0;
  text-align: center;
  color: #fff;
}
.summary-box.out {
  background: linear-gradient(135deg, #409eff, #66b1ff);
}
.summary-box.in {
  background: linear-gradient(135deg, #67c23a, #85ce61);
}
.summary-value {
  font-size: 30px;
  font-weight: 600;
  line-height: 1.2;
}
.summary-label {
  font-size: 13px;
  opacity: 0.9;
}
.idle-card {
  margin-bottom: 16px;
}
.ledger-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
}
.ledger-total {
  font-size: 13px;
  color: #909399;
}
.ledger-filter {
  margin-bottom: 4px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
