<template>
  <PageShell title="共享池">
    <div>
      <!-- 智能推荐（无数据时整块隐藏） -->
      <el-card v-if="recommendations.length" class="rec-card" shadow="never">
        <div class="rec-head">
          <span class="rec-title">为你推荐</span>
          <el-tag v-if="recFallback" size="small" type="info">降级推荐</el-tag>
          <span class="rec-reason">{{ recReason || '最新上架' }}</span>
        </div>
        <el-row :gutter="12">
          <el-col v-for="item in recommendations" :key="`rec-${item.listing_id}`" :xs="12" :sm="8" :md="6" :lg="4">
            <div class="rec-item">
              <div class="rec-cover" @click="openDetail(item)">
                <el-image v-if="itemCover(item)" :src="itemCover(item)" fit="cover" class="cover-img" />
                <div v-else class="cover-empty"><el-icon :size="26"><Picture /></el-icon></div>
              </div>
              <div class="rec-name" :title="item.name">{{ item.name }}</div>
              <div class="rec-meta">
                <el-tag v-if="conditionTag(item.condition)" :type="conditionTag(item.condition).type" size="small">
                  {{ conditionTag(item.condition).text }}
                </el-tag>
                <span class="rec-org">{{ item.org_name || '-' }}</span>
              </div>
              <el-button
                v-if="canApply(item)"
                v-permission="'transfers:create'"
                size="small"
                type="primary"
                link
                @click="openApply(item)"
              >
                快速申请
              </el-button>
            </div>
          </el-col>
        </el-row>
      </el-card>

      <!-- 筛选栏：常驻不折叠 -->
      <el-card class="search-card" shadow="never">
        <el-form inline>
          <el-form-item label="关键字">
            <el-input
              ref="searchInputRef"
              v-model="query.keyword"
              placeholder="名称/规格/备注"
              clearable
              style="width: 200px"
              @keyup.enter="handleSearch"
            />
          </el-form-item>
          <el-form-item label="类别">
            <el-select v-model="query.category_code" placeholder="全部" clearable style="width: 140px">
              <el-option v-for="item in categoryOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="canFilterOrg" label="地区">
            <el-select v-model="query.region" placeholder="全部" clearable style="width: 140px">
              <el-option v-for="region in regions" :key="region" :label="region" :value="region" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="canFilterOrg" label="单位">
            <el-select v-model="query.org_id" placeholder="全部" clearable filterable style="width: 180px">
              <el-option v-for="org in orgOptions" :key="org.id" :label="org.name" :value="org.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="成色">
            <el-select v-model="query.condition" placeholder="全部" clearable style="width: 130px">
              <el-option v-for="item in conditionOptions" :key="item.value" :label="item.label" :value="item.value" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">查询</el-button>
            <el-button @click="clearFilters">重置</el-button>
          </el-form-item>
        </el-form>

        <div v-if="activeFilters.length" class="filter-tags">
          <span class="tags-label">条件：</span>
          <el-tag
            v-for="filter in activeFilters"
            :key="filter.key"
            class="filter-tag"
            closable
            @close="removeFilter(filter.key)"
          >
            {{ filter.label }}: {{ filter.value }}
          </el-tag>
          <el-button link type="primary" @click="clearFilters">清空全部</el-button>
        </div>

        <div class="saved-row">
          <span class="tags-label">我的常用筛选：</span>
          <template v-if="savedFilters.length">
            <el-tag
              v-for="(item, index) in savedFilters"
              :key="item.name"
              class="saved-tag"
              closable
              @close="removeSavedFilter(index)"
            >
              <span class="saved-name" @click="applySavedFilter(item)">{{ item.name }}</span>
            </el-tag>
          </template>
          <span v-else class="saved-empty">暂无，设置条件后可保存</span>
          <el-button link type="primary" @click="openSaveFilterDialog">保存当前筛选</el-button>
        </div>
      </el-card>

      <div v-loading="loading" class="grid-wrap">
        <el-row v-if="list.length" :gutter="16">
          <el-col v-for="item in list" :key="item.listing_id" :xs="24" :sm="12" :md="8" :lg="6">
            <el-card class="asset-card" shadow="hover">
              <div class="card-cover" @click="openDetail(item)">
                <el-image v-if="itemCover(item)" :src="itemCover(item)" fit="cover" class="cover-img" />
                <div v-else class="cover-empty">
                  <el-icon :size="34"><Picture /></el-icon>
                </div>
              </div>
              <div class="card-body">
                <div class="card-title" :title="item.name">{{ item.name }}</div>
                <div class="card-no">{{ item.asset_no }}</div>
                <div class="card-condition">
                  <el-tag v-if="conditionTag(item.condition)" :type="conditionTag(item.condition).type" size="small">
                    {{ conditionTag(item.condition).text }}
                  </el-tag>
                </div>
                <div class="card-line">
                  <span class="label">单位</span>
                  <span class="value">{{ item.org_name || '-' }}</span>
                </div>
                <div class="card-line">
                  <span class="label">存放地</span>
                  <span class="value">{{ item.location || '-' }}</span>
                </div>
                <div class="card-remark">{{ item.description || item.remark || '暂无说明' }}</div>
                <div class="card-actions">
                  <el-button size="small" @click="openDetail(item)">详情</el-button>
                  <el-button
                    v-if="canApply(item)"
                    v-permission="'transfers:create'"
                    size="small"
                    type="primary"
                    @click="openApply(item)"
                  >
                    快速申请
                  </el-button>
                  <el-tag v-else-if="isOwnOrg(item)" size="small" type="info">本单位</el-tag>
                </div>
              </div>
            </el-card>
          </el-col>
        </el-row>
        <GuideEmpty
          v-else-if="!loading"
          :hint="emptyGuide.hint"
          :action-text="emptyGuide.actionText"
          :to="emptyGuide.to"
          :need="emptyGuide.need"
        />
      </div>

      <el-pagination
        class="pagination"
        :current-page="query.page"
        :page-size="query.page_size"
        :total="total"
        layout="total, prev, pager, next, sizes"
        :page-sizes="[12, 24, 48]"
        @current-change="handlePageChange"
        @size-change="handleSizeChange"
      />

      <!-- 快速申请（资产信息自动带入，不跳详情） -->
      <el-dialog v-model="applyVisible" title="快速申请调剂" width="560px">
        <div class="apply-asset">
          <span class="apply-name">{{ applyAsset.name }}</span>
          <span class="apply-meta">{{ applyAsset.asset_no }} · {{ applyAsset.org_name }}</span>
        </div>
        <el-form ref="applyFormRef" :model="applyForm" :rules="applyRules" label-width="100px">
          <el-form-item label="领用部门" prop="receive_dept">
            <el-input v-model="applyForm.receive_dept" placeholder="如 综合科" />
          </el-form-item>
          <el-form-item label="用途" prop="purpose">
            <div class="purpose-field">
              <!-- 常用用途快捷标签：读 transfer_purpose 字典，点击把 label 填入用途输入框，
                   输入框仍可手改（字段保持自由文本，不改成下拉，避免限制真实用途表达） -->
              <div v-if="purposeOptions.length" class="purpose-tags">
                <span class="purpose-tags-label">常用用途：</span>
                <el-tag
                  v-for="item in purposeOptions"
                  :key="item.value"
                  class="purpose-tag"
                  size="small"
                  effect="plain"
                  @click="pickPurpose(item.label)"
                >
                  {{ item.label }}
                </el-tag>
              </div>
              <el-input
                v-model="applyForm.purpose"
                type="textarea"
                :rows="3"
                maxlength="500"
                show-word-limit
                placeholder="如 新入职员工办公使用"
              />
            </div>
          </el-form-item>
          <el-form-item label="交付方式" prop="delivery_method">
            <el-radio-group v-model="applyForm.delivery_method" @change="handleDeliveryChange">
              <el-radio v-for="item in deliveryOptions" :key="item.value" :value="item.value">
                {{ item.label }}
              </el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="期望交付" prop="expected_at">
            <el-date-picker
              v-model="applyForm.expected_at"
              type="date"
              value-format="YYYY-MM-DD"
              :placeholder="applyForm.delivery_method === 'delivery' ? '配送方式必填' : '自取默认当天'"
              style="width: 100%"
            />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="applyForm.remark" type="textarea" :rows="2" maxlength="200" show-word-limit />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="applyVisible = false">取消</el-button>
          <el-button type="primary" :loading="applying" @click="handleApply">提交申请</el-button>
        </template>
      </el-dialog>

      <!-- 保存常用筛选 -->
      <el-dialog v-model="saveFilterVisible" title="保存为常用筛选" width="440px">
        <el-input v-model="savedName" maxlength="20" placeholder="如 办公电脑" @keyup.enter="confirmSaveFilter" />
        <p class="dialog-tip">当前条件：{{ filterSummary || '无' }}</p>
        <template #footer>
          <el-button @click="saveFilterVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmSaveFilter">保存</el-button>
        </template>
      </el-dialog>

      <!-- 池内资产详情：上半区轮播 + 可调剂高亮，下半区分区平铺 -->
      <el-drawer v-model="detailVisible" title="资产详情" size="680px">
        <div v-loading="detailLoading">
          <template v-if="detail">
            <div class="detail-hero">
              <el-carousel
                v-if="detailPhotos.length"
                height="240px"
                :autoplay="false"
                indicator-position="outside"
              >
                <el-carousel-item v-for="(url, index) in detailPhotos" :key="`${url}-${index}`">
                  <el-image :src="url" fit="cover" class="hero-img" :preview-src-list="detailPhotos" :initial-index="index" preview-teleported />
                </el-carousel-item>
              </el-carousel>
              <div v-else class="hero-empty">
                <el-icon :size="48"><Picture /></el-icon>
              </div>
              <div class="hero-status">
                <el-tag type="success" effect="dark" size="small">可调剂</el-tag>
                <span class="hero-name">{{ detail.asset.name }}</span>
                <span class="hero-no">{{ detail.asset.asset_no }}</span>
              </div>
            </div>

            <h4 class="section-title">基础档案</h4>
            <el-descriptions :column="2" border size="small">
              <el-descriptions-item label="类别">{{ categoryLabel(detail.asset.category_code) }}</el-descriptions-item>
              <el-descriptions-item label="规格">{{ detail.asset.spec || '-' }}</el-descriptions-item>
              <el-descriptions-item label="所属单位">{{ detail.org_name || '-' }}</el-descriptions-item>
              <el-descriptions-item label="成色">
                <el-tag v-if="conditionTag(detail.listing.condition)" :type="conditionTag(detail.listing.condition).type" size="small">
                  {{ conditionTag(detail.listing.condition).text }}
                </el-tag>
                <span v-else>-</span>
              </el-descriptions-item>
              <el-descriptions-item label="存放地点">{{ detail.asset.location || '-' }}</el-descriptions-item>
              <el-descriptions-item label="上架时间">{{ formatTime(detail.listing.created_at) }}</el-descriptions-item>
            </el-descriptions>

            <h4 class="section-title">历史流转记录</h4>
            <el-timeline v-if="detailHistory.length">
              <el-timeline-item
                v-for="(node, idx) in detailHistory"
                :key="idx"
                :timestamp="node.operated_at"
                placement="top"
              >
                <div class="history-node">
                  <span class="history-action">{{ node.node }}</span>
                  <span class="history-operator">操作人：{{ node.operator_name || '-' }}</span>
                  <p v-if="node.remark" class="history-remark">{{ node.remark }}</p>
                </div>
              </el-timeline-item>
            </el-timeline>
            <el-empty v-else description="暂无流转记录" :image-size="70" />

            <h4 class="section-title">备注</h4>
            <div class="detail-remark">{{ detail.listing.description || detail.asset.remark || '暂无备注' }}</div>

            <div v-if="canApply(detail.asset)" class="drawer-footer">
              <el-button
                v-permission="'transfers:create'"
                type="primary"
                @click="openApplyFromDetail"
              >
                快速申请
              </el-button>
            </div>
          </template>
          <el-empty v-else-if="!detailLoading" description="该资产已不在共享池" />
        </div>
      </el-drawer>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import GuideEmpty from '@/components/GuideEmpty.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { EMPTY_GUIDES } from '@/config/guides'
