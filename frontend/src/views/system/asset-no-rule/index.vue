<template>
  <PageShell title="编码规则">
    <div class="rule-page">
      <el-alert
        v-if="!configured"
        type="info"
        :closable="false"
        show-icon
        class="config-tip"
      >
        尚未配置编码规则，资产编号需手动填写
      </el-alert>

      <el-card shadow="never">
        <el-form :model="form" label-width="120px">
          <el-form-item label="编码模板">
            <div class="template-field">
              <el-input
                ref="templateRef"
                v-model="form.template"
                placeholder="如 {ORG}-{CAT}-{YYYYMM}-{SEQ:4}"
                clearable
              />
              <div class="var-row">
                <span class="row-label">插入变量</span>
                <el-button
                  v-for="v in VARIABLES"
                  :key="v.label"
                  size="small"
                  @click="insertVar(v.insert)"
                >
                  {{ v.label }}
                </el-button>
              </div>
              <div class="var-row">
                <span class="row-label">一键模板</span>
                <el-button
                  v-for="q in QUICK_TEMPLATES"
                  :key="q.label"
                  size="small"
                  @click="applyQuickTemplate(q)"
                >
                  {{ q.label }}
                </el-button>
              </div>
              <p class="field-tip">点击变量按钮可在光标处插入；插入 {SEQ:N} 时位宽默认为 4</p>
            </div>
          </el-form-item>

          <el-form-item label="流水范围">
            <el-select v-model="form.seq_scope" class="field-select">
              <el-option label="全库统一（global）" value="global" />
              <el-option label="按单位（org）" value="org" />
              <el-option label="按单位加类别（org_category）" value="org_category" />
            </el-select>
          </el-form-item>

          <el-form-item label="重置周期">
            <el-select v-model="form.reset" class="field-select">
              <el-option label="不重置（never）" value="never" />
              <el-option label="按年（year）" value="year" />
              <el-option label="按月（month）" value="month" />
            </el-select>
          </el-form-item>

          <el-form-item label="起始流水号">
            <el-input-number v-model="form.start" :min="1" :max="99999999" :step="1" class="field-number" />
          </el-form-item>

          <el-form-item label="效果预览">
            <div class="preview-box">
              <template v-if="previewError">
                <p class="preview-unavailable">模板暂不可预览</p>
                <p class="preview-reason">{{ previewError }}</p>
              </template>
              <template v-else>
                <p class="preview-value">{{ previewText || '—' }}</p>
                <p class="field-tip">按当前草稿估算的示例编码，仅作参考；保存资产时才生成正式编号</p>
              </template>
              <el-alert
                v-if="consistencyWarning"
                type="warning"
                :closable="false"
                show-icon
                class="consistency-tip"
              >
                {{ consistencyWarning }}
              </el-alert>
            </div>
          </el-form-item>

          <el-form-item>
            <el-button
              v-permission="'assets:rule'"
              type="primary"
              :loading="saving"
              @click="handleSave"
            >
              保存规则
            </el-button>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </PageShell>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import PageShell from '@/components/PageShell.vue'
import { ElMessage } from 'element-plus'
import {
  getAssetNoRule,
  updateAssetNoRule,
  previewAssetNoRule,
  getDictItemsByCode,
} from '@/api'

// 变量按钮：{SEQ:N} 插入时位宽默认 4（示例位宽，用户可自行改数字）
const VARIABLES = [
  { label: '{ORG}', insert: '{ORG}' },
  { label: '{CAT}', insert: '{CAT}' },
  { label: '{YYYY}', insert: '{YYYY}' },
  { label: '{MM}', insert: '{MM}' },
  { label: '{DD}', insert: '{DD}' },
  { label: '{YYYYMM}', insert: '{YYYYMM}' },
  { label: '{SEQ:N}', insert: '{SEQ:4}' },
]

// 一键模板：填入模板并同步重置周期，保证 reset 与模板自洽
const QUICK_TEMPLATES = [
  { label: '月重置', template: '{ORG}-{CAT}-{YYYYMM}-{SEQ:4}', reset: 'month' },
  { label: '年重置', template: '{ORG}-{CAT}-{YYYY}-{SEQ:4}', reset: 'year' },
  { label: '连续编号', template: '{ORG}-{CAT}-{SEQ:5}', reset: 'never' },
]

const form = reactive({
  template: '',
  seq_scope: 'org_category',
  reset: 'month',
  start: 1,
})

const configured = ref(false)
const saving = ref(false)
const previewText = ref('')
const previewError = ref('')
const previewCategory = ref('')
const templateRef = ref(null)

