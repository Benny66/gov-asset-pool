<template>
  <div class="print-page">
    <div class="print-toolbar">
      <el-button type="primary" @click="handlePrint">打印 / 另存 PDF</el-button>
      <el-button @click="goBack">返回</el-button>
    </div>

    <div class="sheet-wrap">
      <div v-loading="loading" class="sheet">
        <template v-if="order">
          <div class="sheet-header">
            <h1 class="sheet-title">资产调拨单</h1>
            <div v-if="qrDataUrl" class="sheet-qr">
              <img :src="qrDataUrl" alt="调拨单二维码" />
              <span>扫码查看摘要</span>
            </div>
          </div>
          <div class="sheet-meta">
            <span>调拨单号：{{ order.order_no || '-' }}</span>
            <span>调剂单号：{{ order.transfer_no || '-' }}</span>
          </div>

          <table class="sheet-table">
            <tbody>
              <tr>
                <th>调出单位</th>
                <td>{{ order.from_org_name || '-' }}</td>
                <th>调入单位</th>
                <td>{{ order.to_org_name || '-' }}</td>
              </tr>
              <tr>
                <th>资产名称</th>
                <td>{{ order.asset_name || '-' }}</td>
                <th>资产编号</th>
                <td>{{ order.asset_no || '-' }}</td>
              </tr>
              <tr>
                <th>资产类别</th>
                <td>{{ categoryLabel }}</td>
                <th>规格型号</th>
                <td>{{ order.asset_spec || '-' }}</td>
              </tr>
              <tr>
                <th>用途</th>
                <td colspan="3">{{ order.purpose || '-' }}</td>
              </tr>
              <tr>
                <th>领用部门</th>
                <td colspan="3">{{ order.receive_dept || '-' }}</td>
              </tr>
              <tr>
                <th>申请人</th>
                <td>{{ order.applicant_name || '-' }}</td>
                <th>审批人</th>
                <td>{{ order.audit_by_name || '-' }}</td>
              </tr>
              <tr>
                <th>审批时间</th>
                <td>{{ order.audit_at || '-' }}</td>
                <th>签收时间</th>
                <td>{{ order.sign_at || '-' }}</td>
              </tr>
            </tbody>
          </table>

          <div v-if="order.sign_photo_url" class="sign-photo">
            <span class="sign-photo-label">签收照片：</span>
            <img :src="order.sign_photo_url" alt="签收照片" class="sign-photo-img" />
          </div>

          <div class="sign-row">
            <div class="sign-item">调出单位（盖章）：</div>
            <div class="sign-item">调入单位（盖章）：</div>
          </div>
          <div class="sign-row">
            <div class="sign-item">经办人签字：</div>
            <div class="sign-item">日期：</div>
          </div>
        </template>

        <el-empty v-else-if="!loading" description="调拨单不存在或尚未生成">
          <el-button @click="goBack">返回调剂列表</el-button>
        </el-empty>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import QRCode from 'qrcode'
import { getTransferOrder, getDictItemsByCode } from '@/api'

// Layout 外打印页：A4 版式，打印时只保留单据本体
const route = useRoute()
const router = useRouter()

const order = ref(null)
const qrDataUrl = ref('')
const loading = ref(true)
const categoryOptions = ref([])
const categoryLabel = computed(
  () => categoryOptions.value.find((c) => c.value === order.value?.category_code)?.label || order.value?.category_code || '-',
)

async function load() {
  try {
    const res = await getTransferOrder(route.params.id)
    order.value = res.data || null
    await buildQRCode()
  } catch (e) {
    // 「调拨单尚未生成」等业务错误由拦截器 toast，这里落到空态
    order.value = null
  } finally {
    loading.value = false
  }
}

// 无 public_token 的历史单据 qr_content 为空：不渲染二维码、不报错
async function buildQRCode() {
  qrDataUrl.value = ''
  const content = order.value?.qr_content
  if (!content) return
  try {
    qrDataUrl.value = await QRCode.toDataURL(content, { width: 240, margin: 1 })
  } catch (e) {
    qrDataUrl.value = ''
  }
}

function handlePrint() {
  window.print()
}

function goBack() {
  router.push('/transfer')
}

onMounted(async () => {
  load()
  try {
    const res = await getDictItemsByCode('asset_category')
    categoryOptions.value = res.data || []
  } catch (e) {
    categoryOptions.value = []
  }
})
</script>

<style scoped>
.print-page {
  min-height: 100vh;
  background: #f0f2f5;
  padding: 16px 0 40px;
  box-sizing: border-box;
}
.print-toolbar {
  width: 210mm;
  margin: 0 auto 12px;
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}
.sheet-wrap {
  display: flex;
  justify-content: center;
}
.sheet {
  width: 210mm;
  min-height: 297mm;
  padding: 20mm 18mm;
  background: #fff;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  box-sizing: border-box;
}
.sheet-title {
  margin: 0 0 12px;
  text-align: center;
  font-size: 24px;
  letter-spacing: 4px;
}
.sheet-header {
  position: relative;
}
.sheet-qr {
  position: absolute;
  top: 0;
  right: 0;
  text-align: center;
}
.sheet-qr img {
  display: block;
  width: 160px;
  height: 160px;
}
.sheet-qr span {
  font-size: 11px;
  color: #909399;
}
.sign-photo {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 16px;
  font-size: 14px;
}
.sign-photo-img {
  width: 120px;
  height: 120px;
  object-fit: cover;
  border: 1px solid #dcdfe6;
}
.sheet-meta {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  color: #606266;
  margin-bottom: 14px;
}
.sheet-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.sheet-table th,
.sheet-table td {
  border: 1px solid #303133;
  padding: 10px 8px;
  text-align: left;
  word-break: break-all;
}
.sheet-table th {
  width: 110px;
  background: #fafafa;
  font-weight: 600;
  white-space: nowrap;
}
.sign-row {
  display: flex;
  justify-content: space-between;
  margin-top: 48px;
  font-size: 14px;
}
.sign-item {
  width: 45%;
}

/* 打印：隐藏工具条与阴影，去除页面底色，只留单据 */
@media print {
  .print-page {
    background: #fff;
    padding: 0;
  }
  .print-toolbar {
    display: none;
  }
  .sheet {
    width: auto;
    min-height: auto;
    padding: 0;
    box-shadow: none;
  }
  .sheet-qr img {
    width: 28mm;
    height: 28mm;
  }
  .sheet-qr span {
    font-size: 8px;
  }
  .sign-photo-img {
    width: 30mm;
    height: 30mm;
  }
  @page {
    size: A4;
    margin: 16mm;
  }
}
</style>
