<template>
  <PageShell title="资产盘点">
    <div>
      <el-card class="search-card" shadow="never">
        <el-form inline>
          <el-form-item label="关键字">
            <el-input v-model="query.keyword" placeholder="盘点任务名称" clearable style="width: 220px" @keyup.enter="handleSearch" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <div class="toolbar">
          <el-button v-permission="'inventories:create'" type="primary" @click="openCreate">新建盘点任务</el-button>
        </div>

        <el-table :data="list" v-loading="loading" border stripe>
          <el-table-column prop="name" label="任务名称" min-width="180" show-overflow-tooltip />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'finished' ? 'info' : 'success'" size="small">
                {{ row.status === 'finished' ? '已结束' : '进行中' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="盘点进度" width="180">
            <template #default="{ row }">
              <el-progress :percentage="progressOf(row)" :stroke-width="10" />
              <span class="progress-text">{{ row.checked_count || 0 }} / {{ row.total_count || 0 }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
          <el-table-column prop="created_at" label="创建时间" width="170" />
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link type="primary" @click="openDetail(row)">明细</el-button>
              <el-button
                v-permission="'inventories:edit'"
                size="small"
                link
                type="warning"
                :disabled="row.status === 'finished'"
                @click="handleFinish(row)"
              >
                结束盘点
              </el-button>
              <el-button size="small" link type="primary" @click="handleExport(row)">导出清单</el-button>
            </template>
          </el-table-column>
          <!-- 空状态：用下一步指引替换 Element Plus 默认「暂无数据」（design D9） -->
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

      <!-- 新建盘点任务 -->
      <el-dialog v-model="createVisible" title="新建盘点任务" width="480px">
        <el-form ref="createFormRef" :model="createForm" :rules="createRules" label-width="90px">
          <el-form-item label="任务名称" prop="name">
            <el-input v-model="createForm.name" placeholder="如 2026 年第一季度盘点" />
          </el-form-item>
          <el-form-item label="备注" prop="remark">
            <el-input v-model="createForm.remark" type="textarea" :rows="3" maxlength="500" show-word-limit />
          </el-form-item>
          <el-alert type="info" :closable="false" show-icon>
            创建时按本单位当前资产生成盘点清单快照，后续新增资产不纳入本任务。
          </el-alert>
        </el-form>
        <template #footer>
          <el-button @click="createVisible = false">取消</el-button>
          <el-button type="primary" :loading="creating" @click="handleCreate">确定</el-button>
        </template>
      </el-dialog>

      <!-- 盘点明细 -->
      <el-drawer v-model="detailVisible" title="盘点明细" size="900px">
        <div v-loading="detailLoading" class="detail-body">
          <template v-if="task">
            <div class="task-head">
              <div class="task-info">
                <span class="task-name">{{ task.name }}</span>
                <el-tag :type="isFinished ? 'info' : 'success'" size="small">{{ isFinished ? '已结束' : '进行中' }}</el-tag>
                <span class="task-count">已盘 {{ task.checked_count || 0 }} / {{ task.total_count || 0 }}</span>
              </div>
              <div class="task-actions">
                <el-button v-permission="'inventories:edit'" :disabled="isFinished" @click="handleFinish(task)">结束盘点</el-button>
                <el-button @click="handleExport(task)">导出清单</el-button>
              </div>
            </div>

            <el-form inline class="item-filter">
              <el-form-item label="关键字">
                <el-input v-model="itemQuery.keyword" placeholder="资产名称/编号" clearable style="width: 200px" @keyup.enter="searchItems" />
              </el-form-item>
              <el-form-item label="结果">
                <el-select v-model="itemQuery.result" placeholder="全部" clearable style="width: 130px">
                  <el-option v-for="r in RESULT_OPTIONS" :key="r.value" :label="r.label" :value="r.value" />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="searchItems">查询</el-button>
              </el-form-item>
            </el-form>

            <el-table :data="items" border size="small">
              <el-table-column prop="asset_no" label="资产编号" width="140" show-overflow-tooltip />
              <el-table-column prop="asset_name" label="资产名称" min-width="150" show-overflow-tooltip />
              <el-table-column label="类别" width="100">
                <template #default="{ row }">{{ categoryLabel(row.category_code) }}</template>
              </el-table-column>
              <el-table-column prop="location" label="存放地点" width="130" show-overflow-tooltip />
              <el-table-column label="盘点结果" width="130">
                <template #default="{ row }">
                  <el-select
                    v-model="row.result"
                    size="small"
                    :disabled="isFinished"
                    @change="saveItem(row)"
                  >
                    <el-option v-for="r in RESULT_OPTIONS" :key="r.value" :label="r.label" :value="r.value" />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column label="备注" min-width="170">
                <template #default="{ row }">
                  <el-input
                    v-model="row.remark"
                    size="small"
                    placeholder="盘亏/损坏原因"
                    :disabled="isFinished"
                    @blur="saveItemIfChecked(row)"
                  />
                </template>
              </el-table-column>
              <el-table-column label="盘点时间" width="160">
                <template #default="{ row }">{{ formatTime(row.checked_at) }}</template>
              </el-table-column>
              <el-table-column label="操作" width="80" fixed="right">
                <template #default="{ row }">
                  <el-button
                    v-permission="'inventories:edit'"
                    size="small"
                    link
                    type="primary"
                    :disabled="isFinished || row.result === 'pending'"
                    @click="saveItem(row)"
                  >
                    保存
                  </el-button>
                </template>
              </el-table-column>
            </el-table>

            <el-pagination
              class="pagination"
              :current-page="itemQuery.page"
              :page-size="itemQuery.page_size"
              :total="itemTotal"
              layout="total, prev, pager, next, sizes"
              :page-sizes="[10, 20, 50]"
              @current-change="handleItemPageChange"
              @size-change="handleItemSizeChange"
            />
          </template>
          <el-empty v-else-if="!detailLoading" description="盘点任务不存在或无权查看" />
        </div>
      </el-drawer>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getInventoryList,
  createInventory,
  getInventory,
  updateInventoryItem,
  finishInventory,
  exportInventory,
  getDictItemsByCode,
} from '@/api'
import { EMPTY_GUIDES } from '@/config/guides'
import GuideEmpty from '@/components/GuideEmpty.vue'

// 空状态文案取自 guides.js 单一数据源（design D9）
const emptyGuide = EMPTY_GUIDES.AssetInventory

const RESULT_OPTIONS = [
  { value: 'pending', label: '未盘' },
  { value: 'present', label: '在册' },
  { value: 'missing', label: '盘亏' },
  { value: 'damaged', label: '损坏' },
]

const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, keyword: '' })