// reset 与模板不自洽的黄色提示（与后端校验同口径，不阻断输入，保存时才由后端返回 400）
const consistencyWarning = computed(() => {
  const t = form.template || ''
  if (form.reset === 'month' && !t.includes('{MM}') && !t.includes('{YYYYMM}')) {
    return '月重置要求模板包含 {YYYYMM} 或 {MM}，否则编号不会按月重置'
  }
  if (form.reset === 'year' && !t.includes('{YYYY}') && !t.includes('{YYYYMM}')) {
    return '年重置要求模板包含 {YYYY} 或 {YYYYMM}，否则编号不会按年重置'
  }
  return ''
})

function buildParams() {
  return {
    seq_scope: form.seq_scope,
    reset: form.reset,
    start: Number(form.start) || 1,
  }
}

// 在光标处插入变量：取输入框的 selectionStart/selectionEnd，插入后把光标移到插入内容之后
function insertVar(token) {
  const vm = templateRef.value
  const el = vm?.input || vm?.$el?.querySelector?.('input')
  const value = form.template || ''
  const start = el?.selectionStart ?? value.length
  const end = el?.selectionEnd ?? value.length
  form.template = value.slice(0, start) + token + value.slice(end)
  nextTick(() => {
    el?.focus()
    const caret = start + token.length
    el?.setSelectionRange?.(caret, caret)
  })
}

function applyQuickTemplate(quick) {
  form.template = quick.template
  form.reset = quick.reset
}

// 草稿预览：只用 POST /assets/no-rule/preview（纯计算、不写库），
// 绝不用 GET /assets/no-rule——后者只读已保存规则，未保存的草稿不会反映。
let hydrated = false
let previewTimer = null
async function runPreview() {
  try {
    const res = await previewAssetNoRule({
      template: form.template,
      params: buildParams(),
      category_code: previewCategory.value,
    })
    const data = res.data || {}
    previewError.value = data.error || ''
    previewText.value = data.preview || ''
  } catch (e) {
    previewError.value = e?.message || '模板暂不可预览'
    previewText.value = ''
  }
}

function schedulePreview() {
  if (!hydrated) return
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(runPreview, 400)
}

// 模板或参数变化（含变量插入、一键模板）防抖 400ms 刷新草稿预览
watch(
  () => [form.template, form.seq_scope, form.reset, form.start],
  () => schedulePreview()
)

async function loadRule() {
  try {
    const res = await getAssetNoRule()
    const data = res.data || {}
    form.template = data.template || ''
    const p = data.params || {}
    form.seq_scope = p.seq_scope || 'org_category'
    form.reset = p.reset || 'month'
    form.start = p.start || 1
    configured.value = !!data.configured
    previewText.value = data.preview || ''
    previewError.value = ''
  } catch (e) {
    // 读取失败由拦截器提示，保留空表单可继续编辑
  }
}

// 预览需要一个类别码来渲染 {CAT}；取资产类别字典首项，空则留空由后端回退默认类别
async function loadPreviewCategory() {
  try {
    const res = await getDictItemsByCode('asset_category')
    const items = res.data || []
    previewCategory.value = items[0]?.value || ''
  } catch (e) {
    previewCategory.value = ''
  }
}

async function handleSave() {
  if (saving.value) return
  saving.value = true
  try {
    const res = await updateAssetNoRule({ template: form.template, params: buildParams() })
    const data = res.data || {}
    configured.value = !!data.configured
    previewText.value = data.preview || ''
    previewError.value = ''
    ElMessage.success('规则已保存')
  } catch (e) {
    // 展示后端中文 message；表单内容保持不变，便于就地修改后重试
    ElMessage.error(e?.message || '规则保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await loadPreviewCategory()
  await loadRule()
  hydrated = true
})

onBeforeUnmount(() => {
  if (previewTimer) clearTimeout(previewTimer)
})
</script>

<style scoped>
.rule-page {
  max-width: 860px;
}
.config-tip {
  margin-bottom: 16px;
}
.template-field {
  width: 100%;
}
.var-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
}
.row-label {
  font-size: 13px;
  color: #606266;
  margin-right: 4px;
}
.field-tip {
  margin: 8px 0 0;
  font-size: 12px;
  color: #909399;
}
.field-select,
.field-number {
  width: 260px;
}
.preview-box {
  width: 100%;
  padding: 12px 16px;
  background: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
}
.preview-value {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  letter-spacing: 0.5px;
  color: #303133;
  font-family: monospace;
}
.preview-unavailable {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: #e6a23c;
}
.preview-reason {
  margin: 6px 0 0;
  font-size: 13px;
  color: #606266;
}
.consistency-tip {
  margin-top: 12px;
}
</style>
