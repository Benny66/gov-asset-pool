package demoseed

// Package demoseed 写入开箱即用的示例数据（design D1～D6）。
//
// 独立包而非放在 database 包内：services 依赖 database（编码规则字典与全局连接），
// 示例资产又必须调 services.GenerateAssetNo 生成编号，若写在 database 包内会形成
// database → services → database 的 import cycle。本包只被 main.go 调用，不构成循环。
//
// 三条铁律：
//  1. 只新增，绝不回写既有行——本文件不调用任何更新类方法（无 Update / Updates / Save）；
//  2. 先开关后门禁：GOV_ASSET_POOL_DEMO_SEED 关闭时即使空库也不写；任一业务表非空则整批短路；
//  3. 任何一条写入失败只记日志，不 panic、不返回 error，绝不阻断启动。

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/internal/noticecat"
	"gov-asset-pool/models"
	"gov-asset-pool/services"

	"golang.org/x/crypto/bcrypt"
)

const (
	// DemoSeedEnvKey 示例数据写入开关的环境变量名（design D6）
	DemoSeedEnvKey = "GOV_ASSET_POOL_DEMO_SEED"
	// DemoSeedPassword 示例账号统一初始密码（design D5）
	DemoSeedPassword = "123456"
)

// Seed 示例数据总入口：开关 → 门禁 → 按依赖顺序写入。
// 门禁放行后依次写单位、账号、资产、上架单、调剂单、流转节点、消息（design D1）。
func Seed() {
	if demoSeedDisabled() {
		log.Printf("示例数据已被 %s 关闭，跳过写入", DemoSeedEnvKey)
		return
	}
	if !demoSeedLibraryEmpty() {
		log.Printf("已有业务数据，跳过示例数据")
		return
	}

	orgIDs := seedDemoOrgs()
	userIDs := seedDemoUsers(orgIDs)
	assets := seedDemoAssets(orgIDs)
	listingIDs := seedDemoListings(userIDs, assets)
	transferIDs := seedDemoTransfers(orgIDs, userIDs, assets, listingIDs)
	seedDemoFlows(transferIDs, userIDs)
	seedDemoInventory(orgIDs, userIDs)
	seedDemoNotices(userIDs, transferIDs)

	log.Printf("示例数据写入完成")
}

// demoSeedDisabled 解析开关：off / false / 0（忽略大小写与首尾空白）视为关闭，其余按开启处理。
func demoSeedDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(DemoSeedEnvKey))) {
	case "off", "false", "0":
		return true
	}
	return false
}

// demoSeedLibraryEmpty 业务表全空才算空库：assets、pool_listings、transfers 任一非空即返回 false。
// 系统内置数据（SYS 单位、admin、角色、权限、字典）不参与判定（design D2）。
func demoSeedLibraryEmpty() bool {
	var n int64
	if err := database.DB.Model(&models.Asset{}).Count(&n).Error; err != nil {
		log.Printf("示例数据门禁读取资产表失败，本次跳过: %v", err)
		return false
	}
	if n == 0 {
		if err := database.DB.Model(&models.PoolListing{}).Count(&n).Error; err != nil {
			log.Printf("示例数据门禁读取上架单表失败，本次跳过: %v", err)
			return false
		}
	}
	if n == 0 {
		if err := database.DB.Model(&models.Transfer{}).Count(&n).Error; err != nil {
			log.Printf("示例数据门禁读取调剂单表失败，本次跳过: %v", err)
			return false
		}
	}
	return n == 0
}

// seedDemoOrgs 写入示例单位，返回 code → ID。已存在同 code 单位时复用既有行，不改任何字段。
func seedDemoOrgs() map[string]uint {
	seeds := []models.Org{
		{Name: "市财政局（示例）", Code: "DEMO1", Type: "unit", Region: "城东区", Status: 1, Sort: 1, Remark: "示例单位 · 调出方"},
		{Name: "市档案馆（示例）", Code: "DEMO2", Type: "unit", Region: "城西区", Status: 1, Sort: 2, Remark: "示例单位 · 调入方"},
	}
	ids := make(map[string]uint, len(seeds))
	for i := range seeds {
		org := seeds[i]
		var existing models.Org
		if err := database.DB.Where("code = ?", org.Code).First(&existing).Error; err == nil {
			ids[org.Code] = existing.ID
			continue
		}
		if err := database.DB.Create(&org).Error; err != nil {
			log.Printf("写入示例单位失败 %s: %v", org.Code, err)
			continue
		}
		ids[org.Code] = org.ID
	}
	return ids
}

// demoUserSeed 示例账号定义（design D5 账号表）
type demoUserSeed struct {
	Username string
	RealName string
	RoleCode string
	OrgCode  string
	Remark   string
}

