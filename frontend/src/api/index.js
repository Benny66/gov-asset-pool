import request from '@/utils/request'

// ==================== 认证 ====================
// config 可传 { skipGlobalError: true }：错误由调用方自行呈现，豁免全局 toast 与
// 「登录已过期」弹窗，避免登录页同一条消息既弹 toast 又显示在表单内联错误区
export const login = (data, config = {}) => request.post('/auth/login', data, config)
export const logout = () => request.post('/auth/logout')
// config 可传 { skipGlobalError: true }：公开页静默校验登录态时避免弹全局错误
export const getUserInfo = (config = {}) => request.get('/auth/info', config)
export const changePassword = (data) => request.put('/auth/password', data)

// ==================== 用户管理 ====================
export const getUserList = (params) => request.get('/users', { params })
export const getUser = (id) => request.get(`/users/${id}`)
export const createUser = (data) => request.post('/users', data)
export const updateUser = (id, data) => request.put(`/users/${id}`, data)
export const deleteUser = (id) => request.delete(`/users/${id}`)
export const resetPassword = (id, data) => request.put(`/users/${id}/password`, data)
export const toggleUserStatus = (id, data) => request.put(`/users/${id}/status`, data)

// ==================== 角色管理 ====================
export const getRoleList = (params) => request.get('/roles', { params })
export const getAllRoles = () => request.get('/roles/all')
export const getRole = (id) => request.get(`/roles/${id}`)
export const createRole = (data) => request.post('/roles', data)
export const updateRole = (id, data) => request.put(`/roles/${id}`, data)
export const deleteRole = (id) => request.delete(`/roles/${id}`)

// ==================== 权限管理 ====================
export const getPermissionList = (params) => request.get('/permissions', { params })
export const getAllPermissions = () => request.get('/permissions/all')
export const getPermission = (id) => request.get(`/permissions/${id}`)
export const createPermission = (data) => request.post('/permissions', data)
export const updatePermission = (id, data) => request.put(`/permissions/${id}`, data)
export const deletePermission = (id) => request.delete(`/permissions/${id}`)
export const getRolePermissions = (roleID) => request.get(`/permissions/role/${roleID}`)
export const assignPermissionsToRole = (roleID, data) => request.post(`/permissions/role/${roleID}/assign`, data)

// ==================== 字典管理 ====================
export const getDictTypeList = (params) => request.get('/dict/types', { params })
export const getDictType = (id) => request.get(`/dict/types/${id}`)
export const createDictType = (data) => request.post('/dict/types', data)
export const updateDictType = (id, data) => request.put(`/dict/types/${id}`, data)
export const deleteDictType = (id) => request.delete(`/dict/types/${id}`)
export const getDictItemList = (params) => request.get('/dict/items', { params })
export const createDictItem = (data) => request.post('/dict/items', data)
export const updateDictItem = (id, data) => request.put(`/dict/items/${id}`, data)
export const deleteDictItem = (id) => request.delete(`/dict/items/${id}`)
export const getDictItemsByCode = (code) => request.get(`/dict/code/${code}`)
// 单类型导出 / 下载导入模板（响应为 blob 文件）
export const exportDictItems = (id, params) => request.get(`/dict/types/${id}/items/export`, { params, responseType: 'blob' })
// 全量导出（多 sheet，响应为 blob 文件）
export const exportAllDictTypes = (params) => request.get('/dict/types/export', { params, responseType: 'blob' })
// 上传 xlsx 按 value 覆盖合并导入
export const importDictItems = (id, formData) => request.post(`/dict/types/${id}/items/import`, formData)

// ==================== 日志管理 ====================
export const getOperationLogList = (params) => request.get('/logs/operation', { params })
export const getLoginLogList = (params) => request.get('/logs/login', { params })
export const clearOperationLog = () => request.delete('/logs/operation')

// ==================== 系统信息 ====================
export const getSystemInfo = () => request.get('/system/info')

