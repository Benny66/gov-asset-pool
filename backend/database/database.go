package database

import (
	"errors"
	"fmt"
	"gov-asset-pool/config"
	"gov-asset-pool/internal/noticecat"
	"gov-asset-pool/models"
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// 资产编码规则默认值的单一真相：services 依赖 database，故常量放这里避免循环引用。
// ensureAssetNoRuleSeed 只在「一条规则都没有」时写入，管理员改过的模板重启不会被覆盖。
const (
	AssetNoRuleDictCode        = "asset_no_rule"
	AssetNoRuleDefaultTemplate = "{ORG}-{CAT}-{YYYYMM}-{SEQ:4}"
	AssetNoRuleDefaultRemark   = `{"seq_scope":"org_category","reset":"month","start":1}`
)

// Init 初始化数据库连接并自动迁移建表
func Init() {
	var err error

	dbType := config.GlobalConfig.Database.Type

	switch dbType {
	case "mysql":
		dsn := config.GlobalConfig.Database.MySQL.DSN()
		log.Printf("连接 MySQL 数据库: %s@%s/%s", config.GlobalConfig.Database.MySQL.Username,
			config.GlobalConfig.Database.MySQL.Host, config.GlobalConfig.Database.MySQL.Database)
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("MySQL 连接失败: %v\n请检查 config.yaml 中的 mysql 配置", err)
		}
		log.Println("MySQL 数据库连接成功")

	default: // sqlite
		dsn := config.GlobalConfig.Database.SQLite.DSN
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("无法创建数据库目录 %s: %v", dir, err)
		}

		DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err != nil {
			log.Fatalf("SQLite 连接失败: %v", err)
		}

		// 启用WAL模式提升SQLite并发性能
		if err := DB.Exec("PRAGMA journal_mode=WAL;").Error; err != nil {
			log.Printf("警告: 无法启用WAL模式（目录可能只读），使用默认journal模式: %v", err)
		}
		DB.Exec("PRAGMA foreign_keys=ON;")
		log.Println("SQLite 数据库连接成功")
	}

	// 临时关闭外键约束（仅 SQLite 需要），避免 AutoMigrate 重建表时外键校验失败
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=OFF;")
	}

	// 自动迁移建表（系统管理五件套相关表）
	err = DB.AutoMigrate(
		// 【gen:migrate】
		&models.User{},
		&models.Role{},
		&models.UserRole{},
		&models.Permission{},
		&models.RolePermission{},
		&models.DictType{},
		&models.DictItem{},
		&models.OperationLog{},
		&models.LoginLog{},
		&models.Org{},
		&models.StorageLocation{},
		&models.Department{},
		&models.Asset{},
		&models.PoolListing{},
		&models.Transfer{},
		&models.TransferFlow{},
		&models.Notice{},
		&models.InventoryTask{},
		&models.InventoryItem{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 迁移完成后重新开启外键约束（仅 SQLite）
	if dbType == "sqlite" {
		DB.Exec("PRAGMA foreign_keys=ON;")
	}

	log.Printf("数据库初始化成功，所有表已自动创建（类型: %s）", dbType)

	// 初始化基础数据
	initBaseData()

	// 回填资产的地点/部门引用（design D3）：建表与基础数据就绪后跑一次；
	// 示例数据在 Init 之后才写入，故 main.go 在 demoseed.Seed() 后再调用一次（函数幂等）。
	BackfillAssetPlaceRefs()
}

// initBaseData 初始化基础数据（管理员账号、默认角色、权限、字典）
func initBaseData() {
	// 创建默认角色
	var roleCount int64
	DB.Model(&models.Role{}).Count(&roleCount)
	if roleCount == 0 {
		roles := []models.Role{
			{Name: "超级管理员", Code: "admin", Description: "系统超级管理员，拥有所有权限", Status: 1},
			{Name: "普通用户", Code: "user", Description: "普通用户，只读权限", Status: 1},
		}
		DB.Create(&roles)
	}

	// 默认单位：users.org_id 对 orgs 有外键约束，初始管理员必须归属一个真实单位，
	// 否则 org_id=0 会触发外键失败导致管理员账号无法创建（表现为空库无法登录）。
	var defaultOrg models.Org
	if err := DB.Where("code = ?", "SYS").First(&defaultOrg).Error; err != nil {
		defaultOrg = models.Org{
			Name:   "系统管理单位",
			Code:   "SYS",
			Type:   "unit",
			Status: 1,
			Remark: "初始化默认单位，供系统管理员归属",
		}
		if err := DB.Create(&defaultOrg).Error; err != nil {
			log.Printf("初始化默认单位失败: %v", err)
		}
	}

	// 创建默认管理员用户
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		adminUser := models.User{
			Username: "admin",
			Password: string(hash),
			RealName: "系统管理员",
			Email:    "admin@company.com",
			Phone:    "13800138000",
			Status:   1,
			IsAdmin:  true,
			OrgID:    defaultOrg.ID,
		}
		if err := DB.Create(&adminUser).Error; err != nil {
			log.Printf("初始化管理员账号失败: %v", err)
		}

		// 绑定管理员角色
		var adminRole models.Role
		DB.Where("code = ?", "admin").First(&adminRole)
		if adminRole.ID > 0 {
			DB.Create(&models.UserRole{UserID: adminUser.ID, RoleID: adminRole.ID})
		}
	}

	// 创建默认权限（系统管理相关 + 各业务模块）
	// 下方权限声明块内的锚点是 make gen 注入新模块权限码的位置，同时也是 guard
	// 「权限码必须注册进 initBaseData」的提取范围起点，不要删除或改名。
	permissions := []models.Permission{
		// 【gen:permissions】
		// 用户管理权限
		{Name: "查看用户", Code: "users:view", Type: "api", Sort: 1, Status: 1},
		{Name: "创建用户", Code: "users:create", Type: "api", Sort: 2, Status: 1},
		{Name: "编辑用户", Code: "users:edit", Type: "api", Sort: 3, Status: 1},
		{Name: "删除用户", Code: "users:delete", Type: "api", Sort: 4, Status: 1},
		// 角色管理权限
		{Name: "查看角色", Code: "roles:view", Type: "api", Sort: 5, Status: 1},
		{Name: "创建角色", Code: "roles:create", Type: "api", Sort: 6, Status: 1},
		{Name: "编辑角色", Code: "roles:edit", Type: "api", Sort: 7, Status: 1},
		{Name: "删除角色", Code: "roles:delete", Type: "api", Sort: 8, Status: 1},
		// 权限管理权限
		{Name: "查看权限", Code: "permissions:view", Type: "api", Sort: 9, Status: 1},
		{Name: "创建权限", Code: "permissions:create", Type: "api", Sort: 10, Status: 1},
		{Name: "编辑权限", Code: "permissions:edit", Type: "api", Sort: 11, Status: 1},
		{Name: "删除权限", Code: "permissions:delete", Type: "api", Sort: 12, Status: 1},
		// 字典权限
		{Name: "查看字典", Code: "dict:view", Type: "api", Sort: 13, Status: 1},
		{Name: "创建字典", Code: "dict:create", Type: "api", Sort: 14, Status: 1},
		{Name: "编辑字典", Code: "dict:edit", Type: "api", Sort: 15, Status: 1},
		{Name: "删除字典", Code: "dict:delete", Type: "api", Sort: 16, Status: 1},
		// 日志权限
		{Name: "查看日志", Code: "logs:view", Type: "api", Sort: 17, Status: 1},
		// 单位管理权限
		{Name: "查看单位", Code: "orgs:view", Type: "api", Sort: 18, Status: 1},
		{Name: "创建单位", Code: "orgs:create", Type: "api", Sort: 19, Status: 1},
		{Name: "编辑单位", Code: "orgs:edit", Type: "api", Sort: 20, Status: 1},
		{Name: "删除单位", Code: "orgs:delete", Type: "api", Sort: 21, Status: 1},
		// 资产档案权限
		{Name: "查看资产", Code: "assets:view", Type: "api", Sort: 22, Status: 1},
		{Name: "创建资产", Code: "assets:create", Type: "api", Sort: 23, Status: 1},
		{Name: "编辑资产", Code: "assets:edit", Type: "api", Sort: 24, Status: 1},
		{Name: "删除资产", Code: "assets:delete", Type: "api", Sort: 25, Status: 1},
		{Name: "导入资产", Code: "assets:import", Type: "api", Sort: 26, Status: 1},
		{Name: "导出资产", Code: "assets:export", Type: "api", Sort: 27, Status: 1},
		{Name: "配置编码规则", Code: "assets:rule", Type: "api", Sort: 0, Status: 1},
		// 盘点权限
		{Name: "查看盘点", Code: "inventories:view", Type: "api", Sort: 28, Status: 1},
		{Name: "创建盘点", Code: "inventories:create", Type: "api", Sort: 29, Status: 1},
		{Name: "编辑盘点", Code: "inventories:edit", Type: "api", Sort: 30, Status: 1},
		// 公物仓权限
		{Name: "查看公物仓", Code: "pools:view", Type: "api", Sort: 31, Status: 1},
		{Name: "上架申请", Code: "pools:list", Type: "api", Sort: 32, Status: 1},
		{Name: "上架审核", Code: "pools:audit", Type: "api", Sort: 33, Status: 1},
		{Name: "编辑上架单", Code: "pools:edit", Type: "api", Sort: 34, Status: 1},
		// 调剂权限
		{Name: "查看调剂", Code: "transfers:view", Type: "api", Sort: 35, Status: 1},
		{Name: "提交调剂", Code: "transfers:create", Type: "api", Sort: 36, Status: 1},
		{Name: "调出确认", Code: "transfers:confirm", Type: "api", Sort: 37, Status: 1},
		{Name: "调剂审批", Code: "transfers:audit", Type: "api", Sort: 38, Status: 1},
		{Name: "调剂签收", Code: "transfers:sign", Type: "api", Sort: 39, Status: 1},
		// 消息与报表权限
		{Name: "查看消息", Code: "notices:view", Type: "api", Sort: 40, Status: 1},
		{Name: "查看报表", Code: "reports:view", Type: "api", Sort: 41, Status: 1},
	}
	syncPermissions(permissions)

	// 创建默认字典类型（通用示例 + 业务字典，按 code 幂等补齐）
	syncDictData()
	ensureAssetNoRuleSeed()

	// 回填历史消息分类（notices.category 为新增列，旧行按 type 幂等归位）
	backfillNoticeCategories()

	// 补齐业务角色（asset_admin / transfer_auditor / applicant），按 code 幂等
	syncBusinessRoles()

	// 为超级管理员角色分配所有权限（幂等：新增权限码自动纳入，使权限管理界面完整可见）
	var adminRole models.Role
	DB.Where("code = ?", "admin").First(&adminRole)
	if adminRole.ID > 0 {
		var permissions []models.Permission
		DB.Find(&permissions)
		syncRolePermissions(adminRole.ID, permissions)
	}

	// 为「普通用户」角色分配只读权限（所有 :view），使 RBAC 可开箱演示权限差异。
	// 否则非管理员用户登录后 permissions 为空，前端菜单会被过滤得一干二净（见 design D9）。
	var userRole models.Role
	DB.Where("code = ?", "user").First(&userRole)
	if userRole.ID > 0 {
		var viewPermissions []models.Permission
		DB.Where("code LIKE ?", "%:view").Find(&viewPermissions)
		syncRolePermissions(userRole.ID, viewPermissions)
	}

	// 为三类业务角色分配权限（按权限码声明，角色-权限关联幂等写入）
	rolePermissionSeeds := []struct {
		RoleCode string
		Codes    []string
	}{
		{
			RoleCode: "asset_admin",
			Codes: []string{
				"assets:view", "assets:create", "assets:edit", "assets:delete", "assets:import", "assets:export", "assets:rule",
				"inventories:view", "inventories:create", "inventories:edit",
				"pools:view", "pools:list", "pools:edit",
				"transfers:view", "transfers:confirm", "transfers:sign",
				"notices:view", "reports:view",
			},
		},
		{
			RoleCode: "transfer_auditor",
			Codes: []string{
				"pools:view", "pools:audit",
				"transfers:view", "transfers:audit", "transfers:confirm",
				"assets:view", "orgs:view", "notices:view", "reports:view",
			},
		},
		{
			RoleCode: "applicant",
			Codes: []string{
				"pools:view", "transfers:view", "transfers:create",
				"assets:view", "notices:view",
			},
		},
	}
	for _, seed := range rolePermissionSeeds {
		var role models.Role
		if err := DB.Where("code = ?", seed.RoleCode).First(&role).Error; err != nil {
			log.Printf("业务角色 %s 不存在，跳过权限分配: %v", seed.RoleCode, err)
			continue
		}
		syncRolePermissionsByCodes(role.ID, seed.Codes)
	}
}

