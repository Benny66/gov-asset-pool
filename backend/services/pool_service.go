package services

import (
	"errors"
	"log"
	"sort"
	"strings"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"

	"gorm.io/gorm"
)

// 上架单状态常量（与 design.md 状态机一致）
const (
	PoolListingStatusPending  = "pending"
	PoolListingStatusApproved = "approved"
	PoolListingStatusLocked   = "locked"
	PoolListingStatusRejected = "rejected"
	PoolListingStatusOff      = "off"
	PoolListingStatusClosed   = "closed"
)

// 池详情 history 节点名
const (
	poolNodeSubmit      = "上架提交"
	poolNodeAuditPass   = "审核通过"
	poolNodeAuditReject = "审核驳回"
	poolNodeOff         = "下架"
)

// 智能推荐参数与共享池卡片查询列（列表与推荐共用，避免两处 SELECT 漂移）
const (
	poolRecommendDefaultLimit = 6
	poolRecommendMaxLimit     = 12
	assetCategoryDictCode     = "asset_category"
	poolItemSelectColumns     = `pool_listings.id AS listing_id, pool_listings.asset_id, pool_listings.org_id,
		pool_listings.condition, pool_listings.description, pool_listings.remark, pool_listings.created_at AS submitted_at,
		assets.asset_no, assets.name, assets.category_code, assets.spec, assets.photo_url, assets.location,
		orgs.name AS org_name, orgs.region`
)

// ErrPoolListingNotFound 上架单不存在
var ErrPoolListingNotFound = errors.New("上架单不存在")

// ErrPoolForbidden 跨单位操作上架单
var ErrPoolForbidden = errors.New("无权操作该单位上架单")

// PoolItemFilter 共享池检索条件
type PoolItemFilter struct {
	CategoryCode string
	Region       string
	OrgID        uint
	Condition    string
	Keyword      string
}

