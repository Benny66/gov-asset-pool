<template>
  <div>
    <!-- 搜索栏 -->
    <el-card class="search-card" shadow="never">
      <el-form inline>
        <el-form-item label="关键字">
          <el-input v-model="query.keyword" placeholder="用户名/姓名/手机号" clearable style="width: 220px" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="never">
      <div class="toolbar">
        <el-button v-permission="'users:create'" type="primary" @click="openCreate">新增用户</el-button>
      </div>

      <el-table :data="list" v-loading="loading" border stripe>
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="real_name" label="姓名" width="100" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="phone" label="手机号" width="130" />
        <el-table-column label="单位" width="160">
          <template #default="{ row }">
            {{ row.org?.name || '—' }}
          </template>
        </el-table-column>
        <el-table-column label="角色" width="160">
          <template #default="{ row }">
            <el-tag v-for="r in row.roles" :key="r.id" size="small" style="margin-right: 4px">
              {{ r.name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'users:edit'" size="small" @click="openEdit(row)">编辑</el-button>
            <el-button v-permission="'users:edit'" size="small" type="warning" @click="handleResetPassword(row)">重置密码</el-button>
            <el-button v-permission="'users:edit'" size="small" :type="row.status === 1 ? 'danger' : 'success'" @click="handleToggleStatus(row)">
              {{ row.status === 1 ? '禁用' : '启用' }}
            </el-button>
            <el-button v-permission="'users:delete'" size="small" type="danger" @click="handleDelete(row)">删除</el-button>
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

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '新增用户'" width="480px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" :disabled="isEdit" placeholder="登录用户名" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码">
          <el-input v-model="form.password" type="password" show-password placeholder="留空默认 123456" />
        </el-form-item>
        <el-form-item label="姓名">
          <el-input v-model="form.real_name" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="单位" required class="org-form-item">
          <el-select
            v-model="form.org_id"
            filterable
            placeholder="请选择单位"
            style="width: 100%"
            :disabled="!appStore.isAdmin"
          >
            <el-option
              v-for="o in orgOptions"
              :key="o.id"
              :label="o.name"
              :value="o.id"
              :disabled="!!o.disabled"
            />
          </el-select>
          <div v-if="!appStore.isAdmin && !appStore.userInfo?.org_id" class="org-tip">
            未归属单位，请联系管理员
          </div>
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role_ids" multiple placeholder="请选择角色" style="width: 100%">
            <el-option v-for="r in allRoles" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  getUserList, createUser, updateUser, deleteUser, resetPassword, toggleUserStatus,
  getAllRoles, getAllOrgs, getUserInfo,
} from '@/api'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()

const list = ref([])
const total = ref(0)
const loading = ref(false)
const allRoles = ref([])
// 单位候选：超管取 /orgs/all 的启用单位；非超管只放本单位一项
const orgOptions = ref([])
// 非超管本单位名称（登录态 userInfo 不含单位名，需走 /auth/info 补）
const myOrgName = ref('')
// 编辑对象归属的单位已停用：回填项不可选，提交时须改选
const orgIsDisabledOriginal = ref(false)
// 被编辑用户行上的原始 org_id：非超管编辑时用它回传，保证「保持原单位不变」，
// 且取自列表行而非 form，DevTools 改 form.org_id 也改不动别人的归属
const editingOrgId = ref(null)

const query = reactive({ page: 1, page_size: 10, keyword: '' })

const dialogVisible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const form = reactive({
  id: null, username: '', password: '', real_name: '', email: '', phone: '',
  status: 1, role_ids: [], org_id: null,
})

// loadOrgOptions 按身份加载单位候选。
// 超管走 GET /orgs/all（需 orgs:view），只留 status=1；
// 非超管不能调该接口（内置 asset_admin 无 orgs:view 会 403），改用登录态 org_id，
// 单位名称通过 /auth/info（仅需登录）取 user.org.name，取不到退化为「本单位」。
async function loadOrgOptions() {
  if (appStore.isAdmin) {
    try {
      const res = await getAllOrgs()
      orgOptions.value = (res.data?.list || []).filter((o) => o.status === 1)
    } catch (e) {
      orgOptions.value = []
    }
    return
  }
  const myOrgId = appStore.userInfo?.org_id
  if (myOrgId) {
    try {
      const res = await getUserInfo({ skipGlobalError: true })
      myOrgName.value = res.data?.user?.org?.name || ''
    } catch (e) {
      myOrgName.value = ''
    }
  }
  orgOptions.value = myOrgId ? [{ id: myOrgId, name: myOrgName.value || '本单位' }] : []
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getUserList(query)
    list.value = res.data.list
    total.value = res.data.total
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
  handleSearch()
}

function handlePageChange(p) {
  query.page = p
  fetchList()
}

function handleSizeChange(s) {
  query.page_size = s
  query.page = 1
  fetchList()
}

function openCreate() {
  isEdit.value = false
  orgIsDisabledOriginal.value = false
  editingOrgId.value = null
  Object.assign(form, {
    id: null, username: '', password: '', real_name: '', email: '', phone: '', status: 1, role_ids: [],
    // 超管留空待选；非超管锁死本单位
    org_id: appStore.isAdmin ? null : (appStore.userInfo?.org_id || null),
  })
  dialogVisible.value = true
}

function openEdit(row) {
  isEdit.value = true
  orgIsDisabledOriginal.value = false
  // 先记下被编辑用户的原单位，非超管提交时原值回传
  editingOrgId.value = row.org_id || null
  Object.assign(form, {
    id: row.id, username: row.username, password: '', real_name: row.real_name,
    email: row.email, phone: row.phone, status: row.status,
    role_ids: (row.roles || []).map((r) => r.id),
    org_id: row.org_id,
  })
  // 清掉上一次编辑追加的占位项，避免候选越积越多
  orgOptions.value = orgOptions.value.filter((o) => !o.disabled)
  const orgKnown = !!row.org_id && orgOptions.value.some((o) => o.id === row.org_id)
  if (appStore.isAdmin) {
    // 目标用户归属单位不在启用候选里（已停用）：补一个不可选项，让下拉能显示原单位名，
    // 并置标记强制改选启用单位后才能保存
    if (row.org_id && !orgKnown) {
      orgOptions.value.push({
        id: row.org_id,
        name: `${row.org?.name || '原单位'}（已停用）`,
        disabled: true,
      })
      orgIsDisabledOriginal.value = true
    }
  } else if (row.org_id && !orgKnown) {
    // 非超管编辑他单位的用户：本单位候选里没有该项，补一个只读占位，
    // 显示被编辑用户自己的单位名（不是编辑者单位）；不置停用标记，否则非超管改不动又存不了
    orgOptions.value.push({
      id: row.org_id,
      name: row.org?.name || '原单位',
      disabled: true,
    })
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  if (!form.username) {
    ElMessage.warning('请输入用户名')
    return
  }
  // 单位校验必须在发起请求之前 return，避免先打到后端再弹「请选择有效单位」
  if (!appStore.isAdmin && !appStore.userInfo?.org_id) {
    ElMessage.warning('当前账号未归属单位，请联系管理员')
    return
  }
  if (!form.org_id) {
    ElMessage.warning('请选择单位')
    return
  }
  if (orgIsDisabledOriginal.value && orgOptions.value.some((o) => o.id === form.org_id && o.disabled)) {
    ElMessage.warning('原单位已停用，请重新选择单位')
    return
  }
  submitting.value = true
  try {
    const payload = {
      username: form.username, password: form.password, real_name: form.real_name,
      email: form.email, phone: form.phone, status: form.status, role_ids: form.role_ids,
      // 非超管：新增用登录态单位（防越权建号到别的单位）；编辑用被编辑行原单位（保持不挪用）；
      // 两者都取服务端下发值而非 form，DevTools 改不出来
      org_id: appStore.isAdmin
        ? form.org_id
        : (isEdit.value ? editingOrgId.value : appStore.userInfo?.org_id),
    }
    if (isEdit.value) {
      await updateUser(form.id, payload)
      ElMessage.success('更新成功')
    } else {
      await createUser(payload)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    fetchList()
  } finally {
    submitting.value = false
  }
}

function handleResetPassword(row) {
  ElMessageBox.prompt(`请输入用户「${row.username}」的新密码`, '重置密码', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputType: 'password',
    inputValidator: (v) => (v && v.length >= 6) || '密码至少 6 位',
  }).then(async ({ value }) => {
    await resetPassword(row.id, { password: value })
    ElMessage.success('密码重置成功')
  }).catch(() => {})
}

function handleToggleStatus(row) {
  const action = row.status === 1 ? '禁用' : '启用'
  ElMessageBox.confirm(`确定${action}用户「${row.username}」？`, '提示', { type: 'warning' })
    .then(async () => {
      await toggleUserStatus(row.id, { status: row.status === 1 ? 0 : 1 })
      ElMessage.success(`${action}成功`)
      fetchList()
    })
    .catch(() => {})
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定删除用户「${row.username}」？此操作不可恢复`, '警告', { type: 'error' })
    .then(async () => {
      await deleteUser(row.id)
      ElMessage.success('删除成功')
      fetchList()
    })
    .catch(() => {})
}

onMounted(async () => {
  fetchList()
  // 单位候选优先加载：它与角色列表互不依赖，不能被后面任何一步的失败拖住
  await loadOrgOptions()
  // 角色候选需要 roles:view，非超管可能没有（误调会 403 并弹全局错误 toast），有权限才拉
  if (appStore.hasPermission('roles:view')) {
    try {
      const res = await getAllRoles()
      allRoles.value = res.data || []
    } catch (e) {
      allRoles.value = []
    }
  }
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
/* 单位项内除下拉外可能还有一行提示文案，允许换行显示 */
.org-form-item :deep(.el-form-item__content) {
  flex-wrap: wrap;
}
.org-tip {
  width: 100%;
  font-size: 12px;
  line-height: 18px;
  color: var(--el-color-warning);
}
</style>