// syncBusinessRoles 按 code 幂等补齐业务角色（已存在则跳过，不覆盖既有名称与描述）。
func syncBusinessRoles() {
	roles := []models.Role{
		{Name: "资产管理员", Code: "asset_admin", Description: "负责资产档案、盘点与公物仓上架", Status: 1, Sort: 10},
		{Name: "调剂审核员", Code: "transfer_auditor", Description: "负责跨单位公物仓审核与调剂审批", Status: 1, Sort: 11},
		{Name: "普通经办人", Code: "applicant", Description: "负责发起调剂申请与签收", Status: 1, Sort: 12},
	}
	for _, role := range roles {
		var existing models.Role
		if err := DB.Where("code = ?", role.Code).First(&existing).Error; err == nil {
			continue
		}
		if err := DB.Create(&role).Error; err != nil {
			log.Printf("初始化业务角色失败 %s: %v", role.Code, err)
		}
	}
}

// syncDictData 按 code 幂等补齐字典类型与字典项（类型按 code、项按 (类型,value) 判重）。
// 旧实现用「整表 Count()==0」守卫，导致已有数据库永远补不进新字典，故改为逐条幂等。
func syncDictData() {
	seeds := []struct {
		Name        string
		Code        string
		Description string
		Items       []models.DictItem
	}{
		{
			Name: "用户状态", Code: "user_status", Description: "用户启用状态",
			Items: []models.DictItem{
				{Label: "启用", Value: "1", Sort: 1, Status: 1},
				{Label: "禁用", Value: "0", Sort: 2, Status: 1},
			},
		},
		{
			Name: "通用状态", Code: "common_status", Description: "通用启用禁用状态",
			Items: []models.DictItem{
				{Label: "是", Value: "1", Sort: 1, Status: 1},
				{Label: "否", Value: "0", Sort: 2, Status: 1},
			},
		},
		{
			Name: "资产类别", Code: "asset_category", Description: "资产档案类别",
			Items: []models.DictItem{
				{Label: "办公设备", Value: "office_equipment", Sort: 1, Status: 1},
				{Label: "家具用具", Value: "furniture", Sort: 2, Status: 1},
				{Label: "电子设备", Value: "electronic", Sort: 3, Status: 1},
				{Label: "车辆", Value: "vehicle", Sort: 4, Status: 1},
				{Label: "其他", Value: "other", Sort: 5, Status: 1},
			},
		},
		{
			Name: "资产成色", Code: "asset_condition", Description: "公物仓上架成色",
			Items: []models.DictItem{
				{Label: "全新", Value: "brand_new", Sort: 1, Status: 1},
				{Label: "良好", Value: "good", Sort: 2, Status: 1},
				{Label: "一般", Value: "normal", Sort: 3, Status: 1},
				{Label: "较差", Value: "poor", Sort: 4, Status: 1},
			},
		},
		{
			// 分类专属字段模板：value=资产类别码，remark=字段定义 JSON 数组（design D2）。
			// DictItem.remark size:500，模板字段建议 ≤6 个；JSON 非法时服务层降级为空数组。
			Name: "资产分类字段模板", Code: "asset_category_fields", Description: "按资产类别渲染的专属字段模板",
			Items: []models.DictItem{
				{
					Label: "电子设备", Value: "electronic", Sort: 1, Status: 1,
					Remark: `[{"key":"cpu","label":"CPU","type":"text","required":false,"unit":""},{"key":"memory","label":"内存","type":"number","required":false,"unit":"GB"},{"key":"disk","label":"硬盘","type":"number","required":false,"unit":"GB"},{"key":"screen_size","label":"屏幕尺寸","type":"number","required":false,"unit":"英寸"}]`,
				},
				{
					Label: "家具用具", Value: "furniture", Sort: 2, Status: 1,
					Remark: `[{"key":"material","label":"材质","type":"text","required":false,"unit":""},{"key":"size","label":"尺寸","type":"text","required":false,"unit":"cm"},{"key":"drawers","label":"抽屉数","type":"number","required":false,"unit":"个"}]`,
				},
				{
					Label: "办公设备", Value: "office_equipment", Sort: 3, Status: 1,
					Remark: `[{"key":"brand","label":"品牌","type":"text","required":false,"unit":""},{"key":"model","label":"型号","type":"text","required":false,"unit":""},{"key":"power","label":"功率","type":"number","required":false,"unit":"W"}]`,
				},
			},
		},
		{
			// 单位类型（design D12）：value 与 orgs.type 取值一致。
			// sort 为「单位=1、区/镇=2」——单位排首位，与单位表单 type 默认值 unit 及字典缺失时的前端回退顺序一致。
			Name: "单位类型", Code: "org_type", Description: "单位（组织）类型",
			Items: []models.DictItem{
				{Label: "单位", Value: "unit", Sort: 1, Status: 1},
				{Label: "区/镇", Value: "region", Sort: 2, Status: 1},
			},
		},
		{
			// 交付方式（design D12）：value 与 transfers.delivery_method 取值一致
			Name: "交付方式", Code: "delivery_method", Description: "调剂单交付方式",
			Items: []models.DictItem{
				{Label: "自取", Value: "self_pickup", Sort: 1, Status: 1},
				{Label: "配送", Value: "delivery", Sort: 2, Status: 1},
			},
		},
		{
			// 常用调剂用途（design D12）：仅作快速填入标签，purpose 仍为自由文本
			Name: "常用调剂用途", Code: "transfer_purpose", Description: "调剂申请常用用途快捷标签",
			Items: []models.DictItem{
				{Label: "新入职员工办公使用", Value: "onboarding", Sort: 1, Status: 1},
				{Label: "临时项目借用", Value: "project", Sort: 2, Status: 1},
				{Label: "设备老化更新", Value: "replace", Sort: 3, Status: 1},
				{Label: "会议与培训保障", Value: "meeting", Sort: 4, Status: 1},
			},
		},
	}

	for _, seed := range seeds {
		var dictType models.DictType
		if err := DB.Where("code = ?", seed.Code).First(&dictType).Error; err != nil {
			dictType = models.DictType{Name: seed.Name, Code: seed.Code, Description: seed.Description, Status: 1}
			if err := DB.Create(&dictType).Error; err != nil {
				log.Printf("初始化字典类型失败 %s: %v", seed.Code, err)
				continue
			}
		}
		for _, item := range seed.Items {
			var count int64
			DB.Model(&models.DictItem{}).
				Where("dict_type_id = ? AND value = ?", dictType.ID, item.Value).Count(&count)
			if count > 0 {
				continue
			}
			item.DictTypeID = dictType.ID
			if err := DB.Create(&item).Error; err != nil {
				log.Printf("初始化字典项失败 %s/%s: %v", seed.Code, item.Value, err)
			}
		}
	}
}