var demoUserSeeds = []demoUserSeed{
	{Username: "asset_admin_demo", RealName: "张资产", RoleCode: "asset_admin", OrgCode: "DEMO1", Remark: "示例账号 · 调出方资产管理员"},
	{Username: "transfer_auditor_demo", RealName: "李审核", RoleCode: "transfer_auditor", OrgCode: "DEMO1", Remark: "示例账号 · 上架审核与调剂审批"},
	{Username: "applicant_demo", RealName: "王经办", RoleCode: "applicant", OrgCode: "DEMO2", Remark: "示例账号 · 调入方经办人"},
	{Username: "asset_admin2_demo", RealName: "赵资产", RoleCode: "asset_admin", OrgCode: "DEMO2", Remark: "示例账号 · 调入方资产管理员（签收）"},
}

// demoUserName 返回示例账号的姓名，供流转节点 operator_name 使用。
func demoUserName(username string) string {
	for _, seed := range demoUserSeeds {
		if seed.Username == username {
			return seed.RealName
		}
	}
	return ""
}

// seedDemoUsers 写入 4 个示例账号并绑定角色，返回 username → ID。
// 已存在同 username 时复用既有行（不改密码、姓名、单位等任何字段），仅按 (user_id, role_id) 幂等补角色绑定。
func seedDemoUsers(orgIDs map[string]uint) map[string]uint {
	ids := make(map[string]uint, len(demoUserSeeds))
	for _, seed := range demoUserSeeds {
		var user models.User
		if err := database.DB.Where("username = ?", seed.Username).First(&user).Error; err != nil {
			orgID := orgIDs[seed.OrgCode]
			if orgID == 0 {
				log.Printf("示例账号 %s 跳过：示例单位 %s 缺失", seed.Username, seed.OrgCode)
				continue
			}
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(DemoSeedPassword), bcrypt.DefaultCost)
			if hashErr != nil {
				log.Printf("示例账号 %s 密码加密失败，跳过: %v", seed.Username, hashErr)
				continue
			}
			user = models.User{
				Username: seed.Username,
				Password: string(hash),
				RealName: seed.RealName,
				Status:   1,
				OrgID:    orgID,
				Remark:   seed.Remark,
			}
			if err := database.DB.Create(&user).Error; err != nil {
				log.Printf("写入示例账号失败 %s: %v", seed.Username, err)
				continue
			}
		}
		ids[seed.Username] = user.ID
		bindDemoUserRole(user.ID, seed.RoleCode)
	}
	return ids
}

// bindDemoUserRole 按 (user_id, role_id) 幂等绑定角色，已存在即跳过。
func bindDemoUserRole(userID uint, roleCode string) {
	if userID == 0 {
		return
	}
	var role models.Role
	if err := database.DB.Where("code = ?", roleCode).First(&role).Error; err != nil {
		log.Printf("示例账号 %d 绑定角色跳过 %s: %v", userID, roleCode, err)
		return
	}
	var count int64
	if err := database.DB.Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ?", userID, role.ID).Count(&count).Error; err != nil {
		log.Printf("示例账号 %d 检查角色绑定失败 %s: %v", userID, roleCode, err)
		return
	}
	if count > 0 {
		return
	}
	if err := database.DB.Create(&models.UserRole{UserID: userID, RoleID: role.ID}).Error; err != nil {
		log.Printf("示例账号 %d 绑定角色失败 %s: %v", userID, roleCode, err)
	}
}

// demoAssetSeed 示例资产定义（design D5 资产表 13 条）
type demoAssetSeed struct {
	Key           string // qr_token，判重兜底键
	OrgCode       string
	Name          string
	CategoryCode  string
	Status        string
	Spec          string
	PurchaseDate  string
	OriginalValue float64
	Location      string
	UseDept       string
	SN            string
	// SourceQR 非空表示该资产由签收环节新建（T3 的 #13），来源示例资产用此 qr_token 定位
	SourceQR string
}

