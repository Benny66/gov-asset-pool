// 引导层级呈现回归用例（design D12，ui-e2e spec 的第 6 条）。
//
// 性质与前 5 条业务关键路径不同：本文件是**单一 UI 组件的呈现约束回归**——
// 只断言引导条的层级文案、字数、禁用元素、单步聚焦与进度、可点跳转、完成态；
// MUST NOT 推进业务状态、MUST NOT 用 request 造数、MUST NOT 断言后端数据。
//
// 三个用例：
//   1. 纯函数断言（不传 page fixture，不开浏览器，毫秒级）：8 页与 15 张任务卡的字数/禁用元素；
//   2. DOM 断言：四层结构、无路径/无箭头/无标签、单步聚焦与「查看全部」；
//   3. 跳转与完成态：跨页主按钮、完成记录持久化、预置完成记录后的完成态与「角色 + 页面」隔离。
//
// 注意：完成记录与收起记忆的键一律用模板字符串拼接（`` `guide:done:${role}:${route}:${i}` ``），
// 源码不得出现被引号包裹的双词冒号字面量——后端 guard 的前端 RBAC 护栏会把它当权限码校验。
import { test, expect } from '@playwright/test'
import { ADMIN, loginAs } from './fixtures/seed.js'
import { PAGE_GUIDES, ROLE_TASKS } from '../src/config/guides.js'
import {
  LIMITS,
  charCount,
  checkGuideBudget,
  checkGuideHygiene,
  focusedChars,
} from '../src/utils/guide-budget.js'

const BAR = 'section[aria-label="页面引导"]'

test('引导文案的字数与禁用元素断言（纯函数，无需浏览器）', async () => {
  // 断言模块自己必须能过：这两条是「文案没超字数、没混入路径/箭头/标签词」的总闸
  expect(checkGuideBudget(PAGE_GUIDES, ROLE_TASKS)).toEqual([])
  expect(checkGuideHygiene(PAGE_GUIDES, ROLE_TASKS)).toEqual([])

  const routes = Object.keys(PAGE_GUIDES)
  expect(routes).toHaveLength(8)

  for (const route of routes) {
    const guide = PAGE_GUIDES[route]

    // L1 句式：以「下一步：」开头且整句 ≤14 字
    expect(guide.title.startsWith('下一步：'), `${route} 的 L1 必须以「下一步：」开头`).toBe(true)
    expect(charCount(guide.title), `${route} 的 L1 字数`).toBeLessThanOrEqual(LIMITS.title)

    // L2 一句原因 ≤24 字
    expect(charCount(guide.reason), `${route} 的 L2 字数`).toBeLessThanOrEqual(LIMITS.reason)

    // 每页 ≥2 步，且每步 L3 ≤18 字、L4 主按钮 ≤10 字
    expect(guide.steps.length, `${route} 的步骤数`).toBeGreaterThanOrEqual(2)
    for (const [index, step] of guide.steps.entries()) {
      expect(charCount(step.title), `${route} 第 ${index} 步 L3 字数`).toBeLessThanOrEqual(LIMITS.step)
      expect(charCount(step.doText), `${route} 第 ${index} 步 L4 字数`).toBeLessThanOrEqual(LIMITS.action)
      expect(step.to === '' || step.to.startsWith('/'), `${route} 第 ${index} 步 to 取值`).toBe(true)
      // 四要素数据仍在（只是不在引导条里以标签呈现）
      for (const field of ['page', 'action', 'input', 'result']) {
        expect(String(step[field] || '').trim(), `${route} 第 ${index} 步缺 ${field}`).not.toBe('')
      }
    }

    // 单步聚焦态合计字数：L1 + L2 + 首步 L3 + 首步主按钮 + 进度文本
    expect(focusedChars(guide), `${route} 的聚焦态合计字数`).toBeLessThanOrEqual(LIMITS.focused)
  }

  // 跨页步骤至少 3 条（资产档案 → 上架管理、上架管理 → 资产档案、站内消息 → 待办工作台）
  const crossPageSteps = routes.flatMap((route) => PAGE_GUIDES[route].steps).filter((step) => step.to)
  expect(crossPageSteps.length).toBeGreaterThanOrEqual(3)

  // 任务卡：5 个角色 × 恰好 3 张，title ≤14 / reason ≤24 / doText ≤10
  const roleKeys = Object.keys(ROLE_TASKS)
  expect(roleKeys).toHaveLength(5)
  for (const roleKey of roleKeys) {
    const tasks = ROLE_TASKS[roleKey]
    expect(tasks, `${roleKey} 的任务卡数量`).toHaveLength(3)
    for (const [index, task] of tasks.entries()) {
      expect(charCount(task.title), `${roleKey} 第 ${index} 张卡标题`).toBeLessThanOrEqual(LIMITS.title)
      expect(charCount(task.reason), `${roleKey} 第 ${index} 张卡原因`).toBeLessThanOrEqual(LIMITS.reason)
      expect(charCount(task.doText), `${roleKey} 第 ${index} 张卡按钮`).toBeLessThanOrEqual(LIMITS.action)
      expect(task.to.startsWith('/'), `${roleKey} 第 ${index} 张卡路由`).toBe(true)
    }
  }
})