// ensureAssetNoRuleSeed 幂等写入资产编码规则。
// 不能走 syncDictData 的「按 value 判重」：管理员改了模板后 value 会变，重启会再插一条默认规则。
// 这里按 dict_type_id 判重——只要该类型下已有任何 item（含管理员改写过的），就整体跳过。
func ensureAssetNoRuleSeed() {
	var dictType models.DictType
	if err := DB.Where("code = ?", AssetNoRuleDictCode).First(&dictType).Error; err != nil {
		dictType = models.DictType{
			Name:        "资产编码规则",
			Code:        AssetNoRuleDictCode,
			Description: "资产编号自动生成规则（单条：value=模板，remark=参数 JSON）",
			Status:      1,
		}
		if err := DB.Create(&dictType).Error; err != nil {
			log.Printf("初始化资产编码规则字典失败: %v", err)
			return
		}
	}
	var count int64
	if err := DB.Model(&models.DictItem{}).Where("dict_type_id = ?", dictType.ID).Count(&count).Error; err != nil {
		log.Printf("读取资产编码规则失败: %v", err)
		return
	}
	if count > 0 {
		return
	}
	item := models.DictItem{
		DictTypeID: dictType.ID,
		Label:      "资产编码规则",
		Value:      AssetNoRuleDefaultTemplate,
		Remark:     AssetNoRuleDefaultRemark,
		Sort:       1,
		Status:     1,
	}
	if err := DB.Create(&item).Error; err != nil {
		log.Printf("初始化资产编码规则失败: %v", err)
	}
}