var demoAssetSeeds = []demoAssetSeed{
	{Key: "demoseed01", OrgCode: "DEMO1", Name: "便携式笔记本电脑", CategoryCode: "electronic", Status: "in_use",
		Spec: "ThinkPad X1 Carbon / 16G / 512G", PurchaseDate: "2022-03-15", OriginalValue: 8900, Location: "城东区财政局三楼301", UseDept: "综合科", SN: "SN-DEMO-0001"},
	{Key: "demoseed02", OrgCode: "DEMO1", Name: "激光打印机", CategoryCode: "office_equipment", Status: "in_use",
		Spec: "惠普 M405dn 黑白激光", PurchaseDate: "2021-06-10", OriginalValue: 2600, Location: "城东区财政局三楼301", UseDept: "综合科", SN: "SN-DEMO-0002"},
	{Key: "demoseed03", OrgCode: "DEMO1", Name: "实木办公桌", CategoryCode: "furniture", Status: "idle",
		Spec: "1800×900×760mm 实木", PurchaseDate: "2020-09-01", OriginalValue: 1600, Location: "城东区财政局三楼302", UseDept: "综合科", SN: "SN-DEMO-0003"},
	{Key: "demoseed04", OrgCode: "DEMO1", Name: "公务用车（帕萨特）", CategoryCode: "vehicle", Status: "scrapped",
		Spec: "帕萨特 1.8T 轿车", PurchaseDate: "2015-04-20", OriginalValue: 185000, Location: "城东区财政局地下车库", UseDept: "办公室", SN: "SN-DEMO-0004"},
	{Key: "demoseed05", OrgCode: "DEMO1", Name: "阅览室书架", CategoryCode: "other", Status: "in_use",
		Spec: "钢制五层书架 2000×900mm", PurchaseDate: "2019-11-05", OriginalValue: 1200, Location: "城东区财政局五楼阅览室", UseDept: "工会", SN: "SN-DEMO-0005"},
	{Key: "demoseed06", OrgCode: "DEMO1", Name: "投影仪", CategoryCode: "electronic", Status: "transferring",
		Spec: "爱普生 CB-X06 3000流明", PurchaseDate: "2021-08-18", OriginalValue: 4200, Location: "城东区财政局三楼会议室", UseDept: "综合科", SN: "SN-DEMO-0006"},
	{Key: "demoseed07", OrgCode: "DEMO1", Name: "铁皮文件柜", CategoryCode: "furniture", Status: "transferring",
		Spec: "四门铁皮柜 1800×850mm", PurchaseDate: "2018-05-22", OriginalValue: 800, Location: "城东区财政局三楼档案角", UseDept: "综合科", SN: "SN-DEMO-0007"},
	{Key: "demoseed08", OrgCode: "DEMO1", Name: "碎纸机", CategoryCode: "office_equipment", Status: "transferred_out",
		Spec: "科密 C-639 静音碎纸机", PurchaseDate: "2020-02-14", OriginalValue: 980, Location: "城东区财政局三楼301", UseDept: "综合科", SN: "SN-DEMO-0008"},
	{Key: "demoseed09", OrgCode: "DEMO2", Name: "台式电脑", CategoryCode: "electronic", Status: "in_use",
		Spec: "联想启天 M450 / 16G / 1T", PurchaseDate: "2022-07-01", OriginalValue: 5200, Location: "城西区档案馆二楼201", UseDept: "档案管理科", SN: "SN-DEMO-0009"},
	{Key: "demoseed10", OrgCode: "DEMO2", Name: "复印机", CategoryCode: "office_equipment", Status: "in_use",
		Spec: "理光 MP2014 黑白复合机", PurchaseDate: "2021-12-08", OriginalValue: 6800, Location: "城西区档案馆二楼大厅", UseDept: "综合科", SN: "SN-DEMO-0010"},
	{Key: "demoseed11", OrgCode: "DEMO2", Name: "会议桌", CategoryCode: "furniture", Status: "idle",
		Spec: "3600×1400mm 会议桌", PurchaseDate: "2020-04-16", OriginalValue: 3200, Location: "城西区档案馆二楼会议室", UseDept: "综合科", SN: "SN-DEMO-0011"},
	{Key: "demoseed12", OrgCode: "DEMO2", Name: "饮水机", CategoryCode: "other", Status: "in_use",
		Spec: "美的 MYR718S-X 立式", PurchaseDate: "2023-01-09", OriginalValue: 620, Location: "城西区档案馆二楼茶水间", UseDept: "综合科", SN: "SN-DEMO-0012"},
	// #13 由 seedDemoTransfers 在 T3 签收环节新建（status=idle、source_asset_id=#8、origin_asset_no=#8 的编号）
	{Key: "demoseed13", OrgCode: "DEMO2", Name: "平板电脑", CategoryCode: "electronic", Status: "idle",
		Spec: "华为 MatePad 11 / 128G", PurchaseDate: "2024-03-11", OriginalValue: 2999, Location: "城西区档案馆二楼201", UseDept: "档案管理科", SN: "SN-DEMO-0013", SourceQR: "demoseed08"},
	// #14 空闲资产（DEMO1、未被调剂单引用）：承载 L5 的 approved 上架单，让共享池有可申请卡片。
	// 必须属 DEMO1——CreateTransfer 拒绝「申请本单位资产」，而 applicant_demo 属 DEMO2。
	// 注意：本条的 DB 主键 ID 与「#14」序号不是一回事（#13 平板电脑由 T3 签收环节稍后创建，主键会更靠后）。
	{Key: "demoseed14", OrgCode: "DEMO1", Name: "办公椅", CategoryCode: "furniture", Status: "idle",
		Spec: "网布人体工学办公椅", PurchaseDate: "2021-05-20", OriginalValue: 480, Location: "城东区财政局三楼302", UseDept: "综合科", SN: "SN-DEMO-0014"},
	// #15：与 T4（pending_from）配套的调出中资产，供 asset_admin_demo 演示「确认调出」。
	// 状态 transferring + 上架单 locked + active_lock=asset:<id>，与业务路径 CreateTransfer 的写入保持一致。
	{Key: "demoseed15", OrgCode: "DEMO1", Name: "扫描仪", CategoryCode: "office_equipment", Status: "transferring",
		Spec: "爱普生 V39 平板扫描仪", PurchaseDate: "2020-10-12", OriginalValue: 780, Location: "城东区财政局三楼301", UseDept: "综合科", SN: "SN-DEMO-0015"},
}

