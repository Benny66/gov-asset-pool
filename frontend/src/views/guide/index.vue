<!-- 新手引导独立页 /guide（design D10 / role-onboarding spec）。
     三段式：我的任务清单 -> 业务全流程 -> 示例账号表。
     页面只读：所有内容来自 config/guides.js 的静态配置，不发任何接口请求。 -->
<template>
  <PageShell title="新手引导">
    <el-alert
      class="guide-page__alert"
      type="warning"
      title="演示账号，请勿用于生产环境"
      description="下列账号由示例数据种子写入，密码为统一弱口令，仅用于试用与培训。"
      show-icon
      closable
    />

    <!-- 第一块：当前角色的 3 张任务卡（design D6，数据来自 ROLE_TASKS） -->
    <section class="guide-page__tasks" aria-label="角色任务卡">
      <div class="guide-page__tasks-title">当前角色最该做的三件事</div>
      <el-row :gutter="16">
        <el-col v-for="(task, index) in roleTasks" :key="index" :xs="24" :sm="8">
          <el-card class="guide-page__task" shadow="hover">
            <div class="guide-page__task-title">{{ task.title }}</div>
            <p class="guide-page__task-reason">{{ task.reason }}</p>
            <el-button class="guide-page__task-action" type="primary" plain @click="goTask(task.to)">
              {{ task.doText }}
            </el-button>
          </el-card>
        </el-col>
      </el-row>
    </section>

    <!-- 第二块：完整清单（四要素细节，默认折叠；数据仍来自 ROLE_GUIDES） -->
    <el-card class="guide-page__card" shadow="never">
      <template #header>
        <div class="guide-page__card-head">
          <span class="guide-page__card-title">完整清单</span>
          <el-tag type="success" effect="plain">{{ roleGuide.label }}</el-tag>
        </div>
      </template>

      <el-collapse class="guide-page__collapse">
        <el-collapse-item :title="`${roleGuide.label}：${roleGuide.summary}`" name="detail">
          <ol class="guide-page__steps">
            <li v-for="(step, index) in roleGuide.steps" :key="index" class="guide-page__step">
              <div class="guide-page__step-head">
                <span class="guide-page__no">{{ index + 1 }}</span>
                <span class="guide-page__step-page">{{ step.page }}</span>
              </div>
              <div class="guide-page__step-body">
                <div class="guide-page__row">
                  <el-tag size="small" type="success" effect="plain">按钮</el-tag>
                  <span>{{ step.action }}</span>
                </div>
                <div class="guide-page__row">
                  <el-tag size="small" type="warning" effect="plain">填写</el-tag>
                  <span>{{ step.input }}</span>
                </div>
                <div class="guide-page__row">
                  <el-tag size="small" type="danger" effect="plain">看到</el-tag>
                  <span>{{ step.result }}</span>
                </div>
              </div>
            </li>
          </ol>
        </el-collapse-item>
      </el-collapse>

      <el-alert
        v-if="roleKey === 'viewer'"
        class="guide-page__viewer-tip"
        type="info"
        :closable="false"
        show-icon
        title="当前账号是只读角色"
        description="联系管理员在 /system/user 给你分配角色，才能建资产、上架或发起申请。"
      />
    </el-card>

    <!-- 第二块：业务全流程（8 步，与既有状态机一致，不得改写） -->
    <el-card class="guide-page__card" shadow="never">
      <template #header>
        <span class="guide-page__card-title">业务全流程</span>
      </template>
      <el-steps :active="FLOW_STEPS.length" align-center finish-status="success" class="guide-page__flow">
        <el-step v-for="item in FLOW_STEPS" :key="item.title" :title="item.title" :description="item.description" />
      </el-steps>
    </el-card>

    <!-- 第三块：示例账号表（含一键复制，指引里的「复制」按钮即此处的真实按钮） -->
    <el-card class="guide-page__card" shadow="never">
      <template #header>
        <span class="guide-page__card-title">示例账号</span>
      </template>
      <el-table :data="DEMO_ACCOUNTS" border class="guide-page__table">
        <el-table-column prop="username" label="账号" min-width="170" show-overflow-tooltip />
        <el-table-column prop="password" label="密码" width="110" />
        <el-table-column prop="role" label="角色" width="120" />
        <el-table-column prop="org" label="单位" min-width="150" show-overflow-tooltip />
        <el-table-column label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="copyAccount(row)">复制</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </PageShell>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import PageShell from '@/components/PageShell.vue'