// backfillNoticeCategories 按 type 幂等回填历史消息的 category（design D11）。
//
// 映射的单一真相在 internal/noticecat（与 services 发送消息共用），本函数不硬编码任何类型；
// 只处理 category 为空（含 NULL）的行，已归位的不动，因此重复启动不会产生变更；未知 type 归 result。
func backfillNoticeCategories() {
	var noticeTypes []string
	if err := DB.Model(&models.Notice{}).
		Where("(category = ? OR category IS NULL)", "").
		Distinct("type").
		Pluck("type", &noticeTypes).Error; err != nil {
		log.Printf("读取待回填消息类型失败: %v", err)
		return
	}
	for _, noticeType := range noticeTypes {
		if err := DB.Model(&models.Notice{}).
			Where("(category = ? OR category IS NULL) AND type = ?", "", noticeType).
			Update("category", noticecat.ByType(noticeType)).Error; err != nil {
			log.Printf("回填消息分类失败 type=%s: %v", noticeType, err)
		}
	}
}

// placeAssetRefSpec 描述一条「资产文本列 → 地点/部门主数据表」的回填规则。
type placeAssetRefSpec struct {
	TextColumn string // assets 上的文本快照列（location / use_dept，语义降级为快照，见 design D2）
	IDColumn   string // assets 上待回填的引用列（location_id / dept_id）
	TableName  string // 主数据表名（storage_locations / departments）
	Label      string // 日志用中文名
	// Insert 创建一条主数据记录（status=1）并返回其 ID。
	Insert func(orgID uint, name string) (uint, error)
}

