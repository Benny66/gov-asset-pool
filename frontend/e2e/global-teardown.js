/* global process */
import fs from 'node:fs'

// 库路径由 playwright.config.js 生成（每次运行唯一）并经 E2E_DB_FILE 注入同一个进程；
// 取不到时直接跳过，避免误删别人的数据库文件。
const DB_FILE = process.env.E2E_DB_FILE || ''

// 运行结束删除临时库，连同 SQLite 的 -wal/-shm/-journal 残留文件
export default function globalTeardown() {
  if (!DB_FILE) {
    console.warn('[e2e teardown] 未拿到 E2E_DB_FILE，跳过临时库清理')
    return
  }
  for (const suffix of ['', '-wal', '-shm', '-journal']) {
    const file = `${DB_FILE}${suffix}`
    try {
      fs.unlinkSync(file)
    } catch (err) {
      if (err.code !== 'ENOENT') {
        console.warn(`[e2e teardown] 无法删除临时库 ${file}: ${err.message}`)
      }
    }
  }
}
