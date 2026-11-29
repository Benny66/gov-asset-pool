package router

import (
	"gov-asset-pool/controllers"
	"gov-asset-pool/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置所有路由
func SetupRouter(r *gin.Engine) {
	// 静态文件服务：品牌图片（logo/favicon）放在 backend/static/，通过 /static/<file> 访问
	r.Static("/static", "./static")

	// API路由组
	api := r.Group("/api")

	// ==================== 公开接口（无需鉴权）====================
	api.GET("/system/info", controllers.GetSystemInfo)

	auth := api.Group("/auth")
	{
		auth.POST("/login", controllers.Login)
		auth.POST("/mp-login", controllers.MpLogin)
		auth.POST("/logout", controllers.Logout)
	}

	// ==================== 需要JWT鉴权的接口 ====================
	protected := api.Group("")
	protected.Use(middleware.JWTAuth())
	protected.Use(middleware.OperationLogger())

	// 用户相关（当前用户自身信息，无需权限码，JWT 即可）
	protected.GET("/auth/info", controllers.GetUserInfo)
	protected.PUT("/auth/password", controllers.ChangePassword)

	// ==================== 系统管理（按权限码 RBAC 接线）====================
	// 用户管理
	userGroup := protected.Group("/users")
	{
		userGroup.GET("", middleware.PermissionRequired("users:view"), controllers.GetUserList)
		userGroup.GET("/:id", middleware.PermissionRequired("users:view"), controllers.GetUser)
		userGroup.POST("", middleware.PermissionRequired("users:create"), controllers.CreateUser)
		userGroup.PUT("/:id", middleware.PermissionRequired("users:edit"), controllers.UpdateUser)
		userGroup.DELETE("/:id", middleware.PermissionRequired("users:delete"), controllers.DeleteUser)
		userGroup.PUT("/:id/password", middleware.PermissionRequired("users:edit"), controllers.ResetPassword)
		userGroup.PUT("/:id/status", middleware.PermissionRequired("users:edit"), controllers.ToggleUserStatus)
	}

	// 角色管理
	roleGroup := protected.Group("/roles")
	{
		roleGroup.GET("", middleware.PermissionRequired("roles:view"), controllers.GetRoleList)
		roleGroup.GET("/all", middleware.PermissionRequired("roles:view"), controllers.GetAllRoles)
		roleGroup.GET("/:id", middleware.PermissionRequired("roles:view"), controllers.GetRole)
		roleGroup.POST("", middleware.PermissionRequired("roles:create"), controllers.CreateRole)
		roleGroup.PUT("/:id", middleware.PermissionRequired("roles:edit"), controllers.UpdateRole)
		roleGroup.DELETE("/:id", middleware.PermissionRequired("roles:delete"), controllers.DeleteRole)
	}

	// 权限管理
	permGroup := protected.Group("/permissions")
	{
		permGroup.GET("", middleware.PermissionRequired("permissions:view"), controllers.GetPermissionList)
		permGroup.GET("/all", middleware.PermissionRequired("permissions:view"), controllers.GetAllPermissions)
		permGroup.GET("/:id", middleware.PermissionRequired("permissions:view"), controllers.GetPermission)
		permGroup.POST("", middleware.PermissionRequired("permissions:create"), controllers.CreatePermission)
		permGroup.PUT("/:id", middleware.PermissionRequired("permissions:edit"), controllers.UpdatePermission)
		permGroup.DELETE("/:id", middleware.PermissionRequired("permissions:delete"), controllers.DeletePermission)
		permGroup.GET("/role/:roleID", middleware.PermissionRequired("permissions:view"), controllers.GetRolePermissions)
		permGroup.POST("/role/:roleID/assign", middleware.PermissionRequired("permissions:edit"), controllers.AssignPermissionsToRole)
	}

	// 日志管理
	logGroup := protected.Group("/logs")
	{
		logGroup.GET("/operation", middleware.PermissionRequired("logs:view"), controllers.GetOperationLogList)
		logGroup.GET("/login", middleware.PermissionRequired("logs:view"), controllers.GetLoginLogList)
		// 清空操作日志属于破坏性高危操作，仅超级管理员可执行
		logGroup.DELETE("/operation", middleware.AdminRequired(), controllers.ClearOperationLog)
	}

	// 字典管理
	dictGroup := protected.Group("/dict")
	{
		dictGroup.GET("/types", middleware.PermissionRequired("dict:view"), controllers.GetDictTypeList)
		// 全量导出：静态段 /types/export 需先于 /types/:id 注册，避免被参数路由抢占
		dictGroup.GET("/types/export", middleware.PermissionRequired("dict:view"), controllers.ExportAllDictTypes)
		dictGroup.GET("/types/:id", middleware.PermissionRequired("dict:view"), controllers.GetDictType)
		dictGroup.GET("/types/:id/items/export", middleware.PermissionRequired("dict:view"), controllers.ExportDictItems)
		dictGroup.POST("/types/:id/items/import", middleware.PermissionRequired("dict:create"), controllers.ImportDictItems)
		dictGroup.POST("/types", middleware.PermissionRequired("dict:create"), controllers.CreateDictType)
		dictGroup.PUT("/types/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictType)
		dictGroup.DELETE("/types/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictType)
		dictGroup.GET("/items", middleware.PermissionRequired("dict:view"), controllers.GetDictItemList)
		dictGroup.POST("/items", middleware.PermissionRequired("dict:create"), controllers.CreateDictItem)
		dictGroup.PUT("/items/:id", middleware.PermissionRequired("dict:edit"), controllers.UpdateDictItem)
		dictGroup.DELETE("/items/:id", middleware.PermissionRequired("dict:delete"), controllers.DeleteDictItem)
		// 按 code 取启用项供前端下拉/标签使用：属只读参照数据（状态文案、交付方式、用途等），
		// 四类业务角色都要用；若沿用 dict:view 则只有 admin 能读，其余账号被 403，
		// 前端只能回退硬编码、字典化形同虚设。故此处只要求登录（仍在 protected 组内），
		// 字典的增删改依旧受 dict:create/edit/delete 保护。
		dictGroup.GET("/code/:code", controllers.GetDictItemsByCode)
	}

	// ==================== 单位管理 ====================
	orgGroup := protected.Group("/orgs")
	{
		orgGroup.GET("", middleware.PermissionRequired("orgs:view"), controllers.GetOrgList)
		// 静态段 /all 需先于 /:id 注册，避免被参数路由抢占
		orgGroup.GET("/all", middleware.PermissionRequired("orgs:view"), controllers.GetAllOrgs)
		orgGroup.GET("/:id", middleware.PermissionRequired("orgs:view"), controllers.GetOrg)
		orgGroup.POST("", middleware.PermissionRequired("orgs:create"), controllers.CreateOrg)
		orgGroup.PUT("/:id", middleware.PermissionRequired("orgs:edit"), controllers.UpdateOrg)
		orgGroup.PUT("/:id/status", middleware.PermissionRequired("orgs:edit"), controllers.ToggleOrgStatus)
		orgGroup.DELETE("/:id", middleware.PermissionRequired("orgs:delete"), controllers.DeleteOrg)
	}

	// ==================== 地点与部门（单位下的基础数据）====================
	// 权限口径见 design D4：管理操作复用 orgs:*（不新增权限码）；/all 下拉只要求登录。
	placeGroup := protected.Group("/places")
	{
		// 静态段 /all 必须先于 /:id 注册，否则 "all" 会被当作 id 匹配（同 dict/types 与 assets 的写法）。
		// /all 是资产表单与列表筛选的下拉数据源：内置角色 asset_admin 的权限清单不含 orgs:view，
		// 挂权限码必然 403（六期踩过的坑），故此处只要求登录，仍在 protected 组内（design D4）。
		placeGroup.GET("/locations/all", controllers.GetPlaceOptions)
		placeGroup.GET("/departments/all", controllers.GetPlaceOptions)
		placeGroup.GET("/locations", middleware.PermissionRequired("orgs:view"), controllers.GetPlaceList)
		placeGroup.GET("/departments", middleware.PermissionRequired("orgs:view"), controllers.GetPlaceList)
		placeGroup.POST("/locations", middleware.PermissionRequired("orgs:create"), controllers.CreatePlace)
		placeGroup.POST("/departments", middleware.PermissionRequired("orgs:create"), controllers.CreatePlace)
		placeGroup.PUT("/locations/:id/status", middleware.PermissionRequired("orgs:edit"), controllers.TogglePlaceStatus)
		placeGroup.PUT("/departments/:id/status", middleware.PermissionRequired("orgs:edit"), controllers.TogglePlaceStatus)
		placeGroup.PUT("/locations/:id", middleware.PermissionRequired("orgs:edit"), controllers.UpdatePlace)
		placeGroup.PUT("/departments/:id", middleware.PermissionRequired("orgs:edit"), controllers.UpdatePlace)
		placeGroup.DELETE("/locations/:id", middleware.PermissionRequired("orgs:delete"), controllers.DeletePlace)
		placeGroup.DELETE("/departments/:id", middleware.PermissionRequired("orgs:delete"), controllers.DeletePlace)
	}

	// ==================== 资产档案 ====================
	assetGroup := protected.Group("/assets")
	{
		assetGroup.GET("", middleware.PermissionRequired("assets:view"), controllers.GetAssetList)
		// 静态段必须先于 /:id 注册，否则 import-template / export / category-fields 会被当作 id 匹配
		assetGroup.GET("/import-template", middleware.PermissionRequired("assets:import"), controllers.DownloadAssetImportTemplate)
		assetGroup.GET("/export", middleware.PermissionRequired("assets:export"), controllers.ExportAssets)
		assetGroup.POST("/import", middleware.PermissionRequired("assets:import"), controllers.ImportAssets)
		assetGroup.POST("/import/preview", middleware.PermissionRequired("assets:import"), controllers.PreviewAssetImport)
		assetGroup.GET("/category-fields", middleware.PermissionRequired("assets:view"), controllers.GetAssetCategoryFields)
		// 编码规则：静态段必须注册在 GET /:id 之前，否则会被当作资产 id 命中
		assetGroup.GET("/no-rule", middleware.PermissionRequired("assets:view"), controllers.GetAssetNoRule)
		assetGroup.PUT("/no-rule", middleware.PermissionRequired("assets:rule"), controllers.UpdateAssetNoRule)
		assetGroup.POST("/no-rule/preview", middleware.PermissionRequired("assets:view"), controllers.PreviewAssetNoRule)
		assetGroup.GET("/next-no", middleware.PermissionRequired("assets:view"), controllers.GetNextAssetNo)
		assetGroup.PUT("/batch-status", middleware.PermissionRequired("assets:edit"), controllers.BatchUpdateAssetStatus)
		assetGroup.PUT("/by-token/:token/mark-idle", middleware.PermissionRequired("assets:edit"), controllers.MarkAssetIdleByToken)
		assetGroup.POST("/upload-photo", middleware.PermissionRequired("assets:edit"), controllers.UploadAssetPhoto)
		assetGroup.GET("/:id", middleware.PermissionRequired("assets:view"), controllers.GetAsset)
		assetGroup.POST("", middleware.PermissionRequired("assets:create"), controllers.CreateAsset)
		assetGroup.PUT("/:id", middleware.PermissionRequired("assets:edit"), controllers.UpdateAsset)
		assetGroup.PUT("/:id/status", middleware.PermissionRequired("assets:edit"), controllers.UpdateAssetStatus)
		assetGroup.DELETE("/:id", middleware.PermissionRequired("assets:delete"), controllers.DeleteAsset)
		assetGroup.GET("/:id/qrcode", middleware.PermissionRequired("assets:view"), controllers.GetAssetQRToken)
	}

	// ==================== 简易盘点 ====================
	inventoryGroup := protected.Group("/inventories")
	{
		inventoryGroup.GET("", middleware.PermissionRequired("inventories:view"), controllers.GetInventoryList)
		inventoryGroup.POST("", middleware.PermissionRequired("inventories:create"), controllers.CreateInventory)
		inventoryGroup.GET("/:id", middleware.PermissionRequired("inventories:view"), controllers.GetInventory)
		inventoryGroup.PUT("/:id/items/:itemId", middleware.PermissionRequired("inventories:edit"), controllers.UpdateInventoryItem)
		inventoryGroup.PUT("/:id/finish", middleware.PermissionRequired("inventories:edit"), controllers.FinishInventory)
		inventoryGroup.GET("/:id/export", middleware.PermissionRequired("inventories:view"), controllers.ExportInventory)
	}

	// ==================== 公物仓共享池 ====================
	poolGroup := protected.Group("/pools")
	{
		poolGroup.GET("/recommendations", middleware.PermissionRequired("pools:view"), controllers.GetPoolRecommendations)
		poolGroup.GET("/items", middleware.PermissionRequired("pools:view"), controllers.GetPoolItems)
		poolGroup.GET("/items/:id", middleware.PermissionRequired("pools:view"), controllers.GetPoolItemDetail)
		poolGroup.GET("/listings", middleware.PermissionRequired("pools:view"), controllers.GetPoolListingList)
		poolGroup.POST("/listings", middleware.PermissionRequired("pools:list"), controllers.CreatePoolListing)
		poolGroup.PUT("/listings/:id/audit", middleware.PermissionRequired("pools:audit"), controllers.AuditPoolListing)
		poolGroup.PUT("/listings/:id/off", middleware.PermissionRequired("pools:edit"), controllers.OffPoolListing)
	}

	// ==================== 调剂调拨 ====================
	transferGroup := protected.Group("/transfers")
	{
		transferGroup.GET("", middleware.PermissionRequired("transfers:view"), controllers.GetTransferList)
		transferGroup.POST("", middleware.PermissionRequired("transfers:create"), controllers.CreateTransfer)
		// 静态段必须先于 /:id 注册，否则 workbench 会被当作 id 匹配
		transferGroup.GET("/workbench", middleware.PermissionRequired("transfers:view"), controllers.GetTransferWorkbench)
		transferGroup.POST("/sign-photo", middleware.PermissionRequired("transfers:sign"), controllers.UploadTransferSignPhoto)
		transferGroup.GET("/:id", middleware.PermissionRequired("transfers:view"), controllers.GetTransferDetail)
		transferGroup.PUT("/:id/confirm", middleware.PermissionRequired("transfers:confirm"), controllers.ConfirmTransfer)
		transferGroup.PUT("/:id/audit", middleware.PermissionRequired("transfers:audit"), controllers.AuditTransfer)
		transferGroup.PUT("/:id/sign", middleware.PermissionRequired("transfers:sign"), controllers.SignTransfer)
		transferGroup.PUT("/:id/cancel", middleware.PermissionRequired("transfers:create"), controllers.CancelTransfer)
		transferGroup.GET("/:id/order", middleware.PermissionRequired("transfers:view"), controllers.GetTransferOrder)
	}

	// ==================== 站内消息（仅本人）====================
	noticeGroup := protected.Group("/notices")
	{
		noticeGroup.GET("", middleware.PermissionRequired("notices:view"), controllers.GetNoticeList)
		noticeGroup.GET("/unread-count", middleware.PermissionRequired("notices:view"), controllers.GetNoticeUnreadCount)
		noticeGroup.PUT("/read-all", middleware.PermissionRequired("notices:view"), controllers.MarkAllNoticesRead)
		noticeGroup.PUT("/:id/read", middleware.PermissionRequired("notices:view"), controllers.MarkNoticeRead)
	}

	// ==================== 统计报表 ====================
	reportGroup := protected.Group("/reports")
	{
		reportGroup.GET("/dashboard", middleware.PermissionRequired("reports:view"), controllers.GetReportDashboard)
		reportGroup.GET("/assets/export", middleware.PermissionRequired("reports:view"), controllers.ExportReportAssets)
		reportGroup.GET("/transfers/export", middleware.PermissionRequired("reports:view"), controllers.ExportReportTransfers)
		reportGroup.GET("/idle-assets/export", middleware.PermissionRequired("reports:view"), controllers.ExportReportIdleAssets)
	}

	// 公开资产详情（扫码，免鉴权；不得挂到 protected 组下）
	api.GET("/public/assets/:token", controllers.GetPublicAssetByToken)
	// 公开调拨单摘要（扫码，免鉴权；仅最小披露字段）
	api.GET("/public/transfers/:token", controllers.GetPublicTransferByToken)

	// 【gen:routes】

	// 静态托管前端产物（dist/dist-mobile 存在时启用，SPA 回退）
	setupStaticServing(r)
}