// BackfillAssetPlaceRefs 幂等回填 assets.location_id / assets.dept_id（design D3）。
//
// 只处理「引用列为 NULL 且文本 TRIM 后非空」的行，按 (org_id, 文本) 分组：先查主数据表，
// 缺失则新建（status=1），再批量回填引用列。location / use_dept 保留为兼容快照（design D2），
// 故已回填的行不再进入扫描范围，重复调用不会产生变更。
// 任何错误只 log.Printf 后返回，绝不 log.Fatalf：历史脏数据不该让服务起不来，未处理的行下次启动重试。
func BackfillAssetPlaceRefs() {
	specs := []placeAssetRefSpec{
		{
			TextColumn: "location",
			IDColumn:   "location_id",
			TableName:  "storage_locations",
			Label:      "地点",
			Insert: func(orgID uint, name string) (uint, error) {
				record := models.StorageLocation{OrgID: orgID, Name: name, Status: 1}
				if err := DB.Create(&record).Error; err != nil {
					return 0, err
				}
				return record.ID, nil
			},
		},
		{
			TextColumn: "use_dept",
			IDColumn:   "dept_id",
			TableName:  "departments",
			Label:      "部门",
			Insert: func(orgID uint, name string) (uint, error) {
				record := models.Department{OrgID: orgID, Name: name, Status: 1}
				if err := DB.Create(&record).Error; err != nil {
					return 0, err
				}
				return record.ID, nil
			},
		},
	}

	for _, spec := range specs {
		if err := backfillAssetPlaceRef(spec); err != nil {
			log.Printf("回填资产%s引用失败（assets.%s → %s）: %v", spec.Label, spec.TextColumn, spec.IDColumn, err)
		}
	}
}