// ==================== 单位管理 ====================
export const getOrgList = (params) => request.get('/orgs', { params })
// 启用单位下拉：返回 { list, regions }，下拉取 data.list，地区筛选取 data.regions
export const getAllOrgs = () => request.get('/orgs/all')
export const getOrg = (id) => request.get(`/orgs/${id}`)
export const createOrg = (data) => request.post('/orgs', data)
export const updateOrg = (id, data) => request.put(`/orgs/${id}`, data)
export const toggleOrgStatus = (id, data) => request.put(`/orgs/${id}/status`, data)
export const deleteOrg = (id) => request.delete(`/orgs/${id}`)

// ==================== 地点与部门（单位下的基础数据）====================
// kind 取 'locations' | 'departments'，直接拼到路径上与后端 7.1 的注册路径一致。
export const getPlaceList = (kind, params) => request.get(`/places/${kind}`, { params })
// 启用项下拉：不挂权限码，仅需登录（内置 asset_admin 无 orgs:view 也能取）
export const getPlaceOptions = (kind, params) => request.get(`/places/${kind}/all`, { params })
export const createPlace = (kind, data) => request.post(`/places/${kind}`, data)
export const updatePlace = (kind, id, data) => request.put(`/places/${kind}/${id}`, data)
export const togglePlaceStatus = (kind, id, data) => request.put(`/places/${kind}/${id}/status`, data)
export const deletePlace = (kind, id) => request.delete(`/places/${kind}/${id}`)

// ==================== 资产管理 ====================
export const getAssetList = (params) => request.get('/assets', { params })
export const getAsset = (id) => request.get(`/assets/${id}`)
export const createAsset = (data) => request.post('/assets', data)
export const updateAsset = (id, data) => request.put(`/assets/${id}`, data)
export const updateAssetStatus = (id, data) => request.put(`/assets/${id}/status`, data)
export const deleteAsset = (id) => request.delete(`/assets/${id}`)
// 一物一码：返回 { qr_token, qr_content }，二维码由前端本地渲染（qrcode）
export const getAssetQRCode = (id) => request.get(`/assets/${id}/qrcode`)
// multipart 上传：字段名 photo，≤5MB
export const uploadAssetPhoto = (formData) => request.post('/assets/upload-photo', formData)
// 下载导入模板（xlsx 二进制）
export const downloadAssetImportTemplate = (params) => request.get('/assets/import-template', { params, responseType: 'blob' })
// multipart 导入：字段名 file
export const importAssets = (formData) => request.post('/assets/import', formData)
// multipart 导入预览：字段名 file，只解析不写库，返回逐行校验结果
export const previewAssetImport = (formData) => request.post('/assets/import/preview', formData)
// 批量状态：{ ids: [], status: 'idle' }，返回 { success_count, skipped }
export const batchUpdateAssetStatus = (data) => request.put('/assets/batch-status', data)
// 分类专属字段模板：?category_code=electronic，缺失时返回空数组
export const getAssetCategoryFields = (params) => request.get('/assets/category-fields', { params })
// 扫码标记闲置：按 qr_token 定位，需登录且有 assets:edit
export const markAssetIdleByToken = (token) => request.put(`/assets/by-token/${token}/mark-idle`)
// 本单位资产台账导出（xlsx 二进制），透传 keyword/status/category_code/org_id 等筛选
export const exportAssets = (params) => request.get('/assets/export', { params, responseType: 'blob' })

// ==================== 资产编码规则 ====================
// 读取已配置规则（含 preview / configured）
export const getAssetNoRule = () => request.get('/assets/no-rule')
// 保存规则，成功返回含新 preview 的规则视图；skipGlobalError 让配置页自行展示后端中文 message，避免双弹
export const updateAssetNoRule = (data) => request.put('/assets/no-rule', data, { skipGlobalError: true })
// 草稿预览：纯计算不写库，失败也返回 code=200 且 data.error 为中文原因。
// skipGlobalError 避免草稿输入过程被全局错误弹窗打断，交给配置页读 error 字段呈现。
export const previewAssetNoRule = (data) => request.post('/assets/no-rule/preview', data, { skipGlobalError: true })
// 下一个可用编号（只读估算、不占号）：规则未配置等失败静默降级，
// 由资产表单仅清空预览、不报错、不阻断填写。
export const getNextAssetNo = (params) => request.get('/assets/next-no', { params, skipGlobalError: true })