import {
  getPoolItems,
  getPoolItemDetail,
  getPoolRecommendations,
  createTransfer,
  getDictItemsByCode,
  getAllOrgs,
} from '@/api'
import { useAppStore } from '@/stores/app'
import { useHotkeys } from '@/composables/useHotkeys'

const appStore = useAppStore()

const SAVED_FILTER_LIMIT = 5

const list = ref([])
const total = ref(0)
const loading = ref(false)
const searchInputRef = ref(null)
const query = reactive({
  page: 1,
  page_size: 12,
  keyword: '',
  category_code: '',
  region: '',
  org_id: '',
  condition: '',
})

const categoryOptions = ref([])
const conditionOptions = ref([])
const regions = ref([])
const orgOptions = ref([])

// 卡片区空态：文案与按钮统一取 config/guides.js，避免与角色引导漂移
const emptyGuide = EMPTY_GUIDES.PoolBrowse

// 交付方式字典兜底：字典被停用或接口失败时回退原两项，绝不出现空白单选
const DELIVERY_FALLBACK = [
  { label: '自取', value: 'self_pickup' },
  { label: '配送', value: 'delivery' },
]
const deliveryOptions = ref([...DELIVERY_FALLBACK])
// 常用用途快捷标签：字典为空即整组隐藏（用途仍是自由文本，不影响必填校验）
const purposeOptions = ref([])
// 地区/单位下拉依赖 orgs:view，经办人角色无此权限时隐藏两个筛选项
const canFilterOrg = computed(() => appStore.hasPermission('orgs:view'))