const categoryOptions = ref([])
const categoryLabel = (code) => categoryOptions.value.find((c) => c.value === code)?.label || code || '-'

function progressOf(row) {
  const totalCount = row.total_count || 0
  if (totalCount === 0) return 0
  return Math.min(100, Math.round(((row.checked_count || 0) / totalCount) * 100))
}

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

// 新建任务
const createVisible = ref(false)
const creating = ref(false)
const createFormRef = ref(null)
const createForm = reactive({ name: '', remark: '' })
const createRules = {
  name: [{ required: true, message: '请填写任务名称', trigger: 'blur' }],
}

// 明细
const detailVisible = ref(false)
const detailLoading = ref(false)
const task = ref(null)
const items = ref([])
const itemTotal = ref(0)
const itemQuery = reactive({ page: 1, page_size: 10, keyword: '', result: '' })
const isFinished = computed(() => task.value?.status === 'finished')

async function fetchList() {
  loading.value = true
  try {
    const res = await getInventoryList({ page: query.page, page_size: query.page_size, keyword: query.keyword })
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

async function loadCategoryDict() {
  try {
    const res = await getDictItemsByCode('asset_category')
    categoryOptions.value = res.data || []
  } catch (e) {
    categoryOptions.value = []
  }
}

function handleSearch() {
  query.page = 1
  fetchList()
}

function handleReset() {
  query.keyword = ''
  handleSearch()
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

function openCreate() {
  Object.assign(createForm, { name: '', remark: '' })
  createVisible.value = true
  createFormRef.value?.clearValidate()
}

async function handleCreate() {
  const valid = await createFormRef.value.validate().catch(() => false)
  if (!valid) return
  creating.value = true
  try {
    await createInventory({ name: createForm.name, remark: createForm.remark })
    ElMessage.success('盘点任务已创建')
    createVisible.value = false
    handleSearch()
  } finally {
    creating.value = false
  }
}

async function openDetail(row) {
  detailVisible.value = true
  itemQuery.page = 1
  itemQuery.keyword = ''
  itemQuery.result = ''
  await fetchDetail(row.id)
}

async function fetchDetail(taskId) {
  detailLoading.value = true
  try {
    const params = { page: itemQuery.page, page_size: itemQuery.page_size, keyword: itemQuery.keyword }
    if (itemQuery.result) params.result = itemQuery.result
    const res = await getInventory(taskId, params)
    task.value = res.data?.task || null
    const pageData = res.data?.items || {}
    items.value = pageData.list || []
    itemTotal.value = pageData.total || 0
  } finally {
    detailLoading.value = false
  }
}

async function searchItems() {
  itemQuery.page = 1
  await fetchDetail(task.value.id)
}

function handleItemPageChange(page) {
  itemQuery.page = page
  fetchDetail(task.value.id)
}

function handleItemSizeChange(size) {
  itemQuery.page_size = size
  itemQuery.page = 1
  fetchDetail(task.value.id)
}

async function saveItem(row) {
  if (isFinished.value) return
  await updateInventoryItem(task.value.id, row.id, { result: row.result, remark: row.remark || '' })
  // 保存后重取任务头，刷新 checked_count 与盘点时间
  await fetchDetail(task.value.id)
}

function saveItemIfChecked(row) {
  if (row.result === 'pending') return
  saveItem(row)
}

function handleFinish(row) {
  ElMessageBox.confirm(`确定结束盘点任务「${row.name}」？结束后不可再修改盘点结果。`, '提示', { type: 'warning' })
    .then(async () => {
      await finishInventory(row.id)
      ElMessage.success('盘点任务已结束')
      fetchList()
      if (detailVisible.value) await fetchDetail(row.id)
    })
    .catch(() => {})
}

// 下载 blob 文件（沿用基座字典页的下载方式）
function downloadBlob(res, fallbackName) {
  const blob = new Blob([res.data], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  let filename = fallbackName
  const cd = res.headers && res.headers['content-disposition']
  if (cd) {
    const m = /filename\*=UTF-8''([^;]+)/.exec(cd)
    if (m && m[1]) {
      try {
        filename = decodeURIComponent(m[1])
      } catch (e) {
        // 保留兜底文件名
      }
    }
  }
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

async function handleExport(row) {
  const res = await exportInventory(row.id)
  downloadBlob(res, `${row.name || '盘点清单'}.xlsx`)
}

onMounted(() => {
  loadCategoryDict()
  fetchList()
})
</script>

<style scoped>
.search-card {
  margin-bottom: 16px;
}
.toolbar {
  margin-bottom: 16px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
.progress-text {
  font-size: 12px;
  color: #909399;
}
.detail-body {
  min-height: 200px;
}
.task-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 12px;
}
.task-info {
  display: flex;
  align-items: center;
  gap: 10px;
}
.task-name {
  font-size: 15px;
  font-weight: 600;
}
.task-count {
  font-size: 13px;
  color: #909399;
}
.item-filter {
  margin-bottom: 4px;
}
</style>