test('引导条四层结构与单步聚焦（无路径、无标签、无箭头）', async ({ page }) => {
  await loginAs(page, ADMIN.username, ADMIN.password)
  await page.goto('/asset/list')

  const bar = page.locator(BAR)
  await expect(bar).toBeVisible()

  // 禁用元素：不出现路径文本、箭头字符、四要素标签
  const text = await bar.textContent()
  expect(text).not.toContain('/asset')
  expect(text).not.toContain('/pools')
  expect(text).not.toContain('/transfer')
  expect(text).not.toContain('→')
  expect(await bar.locator('.el-tag').count()).toBe(0)

  // 四层：L1 标题 + L2 原因 + 当前一步 L3 + L4 主按钮
  await expect(bar.locator('.guide-bar__title')).toHaveText('下一步：登记一条闲置资产')
  await expect(bar.locator('.guide-bar__reason')).toHaveText('先有闲置资产，才能上架让别人申请')

  // 单步聚焦：只渲染 1 条步骤文案 + 进度 1/4，且不渲染第 2～4 步
  await expect(bar.locator('.guide-bar__focus .guide-bar__text')).toHaveCount(1)
  await expect(bar.locator('.guide-bar__progress')).toHaveText('1/4')
  await expect(bar).not.toContainText('选一行点【标记闲置】')
  await expect(bar.locator('.guide-bar__primary')).toHaveText('标记已完成')

  // 查看全部：4 条步骤，仍是精简形态（序号 + 一句话），无标签/无路径/无箭头
  await bar.locator('.guide-bar__show-all').click()
  await expect(bar.locator('.guide-bar__steps .guide-bar__text')).toHaveCount(4)
  const expandedText = await bar.textContent()
  expect(expandedText).not.toContain('/asset')
  expect(expandedText).not.toContain('→')
  expect(await bar.locator('.el-tag').count()).toBe(0)
  // 展开态仍有「收起」入口，并可折回单步聚焦
  await expect(bar.locator('.guide-bar__collapse')).toHaveText('收起')
  await bar.locator('.guide-bar__focus-one').click()
  await expect(bar.locator('.guide-bar__focus .guide-bar__text')).toHaveCount(1)
})

