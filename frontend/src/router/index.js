import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/layout/Layout.vue'
import { useAppStore } from '@/stores/app'

// 读取本地登录态并决定默认落地页（design D4）：
// permissions 从 localStorage 读（守卫与 redirect 都早于 store 初始化）；
// JSON 损坏/缺失一律按空数组处理，走 /403 兜底，不抛错、不白屏。
function readStorageJSON(key, fallback) {
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return fallback
    const parsed = JSON.parse(raw)
    return parsed ?? fallback
  } catch (e) {
    return fallback
  }
}

// 按菜单声明顺序解析落地页（design D4 / menu-navigation spec）：
// 按根路由 children 的数组次序先序遍历两级分组的叶子，返回第一个
// 「meta.permission 为空 或 localStorage.permissions 含该码」的叶子完整路径；
// 全部不通过返回 /403。落地页与侧边栏 menus 读同一个 routes 数组，菜单调序后自动跟随。
// MUST NOT 读取 is_admin / 角色名 / 用户名，也不对 /report 做任何特判或降级链。
function resolveLanding() {
  const permissions = readStorageJSON('permissions', [])
  const codes = Array.isArray(permissions) ? permissions : []
  const root = routes.find((r) => r.path === '/')
  const groups = (root && root.children) || []
  for (const group of groups) {
    const leaves = Array.isArray(group.children) ? group.children : []
    for (const leaf of leaves) {
      const required = leaf.meta && leaf.meta.permission
      if (!required || codes.includes(required)) {
        return '/' + [group.path, (leaf.path || '').replace(/^\//, '')]
          .filter(Boolean)
          .join('/')
      }
    }
  }
  return '/403'
}

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录' },
  },
  {
    path: '/',
    component: Layout,
    redirect: () => resolveLanding(),
    children: [
      {
        // 统计报表分组：资产看板为 path: '' 首叶子，分组可达 /report
        path: 'report',
        meta: { title: '统计报表', icon: 'DataAnalysis' },
        children: [
          {
            path: '',
            name: 'ReportDashboard',
            component: () => import('@/views/report/dashboard/index.vue'),
            meta: { title: '资产看板', icon: 'PieChart', permission: 'reports:view' },
          },
        ],
      },
      {
        // 资产管理分组：设计给定 /asset/list、/asset/inventory，无 path: '' 首叶子，
        // 故用 redirect 兜底直达 /asset 的访问（满足 menu-grouping「分组可达」）。
        path: 'asset',
        meta: { title: '资产管理', icon: 'Box' },
        redirect: '/asset/list',
        children: [
          {
            path: 'list',
            name: 'AssetList',
            component: () => import('@/views/asset/list/index.vue'),
            meta: { title: '资产档案', icon: 'Files', permission: 'assets:view' },
          },
          {
            path: 'inventory',
            name: 'AssetInventory',
            component: () => import('@/views/asset/inventory/index.vue'),
            meta: { title: '资产盘点', icon: 'Checked', permission: 'inventories:view' },
          },
        ],
      },
      {
        path: 'pools',
        meta: { title: '公物仓', icon: 'Shop' },
        children: [
          {
            path: '',
            name: 'PoolBrowse',
            component: () => import('@/views/pool/browse/index.vue'),
            meta: { title: '共享池', icon: 'Search', permission: 'pools:view' },
          },
          {
            path: 'listings',
            name: 'PoolListing',
            component: () => import('@/views/pool/listing/index.vue'),
            meta: { title: '上架管理', icon: 'Sell', permission: 'pools:view' },
          },
        ],
      },
      {
        // 调剂管理分组：待办工作台提到首位；path: '' 仍留在「调剂单」叶子上。
        // menu-group.js 只要求组内「存在」空 path 叶子（不要求首个），故 /transfer 仍落调剂单。
        path: 'transfer',
        meta: { title: '调剂管理', icon: 'Switch' },
        children: [
          {
            path: 'workbench',
            name: 'TransferWorkbench',
            component: () => import('@/views/transfer/workbench/index.vue'),
            meta: { title: '待办工作台', icon: 'Odometer', permission: 'transfers:view' },
          },
          {
            path: '',
            name: 'TransferList',
            component: () => import('@/views/transfer/index.vue'),
            meta: { title: '调剂单', icon: 'Tickets', permission: 'transfers:view' },
          },
        ],
      },
      {
        path: 'notice',
        meta: { title: '消息中心', icon: 'Bell' },
        children: [
          {
            path: '',
            name: 'NoticeCenter',
            component: () => import('@/views/notice/index.vue'),
            meta: { title: '站内消息', icon: 'Message', permission: 'notices:view' },
          },
        ],
      },
      {
        // 新手入门分组（role-onboarding / menu-and-dict）：单叶子 path: '' 与公物仓、消息中心同构。
        // 位置固定在「消息中心」之后、「系统管理」之前：放最前会让无 reports:view 的角色
        // 落地页变成 /guide（扰动 resolveLanding），放最后会破坏「系统管理必须末位」的既有口径。
        // 复用 notices:view（5 个角色全部持有）表达「所有登录用户可见」，不新增权限码。
        path: 'guide',
        meta: { title: '新手入门', icon: 'Compass' },
        children: [
          {
            path: '',
            name: 'GuideHome',
            component: () => import('@/views/guide/index.vue'),
            meta: { title: '新手引导', icon: 'Reading', permission: 'notices:view' },
          },
        ],
      },
      {
        // 系统管理分组：纯容器，无 component/name，仅承载子路由（见 menu-grouping D1/D2）。
        // 系统管理下没有「首页」叶子（path: ''），故用 redirect 兜底直达 /system 的访问
        // 不被 404——满足 menu-grouping ESLint 规则「分组可达」要求。
        path: 'system',
        meta: { title: '系统管理', icon: 'Setting' },
        redirect: '/system/user',
        children: [
          {
            path: 'user',
            name: 'SystemUser',
            component: () => import('@/views/system/user/index.vue'),
            meta: { title: '用户管理', icon: 'User', permission: 'users:view' },
          },
          {
            path: 'role',
            name: 'SystemRole',
            component: () => import('@/views/system/role/index.vue'),
            meta: { title: '角色管理', icon: 'UserFilled', permission: 'roles:view' },
          },
          {
            path: 'org',
            name: 'SystemOrg',
            component: () => import('@/views/system/org/index.vue'),
            meta: { title: '单位管理', icon: 'OfficeBuilding', permission: 'orgs:view' },
          },
          {
            path: 'permission',
            name: 'SystemPermission',
            component: () => import('@/views/system/permission/index.vue'),
            meta: { title: '权限管理', icon: 'Key', permission: 'permissions:view' },
          },
          {
            path: 'dict',
            name: 'SystemDict',
            component: () => import('@/views/system/dict/index.vue'),
            meta: { title: '字典管理', icon: 'Collection', permission: 'dict:view' },
          },
          {
            path: 'place',
            name: 'SystemPlace',
            component: () => import('@/views/system/place/index.vue'),
            meta: { title: '地点与部门', icon: 'Location', permission: 'orgs:view' },
          },
          {
            path: 'asset-no-rule',
            name: 'SystemAssetNoRule',
            component: () => import('@/views/system/asset-no-rule/index.vue'),
            meta: { title: '编码规则', icon: 'Postcard', permission: 'assets:rule' },
          },
          {
            path: 'log',
            name: 'SystemLog',
            component: () => import('@/views/system/log/index.vue'),
            meta: { title: '操作日志', icon: 'Document', permission: 'logs:view' },
          },
        ],
      },
      // 【gen:route】
    ],
  },
  {
    // 免登录公开详情页：Layout 外，手机扫码直接打开（design D6）
    path: '/public/asset/:token',
    name: 'PublicAsset',
    component: () => import('@/views/public/AssetPublic.vue'),
    meta: { title: '资产信息' },
  },
  {
    // 免登录调拨单摘要：最小披露，扫码或点链接直接打开（design D12）
    path: '/public/transfer/:token',
    name: 'PublicTransfer',
    component: () => import('@/views/public/TransferPublic.vue'),
    meta: { title: '调拨单摘要' },
  },
  {
    // 调拨单打印页：Layout 外，浏览器打印/另存 PDF，零依赖（design D8）
    path: '/print/transfer/:id',
    name: 'PrintTransfer',
    component: () => import('@/views/transfer/order/Print.vue'),
    meta: { title: '调拨单打印' },
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/ErrorPage.vue'),
    meta: { title: '无权限', code: 403 },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/ErrorPage.vue'),
    meta: { title: '页面不存在', code: 404 },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 系统名称优先取后端配置，路由守卫早于 store 初始化时用安全兜底
  const appStore = useAppStore()
  const systemName = appStore.systemName || '管理系统'
  document.title = (to.meta.title ? to.meta.title + ' - ' : '') + systemName
  const token = localStorage.getItem('token')

  // 白名单：登录页与错误页无条件放行。必须放在权限判断之前，
  // 否则 /403 页面本身会因「无权限」再次被重定向到 /403，形成死循环（见 design D5）。
  // 免登录页（/public/ 公开详情、/print/ 打印页）同样无条件放行——它们是持有链接即可访问的
  // 对外页面，不能要求登录态。
  if (to.path === '/login' || to.path === '/403' || to.path.startsWith('/public/') || to.path.startsWith('/print/')) {
    if (to.path === '/login' && token) {
      next('/')
    } else {
      next()
    }
    return
  }

  // 未登录访问受保护路由 → 登录页
  if (!token) {
    next('/login')
    return
  }

  // 已登录访问声明了权限码的路由 → 无权限则进 403
  const required = to.meta && to.meta.permission
  if (required && !appStore.hasPermission(required)) {
    next('/403')
    return
  }

  next()
})

export default router
