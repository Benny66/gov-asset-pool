<template>
  <PageShell title="地点与部门">
    <div>
      <!-- 两类记录字段与操作同构：一个页面两个 tab，各自独立维护查询条件与分页（design D5） -->
      <el-tabs v-model="activeKind">
        <el-tab-pane v-for="tab in tabList" :key="tab.kind" :label="tab.label" :name="tab.kind">
          <!-- 搜索栏 -->
          <el-card class="search-card" shadow="never">
            <el-form inline>
              <el-form-item label="关键字">
                <el-input
                  v-model="tabs[tab.kind].query.keyword"
                  :placeholder="`${tab.noun}名称`"
                  clearable
                  style="width: 200px"
                  @keyup.enter="handleSearch(tab.kind)"
                />
              </el-form-item>
              <!-- 单位选择仅超管渲染：非超管调 /orgs/all 会 403（很多业务角色没有 orgs:view） -->
              <el-form-item v-if="appStore.isAdmin" label="单位">
                <el-select
                  v-model="tabs[tab.kind].query.org_id"
                  placeholder="请选择单位"
                  clearable
                  filterable
                  style="width: 200px"
                >
                  <el-option v-for="o in orgOptions" :key="o.id" :label="o.name" :value="o.id" />
                </el-select>
              </el-form-item>
              <el-form-item label="状态">
                <el-select v-model="tabs[tab.kind].query.status" placeholder="全部" clearable style="width: 120px">
                  <el-option label="启用" :value="1" />
                  <el-option label="停用" :value="0" />
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" @click="handleSearch(tab.kind)">查询</el-button>
                <el-button @click="handleReset(tab.kind)">重置</el-button>
              </el-form-item>
            </el-form>
          </el-card>

          <el-card shadow="never">
            <div class="toolbar">
              <el-button v-permission="'orgs:create'" type="primary" @click="openCreate(tab.kind)">
                新增{{ tab.noun }}
              </el-button>
            </div>

            <el-table :data="tabs[tab.kind].list" v-loading="tabs[tab.kind].loading" border stripe>
              <el-table-column prop="name" :label="`${tab.noun}名称`" min-width="200" />
              <el-table-column label="所属单位" min-width="160">
                <template #default="{ row }">{{ orgNameOf(row.org_id) }}</template>
              </el-table-column>
              <el-table-column label="状态" width="90">
                <template #default="{ row }">
                  <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                    {{ row.status === 1 ? '启用' : '停用' }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
              <el-table-column label="操作" width="220" fixed="right">
                <template #default="{ row }">
                  <el-button v-permission="'orgs:edit'" size="small" @click="openEdit(tab.kind, row)">编辑</el-button>
                  <el-button
                    v-permission="'orgs:edit'"
                    size="small"
                    :type="row.status === 1 ? 'warning' : 'success'"
                    @click="handleToggleStatus(tab.kind, row)"
                  >
                    {{ row.status === 1 ? '停用' : '启用' }}
                  </el-button>
                  <el-button v-permission="'orgs:delete'" size="small" type="danger" @click="handleDelete(tab.kind, row)">
                    删除
                  </el-button>
                </template>
              </el-table-column>
            </el-table>

            <el-pagination
              class="pagination"
              :current-page="tabs[tab.kind].query.page"
              :page-size="tabs[tab.kind].query.page_size"
              :total="tabs[tab.kind].total"
              layout="total, prev, pager, next, sizes"
              :page-sizes="[10, 20, 50]"
              @current-change="(page) => handlePageChange(tab.kind, page)"
              @size-change="(size) => handleSizeChange(tab.kind, size)"
            />
          </el-card>
        </el-tab-pane>
      </el-tabs>

      <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px">
        <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
          <el-form-item :label="`${dialogNoun}名称`" prop="name">
            <el-input v-model="form.name" placeholder="必填，同一单位下不可重名" />
          </el-form-item>
          <el-form-item label="所属单位" prop="org_id">
            <!-- 非超管固定本单位且不可改；编辑时单位不可变更（记录归属由后端保证） -->
            <el-select
              v-model="form.org_id"
              placeholder="请选择单位"
              filterable
              style="width: 100%"
              :disabled="isEdit || !appStore.isAdmin"
            >
              <el-option v-for="o in dialogOrgOptions" :key="o.id" :label="o.name" :value="o.id" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="停用" />
          </el-form-item>
          <el-form-item label="备注">
            <el-input v-model="form.remark" type="textarea" :rows="3" maxlength="500" show-word-limit />
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
        </template>
      </el-dialog>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getPlaceList, createPlace, updatePlace, togglePlaceStatus, deletePlace,
  getAllOrgs, getUserInfo,
} from '@/api'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