// backfillAssetPlaceRef 按单条规则执行回填；单行失败只记日志并继续处理其余分组。
func backfillAssetPlaceRef(spec placeAssetRefSpec) error {
	type placeKey struct {
		OrgID uint
		Name  string
	}
	var keys []placeKey
	if err := DB.Model(&models.Asset{}).
		Select(fmt.Sprintf("org_id, TRIM(%s) AS name", spec.TextColumn)).
		Where(fmt.Sprintf("%s IS NULL AND TRIM(%s) <> ?", spec.IDColumn, spec.TextColumn), "").
		Group(fmt.Sprintf("org_id, TRIM(%s)", spec.TextColumn)).
		Scan(&keys).Error; err != nil {
		return err
	}

	for _, key := range keys {
		id, err := ensurePlaceRecord(spec, key.OrgID, key.Name)
		if err != nil {
			log.Printf("准备%s主数据失败 org=%d name=%s: %v", spec.Label, key.OrgID, key.Name, err)
			continue
		}
		if err := DB.Model(&models.Asset{}).
			Where(fmt.Sprintf("%s IS NULL AND org_id = ? AND TRIM(%s) = ?", spec.IDColumn, spec.TextColumn), key.OrgID, key.Name).
			Update(spec.IDColumn, id).Error; err != nil {
			log.Printf("回填资产%s引用失败 org=%d name=%s: %v", spec.Label, key.OrgID, key.Name, err)
		}
	}
	return nil
}