// seedDemoAssets 写入 13 条示例资产中的 12 条（#13 由签收环节创建），返回 qr_token → 资产。
func seedDemoAssets(orgIDs map[string]uint) map[string]models.Asset {
	assets := make(map[string]models.Asset, len(demoAssetSeeds))
	for _, seed := range demoAssetSeeds {
		if strings.TrimSpace(seed.SourceQR) != "" {
			continue
		}
		asset, ok := ensureDemoAsset(seed, orgIDs, nil)
		if !ok {
			continue
		}
		assets[seed.Key] = asset
	}
	return assets
}

// ensureDemoAsset 幂等写入一条示例资产：先按 (org_id, name) 查，未命中再用 qr_token 兜底识别被改名的行；
// 命中即复用既有行、不写任何字段。origin 非空时作为签收新建资产的来源（source_asset_id / origin_asset_no）。
func ensureDemoAsset(seed demoAssetSeed, orgIDs map[string]uint, origin *models.Asset) (models.Asset, bool) {
	var stored models.Asset
	orgID := orgIDs[seed.OrgCode]
	if orgID == 0 {
		log.Printf("示例资产跳过 %s：示例单位 %s 缺失", seed.Name, seed.OrgCode)
		return stored, false
	}
	err := database.DB.Where("org_id = ? AND name = ?", orgID, seed.Name).First(&stored).Error
	if err != nil {
		err = database.DB.Where("qr_token = ?", seed.Key).First(&stored).Error
	}
	if err == nil {
		return stored, true
	}
	assetNo, genErr := services.GenerateAssetNo(orgID, seed.CategoryCode)
	if genErr != nil {
		log.Printf("示例资产跳过 %s：生成编号失败 %v", seed.Name, genErr)
		return stored, false
	}
	asset := models.Asset{
		AssetNo:       assetNo,
		Name:          seed.Name,
		CategoryCode:  seed.CategoryCode,
		Spec:          seed.Spec,
		PurchaseDate:  seed.PurchaseDate,
		OriginalValue: seed.OriginalValue,
		Location:      seed.Location,
		UseDept:       seed.UseDept,
		SN:            seed.SN,
		Status:        seed.Status,
		OrgID:         orgID,
		QRToken:       seed.Key,
		Remark:        "示例数据",
		ExtraAttrs:    "",
		Photos:        "",
	}
	if origin != nil && origin.ID > 0 {
		sourceID := origin.ID
		asset.SourceAssetID = &sourceID
		asset.OriginAssetNo = origin.AssetNo
	}
	if err := database.DB.Create(&asset).Error; err != nil {
		log.Printf("写入示例资产失败 %s: %v", seed.Name, err)
		return models.Asset{}, false
	}
	return asset, true
}

// demoListingSeed 示例上架单定义（design D5 上架单表 L1～L4）
type demoListingSeed struct {
	Key         string
	AssetQR     string
	Status      string
	Condition   string
	Description string
	// Active 为 true 时写 active_asset_id（pending/approved/locked），false 时留 NULL（closed）
	Active bool
	// Audited 为 true 时补审核人与审核时间（locked / closed 均由审核通过而来）
	Audited bool
}

var demoListingSeeds = []demoListingSeed{
	{Key: "L1", AssetQR: "demoseed03", Status: "pending", Condition: "good", Description: "办公桌更新换代，闲置转出", Active: true, Audited: false},
	{Key: "L2", AssetQR: "demoseed06", Status: "locked", Condition: "good", Description: "会议室改造，投影仪闲置可调", Active: true, Audited: true},
	{Key: "L3", AssetQR: "demoseed07", Status: "locked", Condition: "normal", Description: "档案搬迁，文件柜多余", Active: true, Audited: true},
	{Key: "L4", AssetQR: "demoseed08", Status: "closed", Condition: "normal", Description: "碎纸机已调剂给市档案馆", Active: false, Audited: true},
	// L5 已审核通过 → 资产进共享池，供调入方「快速申请」（共享池只查 approved）
	{Key: "L5", AssetQR: "demoseed14", Status: "approved", Condition: "good", Description: "科室合并后办公椅富余，可调剂", Active: true, Audited: true},
	// L6 已被调剂单 T4 占用（locked）：演示「确认调出」前的占用态
	{Key: "L6", AssetQR: "demoseed15", Status: "locked", Condition: "good", Description: "扫描仪随办公调整一并调剂", Active: true, Audited: true},
}