const categoryLabel = (code) => categoryOptions.value.find((c) => c.value === code)?.label || code || '-'
const conditionLabel = (code) => conditionOptions.value.find((c) => c.value === code)?.label || ''

function formatTime(value) {
  if (!value) return '-'
  return String(value).replace('T', ' ').slice(0, 19)
}

const isOwnOrg = (item) => !!appStore.userInfo?.org_id && item.org_id === appStore.userInfo.org_id
const canApply = (item) => !isOwnOrg(item)

// 成色语义标签：完好类绿色、需维修类黄色；未知成色不显示标签（不臆造）
function conditionTag(code) {
  if (['brand_new', 'good'].includes(code)) return { text: '完好可用', type: 'success' }
  if (['normal', 'poor'].includes(code)) return { text: '需简单维修', type: 'warning' }
  return null
}

function parsePhotos(row) {
  try {
    const arr = JSON.parse(row?.photos || '[]')
    if (Array.isArray(arr)) {
      const cleaned = arr.filter((url) => typeof url === 'string' && url)
      if (cleaned.length) return cleaned
    }
  } catch (e) {
    // 老数据无 photos：回落 photo_url
  }
  return row?.photo_url ? [row.photo_url] : []
}

const itemCover = (item) => parsePhotos(item)[0] || ''

