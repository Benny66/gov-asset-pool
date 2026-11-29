import { test, expect } from '@playwright/test'
import { ADMIN, loginAs, uniqueSuffix } from './fixtures/seed.js'

test('新增资产自动生成编号并弹出二维码', async ({ page }) => {
  await loginAs(page, ADMIN.username, ADMIN.password)
  await page.goto('/asset/list')

  const name = `E2E自动编号资产${uniqueSuffix()}`
  // 限定到页头工具栏：空态（GuideEmpty）里也有一个「新增资产」按钮，全页定位会命中 2 个
  await page.locator('.toolbar').getByRole('button', { name: '新增资产' }).click()
  const formDialog = page.locator('.el-dialog').filter({ hasText: '新增资产' })
  await expect(formDialog).toBeVisible()

  // 默认「自动生成」：不手填资产编号，只填名称与类别，编号交给后端生成
  await formDialog
    .locator('.el-form-item')
    .filter({ hasText: '资产名称' })
    .locator('input')
    .fill(name)
  await formDialog
    .locator('.el-form-item')
    .filter({ hasText: '资产类别' })
    .locator('.el-select')
    .click()
  // 「其他」类别没有分类专属字段模板，避免额外必填项干扰
  await page.locator('.el-select-dropdown__item:visible').filter({ hasText: '其他' }).first().click()
  await formDialog.getByRole('button', { name: '确定' }).click()

  // 保存成功提示（保存失败时弹窗不关、二维码不会弹）
  await expect(page.getByText('创建成功', { exact: true })).toBeVisible()

  const qrDialog = page.locator('.el-dialog').filter({ hasText: '资产二维码' })
  await expect(qrDialog).toBeVisible()
  const assetNo = qrDialog.locator('.qr-no')
  await expect(assetNo).not.toBeEmpty()
  // 默认规则 {ORG}-{CAT}-{YYYYMM}-{SEQ:4}，如 SYS-other-202611-0001
  await expect(assetNo).toHaveText(/^[A-Za-z0-9][A-Za-z0-9._/-]{5,63}$/)
})