// seedDemoListings 写入示例上架单，返回 L1～L4 → 上架单 ID。
// 行级防御键为 asset_id（该资产已有任意上架单即复用），保证 active_asset_id 唯一索引不被撞。
func seedDemoListings(userIDs map[string]uint, assets map[string]models.Asset) map[string]uint {
	ids := make(map[string]uint, len(demoListingSeeds))
	now := time.Now()
	for _, seed := range demoListingSeeds {
		asset, ok := assets[seed.AssetQR]
		if !ok || asset.ID == 0 {
			log.Printf("示例上架单跳过 %s：示例资产 %s 缺失", seed.Key, seed.AssetQR)
			continue
		}
		var existing models.PoolListing
		if err := database.DB.Where("asset_id = ?", asset.ID).Order("id ASC").First(&existing).Error; err == nil {
			ids[seed.Key] = existing.ID
			continue
		}
		listing := models.PoolListing{
			AssetID:     asset.ID,
			OrgID:       asset.OrgID,
			Status:      seed.Status,
			Condition:   seed.Condition,
			Description: seed.Description,
			SubmittedBy: userIDs["asset_admin_demo"],
			Remark:      "示例数据",
		}
		if seed.Active {
			activeID := asset.ID
			listing.ActiveAssetID = &activeID
		}
		if seed.Audited {
			listing.AuditedBy = userIDs["transfer_auditor_demo"]
			listing.AuditRemark = "同意上架"
			auditedAt := now.Add(-144 * time.Hour)
			listing.AuditedAt = &auditedAt
		}
		if err := database.DB.Create(&listing).Error; err != nil {
			log.Printf("写入示例上架单失败 %s: %v", seed.Key, err)
			continue
		}
		ids[seed.Key] = listing.ID
	}
	return ids
}

// demoTransferSeed 示例调剂单定义（design D5 调剂单表 T1～T3）
type demoTransferSeed struct {
	Key            string
	TransferNo     string
	ListingKey     string
	AssetQR        string
	Status         string
	Lock           bool // true 时写 active_lock = asset:<asset_id>（仅进行中单据）
	HasFromConfirm bool
	HasAudit       bool
	HasSign        bool
	OrderNo        string
	PublicToken    string
	Purpose        string
	ReceiveDept    string
	Delivery       string
	// ExpectedFromAuditHours > 0 时按「审核通过时刻 + 该小时数」写 expected_at
	ExpectedFromAuditHours int
}