// kind 与后端路径一致：locations / departments
const tabList = [
  { kind: 'locations', label: '存放地点', noun: '地点' },
  { kind: 'departments', label: '使用部门', noun: '部门' },
]
const activeKind = ref('locations')

// 每个 tab 一份独立状态：切换 tab 时关键字/状态/分页互不干扰
function createTabState() {
  return {
    list: [],
    total: 0,
    loading: false,
    query: { page: 1, page_size: 10, keyword: '', status: '', org_id: '' },
  }
}
const tabs = reactive({ locations: createTabState(), departments: createTabState() })

// 单位候选：超管走 /orgs/all（需 orgs:view）；非超管不调该接口，只用本单位
const orgOptions = ref([])
const myOrgName = ref('')

const orgNameMap = computed(() => {
  const map = {}
  for (const org of orgOptions.value) map[org.id] = org.name
  return map
})

function nounOf(kind) {
  return tabList.find((tab) => tab.kind === kind)?.noun || '记录'
}

function orgNameOf(orgID) {
  return orgNameMap.value[orgID] || myOrgName.value || '本单位'
}

// loadOrgOptions 按身份加载单位候选。
// 非超管不调 /orgs/all（内置 asset_admin 等业务角色无 orgs:view 会 403，六期踩过的坑），
// 单位名称改走 /auth/info（仅需登录）取 user.org.name，取不到退化为「本单位」。
async function loadOrgOptions() {
  if (!appStore.isAdmin) {
    if (!appStore.userInfo?.org_id) return
    try {
      const res = await getUserInfo({ skipGlobalError: true })
      myOrgName.value = res.data?.user?.org?.name || ''
    } catch (e) {
      myOrgName.value = ''
    }
    return
  }
  try {
    const res = await getAllOrgs()
    orgOptions.value = (res.data?.list || []).filter((o) => o.status === 1)
  } catch (e) {
    orgOptions.value = []
  }
  // 超管默认落在本单位，未归属本单位时取首个启用单位，避免首屏空列表让人误判「没数据」
  const own = appStore.userInfo?.org_id
  const fallback = orgOptions.value.some((o) => o.id === own) ? own : orgOptions.value[0]?.id
  if (fallback) {
    for (const tab of tabList) {
      if (!tabs[tab.kind].query.org_id) tabs[tab.kind].query.org_id = fallback
    }
  }
}

async function fetchList(kind) {
  const state = tabs[kind]
  state.loading = true
  try {
    const params = { page: state.query.page, page_size: state.query.page_size, keyword: state.query.keyword }
    // status 为空表示「全部」，不传该参数，避免后端按 0 过滤成「停用」
    if (state.query.status !== '' && state.query.status !== null && state.query.status !== undefined) {
      params.status = state.query.status
    }
    // 非超管不传 org_id：后端强制取登录账号单位
    if (appStore.isAdmin && state.query.org_id) params.org_id = state.query.org_id
    const res = await getPlaceList(kind, params)
    state.list = res.data.list || []
    state.total = res.data.total || 0
  } finally {
    state.loading = false
  }
}

function handleSearch(kind) {
  tabs[kind].query.page = 1
  fetchList(kind)
}