// PoolItemView 共享池卡片字段
type PoolItemView struct {
	ListingID    uint      `json:"listing_id"`
	AssetID      uint      `json:"asset_id"`
	AssetNo      string    `json:"asset_no"`
	Name         string    `json:"name"`
	CategoryCode string    `json:"category_code"`
	Spec         string    `json:"spec"`
	PhotoURL     string    `json:"photo_url"`
	Location     string    `json:"location"`
	OrgID        uint      `json:"org_id"`
	OrgName      string    `json:"org_name"`
	Region       string    `json:"region"`
	Condition    string    `json:"condition"`
	Description  string    `json:"description"`
	Remark       string    `json:"remark"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

// PoolRecommendation 推荐卡片：复用共享池卡片字段 + 推荐理由
type PoolRecommendation struct {
	PoolItemView
	RecommendReason string `json:"recommend_reason"`
}

// PoolRecommendResult 智能推荐结果；fallback=true 表示已降级为最新在池资产
type PoolRecommendResult struct {
	List     []PoolRecommendation `json:"list"`
	Fallback bool                 `json:"fallback"`
}

// PoolListingView 上架单列表视图（含资产与人员名称）
type PoolListingView struct {
	models.PoolListing
	AssetName       string `json:"asset_name"`
	AssetNo         string `json:"asset_no"`
	OrgName         string `json:"org_name"`
	SubmittedByName string `json:"submitted_by_name"`
	AuditedByName   string `json:"audited_by_name"`
}

// PoolHistoryNode 池详情流转节点
type PoolHistoryNode struct {
	Node         string `json:"node"`
	OperatorName string `json:"operator_name"`
	OperatedAt   string `json:"operated_at"`
	Remark       string `json:"remark"`
}

// poolHistoryEntry 排序用内部结构
type poolHistoryEntry struct {
	at   time.Time
	node PoolHistoryNode
}

// PoolItemDetail 共享池资产详情（完整档案 + 流转历史）
type PoolItemDetail struct {
	Listing models.PoolListing `json:"listing"`
	Asset   models.Asset       `json:"asset"`
	OrgName string             `json:"org_name"`
	History []PoolHistoryNode  `json:"history"`
}

// CreatePoolListing 提交上架申请：本单位 + 闲置 + 无进行中上架单
func CreatePoolListing(userID, assetID uint, condition, description string) (*models.PoolListing, error) {
	asset, err := GetAsset(assetID, userID, false)
	if err != nil {
		return nil, err
	}
	if asset.Status != AssetStatusIdle {
		return nil, errors.New("仅闲置资产可上架")
	}

	var count int64
	if err := database.DB.Model(&models.PoolListing{}).
		Where("asset_id = ? AND status IN ?", assetID,
			[]string{PoolListingStatusPending, PoolListingStatusApproved, PoolListingStatusLocked}).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("该资产已在上架流程中")
	}

	activeAssetID := assetID
	listing := &models.PoolListing{
		AssetID:       assetID,
		OrgID:         asset.OrgID,
		Status:        PoolListingStatusPending,
		ActiveAssetID: &activeAssetID,
		Condition:     condition,
		Description:   description,
		SubmittedBy:   userID,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(listing).Error; err != nil {
			// 并发下由 active_asset_id 唯一索引兜底
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return errors.New("该资产已在上架流程中")
			}
			return err
		}
		return SendNoticeByPermissionTx(tx, "pools:audit", 0,
			"待审核上架申请",
			"资产「"+asset.Name+"」提交上架申请，请及时审核",
			NoticeTypePoolAudited, NoticeRelatedPoolListing, listing.ID)
	})
	if err != nil {
		return nil, err
	}
	return listing, nil
}

// AuditPoolListing 一级审核：仅 pending 可审；通过置 approved，驳回置 rejected 并清空 active_asset_id
func AuditPoolListing(userID, listingID uint, action, remark string) error {
	var listing models.PoolListing
	if err := database.DB.First(&listing, listingID).Error; err != nil {
		return ErrPoolListingNotFound
	}
	if listing.Status != PoolListingStatusPending {
		return errors.New("该上架单已审核")
	}

	var approve bool
	switch action {
	case "approve":
		approve = true
	case "reject":
		if strings.TrimSpace(remark) == "" {
			return errors.New("请填写驳回理由")
		}
	default:
		return errors.New("无效的审核动作")
	}

	var asset models.Asset
	if err := database.DB.First(&asset, listing.AssetID).Error; err != nil {
		return errors.New("资产不存在")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"audited_by":   userID,
		"audited_at":   now,
		"audit_remark": remark,
	}
	if approve {
		updates["status"] = PoolListingStatusApproved
	} else {
		updates["status"] = PoolListingStatusRejected
		updates["active_asset_id"] = nil
	}

	title := "上架审核通过"
	content := "资产「" + asset.Name + "」已通过上架审核，已进入共享池"
	if !approve {
		title = "上架审核驳回"
		content = "资产「" + asset.Name + "」上架申请被驳回：" + remark
	}

	return database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&listing).Updates(updates).Error; err != nil {
			return err
		}
		return SendNoticeTx(tx, listing.SubmittedBy, title, content,
			NoticeTypePoolAudited, NoticeRelatedPoolListing, listing.ID)
	})
}

// OffPoolListing 下架：仅 approved → off，并释放该资产的上架并发锁
func OffPoolListing(userID uint, isAdmin bool, listingID uint) error {
	var listing models.PoolListing
	if err := database.DB.First(&listing, listingID).Error; err != nil {
		return ErrPoolListingNotFound
	}
	if !isAdmin {
		orgID, err := resolveOrgID(userID)
		if err != nil {
			return err
		}
		if listing.OrgID != orgID {
			return ErrPoolForbidden
		}
	}
	if listing.Status != PoolListingStatusApproved {
		return errors.New("当前状态不允许该操作")
	}

	return database.DB.Model(&listing).Updates(map[string]interface{}{
		"status":          PoolListingStatusOff,
		"active_asset_id": nil,
	}).Error
}

// poolItemBaseQuery 共享池卡片基础查询：仅 approved 上架单，联表资产与单位
func poolItemBaseQuery() *gorm.DB {
	return database.DB.Table("pool_listings").
		Joins("JOIN assets ON assets.id = pool_listings.asset_id").
		Joins("LEFT JOIN orgs ON orgs.id = pool_listings.org_id").
		Where("pool_listings.status = ?", PoolListingStatusApproved)
}

// scanPoolItems 按上架时间倒序取共享池卡片（limit 必须 > 0，由调用方保证）
func scanPoolItems(query *gorm.DB, limit int) ([]PoolItemView, error) {
	var list []PoolItemView
	if err := query.Select(poolItemSelectColumns).
		Order("pool_listings.created_at DESC, pool_listings.id DESC").
		Limit(limit).
		Scan(&list).Error; err != nil {
		return nil, err
	}
	if list == nil {
		list = []PoolItemView{}
	}
	return list, nil
}

// GetPoolItems 共享池检索：仅 approved 上架单，按类别/地区/单位/成色/关键词筛选
func GetPoolItems(page, pageSize int, filter PoolItemFilter) ([]PoolItemView, int64, error) {
	base := poolItemBaseQuery()

	if filter.CategoryCode != "" {
		base = base.Where("assets.category_code = ?", filter.CategoryCode)
	}
	if filter.Region != "" {
		base = base.Where("orgs.region = ?", filter.Region)
	}
	if filter.OrgID > 0 {
		base = base.Where("pool_listings.org_id = ?", filter.OrgID)
	}
	if filter.Condition != "" {
		base = base.Where("pool_listings.condition = ?", filter.Condition)
	}
	if filter.Keyword != "" {
		kw := "%" + filter.Keyword + "%"
		base = base.Where("assets.name LIKE ? OR assets.spec LIKE ? OR assets.remark LIKE ?", kw, kw, kw)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []PoolItemView
	err := base.Select(poolItemSelectColumns).
		Order("pool_listings.id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Scan(&list).Error
	if err != nil {
		return nil, 0, err
	}
	if list == nil {
		list = []PoolItemView{}
	}
	return list, total, nil
}

// RecommendPoolItems 智能推荐（design D9）：按本单位历史申请的类别 Top3 推荐同类别在池资产，
// 排除本单位；无历史或同类别无结果时降级为最新在池资产，并标记 fallback。
func RecommendPoolItems(userID uint, limit int) (*PoolRecommendResult, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = poolRecommendDefaultLimit
	}
	if limit > poolRecommendMaxLimit {
		limit = poolRecommendMaxLimit
	}

	result := &PoolRecommendResult{List: make([]PoolRecommendation, 0, limit)}

	// 历史申请类别 Top3（按调入单位统计，不含空类别）
	type categoryStat struct {
		CategoryCode string `gorm:"column:category_code"`
		Count        int64  `gorm:"column:cnt"`
	}
	var stats []categoryStat
	if err := database.DB.Table("transfers").
		Select("assets.category_code AS category_code, COUNT(*) AS cnt").
		Joins("JOIN assets ON assets.id = transfers.asset_id").
		Where("transfers.to_org_id = ? AND assets.category_code <> ''", orgID).
		Group("assets.category_code").
		Order("cnt DESC, assets.category_code ASC").
		Limit(3).
		Scan(&stats).Error; err != nil {
		return nil, err
	}

	if len(stats) > 0 {
		codes := make([]string, 0, len(stats))
		for _, stat := range stats {
			codes = append(codes, stat.CategoryCode)
		}
		items, err := scanPoolItems(poolItemBaseQuery().
			Where("pool_listings.org_id <> ?", orgID).
			Where("assets.category_code IN ?", codes), limit)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			names := loadCategoryNameMap(codes)
			for _, item := range items {
				result.List = append(result.List, PoolRecommendation{
					PoolItemView:    item,
					RecommendReason: names[item.CategoryCode],
				})
			}
			return result, nil
		}
	}

	// 降级：最新在池资产（排除本单位）
	items, err := scanPoolItems(poolItemBaseQuery().Where("pool_listings.org_id <> ?", orgID), limit)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		result.List = append(result.List, PoolRecommendation{PoolItemView: item})
	}
	result.Fallback = true
	return result, nil
}

// loadCategoryNameMap 按类别码取中文名（字典缺失时返回空映射，不阻断推荐）
func loadCategoryNameMap(codes []string) map[string]string {
	result := make(map[string]string, len(codes))
	if len(codes) == 0 {
		return result
	}
	var dictType models.DictType
	if err := database.DB.Where("code = ?", assetCategoryDictCode).First(&dictType).Error; err != nil {
		return result
	}
	var items []models.DictItem
	if err := database.DB.Where("dict_type_id = ? AND value IN ?", dictType.ID, codes).
		Find(&items).Error; err != nil {
		log.Printf("加载资产类别名称失败: %v", err)
		return result
	}
	for _, item := range items {
		result[item.Value] = item.Label
	}
	return result
}

// GetPoolItemDetail 共享池资产详情：:id 同时兼容上架单 ID 与资产 ID（仅 approved 可见）
func GetPoolItemDetail(id uint) (*PoolItemDetail, error) {
	var listing models.PoolListing
	err := database.DB.Where("id = ? AND status = ?", id, PoolListingStatusApproved).First(&listing).Error
	if err != nil {
		err = database.DB.Where("asset_id = ? AND status = ?", id, PoolListingStatusApproved).First(&listing).Error
	}
	if err != nil {
		return nil, ErrPoolListingNotFound
	}

	var asset models.Asset
	if err := database.DB.First(&asset, listing.AssetID).Error; err != nil {
		return nil, ErrAssetNotFound
	}

	detail := &PoolItemDetail{Listing: listing, Asset: asset}
	var org models.Org
	if err := database.DB.Select("name").First(&org, listing.OrgID).Error; err == nil {
		detail.OrgName = org.Name
	}

	history, err := buildPoolHistory(asset.ID)
	if err != nil {
		return nil, err
	}
	detail.History = history
	return detail, nil
}

// GetPoolListingList 上架单列表：scope=mine（我提交）/pending（待审核，跨单位）/all（本单位，超管全量）
func GetPoolListingList(userID uint, isAdmin bool, page, pageSize int, scope, status string) ([]PoolListingView, int64, error) {
	query := database.DB.Model(&models.PoolListing{})

	switch scope {
	case "mine":
		query = query.Where("submitted_by = ?", userID)
	case "pending":
		query = query.Where("status = ?", PoolListingStatusPending)
	default:
		orgID, err := resolveOrgID(userID)
		if err != nil && !isAdmin {
			return nil, 0, err
		}
		if !isAdmin && orgID > 0 {
			query = query.Where("org_id = ?", orgID)
		}
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var listings []models.PoolListing
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&listings).Error; err != nil {
		return nil, 0, err
	}
	if len(listings) == 0 {
		return []PoolListingView{}, total, nil
	}

	assetIDs := make([]uint, 0, len(listings))
	orgIDs := make([]uint, 0, len(listings))
	userIDs := make([]uint, 0, len(listings)*2)
	for _, listing := range listings {
		assetIDs = append(assetIDs, listing.AssetID)
		orgIDs = append(orgIDs, listing.OrgID)
		userIDs = append(userIDs, listing.SubmittedBy, listing.AuditedBy)
	}

	assetMap := loadAssetMap(assetIDs)
	orgMap := loadOrgNameMap(orgIDs)
	userMap := loadUserNameMap(userIDs)

	views := make([]PoolListingView, 0, len(listings))
	for _, listing := range listings {
		view := PoolListingView{PoolListing: listing}
		if asset, ok := assetMap[listing.AssetID]; ok {
			view.AssetName = asset.Name
			view.AssetNo = asset.AssetNo
		}
		view.OrgName = orgMap[listing.OrgID]
		view.SubmittedByName = userMap[listing.SubmittedBy]
		view.AuditedByName = userMap[listing.AuditedBy]
		views = append(views, view)
	}
	return views, total, nil
}

// buildPoolHistory 组装资产流转节点：上架提交/审核/下架（取自上架单）+ 调剂各节点（取自 transfer_flows）
func buildPoolHistory(assetID uint) ([]PoolHistoryNode, error) {
	var listings []models.PoolListing
	if err := database.DB.Where("asset_id = ?", assetID).Order("id ASC").Find(&listings).Error; err != nil {
		return nil, err
	}

	var transfers []models.Transfer
	if err := database.DB.Where("asset_id = ?", assetID).Order("id ASC").Find(&transfers).Error; err != nil {
		return nil, err
	}
	transferIDs := make([]uint, 0, len(transfers))
	for _, transfer := range transfers {
		transferIDs = append(transferIDs, transfer.ID)
	}

	var flows []models.TransferFlow
	if len(transferIDs) > 0 {
		if err := database.DB.Where("transfer_id IN ?", transferIDs).
			Order("id ASC").Find(&flows).Error; err != nil {
			return nil, err
		}
	}

	userIDs := make([]uint, 0)
	for _, listing := range listings {
		userIDs = append(userIDs, listing.SubmittedBy, listing.AuditedBy)
	}
	userIDs = append(userIDs, flowOperatorIDs(flows)...)
	userMap := loadUserNameMap(userIDs)

	entries := make([]poolHistoryEntry, 0, len(listings)*3+len(flows))
	for _, listing := range listings {
		entries = append(entries, poolHistoryEntry{
			at: listing.CreatedAt,
			node: PoolHistoryNode{
				Node:         poolNodeSubmit,
				OperatorName: userMap[listing.SubmittedBy],
				OperatedAt:   formatHistoryTime(listing.CreatedAt),
				Remark:       listing.Description,
			},
		})
		if listing.AuditedAt != nil {
			node := poolNodeAuditPass
			if listing.Status == PoolListingStatusRejected {
				node = poolNodeAuditReject
			}
			entries = append(entries, poolHistoryEntry{
				at: *listing.AuditedAt,
				node: PoolHistoryNode{
					Node:         node,
					OperatorName: userMap[listing.AuditedBy],
					OperatedAt:   formatHistoryTime(*listing.AuditedAt),
					Remark:       listing.AuditRemark,
				},
			})
		}
		// 下架无独立操作人/时间字段，以上架单更新时间近似记录
		if listing.Status == PoolListingStatusOff {
			entries = append(entries, poolHistoryEntry{
				at: listing.UpdatedAt,
				node: PoolHistoryNode{
					Node:       poolNodeOff,
					OperatedAt: formatHistoryTime(listing.UpdatedAt),
				},
			})
		}
	}
	for _, flow := range flows {
		entries = append(entries, poolHistoryEntry{
			at: flow.CreatedAt,
			node: PoolHistoryNode{
				Node:         transferFlowNodeLabel(flow.Node),
				OperatorName: flow.OperatorName,
				OperatedAt:   formatHistoryTime(flow.CreatedAt),
				Remark:       flow.Remark,
			},
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].at.Before(entries[j].at)
	})
	history := make([]PoolHistoryNode, 0, len(entries))
	for _, entry := range entries {
		history = append(history, entry.node)
	}
	return history, nil
}

// transferFlowNodeLabel 调剂流转节点中文名
func transferFlowNodeLabel(node string) string {
	switch node {
	case "submit":
		return "提交调剂申请"
	case "from_confirm":
		return "调出单位确认"
	case "audit_pass":
		return "调剂审批通过"
	case "audit_reject":
		return "调剂审批驳回"
	case "sign":
		return "调入方签收"
	case "cancel":
		return "申请人撤回"
	case "pool_audit":
		return "上架审核"
	default:
		return node
	}
}

// flowOperatorIDs 收集流转节点操作人 ID
func flowOperatorIDs(flows []models.TransferFlow) []uint {
	ids := make([]uint, 0, len(flows))
	for _, flow := range flows {
		if flow.OperatorID > 0 {
			ids = append(ids, flow.OperatorID)
		}
	}
	return ids
}

// formatHistoryTime 统一时间展示格式（D14：日期用字符串）
func formatHistoryTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// loadAssetMap 批量加载资产
func loadAssetMap(ids []uint) map[uint]models.Asset {
	result := make(map[uint]models.Asset)
	if len(ids) == 0 {
		return result
	}
	var assets []models.Asset
	if err := database.DB.Where("id IN ?", ids).Find(&assets).Error; err != nil {
		log.Printf("批量加载资产失败: %v", err)
		return result
	}
	for _, asset := range assets {
		result[asset.ID] = asset
	}
	return result
}

// loadOrgNameMap 批量加载单位名称
func loadOrgNameMap(ids []uint) map[uint]string {
	result := make(map[uint]string)
	if len(ids) == 0 {
		return result
	}
	var orgs []models.Org
	if err := database.DB.Select("id", "name").Where("id IN ?", ids).Find(&orgs).Error; err != nil {
		log.Printf("批量加载单位失败: %v", err)
		return result
	}
	for _, org := range orgs {
		result[org.ID] = org.Name
	}
	return result
}

// loadUserNameMap 批量加载操作人显示名（RealName 优先，回退 Username）
func loadUserNameMap(ids []uint) map[uint]string {
	result := make(map[uint]string)
	if len(ids) == 0 {
		return result
	}
	var users []models.User
	if err := database.DB.Select("id", "real_name", "username").
		Where("id IN ?", ids).Find(&users).Error; err != nil {
		log.Printf("批量加载用户失败: %v", err)
		return result
	}
	for _, user := range users {
		name := user.RealName
		if name == "" {
			name = user.Username
		}
		result[user.ID] = name
	}
	return result
}