test('引导条跨页跳转、完成记录持久化与完成态', async ({ page }) => {
  await loginAs(page, ADMIN.username, ADMIN.password)
  await page.goto('/asset/list')

  const bar = page.locator(BAR)
  await expect(bar.locator('.guide-bar__progress')).toHaveText('1/4')

  // 第 1 步标记完成 → 当前步前移到第 2 步、进度 2/4
  await bar.locator('.guide-bar__primary').click()
  await expect(bar.locator('.guide-bar__progress')).toHaveText('2/4')
  await expect(bar.locator('.guide-bar__focus .guide-bar__text')).toHaveText('选一行点【标记闲置】')

  // 刷新后完成记录仍在。先「收起」再「查看引导」把「手动展开」写进记忆（键值 '0'），
  // 使刷新后的形态确定，不受列表加载瞬间空状态（D7 已知取舍）影响。
  await bar.locator('.guide-bar__collapse').click()
  await bar.locator('.guide-bar__expand').click()
  await page.reload()

  const doneKeys = await page.evaluate(() => {
    const prefix = `guide:done:admin:AssetList:`
    const keys = []
    for (let i = 0; i < localStorage.length; i += 1) {
      const key = localStorage.key(i)
      if (typeof key === 'string' && key.startsWith(prefix)) keys.push(key)
    }
    return keys
  })
  expect(doneKeys, '刷新后完成记录必须仍在 localStorage').toHaveLength(1)

  const reloaded = page.locator(BAR)
  await expect(reloaded.locator('.guide-bar__progress')).toHaveText('2/4')
  await expect(reloaded.locator('.guide-bar__focus .guide-bar__text')).toHaveText('选一行点【标记闲置】')

  // 第 2、3 步也标记完成 → 第 4 步是跨页步：主按钮文案为菜单名 + 图标（不含箭头字符）
  await reloaded.locator('.guide-bar__primary').click()
  await reloaded.locator('.guide-bar__primary').click()
  await expect(reloaded.locator('.guide-bar__progress')).toHaveText('4/4')
  const primary = reloaded.locator('.guide-bar__primary')
  await expect(primary).toHaveText('去上架管理')
  expect(await primary.textContent()).not.toContain('→')

  // 点击跨页主按钮 → 落到上架管理
  await primary.click()
  await expect(page).toHaveURL(/\/pools\/listings$/)
  await expect(page.getByRole('heading', { name: '上架管理' })).toBeVisible()

  // 预置 4 条完成记录（每个页面加载前写入）→ 引导条只剩完成提示一行
  await page.addInitScript(() => {
    try {
      const role = 'admin'
      const route = 'AssetList'
      localStorage.removeItem(`guide:collapsed:${role}:${route}`)
      for (let i = 0; i < 4; i += 1) {
        localStorage.setItem(`guide:done:${role}:${route}:${i}`, '1')
      }
    } catch (e) {
      // 存储不可用：用例会在断言处直接失败，无需额外处理
    }
  })
  await page.goto('/asset/list')
  const finishedBar = page.locator(BAR)
  await expect(finishedBar.locator('.guide-bar__finished-text')).toHaveText('本页引导已完成')
  await expect(finishedBar.locator('.guide-bar__focus')).toHaveCount(0)
  await expect(finishedBar.locator('.guide-bar__steps')).toHaveCount(0)
  await expect(finishedBar.locator('.guide-bar__progress')).toHaveCount(0)

  // 完成记录按「角色 + 页面」隔离：把页面名换成别的路由后，资产档案不得进入完成态
  await page.addInitScript(() => {
    try {
      const role = 'admin'
      const route = 'AssetList'
      const otherRoute = 'NoticeCenter'
      for (let i = localStorage.length - 1; i >= 0; i -= 1) {
        const key = localStorage.key(i)
        if (typeof key === 'string' && key.startsWith(`guide:`)) localStorage.removeItem(key)
      }
      for (let i = 0; i < 4; i += 1) {
        localStorage.setItem(`guide:done:${role}:${otherRoute}:${i}`, '1')
      }
      // 显式展开，避免「本角色已有完成记录」把引导条按老用户默认收起，从而拿不到步骤
      localStorage.setItem(`guide:collapsed:${role}:${route}`, '0')
    } catch (e) {
      // 同上：存储不可用时由断言暴露
    }
  })
  await page.goto('/asset/list')
  const isolatedBar = page.locator(BAR)
  await expect(isolatedBar.locator('.guide-bar__focus .guide-bar__text')).toHaveCount(1)
  await expect(isolatedBar.locator('.guide-bar__progress')).toHaveText('1/4')
  await expect(isolatedBar.locator('.guide-bar__finished-text')).toHaveCount(0)
})