// 智能推荐
const recommendations = ref([])
const recFallback = ref(false)
const recReason = ref('')

async function loadRecommendations() {
  try {
    const res = await getPoolRecommendations({ limit: 6 })
    recommendations.value = res.data?.list || []
    recFallback.value = !!res.data?.fallback
    // 理由落在每条卡片上（类别名）；区块标题复用首条，缺失时展示「最新上架」
    recReason.value = res.data?.list?.[0]?.recommend_reason || ''
  } catch (e) {
    // 推荐失败不影响主列表，静默隐藏推荐区
    recommendations.value = []
  }
}

// 筛选条件标签
const FILTER_LABELS = {
  keyword: '关键字',
  category_code: '类别',
  region: '地区',
  org_id: '单位',
  condition: '成色',
}
const FILTER_KEYS = Object.keys(FILTER_LABELS)

const activeFilters = computed(() =>
  FILTER_KEYS.filter((key) => query[key] !== '' && query[key] !== null && query[key] !== undefined).map((key) => ({
    key,
    label: FILTER_LABELS[key],
    value: filterDisplayValue(key),
  }))
)

function filterDisplayValue(key) {
  if (key === 'category_code') return categoryLabel(query.category_code)
  if (key === 'condition') return conditionLabel(query.condition) || query.condition
  if (key === 'org_id') return orgOptions.value.find((org) => org.id === query.org_id)?.name || `#${query.org_id}`
  return String(query[key] ?? '')
}