// seedDemoTransfers 写入示例调剂单（T3 前先建 #13 新资产），返回 T1～T3 → 调剂单 ID。
func seedDemoTransfers(orgIDs map[string]uint, userIDs map[string]uint, assets map[string]models.Asset, listingIDs map[string]uint) map[string]uint {
	ids := make(map[string]uint, 3)
	now := time.Now()

	// T3 签收会在调入单位新建一条资产（#13），先建好再挂到 new_asset_id 上
	var signedAsset models.Asset
	if seed, ok := demoAssetSeedByKey("demoseed13"); ok {
		origin, originOK := assets[seed.SourceQR]
		if originOK && origin.ID > 0 {
			if created, createdOK := ensureDemoAsset(seed, orgIDs, &origin); createdOK {
				signedAsset = created
			}
		} else {
			log.Printf("示例签收资产跳过 %s：来源资产 %s 缺失", seed.Name, seed.SourceQR)
		}
	}

	seeds := []demoTransferSeed{
		{
			Key: "T1", TransferNo: "DEMO-TR-0001", ListingKey: "L2", AssetQR: "demoseed06",
			Status: "pending_audit", Lock: true, HasFromConfirm: true, HasAudit: false, HasSign: false,
			Purpose: "新入职员工办公使用", ReceiveDept: "综合科", Delivery: "self_pickup",
		},
		{
			Key: "T2", TransferNo: "DEMO-TR-0002", ListingKey: "L3", AssetQR: "demoseed07",
			Status: "approved", Lock: true, HasFromConfirm: true, HasAudit: true, HasSign: false,
			OrderNo: "DEMO-ORD-0002", PublicToken: "demopublic02",
			Purpose: "综合科档案整理周转使用", ReceiveDept: "综合科", Delivery: "delivery",
			ExpectedFromAuditHours: 144,
		},
		{
			Key: "T3", TransferNo: "DEMO-TR-0003", ListingKey: "L4", AssetQR: "demoseed08",
			Status: "signed", Lock: false, HasFromConfirm: true, HasAudit: true, HasSign: true,
			OrderNo: "DEMO-ORD-0003", PublicToken: "demopublic03",
			Purpose: "档案室文件销毁使用", ReceiveDept: "档案管理科", Delivery: "self_pickup",
			ExpectedFromAuditHours: 24,
		},
		{
			// pending_from：尚未调出确认，供 asset_admin_demo 在待办工作台点「确认调出」
			Key: "T4", TransferNo: "DEMO-TR-0004", ListingKey: "L6", AssetQR: "demoseed15",
			Status: "pending_from", Lock: true, HasFromConfirm: false, HasAudit: false, HasSign: false,
			Purpose: "科室调整后需扫描归档，申请调剂扫描仪", ReceiveDept: "综合科", Delivery: "self_pickup",
		},
	}

	for i := range seeds {
		seed := seeds[i]
		asset, assetOK := assets[seed.AssetQR]
		if !assetOK || asset.ID == 0 {
			log.Printf("示例调剂单跳过 %s：示例资产 %s 缺失", seed.TransferNo, seed.AssetQR)
			continue
		}
		var existing models.Transfer
		if err := database.DB.Where("transfer_no = ?", seed.TransferNo).First(&existing).Error; err == nil {
			ids[seed.Key] = existing.ID
			continue
		}
		// 时间线：提交 → 调出确认 +6h → 审核 +24h → 签收 +48h，全部落在过去（见 demoTransferBaseHours）
		submitAt := now.Add(time.Duration(demoTransferBaseHours(seed.Key)) * time.Hour)
		transfer := models.Transfer{
			TransferNo:     seed.TransferNo,
			ListingID:      listingIDs[seed.ListingKey],
			AssetID:        asset.ID,
			FromOrgID:      asset.OrgID,
			ToOrgID:        orgIDs["DEMO2"],
			ApplicantID:    userIDs["applicant_demo"],
			Purpose:        seed.Purpose,
			ReceiveDept:    seed.ReceiveDept,
			Status:         seed.Status,
			DeliveryMethod: seed.Delivery,
			OrderNo:        seed.OrderNo,
			Remark:         "示例数据",
		}
		transfer.CreatedAt = submitAt
		if transfer.ToOrgID == 0 {
			transfer.ToOrgID = asset.OrgID
		}
		if seed.Lock {
			lock := fmt.Sprintf("asset:%d", asset.ID)
			transfer.ActiveLock = &lock
		}
		if seed.HasFromConfirm {
			transfer.FromConfirmBy = userIDs["asset_admin_demo"]
			confirmedAt := submitAt.Add(demoConfirmOffsetHours * time.Hour)
			transfer.FromConfirmAt = &confirmedAt
		}
		if seed.HasAudit {
			transfer.AuditBy = userIDs["transfer_auditor_demo"]
			transfer.AuditRemark = "同意调剂"
			auditedAt := submitAt.Add(demoAuditOffsetHours * time.Hour)
			transfer.AuditAt = &auditedAt
			if seed.ExpectedFromAuditHours > 0 {
				transfer.ExpectedAt = auditedAt.Add(time.Duration(seed.ExpectedFromAuditHours) * time.Hour).
					Format("2006-01-02")
			}
		}
		if seed.HasSign {
			transfer.SignBy = userIDs["asset_admin2_demo"]
			signedAt := submitAt.Add(demoSignOffsetHours * time.Hour)
			transfer.SignAt = &signedAt
			if signedAsset.ID > 0 {
				newAssetID := signedAsset.ID
				transfer.NewAssetID = &newAssetID
			}
		}
		if seed.PublicToken != "" {
			token := seed.PublicToken
			transfer.PublicToken = &token
		}
		if err := database.DB.Create(&transfer).Error; err != nil {
			log.Printf("写入示例调剂单失败 %s: %v", seed.TransferNo, err)
			continue
		}
		ids[seed.Key] = transfer.ID
	}
	return ids
}

// demoAssetSeedByKey 按 qr_token 取示例资产定义。
func demoAssetSeedByKey(key string) (demoAssetSeed, bool) {
	for _, seed := range demoAssetSeeds {
		if seed.Key == key {
			return seed, true
		}
	}
	return demoAssetSeed{}, false
}

// 示例调剂单/流转节点的时间线锚点（相对 now 的小时偏移，全部为过去时刻）：
// 提交 T1 -120h / T2 -96h / T3 -72h；调出确认 +6h；审核通过 +24h；签收 +48h。
const (
	demoConfirmOffsetHours = 6
	demoAuditOffsetHours   = 24
	demoSignOffsetHours    = 48
)

