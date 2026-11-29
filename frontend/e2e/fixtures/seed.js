/* global process */
import { expect } from '@playwright/test'

// 直连后端 API 造数（不经浏览器，也不读写 SQLite）。端口由 playwright.config.js
// 通过 E2E_API_BASE 注入；单独运行某个 spec 时用固定常量兜底。
const API_BASE = process.env.E2E_API_BASE || 'http://127.0.0.1:18080/api'

export const ADMIN = { username: 'admin', password: 'admin123' }

// 统一调用：业务成功以 code===200 判定（后端 utils.Success / SuccessPage 的形状）。
async function call(request, method, apiPath, { token, data } = {}) {
  const headers = {}
  if (token) headers.Authorization = `Bearer ${token}`
  const response = await request.fetch(`${API_BASE}${apiPath}`, {
    method,
    headers,
    ...(data === undefined ? {} : { data }),
  })
  const body = await response.json()
  if (body.code !== 200) {
    throw new Error(`[seed] ${method} ${apiPath} → code=${body.code} ${body.message || ''}`)
  }
  return body.data
}

// 取 API token（造数用）
export async function apiLogin(request, username, password) {
  const data = await call(request, 'POST', '/auth/login', { data: { username, password } })
  return data.token
}

// UI 登录：走真实登录页，保证 token / userInfo / permissions 全部落到 localStorage。
export async function loginAs(page, username, password) {
  await page.goto('/login')
  await page.getByPlaceholder('用户名').fill(username)
  await page.getByPlaceholder('密码').fill(password)
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await expect(page).not.toHaveURL(/\/login$/, { timeout: 15_000 })
}

// 唯一后缀：各用例各自造数，即使 workers:1 也能单独运行、互不踩踏。
export function uniqueSuffix() {
  return `${Date.now()}${String(Math.floor(Math.random() * 1000)).padStart(3, '0')}`
}

// 第二单位 + 经办人（applicant 角色含 pools:view / transfers:create），
// 满足「不能申请本单位资产」的既有业务规则。
export async function seedApplicant(request, adminToken, suffix) {
  const org = await call(request, 'POST', '/orgs', {
    token: adminToken,
    data: {
      name: `E2E调入单位${suffix}`,
      code: `E2E${suffix}`,
      type: 'unit',
      region: '测试区域',
    },
  })
  const rolesData = await call(request, 'GET', '/roles/all', { token: adminToken })
  const roles = Array.isArray(rolesData) ? rolesData : rolesData?.list || []
  const applicantRole = roles.find((role) => role.code === 'applicant')
  if (!applicantRole) throw new Error('[seed] 未找到 applicant 角色')
  const username = `e2e_apply_${suffix}`
  const password = 'e2e123456'
  await call(request, 'POST', '/users', {
    token: adminToken,
    data: {
      username,
      password,
      real_name: `E2E经办人${suffix}`,
      org_id: org.id,
      role_ids: [applicantRole.id],
      status: 1,
    },
  })
  return { org, username, password }
}

// 造一条本单位闲置资产 → 上架 → 审核通过，返回共享池卡片所需的 asset / listing。
// asset_no 留空走后端自动生成，顺便验证编码规则链路可用。
export async function seedApprovedListing(request, adminToken, { name, categoryCode = 'office_equipment' }) {
  const asset = await call(request, 'POST', '/assets', {
    token: adminToken,
    data: { name, category_code: categoryCode, asset_no: '' },
  })
  await call(request, 'PUT', `/assets/${asset.id}/status`, {
    token: adminToken,
    data: { status: 'idle' },
  })
  const listing = await call(request, 'POST', '/pools/listings', {
    token: adminToken,
    data: { asset_id: asset.id, condition: 'good', description: `E2E 造数 ${name}` },
  })
  await call(request, 'PUT', `/pools/listings/${listing.id}/audit`, {
    token: adminToken,
    data: { action: 'approve', remark: '' },
  })
  return { asset, listing }
}

// 造一条待审核（pending_audit）调剂单：第二单位经办人申请 → 超管确认调出。
export async function seedPendingAuditTransfer(request, adminToken, name) {
  const applicant = await seedApplicant(request, adminToken, uniqueSuffix())
  const { asset, listing } = await seedApprovedListing(request, adminToken, { name })
  const applicantToken = await apiLogin(request, applicant.username, applicant.password)
  const transfer = await call(request, 'POST', '/transfers', {
    token: applicantToken,
    data: {
      listing_id: listing.id,
      purpose: `E2E 审批用例 ${name}`,
      receive_dept: '综合科',
      delivery_method: 'self_pickup',
    },
  })
  // 超管放行确认，进入 pending_audit，admin 工作台「待我处理」组即可见
  await call(request, 'PUT', `/transfers/${transfer.id}/confirm`, {
    token: adminToken,
    data: { action: 'confirm', remark: '' },
  })
  return { applicant, asset, listing, transfer }
}
