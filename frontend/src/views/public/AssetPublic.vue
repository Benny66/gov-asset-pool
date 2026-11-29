<template>
  <div class="public-page">
    <div class="public-card" v-loading="loading">
      <template v-if="asset">
        <h1 class="asset-name">{{ asset.name || '未命名资产' }}</h1>
        <p class="asset-no">编号 {{ asset.asset_no || '-' }}</p>

        <div v-if="asset.photo_url" class="photo-wrap">
          <el-image :src="asset.photo_url" fit="cover" class="photo" :preview-src-list="[asset.photo_url]" preview-teleported />
        </div>

        <dl class="fields">
          <div class="field">
            <dt>类别</dt>
            <dd>{{ asset.category_code || '-' }}</dd>
          </div>
          <div class="field">
            <dt>规格</dt>
            <dd>{{ asset.spec || '-' }}</dd>
          </div>
          <div class="field">
            <dt>状态</dt>
            <dd>
              <el-tag :type="statusTagType(asset.status)" size="small">{{ statusLabel(asset.status) }}</el-tag>
            </dd>
          </div>
          <div class="field">
            <dt>所属单位</dt>
            <dd>{{ asset.org_name || '-' }}</dd>
          </div>
          <div class="field">
            <dt>存放地点</dt>
            <dd>{{ asset.location || '-' }}</dd>
          </div>
          <div class="field" v-if="tagList.length">
            <dt>标签</dt>
            <dd>
              <el-tag v-for="tag in tagList" :key="tag" size="small" type="info" class="tag">{{ tag }}</el-tag>
            </dd>
          </div>
          <div class="field" v-if="asset.remark">
            <dt>备注</dt>
            <dd class="remark">{{ asset.remark }}</dd>
          </div>
        </dl>

        <div v-if="canMarkIdle" class="actions">
          <el-button type="primary" :loading="marking" @click="handleMarkIdle">标记闲置</el-button>
        </div>
      </template>

      <el-empty v-else-if="!loading" description="未找到该资产信息，二维码可能已失效" />
    </div>
    <p class="footer">本页面仅展示资产公开信息</p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getPublicAsset, getUserInfo, markAssetIdleByToken } from '@/api'
import { useAppStore } from '@/stores/app'

// 免登录公开详情：只读最小披露字段（不含原值、SN、购置日期）
// 仅「已登录 + assets:edit + 同单位 + 在用」时追加「标记闲置」入口（见 asset-qrcode spec）
const route = useRoute()
const appStore = useAppStore()
const asset = ref(null)
const loading = ref(true)
const canMarkIdle = ref(false)
const marking = ref(false)

const STATUS_LABELS = {
  in_use: '在用',
  idle: '闲置',
  transferring: '调剂中',
  transferred_out: '已调出',
  scrapped: '已报废',
}
const STATUS_TAG_TYPES = {
  in_use: 'success',
  idle: 'info',
  transferring: 'warning',
  transferred_out: 'info',
  scrapped: 'danger',
}

const statusLabel = (status) => STATUS_LABELS[status] || status || '-'
const statusTagType = (status) => STATUS_TAG_TYPES[status] || 'info'

const tagList = computed(() => {
  const raw = asset.value?.tags || ''
  return raw
    .split(/[,，\s]+/)
    .map((t) => t.trim())
    .filter(Boolean)
})

async function load() {
  try {
    const res = await getPublicAsset(route.params.token)
    // 兜底：拦截器已把非 200 转成 reject，这里再判一次 code，避免直接消费原始响应时误渲染
    asset.value = res.code === 200 ? res.data : null
  } catch (e) {
    // 无效/已报废 token：后端返回 code=404（HTTP 200），页面展示空态而非错误弹窗
    asset.value = null
  } finally {
    loading.value = false
  }
  canMarkIdle.value = await detectMarkPermission()
}

// 归属判定：公开接口只返回 org_name，用当前账号单位名比对（无需额外暴露 org_id）。
// 未登录 / 无 assets:edit / 跨单位 / 非在用 一律不展示入口，绕过前端调用由后端 403 拦截。
async function detectMarkPermission() {
  if (!localStorage.getItem('token') || !asset.value || asset.value.status !== 'in_use') return false
  try {
    const res = await getUserInfo({ skipGlobalError: true })
    const user = res.data?.user
    const permissions = res.data?.permissions || []
    if (user) {
      appStore.setUserInfo(user)
      appStore.setPermissions(permissions)
    }
    const orgName = user?.org?.name || ''
    return appStore.hasPermission('assets:edit') && !!orgName && orgName === asset.value.org_name
  } catch (e) {
    return false
  }
}

function handleMarkIdle() {
  ElMessageBox.confirm(`确定将「${asset.value?.name || '该资产'}」标记为闲置？`, '提示', {
    type: 'warning',
    confirmButtonText: '标记闲置',
    cancelButtonText: '取消',
  })
    .then(async () => {
      marking.value = true
      try {
        await markAssetIdleByToken(route.params.token)
        ElMessage.success('已标记为闲置')
        canMarkIdle.value = false
        await load()
      } catch (e) {
        // 跨单位/无权限由拦截器提示（403）
      } finally {
        marking.value = false
      }
    })
    .catch(() => {})
}

onMounted(load)
</script>

<style scoped>
.public-page {
  min-height: 100vh;
  padding: 16px;
  background: #f5f7fa;
  box-sizing: border-box;
}
.public-card {
  max-width: 560px;
  margin: 0 auto;
  padding: 20px 16px;
  background: #fff;
  border-radius: 10px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  box-sizing: border-box;
}
.asset-name {
  margin: 0 0 6px;
  font-size: 20px;
  line-height: 1.4;
  color: #303133;
  word-break: break-all;
}
.asset-no {
  margin: 0 0 16px;
  font-size: 13px;
  color: #909399;
}
.photo-wrap {
  margin-bottom: 16px;
  text-align: center;
}
.photo {
  width: 100%;
  max-height: 260px;
  border-radius: 8px;
}
.fields {
  margin: 0;
}
.field {
  display: flex;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid #f0f2f5;
}
.field:last-child {
  border-bottom: none;
}
.field dt {
  flex: 0 0 70px;
  font-size: 13px;
  color: #909399;
}
.field dd {
  flex: 1;
  margin: 0;
  font-size: 14px;
  color: #303133;
  word-break: break-all;
}
.remark {
  white-space: pre-wrap;
}
.tag {
  margin: 0 6px 4px 0;
}
.actions {
  margin-top: 18px;
  text-align: center;
}
.actions .el-button {
  min-width: 140px;
}
.footer {
  margin: 16px 0 0;
  text-align: center;
  font-size: 12px;
  color: #b1b3b8;
}
</style>