// demoTransferBaseHours 返回示例调剂单提交时刻相对 now 的小时偏移。
func demoTransferBaseHours(key string) int {
	switch key {
	case "T2":
		return -96
	case "T3":
		return -72
	case "T4":
		return -12
	default:
		return -120
	}
}

// demoFlowOffsetHours 返回流转节点相对所属调剂单提交时刻的小时偏移，与单据字段时间严格对齐。
func demoFlowOffsetHours(node string) int {
	switch node {
	case "from_confirm":
		return demoConfirmOffsetHours
	case "audit_pass":
		return demoAuditOffsetHours
	case "sign":
		return demoSignOffsetHours
	default:
		return 0
	}
}

// demoFlowSeed 流转节点定义：按调剂单键归集，顺序即时间顺序
type demoFlowSeed struct {
	TransferKey  string
	Node         string
	OperatorName string // 示例账号 username
}

var demoFlowSeeds = []demoFlowSeed{
	{TransferKey: "T1", Node: "submit", OperatorName: "applicant_demo"},
	{TransferKey: "T1", Node: "from_confirm", OperatorName: "asset_admin_demo"},
	{TransferKey: "T2", Node: "submit", OperatorName: "applicant_demo"},
	{TransferKey: "T2", Node: "from_confirm", OperatorName: "asset_admin_demo"},
	{TransferKey: "T2", Node: "audit_pass", OperatorName: "transfer_auditor_demo"},
	{TransferKey: "T3", Node: "submit", OperatorName: "applicant_demo"},
	{TransferKey: "T3", Node: "from_confirm", OperatorName: "asset_admin_demo"},
	{TransferKey: "T3", Node: "audit_pass", OperatorName: "transfer_auditor_demo"},
	{TransferKey: "T3", Node: "sign", OperatorName: "asset_admin2_demo"},
	{TransferKey: "T4", Node: "submit", OperatorName: "applicant_demo"},
}

// 流转节点备注文案（与节点枚举一一对应，便于详情时间线可读）
var demoFlowRemarks = map[string]string{
	"submit":       "提交调剂申请",
	"from_confirm": "调出单位确认可调出",
	"audit_pass":   "审核通过，生成调拨单",
	"sign":         "调入单位已签收",
}

// seedDemoFlows 写入示例流转节点，判重键 (transfer_id, node)；created_at 与单据时间线对齐并依次递增。
func seedDemoFlows(transferIDs map[string]uint, userIDs map[string]uint) {
	now := time.Now()
	for _, seed := range demoFlowSeeds {
		transferID := transferIDs[seed.TransferKey]
		if transferID == 0 {
			log.Printf("示例流转节点跳过 %s/%s：示例调剂单缺失", seed.TransferKey, seed.Node)
			continue
		}
		var count int64
		if err := database.DB.Model(&models.TransferFlow{}).
			Where("transfer_id = ? AND node = ?", transferID, seed.Node).Count(&count).Error; err != nil {
			log.Printf("检查示例流转节点失败 %s/%s: %v", seed.TransferKey, seed.Node, err)
			continue
		}
		if count > 0 {
			continue
		}
		flow := models.TransferFlow{
			TransferID:   transferID,
			Node:         seed.Node,
			OperatorID:   userIDs[seed.OperatorName],
			OperatorName: demoUserName(seed.OperatorName),
			Remark:       demoFlowRemarks[seed.Node],
		}
		offset := demoTransferBaseHours(seed.TransferKey) + demoFlowOffsetHours(seed.Node)
		flow.CreatedAt = now.Add(time.Duration(offset) * time.Hour)
		if err := database.DB.Create(&flow).Error; err != nil {
			log.Printf("写入示例流转节点失败 %s/%s: %v", seed.TransferKey, seed.Node, err)
		}
	}
}

// demoNoticeSeed 示例站内消息定义（design D5 消息表，category 由 noticecat 求值，不硬编码）
type demoNoticeSeed struct {
	Username   string
	Type       string
	Title      string
	Content    string
	RelatedKey string // 关联示例调剂单键
	IsRead     bool
	// CreatedHours 相对 now 的小时偏移（负数），对齐所关联业务事件发生的时刻
	CreatedHours int
}