import { useRoleKey } from '@/components/GuideBar.vue'
import { DEMO_ACCOUNTS, ROLE_GUIDES, ROLE_TASKS } from '@/config/guides'

// 业务全流程八步：顺序与既有状态机一致（资产入库 -> 标记闲置 -> 上架申请 -> 上架审核 ->
// 共享池申请 -> 调出确认 -> 调剂审批 -> 签收），description 写「谁来做 + 在哪页做」。
const FLOW_STEPS = [
  { title: '资产入库', description: '资产管理员在 /asset/list 点「新增资产」' },
  { title: '标记闲置', description: '资产管理员在 /asset/list 行内点「标记闲置」' },
  { title: '上架申请', description: '资产管理员在 /pools/listings 点「上架资产」' },
  { title: '上架审核', description: '调剂审核员在 /pools/listings 切「待审核」点「通过」' },
  { title: '共享池申请', description: '经办人在 /pools 点「快速申请」' },
  { title: '调出确认', description: '调出方资产管理员在 /transfer/workbench 点「确认调出」' },
  { title: '调剂审批', description: '调剂审核员在 /transfer/workbench 点「审批」' },
  { title: '签收', description: '调入方资产管理员在 /transfer/workbench 点「签收」' },
]

const roleKey = useRoleKey()
const router = useRouter()

// 角色解析结果只可能是五个键之一，兜底到 viewer 只为防配置被误删时页面空白
const roleGuide = computed(() => ROLE_GUIDES[roleKey.value] || ROLE_GUIDES.viewer)

// 任务卡：与引导条同源解析 roleKey（不另写角色判断），每个角色恰好 3 张
const roleTasks = computed(() => ROLE_TASKS[roleKey.value] || [])

function goTask(to) {
  if (to) router.push(to)
}

// 复制「账号 密码」：剪贴板 API 在 http（非 localhost）或无痕模式下可能不可用，
// 失败时给可操作的提示（手动选中），不抛错、不白屏。
async function copyAccount(row) {
  const text = row.username + ' ' + row.password
  try {
    if (!navigator.clipboard || typeof navigator.clipboard.writeText !== 'function') {
      throw new Error('clipboard unavailable')
    }
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch (e) {
    ElMessage.warning('复制失败，请手动选中')
  }
}
</script>

<style scoped>
.guide-page__alert {
  margin-bottom: 16px;
}

.guide-page__card {
  margin-bottom: 16px;
}

.guide-page__card-head {
  display: flex;
  align-items: center;
  gap: 8px;
}

.guide-page__card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-page__tasks {
  margin-bottom: 16px;
}

.guide-page__tasks-title {
  margin-bottom: 10px;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-page__task {
  margin-bottom: 12px;
}

.guide-page__task-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-page__task-reason {
  margin: 6px 0 12px;
  min-height: 44px;
  color: var(--el-text-color-regular, #606266);
}

.guide-page__collapse {
  border-top: none;
}

.guide-page__steps {
  margin: 0;
  padding: 0;
  list-style: none;
}

.guide-page__step {
  padding: 10px 0;
  border-top: 1px dashed var(--el-border-color-lighter, #e4e7ed);
}

.guide-page__step:first-child {
  border-top: none;
  padding-top: 0;
}

.guide-page__step-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 6px;
}

.guide-page__no {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  font-size: 12px;
  color: #fff;
  background: var(--el-color-primary, #409eff);
  border-radius: 50%;
}

.guide-page__step-page {
  font-weight: 600;
  color: var(--el-text-color-primary, #303133);
}

.guide-page__step-body {
  padding-left: 28px;
}

.guide-page__row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 2px 0;
  line-height: 1.7;
  color: var(--el-text-color-regular, #606266);
}

.guide-page__viewer-tip {
  margin-top: 12px;
}

.guide-page__flow {
  margin-top: 4px;
}

.guide-page__table {
  width: 100%;
}
</style>