// ensurePlaceRecord 取 (org_id, name) 对应的主数据 ID，不存在则按 status=1 新建。
func ensurePlaceRecord(spec placeAssetRefSpec, orgID uint, name string) (uint, error) {
	var existing struct{ ID uint }
	err := DB.Table(spec.TableName).
		Select("id").
		Where("org_id = ? AND name = ?", orgID, name).
		Take(&existing).Error
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, err
	}
	return spec.Insert(orgID, name)
}

// syncRolePermissionsByCodes 按权限码为角色幂等写入关联；未注册的权限码记录日志后跳过。
func syncRolePermissionsByCodes(roleID uint, codes []string) {
	for _, code := range codes {
		var perm models.Permission
		if err := DB.Where("code = ?", code).First(&perm).Error; err != nil {
			log.Printf("角色权限分配跳过未注册权限码 %s: %v", code, err)
			continue
		}
		var count int64
		DB.Model(&models.RolePermission{}).
			Where("role_id = ? AND permission_id = ?", roleID, perm.ID).Count(&count)
		if count > 0 {
			continue
		}
		if err := DB.Create(&models.RolePermission{RoleID: roleID, PermissionID: perm.ID}).Error; err != nil {
			log.Printf("分配角色权限失败 role=%d perm=%s: %v", roleID, code, err)
		}
	}
}

// syncPermissions 按 code 幂等写入权限：已存在则跳过（不覆盖既有记录），不存在则创建。
//
// 刻意不使用「整批 Count()==0 才写入」的守卫——否则新增权限码对已有数据库永远不生效，
// 这正是「新模块生成后非管理员用户 403」的放大器。Sort 按当前表内最大值递增，
// 故声明里的 Sort 仅决定空库首次初始化的顺序，不会与存量排序值冲突。
func syncPermissions(permissions []models.Permission) {
	var maxSort int
	row := DB.Model(&models.Permission{}).Select("COALESCE(MAX(sort), 0)").Row()
	if err := row.Scan(&maxSort); err != nil {
		log.Printf("读取权限最大排序值失败，从 1 开始: %v", err)
		maxSort = 0
	}

	for _, perm := range permissions {
		var existing models.Permission
		if err := DB.Where("code = ?", perm.Code).First(&existing).Error; err == nil {
			continue
		}
		maxSort++
		perm.Sort = maxSort
		if err := DB.Create(&perm).Error; err != nil {
			log.Printf("初始化权限失败 %s: %v", perm.Code, err)
		}
	}
}

// syncRolePermissions 按 (role_id, permission_id) 幂等写入角色权限关联。
// 与 syncPermissions 配套：仅有 permissions 记录而缺关联，新权限码依然不生效。
func syncRolePermissions(roleID uint, permissions []models.Permission) {
	for _, perm := range permissions {
		var count int64
		DB.Model(&models.RolePermission{}).
			Where("role_id = ? AND permission_id = ?", roleID, perm.ID).Count(&count)
		if count > 0 {
			continue
		}
		if err := DB.Create(&models.RolePermission{RoleID: roleID, PermissionID: perm.ID}).Error; err != nil {
			log.Printf("分配角色权限失败 role=%d perm=%s: %v", roleID, perm.Code, err)
		}
	}
}
