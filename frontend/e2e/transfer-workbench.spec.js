import { test, expect } from '@playwright/test'
import {
  ADMIN,
  apiLogin,
  loginAs,
  seedPendingAuditTransfer,
  uniqueSuffix,
} from './fixtures/seed.js'

test('待办工作台审批通过后卡片离开待我处理组', async ({ page, request }) => {
  const name = `E2E审批资产${uniqueSuffix()}`
  const adminToken = await apiLogin(request, ADMIN.username, ADMIN.password)
  await seedPendingAuditTransfer(request, adminToken, name)

  await loginAs(page, ADMIN.username, ADMIN.password)
  await page.goto('/transfer/workbench')

  const pendingGroup = page.locator('.wb-group').filter({ hasText: '待我处理' })
  const card = pendingGroup.locator('.wb-card').filter({ hasText: name })
  await expect(card).toBeVisible()

  await card.getByRole('button', { name: '审批' }).click()
  // ElMessageBox.confirm：确认按钮「通过」，取消按钮「驳回」
  await page.getByRole('button', { name: '通过', exact: true }).click()

  await expect(page.getByText(/审批通过，已生成调拨单/)).toBeVisible()
  // 审批后状态变为 approved，不再落在超管的「待我处理」口径内
  await expect(card).toHaveCount(0)
})