function collectFilters() {
  const filters = {}
  FILTER_KEYS.forEach((key) => {
    if (query[key] !== '' && query[key] !== null && query[key] !== undefined) filters[key] = query[key]
  })
  return filters
}

function removeFilter(key) {
  if (!FILTER_KEYS.includes(key)) return
  query[key] = ''
  handleSearch()
}

function clearFilters() {
  FILTER_KEYS.forEach((key) => {
    query[key] = ''
  })
  handleSearch()
}

// 我的常用筛选：localStorage 按账号隔离，最多 5 条
const savedKey = computed(() => `pool_saved_filters_${appStore.userInfo?.username || appStore.userInfo?.id || 'anonymous'}`)
const savedFilters = ref([])
const saveFilterVisible = ref(false)
const savedName = ref('')

function loadSavedFilters() {
  try {
    const raw = localStorage.getItem(savedKey.value)
    const parsed = raw ? JSON.parse(raw) : []
    savedFilters.value = Array.isArray(parsed)
      ? parsed.filter((item) => item && item.name && item.filters).slice(0, SAVED_FILTER_LIMIT)
      : []
  } catch (e) {
    savedFilters.value = []
  }
}

function persistSavedFilters() {
  try {
    localStorage.setItem(savedKey.value, JSON.stringify(savedFilters.value.slice(0, SAVED_FILTER_LIMIT)))
  } catch (e) {
    // 存储被禁用：仅本次会话生效
  }
}

const filterSummary = computed(() => activeFilters.value.map((item) => `${item.label}:${item.value}`).join(' / '))

function openSaveFilterDialog() {
  if (!activeFilters.value.length) {
    ElMessage.warning('请先设置筛选条件')
    return
  }
  savedName.value = ''
  saveFilterVisible.value = true
}

async function confirmSaveFilter() {
  const name = (savedName.value || '').trim()
  if (!name) {
    ElMessage.warning('请填写筛选名称')
    return
  }
  const existingIndex = savedFilters.value.findIndex((item) => item.name === name)
  if (existingIndex >= 0) {
    try {
      await ElMessageBox.confirm(`已存在「${name}」，是否覆盖保存？`, '提示', {
        type: 'warning',
        confirmButtonText: '覆盖',
        cancelButtonText: '取消',
      })
    } catch (e) {
      return
    }
  } else if (savedFilters.value.length >= SAVED_FILTER_LIMIT) {
    ElMessage.warning(`最多保存 ${SAVED_FILTER_LIMIT} 条常用筛选，请先删除一条`)
    return
  }
  const entry = { name, filters: collectFilters() }
  if (existingIndex >= 0) savedFilters.value[existingIndex] = entry
  else savedFilters.value.push(entry)
  persistSavedFilters()
  saveFilterVisible.value = false
  ElMessage.success('常用筛选已保存')
}

function applySavedFilter(item) {
  if (!item || !item.filters) return
  FILTER_KEYS.forEach((key) => {
    query[key] = item.filters[key] ?? ''
  })
  handleSearch()
}

function removeSavedFilter(index) {
  savedFilters.value.splice(index, 1)
  persistSavedFilters()
}