function handleReset(kind) {
  const state = tabs[kind]
  state.query.keyword = ''
  state.query.status = ''
  if (appStore.isAdmin && orgOptions.value.length) {
    const own = appStore.userInfo?.org_id
    state.query.org_id = orgOptions.value.some((o) => o.id === own) ? own : orgOptions.value[0].id
  }
  handleSearch(kind)
}

function handlePageChange(kind, page) {
  tabs[kind].query.page = page
  fetchList(kind)
}

function handleSizeChange(kind, size) {
  tabs[kind].query.page_size = size
  tabs[kind].query.page = 1
  fetchList(kind)
}

// ==================== 新增 / 编辑 ====================
const dialogVisible = ref(false)
const dialogKind = ref('locations')
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref(null)
const form = reactive(emptyForm())

const rules = {
  name: [{ required: true, message: '请填写名称', trigger: 'blur' }],
}

const dialogNoun = computed(() => nounOf(dialogKind.value))
const dialogTitle = computed(() => `${isEdit.value ? '编辑' : '新增'}${dialogNoun.value}`)

// 弹窗里的单位选项：超管用启用单位；非超管只放本单位（含名称兜底）
const dialogOrgOptions = computed(() => {
  if (appStore.isAdmin) return orgOptions.value
  const ownID = appStore.userInfo?.org_id
  return ownID ? [{ id: ownID, name: myOrgName.value || '本单位' }] : []
})

function defaultOrgID(kind) {
  if (!appStore.isAdmin) return appStore.userInfo?.org_id || null
  return tabs[kind].query.org_id || orgOptions.value[0]?.id || null
}

function emptyForm(kind = 'locations') {
  return { id: null, name: '', org_id: defaultOrgID(kind), status: 1, remark: '' }
}

function openCreate(kind) {
  dialogKind.value = kind
  isEdit.value = false
  Object.assign(form, emptyForm(kind))
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

function openEdit(kind, row) {
  dialogKind.value = kind
  isEdit.value = true
  Object.assign(form, emptyForm(kind), {
    id: row.id,
    name: row.name,
    org_id: row.org_id,
    status: row.status,
    remark: row.remark,
  })
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  const kind = dialogKind.value
  submitting.value = true
  try {
    if (isEdit.value) {
      // 不传 org_id：记录归属单位不可变更，避免误触发「记录不属于该单位」
      await updatePlace(kind, form.id, { name: form.name, status: form.status, remark: form.remark })
      ElMessage.success('更新成功')
    } else {
      const payload = { name: form.name, status: form.status, remark: form.remark }
      if (form.org_id) payload.org_id = form.org_id
      await createPlace(kind, payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList(kind)
  } catch (e) {
    // 重名等业务错误已由请求拦截器统一 toast（后端中文提示），这里只保持弹窗可继续修改
  } finally {
    submitting.value = false
  }
}

// ==================== 启停 / 删除 ====================
function handleToggleStatus(kind, row) {
  const noun = nounOf(kind)
  const next = row.status === 1 ? 0 : 1
  const action = next === 1 ? '启用' : '停用'
  ElMessageBox.confirm(`确定${action}${noun}「${row.name}」？停用后该${noun}不再出现在资产表单下拉中。`, '提示', {
    type: 'warning',
  })
    .then(async () => {
      await togglePlaceStatus(kind, row.id, { status: next })
      ElMessage.success(`${action}成功`)
      fetchList(kind)
    })
    .catch(() => {})
}

function handleDelete(kind, row) {
  const noun = nounOf(kind)
  ElMessageBox.confirm(`确定删除${noun}「${row.name}」？删除后不可恢复。`, '警告', {
    type: 'error',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  })
    .then(async () => {
      // 已被资产引用时后端返回 code=400 + 中文原因，由拦截器统一 toast 展示
      await deletePlace(kind, row.id)
      ElMessage.success('删除成功')
      fetchList(kind)
    })
    .catch(() => {})
}

async function init() {
  await loadOrgOptions()
  for (const tab of tabList) {
    fetchList(tab.kind)
  }
}

onMounted(init)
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
</style>