var demoNoticeSeeds = []demoNoticeSeed{
	{
		Username: "asset_admin2_demo", Type: noticecat.TypePendingSign,
		Title:      "调剂单 DEMO-TR-0002 待签收",
		Content:    "市财政局调出的「铁皮文件柜」已审批通过，请及时确认签收。",
		RelatedKey: "T2", IsRead: false, CreatedHours: -72,
	},
	{
		Username: "transfer_auditor_demo", Type: noticecat.TypeTransferSubmitted,
		Title:      "调剂申请 DEMO-TR-0001 待审批",
		Content:    "市档案馆申请调剂「投影仪」，调出单位已确认，请审批。",
		RelatedKey: "T1", IsRead: false, CreatedHours: -114,
	},
	{
		Username: "applicant_demo", Type: noticecat.TypeTransferApproved,
		Title:      "调剂申请 DEMO-TR-0002 已通过审批",
		Content:    "您申请的「铁皮文件柜」已审批通过，等待调入单位签收。",
		RelatedKey: "T2", IsRead: true, CreatedHours: -70,
	},
	{
		Username: "applicant_demo", Type: noticecat.TypeTransferSigned,
		Title:      "调剂单 DEMO-TR-0003 已完成签收",
		Content:    "「碎纸机」已完成签收，调入单位资产档案已新增一条资产。",
		RelatedKey: "T3", IsRead: true, CreatedHours: -22,
	},
}

// seedDemoNotices 写入示例站内消息，判重键 (user_id, type, related_type, related_id)。
// category 一律调 noticecat.ByType 求值，与 services 发送口径同源。
func seedDemoNotices(userIDs map[string]uint, transferIDs map[string]uint) {
	now := time.Now()
	for _, seed := range demoNoticeSeeds {
		userID := userIDs[seed.Username]
		if userID == 0 {
			log.Printf("示例消息跳过 %s：示例账号缺失", seed.Title)
			continue
		}
		relatedID := transferIDs[seed.RelatedKey]
		if relatedID == 0 {
			log.Printf("示例消息跳过 %s：示例调剂单 %s 缺失", seed.Title, seed.RelatedKey)
			continue
		}
		var count int64
		if err := database.DB.Model(&models.Notice{}).
			Where("user_id = ? AND type = ? AND related_type = ? AND related_id = ?",
				userID, seed.Type, services.NoticeRelatedTransfer, relatedID).Count(&count).Error; err != nil {
			log.Printf("检查示例消息失败 %s: %v", seed.Title, err)
			continue
		}
		if count > 0 {
			continue
		}
		notice := models.Notice{
			UserID:      userID,
			Title:       seed.Title,
			Content:     seed.Content,
			Type:        seed.Type,
			RelatedType: services.NoticeRelatedTransfer,
			RelatedID:   relatedID,
			IsRead:      seed.IsRead,
			Category:    noticecat.ByType(seed.Type),
		}
		notice.CreatedAt = now.Add(time.Duration(seed.CreatedHours) * time.Hour)
		if seed.IsRead {
			readAt := notice.CreatedAt.Add(2 * time.Hour)
			notice.ReadAt = &readAt
		}
		if err := database.DB.Create(&notice).Error; err != nil {
			log.Printf("写入示例消息失败 %s: %v", seed.Title, err)
		}
	}
}

// seedDemoInventory 写入 1 个「进行中」的盘点任务（绑定示例单位 DEMO1 的全部资产），
// 供资产管理员在 /asset/inventory 演示「结束盘点」。判重键 (org_id, name)。
// 明细一律 pending（与 services.CreateInventoryTask 的初始态一致），进度显示 0/N。
func seedDemoInventory(orgIDs map[string]uint, userIDs map[string]uint) {
	orgID := orgIDs["DEMO1"]
	if orgID == 0 {
		log.Printf("示例盘点任务跳过：示例单位 DEMO1 缺失")
		return
	}
	const taskName = "2026 年第四季度资产盘点"
	var existing models.InventoryTask
	if err := database.DB.Where("org_id = ? AND name = ?", orgID, taskName).First(&existing).Error; err == nil {
		return
	}
	// 只绑定 5 条资产（不是全量）：演示时进度为 0/5，扫描/结束盘点都有意义，也不会把单位全部台账卷进来。
	const demoInventoryAssetLimit = 5
	var assets []models.Asset
	if err := database.DB.Where("org_id = ?", orgID).Order("id ASC").
		Limit(demoInventoryAssetLimit).Find(&assets).Error; err != nil {
		log.Printf("示例盘点任务跳过：读取示例单位资产失败 %v", err)
		return
	}
	task := models.InventoryTask{
		Name:       taskName,
		OrgID:      orgID,
		Status:     "ongoing",
		TotalCount: len(assets),
		CreatedBy:  userIDs["asset_admin_demo"],
		Remark:     "示例数据",
	}
	if err := database.DB.Create(&task).Error; err != nil {
		log.Printf("写入示例盘点任务失败: %v", err)
		return
	}
	if len(assets) == 0 {
		return
	}
	items := make([]models.InventoryItem, 0, len(assets))
	for _, asset := range assets {
		items = append(items, models.InventoryItem{TaskID: task.ID, AssetID: asset.ID, Result: "pending"})
	}
	if err := database.DB.CreateInBatches(items, 200).Error; err != nil {
		log.Printf("写入示例盘点明细失败: %v", err)
	}
}
