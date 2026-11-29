import { test, expect } from '@playwright/test'
import {
  ADMIN,
  apiLogin,
  loginAs,
  seedApplicant,
  seedApprovedListing,
  uniqueSuffix,
} from './fixtures/seed.js'

test('共享池卡片快速申请提交成功', async ({ page, request }) => {
  const suffix = uniqueSuffix()
  const adminToken = await apiLogin(request, ADMIN.username, ADMIN.password)
  const applicant = await seedApplicant(request, adminToken, suffix)
  const name = `E2E共享池资产${suffix}`
  await seedApprovedListing(request, adminToken, { name })

  // 用第二单位经办人登录：卡片资产属于 admin 单位，才会显示「快速申请」
  await loginAs(page, applicant.username, applicant.password)
  await page.goto('/pools')

  const card = page.locator('.asset-card').filter({ hasText: name })
  await expect(card).toBeVisible()
  await card.getByRole('button', { name: '快速申请' }).click()

  const applyDialog = page.locator('.el-dialog').filter({ hasText: '快速申请调剂' })
  await expect(applyDialog).toBeVisible()
  await applyDialog.getByPlaceholder('如 综合科').fill('综合科')
  await applyDialog.getByPlaceholder('如 新入职员工办公使用').fill('E2E 冒烟用途')
  await applyDialog.getByRole('button', { name: '提交申请' }).click()

  // 限定到 toast：引导条里也有「调剂申请已提交，单号 DEMO-TR-…」这句文案，全页文本定位会命中 2 个
  await expect(page.locator('.el-message').filter({ hasText: '调剂申请已提交' })).toBeVisible()
  await expect(applyDialog).toBeHidden()
})
