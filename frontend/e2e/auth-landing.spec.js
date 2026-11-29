import { test, expect } from '@playwright/test'
import { ADMIN, loginAs } from './fixtures/seed.js'

test('登录后落在资产看板，侧边栏分组按新次序排列', async ({ page }) => {
  await loginAs(page, ADMIN.username, ADMIN.password)

  // 落地页：按菜单顺序解析出的第一个可见页
  await expect(page).toHaveURL(/\/report$/)
  await expect(page.getByRole('heading', { name: '资产看板' })).toBeVisible()

  // 不改 Layout.vue，纯 DOM 断言分组标题顺序：统计报表第一、系统管理最后
  const groupTitles = page.locator('.layout-container .aside .el-sub-menu__title')
  await expect(groupTitles.first()).toContainText('统计报表')
  await expect(groupTitles.last()).toContainText('系统管理')
})
