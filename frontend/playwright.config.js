/* global process */
import { defineConfig } from '@playwright/test'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const BACKEND_PORT = 18080
const FRONTEND_PORT = 15173
const BACKEND_URL = `http://127.0.0.1:${BACKEND_PORT}`
const FRONTEND_URL = `http://127.0.0.1:${FRONTEND_PORT}`

// 临时 SQLite 库固定在系统临时目录，且每次运行唯一（含进程号 + 时间戳）：
// 绝不写 backend/*.db，也不留在仓库里；E2E_DB_FILE 交给 global-teardown 删同一组文件，
// 避免两次运行串到同一个库导致「上一次的残留数据」影响断言。
const DB_FILE = path.join(os.tmpdir(), `gov-asset-pool-e2e-${process.pid}-${Date.now()}.db`)
process.env.E2E_DB_FILE = DB_FILE
process.env.E2E_API_BASE = `${BACKEND_URL}/api`

export default defineConfig({
  testDir: './e2e',
  globalTeardown: './e2e/global-teardown.js',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  // 共用一个临时库：串行执行，避免各用例造数互相踩踏。
  workers: 1,
  retries: process.env.CI ? 2 : 0,
  reporter: [['list']],
  use: {
    baseURL: FRONTEND_URL,
    headless: true,
    // 失败必留 trace + 截图，产物落 frontend/test-results/
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  webServer: [
    {
      command: 'go run main.go',
      cwd: path.resolve(here, '../backend'),
      url: `${BACKEND_URL}/api/system/info`,
      env: {
        GOV_ASSET_POOL_SERVER_PORT: String(BACKEND_PORT),
        GOV_ASSET_POOL_DB_DSN: DB_FILE,
        GOV_ASSET_POOL_GIN_MODE: 'release',
      },
      // 临时库名每次唯一，复用旧进程会拿到别的库 → 一律自己拉起，不复用
      reuseExistingServer: false,
      timeout: 180_000, // 首次 go 编译可能需要 30s+
      stdout: 'pipe',
      stderr: 'pipe',
    },
    {
      // --host 127.0.0.1：Vite 默认 host=localhost，在 Node 22 下可能只绑到 IPv6 ::1，
      // 而就绪检查与浏览器都走 127.0.0.1，不显式指定会连接不上导致等待超时。
      command: `npm run dev -- --port ${FRONTEND_PORT} --strictPort --host 127.0.0.1`,
      cwd: here,
      url: FRONTEND_URL,
      // vite.config.js 的 /api、/static 代理读 VITE_API_BASE，指向同一次拉起的后端
      env: { VITE_API_BASE: BACKEND_URL },
      reuseExistingServer: false,
      timeout: 120_000,
      stdout: 'pipe',
      stderr: 'pipe',
    },
  ],
})
