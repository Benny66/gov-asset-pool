import { test, expect } from '@playwright/test'
import { ADMIN, loginAs } from './fixtures/seed.js'

test('导出资产台账触发下载且文件名含日期', async ({ page }) => {
  await loginAs(page, ADMIN.username, ADMIN.password)
  await page.goto('/report')
  await expect(page.getByRole('heading', { name: '资产看板' })).toBeVisible()

  const downloadPromise = page.waitForEvent('download')
  await page.getByRole('button', { name: '导出资产台账' }).click()
  const download = await downloadPromise
  expect(download.suggestedFilename()).toMatch(/\d{4}-\d{2}-\d{2}/)
})