// 免登录公开详情（最小披露）。无效 token 返回 code=404 且被拦截器 reject，
// 故带 skipGlobalError 让调用方自行呈现空态，避免公开页弹全局错误 toast。
export const getPublicAsset = (token) => request.get(`/public/assets/${token}`, { skipGlobalError: true })

// ==================== 盘点管理 ====================
export const getInventoryList = (params) => request.get('/inventories', { params })
export const createInventory = (data) => request.post('/inventories', data)
// 返回 { task, items: { list, total, page, page_size } }
export const getInventory = (id, params) => request.get(`/inventories/${id}`, { params })
export const updateInventoryItem = (id, itemId, data) => request.put(`/inventories/${id}/items/${itemId}`, data)
export const finishInventory = (id, data) => request.put(`/inventories/${id}/finish`, data)
// 盘点清单导出（xlsx 二进制）
export const exportInventory = (id) => request.get(`/inventories/${id}/export`, { responseType: 'blob' })

// ==================== 公物仓 ====================
// 空结果可能返回 list: null，调用方需 res.data.list || [] 兜底
export const getPoolItems = (params) => request.get('/pools/items', { params })
// 智能推荐：?limit=6（默认 6，≤12），返回 { list, fallback, recommend_reason }
export const getPoolRecommendations = (params) => request.get('/pools/recommendations', { params })
export const getPoolItemDetail = (id) => request.get(`/pools/items/${id}`)
export const getPoolListingList = (params) => request.get('/pools/listings', { params })
export const createPoolListing = (data) => request.post('/pools/listings', data)
export const auditPoolListing = (id, data) => request.put(`/pools/listings/${id}/audit`, data)
export const offPoolListing = (id, data) => request.put(`/pools/listings/${id}/off`, data)

// ==================== 调剂管理 ====================
export const getTransferList = (params) => request.get('/transfers', { params })
// data 支持 delivery_method（self_pickup/delivery）与 expected_at（配送必填）
export const createTransfer = (data) => request.post('/transfers', data)
export const getTransferDetail = (id) => request.get(`/transfers/${id}`)
export const confirmTransfer = (id, data) => request.put(`/transfers/${id}/confirm`, data)
export const auditTransfer = (id, data) => request.put(`/transfers/${id}/audit`, data)
// data 支持 sign_photo_url（签收照片地址）
export const signTransfer = (id, data) => request.put(`/transfers/${id}/sign`, data)
export const cancelTransfer = (id, data) => request.put(`/transfers/${id}/cancel`, data)
// 调拨单结构化数据（打印页用）
export const getTransferOrder = (id) => request.get(`/transfers/${id}/order`)
// 工作台聚合：?limit=5，返回 { counts, groups }
export const getTransferWorkbench = (params) => request.get('/transfers/workbench', { params })
// multipart 签收照片：字段名 file，≤5MB，返回 { url }
export const uploadTransferSignPhoto = (formData) => request.post('/transfers/sign-photo', formData)
// 免登录调拨单摘要（最小披露）。无效 token 返回 code=404，故 skipGlobalError
// 由调用方自行呈现空态，避免公开页弹全局错误 toast（与 getPublicAsset 一致）。
export const getPublicTransfer = (token) => request.get(`/public/transfers/${token}`, { skipGlobalError: true })

// ==================== 消息中心 ====================
export const getNoticeList = (params) => request.get('/notices', { params })
// 返回 { unread_count }；scope=badge 时按「待处理」口径（todo+sign）统计
export const getNoticeUnreadCount = (params) => request.get('/notices/unread-count', { params })
export const markNoticeRead = (id) => request.put(`/notices/${id}/read`)
export const markAllNoticesRead = () => request.put('/notices/read-all')

// ==================== 统计报表 ====================
export const getReportDashboard = (params) => request.get('/reports/dashboard', { params })
// 三张台账导出（xlsx 二进制），params 透传当前筛选：资产台账支持
// keyword/status/category_code/org_id，调剂台账支持 keyword
export const exportReportAssets = (params) => request.get('/reports/assets/export', { params, responseType: 'blob' })
export const exportReportTransfers = (params) => request.get('/reports/transfers/export', { params, responseType: 'blob' })
export const exportReportIdleAssets = (params) => request.get('/reports/idle-assets/export', { params, responseType: 'blob' })
