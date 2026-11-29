<template>
  <PageShell title="单位管理">
    <div>
      <!-- 搜索栏 -->
      <el-card class="search-card" shadow="never">
        <el-form inline>
          <el-form-item label="关键字">
            <el-input v-model="query.keyword" placeholder="单位名称/编码" clearable style="width: 220px" @keyup.enter="handleSearch" />
          </el-form-item>
          <el-form-item label="类型">
            <el-select v-model="query.type" placeholder="全部" clearable style="width: 120px">
              <el-option v-for="opt in typeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="query.status" placeholder="全部" clearable style="width: 120px">
              <el-option label="启用" :value="1" />
              <el-option label="停用" :value="0" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never">
        <div class="toolbar">
          <el-button v-permission="'orgs:create'" type="primary" @click="openCreate">新增单位</el-button>
        </div>

        <el-table :data="list" v-loading="loading" border stripe>
          <el-table-column prop="name" label="单位名称" min-width="180" />
          <el-table-column prop="code" label="编码" width="120" />
          <el-table-column label="类型" width="90">
            <template #default="{ row }">{{ typeLabel(row.type) }}</template>
          </el-table-column>
          <el-table-column prop="region" label="所属地区" width="120" />
          <el-table-column prop="contact" label="联系人" width="100" />
          <el-table-column prop="phone" label="联系电话" width="130" />
          <el-table-column prop="sort" label="排序" width="70" />
          <el-table-column label="状态" width="80">
            <template #default="{ row }">
              <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
                {{ row.status === 1 ? '启用' : '停用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button v-permission="'orgs:edit'" size="small" @click="openEdit(row)">编辑</el-button>
              <el-button
                v-permission="'orgs:edit'"
                size="small"
                :type="row.status === 1 ? 'warning' : 'success'"
                @click="handleToggleStatus(row)"
              >
                {{ row.status === 1 ? '停用' : '启用' }}
              </el-button>
              <el-button v-permission="'orgs:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
            </template>
          </el-table-column>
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

      <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑单位' : '新增单位'" width="560px">
        <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
          <el-form-item label="单位名称" prop="name">
            <el-input v-model="form.name" placeholder="必填，全局唯一" />
          </el-form-item>
          <el-form-item label="单位编码" prop="code">
            <el-input v-model="form.code" placeholder="唯一，可留空" />
          </el-form-item>
          <el-form-item label="类型" prop="type">
            <el-select v-model="form.type" style="width: 100%">
              <el-option v-for="opt in typeOptions" :key="opt.value" :label="opt.label" :value="opt.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="所属地区" prop="region">
            <el-input v-model="form.region" placeholder="如 XX 区" />
          </el-form-item>
          <el-form-item label="联系人" prop="contact">
            <el-input v-model="form.contact" />
          </el-form-item>
          <el-form-item label="联系电话" prop="phone">
            <el-input v-model="form.phone" />
          </el-form-item>
          <el-form-item label="排序" prop="sort">
            <el-input-number v-model="form.sort" :min="0" :max="9999" />
          </el-form-item>
          <el-form-item label="状态" prop="status">
            <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
          </el-form-item>
          <el-form-item label="备注" prop="remark">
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
import { getOrgList, createOrg, updateOrg, toggleOrgStatus, deleteOrg, getDictItemsByCode } from '@/api'

const list = ref([])
const total = ref(0)
const loading = ref(false)
const query = reactive({ page: 1, page_size: 10, keyword: '', type: '', status: '' })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref(null)
const form = reactive(emptyForm())

const rules = {
  name: [{ required: true, message: '请填写单位名称', trigger: 'blur' }],
}

// 单位类型文案回退常量：org_type 字典停用/接口失败/为空时用它，保证表格无 undefined、无空白
const TYPE_LABELS = { unit: '单位', region: '区/镇' }
const orgTypeDict = ref([])

// 类型标签映射：优先读 org_type 字典的 label，缺失项回退原常量（design D12）
const typeLabels = computed(() => {
  const map = { ...TYPE_LABELS }
  for (const item of orgTypeDict.value || []) {
    if (item && item.value) map[item.value] = item.label || map[item.value] || item.value
  }
  return map
})

// 类型下拉项：字典可用时按字典顺序渲染，否则回退两项目常量
const typeOptions = computed(() => {
  const fromDict = (orgTypeDict.value || [])
    .filter((item) => item && item.value)
    .map((item) => ({ value: item.value, label: typeLabels.value[item.value] || item.value }))
  if (fromDict.length) return fromDict
  return Object.entries(TYPE_LABELS).map(([value, label]) => ({ value, label }))
})

function typeLabel(type) {
  return typeLabels.value[type] || type || '单位'
}

async function loadOrgTypeDict() {
  try {
    const res = await getDictItemsByCode('org_type')
    orgTypeDict.value = res.data || []
  } catch (e) {
    // 字典不可用：typeLabels/typeOptions 已回退到 TYPE_LABELS，页面不空白
    orgTypeDict.value = []
  }
}

function emptyForm() {
  return {
    id: null,
    name: '',
    code: '',
    type: 'unit',
    region: '',
    contact: '',
    phone: '',
    sort: 0,
    status: 1,
    remark: '',
  }
}

async function fetchList() {
  loading.value = true
  try {
    // status 为空表示「全部」，不传该参数，避免后端按 0 过滤成「停用」
    const params = { page: query.page, page_size: query.page_size, keyword: query.keyword, type: query.type }
    if (query.status !== '' && query.status !== null && query.status !== undefined) {
      params.status = query.status
    }
    const res = await getOrgList(params)
    list.value = res.data.list || []
    total.value = res.data.total || 0
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  query.page = 1
  fetchList()
}

function handleReset() {
  query.keyword = ''
  query.type = ''
  query.status = ''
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
  isEdit.value = false
  Object.assign(form, emptyForm())
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

function openEdit(row) {
  isEdit.value = true
  Object.assign(form, emptyForm(), {
    id: row.id,
    name: row.name,
    code: row.code,
    type: row.type || 'unit',
    region: row.region,
    contact: row.contact,
    phone: row.phone,
    sort: row.sort,
    status: row.status,
    remark: row.remark,
  })
  dialogVisible.value = true
  formRef.value?.clearValidate()
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  const payload = {
    name: form.name,
    code: form.code,
    type: form.type,
    region: form.region,
    contact: form.contact,
    phone: form.phone,
    sort: form.sort,
    status: form.status,
    remark: form.remark,
  }
  submitting.value = true
  try {
    if (isEdit.value) {
      await updateOrg(form.id, payload)
      ElMessage.success('更新成功')
    } else {
      await createOrg(payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } catch (e) {
    // 唯一性冲突等业务错误已由请求拦截器统一 toast（后端中文提示），此处仅保持弹窗可继续修改
  } finally {
    submitting.value = false
  }
}

function handleToggleStatus(row) {
  const next = row.status === 1 ? 0 : 1
  const action = next === 1 ? '启用' : '停用'
  ElMessageBox.confirm(`确定${action}单位「${row.name}」？`, '提示', { type: 'warning' })
    .then(async () => {
      await toggleOrgStatus(row.id, { status: next })
      ElMessage.success(`${action}成功`)
      fetchList()
    })
    .catch(() => {})
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除单位「${row.name}」？删除后不可恢复。`, '警告', {
    type: 'error',
    confirmButtonText: '删除',
    cancelButtonText: '取消',
  })
    .then(async () => {
      // 该单位下存在账号时后端返回 code=400 + 中文原因，由拦截器统一 toast 展示
      await deleteOrg(row.id)
      ElMessage.success('删除成功')
      fetchList()
    })
    .catch(() => {})
}

onMounted(() => {
  loadOrgTypeDict()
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
</style>