async function fetchList() {
  loading.value = true
  try {
    const params = { page: query.page, page_size: query.page_size, keyword: query.keyword }
    if (query.category_code) params.category_code = query.category_code
    if (query.region) params.region = query.region
    if (query.org_id) params.org_id = query.org_id
    if (query.condition) params.condition = query.condition
    const res = await getPoolItems(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

async function loadOptions() {
  try {
    const category = await getDictItemsByCode('asset_category')
    categoryOptions.value = category.data || []
  } catch (e) {
    categoryOptions.value = []
  }
  try {
    const condition = await getDictItemsByCode('asset_condition')
    conditionOptions.value = condition.data || []
  } catch (e) {
    conditionOptions.value = []
  }
  // 交付方式：字典项即单选项；失败/为空回退「自取 / 配送」两项固定常量
  try {
    const delivery = await getDictItemsByCode('delivery_method')
    const items = Array.isArray(delivery.data) ? delivery.data : []
    deliveryOptions.value = items.length
      ? items.map((item) => ({ label: item.label, value: item.value }))
      : [...DELIVERY_FALLBACK]
  } catch (e) {
    deliveryOptions.value = [...DELIVERY_FALLBACK]
  }
  // 常用用途：仅作快捷填入，字典不可用时整组隐藏，不影响表单提交
  try {
    const purpose = await getDictItemsByCode('transfer_purpose')
    purposeOptions.value = Array.isArray(purpose.data) ? purpose.data : []
  } catch (e) {
    purposeOptions.value = []
  }
  if (canFilterOrg.value) {
    try {
      const res = await getAllOrgs()
      orgOptions.value = res.data.list || []
      regions.value = res.data.regions || []
    } catch (e) {
      orgOptions.value = []
      regions.value = []
    }
  }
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

// 详情抽屉
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref(null)
const detailPhotos = computed(() => (detail.value ? parsePhotos(detail.value.asset) : []))
const detailHistory = computed(() => {
  const nodes = detail.value?.history || []
  // 平铺 + 正序：全部节点直接渲染，不折叠不分页
  return [...nodes].sort((a, b) => String(a.operated_at || '').localeCompare(String(b.operated_at || '')))
})

async function openDetail(item) {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  try {
    const res = await getPoolItemDetail(item.asset_id)
    detail.value = res.data
  } catch (e) {
    detail.value = null
  } finally {
    detailLoading.value = false
  }
}

function openApplyFromDetail() {
  if (!detail.value) return
  openApply({
    listing_id: detail.value.listing.id,
    name: detail.value.asset.name,
    asset_no: detail.value.asset.asset_no,
    org_name: detail.value.org_name,
    org_id: detail.value.listing.org_id,
  })
}

// 快速申请：资产信息自动带入
const applyVisible = ref(false)
const applying = ref(false)
const applyFormRef = ref(null)
const applyAsset = reactive({ listing_id: null, name: '', asset_no: '', org_name: '', org_id: 0 })
const applyForm = reactive({
  receive_dept: '',
  purpose: '',
  expected_at: '',
  delivery_method: 'self_pickup',
  remark: '',
})

function todayString() {
  const now = new Date()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${now.getFullYear()}-${month}-${day}`
}

const applyRules = {
  receive_dept: [{ required: true, message: '请填写领用部门', trigger: 'blur' }],
  purpose: [{ required: true, message: '请填写用途', trigger: 'blur' }],
  expected_at: [
    {
      validator: (rule, value, callback) => {
        if (applyForm.delivery_method === 'delivery' && !value) {
          callback(new Error('配送方式需选择期望交付时间'))
          return
        }
        callback()
      },
      trigger: 'change',
    },
  ],
}

function openApply(item) {
  Object.assign(applyAsset, {
    listing_id: item.listing_id,
    name: item.name,
    asset_no: item.asset_no,
    org_name: item.org_name,
    org_id: item.org_id,
  })
  Object.assign(applyForm, {
    receive_dept: '',
    purpose: '',
    expected_at: todayString(),
    delivery_method: 'self_pickup',
    remark: '',
  })
  applyVisible.value = true
  applyFormRef.value?.clearValidate()
}

function handleDeliveryChange(value) {
  if (value === 'self_pickup' && !applyForm.expected_at) {
    applyForm.expected_at = todayString()
  }
  applyFormRef.value?.validateField('expected_at').catch(() => {})
}

// 点「常用用途」标签：把字典 label 填入用途框，并即时清掉「请填写用途」的校验红字
function pickPurpose(label) {
  applyForm.purpose = label
  applyFormRef.value?.validateField('purpose').catch(() => {})
}

async function handleApply() {
  const valid = await applyFormRef.value?.validate().catch(() => false)
  if (!valid) return
  applying.value = true
  try {
    const res = await createTransfer({
      listing_id: applyAsset.listing_id,
      purpose: applyForm.purpose,
      receive_dept: applyForm.receive_dept,
      expected_at: applyForm.expected_at,
      delivery_method: applyForm.delivery_method,
      remark: applyForm.remark,
    })
    applyVisible.value = false
    detailVisible.value = false
    ElMessage.success(`调剂申请已提交，单号 ${res.data?.transfer_no || ''}`)
    fetchList()
    loadRecommendations()
  } finally {
    applying.value = false
  }
}

// Ctrl/Cmd+F 聚焦关键字搜索（preventDefault 由 useHotkeys 处理）
useHotkeys('app-search', () => {
  searchInputRef.value?.focus()
  return true
})

onMounted(() => {
  loadOptions()
  fetchList()
  loadRecommendations()
  loadSavedFilters()
})
</script>

<style scoped>
.rec-card {
  margin-bottom: 16px;
}
.rec-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
}
.rec-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}
.rec-reason {
  font-size: 12px;
  color: #909399;
}
.rec-item {
  padding: 8px;
  margin-bottom: 8px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
}
.rec-cover {
  height: 96px;
  margin-bottom: 6px;
  overflow: hidden;
  cursor: pointer;
  background: #f5f7fa;
  border-radius: 4px;
}
.rec-cover .cover-img {
  width: 100%;
  height: 100%;
}
.rec-name {
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rec-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 4px 0;
  font-size: 12px;
  color: #909399;
  overflow: hidden;
}
.rec-org {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.search-card {
  margin-bottom: 16px;
}
.filter-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding-top: 4px;
}
.tags-label {
  font-size: 13px;
  color: #909399;
}
.filter-tag {
  cursor: default;
}
.saved-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px dashed #ebeef5;
}
.saved-tag {
  cursor: pointer;
}
.saved-name {
  cursor: pointer;
}
.saved-empty {
  font-size: 12px;
  color: #c0c4cc;
}
.grid-wrap {
  min-height: 200px;
}
.asset-card {
  margin-bottom: 16px;
}
.card-cover {
  height: 140px;
  margin: -20px -20px 12px;
  cursor: pointer;
  overflow: hidden;
  border-radius: 4px 4px 0 0;
  background: #f5f7fa;
}
.cover-img {
  width: 100%;
  height: 100%;
}
.cover-empty {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #c0c4cc;
}
.card-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-no {
  font-size: 12px;
  color: #909399;
  margin: 2px 0 8px;
}
.card-condition {
  margin-bottom: 4px;
}
.card-line {
  display: flex;
  gap: 8px;
  font-size: 13px;
  line-height: 22px;
}
.card-line .label {
  flex: 0 0 44px;
  color: #909399;
}
.card-line .value {
  color: #606266;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-remark {
  margin: 8px 0;
  font-size: 12px;
  color: #909399;
  height: 34px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.card-actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 8px;
}
.pagination {
  margin-top: 8px;
  justify-content: flex-end;
}
.apply-asset {
  padding: 10px 12px;
  margin-bottom: 16px;
  background: #f5f7fa;
  border-radius: 6px;
}
.apply-name {
  display: block;
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}
.apply-meta {
  font-size: 12px;
  color: #909399;
}
.purpose-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}
.purpose-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.purpose-tags-label {
  font-size: 12px;
  color: #909399;
}
.purpose-tag {
  cursor: pointer;
}
.dialog-tip {
  margin: 12px 0 0;
  font-size: 12px;
  color: #909399;
}
.detail-hero {
  margin-bottom: 8px;
}
.hero-img {
  width: 100%;
  height: 240px;
}
.hero-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 180px;
  color: #c0c4cc;
  background: #f5f7fa;
  border-radius: 6px;
}
.hero-status {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 12px;
}
.hero-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}
.hero-no {
  font-size: 12px;
  color: #909399;
}
.section-title {
  margin: 20px 0 12px;
  font-size: 14px;
  color: #303133;
}
.detail-remark {
  font-size: 13px;
  color: #606266;
  line-height: 1.7;
  white-space: pre-wrap;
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
</style>
