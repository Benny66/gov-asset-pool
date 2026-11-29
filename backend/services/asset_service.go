package services

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// 资产状态常量（与 design.md 状态机一致）
const (
	AssetStatusInUse         = "in_use"
	AssetStatusIdle          = "idle"
	AssetStatusTransferring  = "transferring"
	AssetStatusTransferred   = "transferred_out"
	AssetStatusScrapped      = "scrapped"
	AssetImportMaxRows       = 2000
	AssetImportMaxFileSize   = 10 * 1024 * 1024
	AssetPhotoMaxSize        = 5 * 1024 * 1024
	AssetPhotosMaxCount      = 9
	AssetBatchStatusMaxCount = 100
	assetUploadDir           = "static/uploads"
	assetUploadURLPrefix     = "/static/uploads/"
	assetImportTemplateSheet = "资产导入模板"
	assetExportSheet         = "资产台账"
	// assetCategoryFieldsDictCode 分类专属字段模板字典类型（design D2）
	assetCategoryFieldsDictCode = "asset_category_fields"
)

// 资产相关哨兵错误，由 controller 转成对应业务码
var (
	ErrAssetForbidden = errors.New("无权操作该单位资产")
	ErrAssetNotFound  = errors.New("资产不存在")
)

// AssetImportHeaders 导入模板与导出共用的列头（顺序即列序，禁止两处各写一份）
var AssetImportHeaders = []string{
	"资产名称", "资产类别", "规格型号", "购置日期", "原值",
	"存放地点", "使用部门", "资产编号", "SN 序列号", "标签", "备注",
}

// AssetListFilter 资产列表筛选条件
type AssetListFilter struct {
	Keyword      string
	Status       string
	CategoryCode string
	OrgID        uint
	// LocationID / DeptID 按主数据 ID 等值筛选（design D10：仅 ID，0 表示不筛选）。
	// 列表、导出、报表台账共用同一条件，保证「导出即当前筛选视图」。
	LocationID uint
	DeptID     uint
}

// AssetImportError 导入失败行
type AssetImportError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

// AssetImportResult 导入结果（合法行入库，非法行返回行号与原因）
type AssetImportResult struct {
	SuccessCount int                `json:"success_count"`
	FailCount    int                `json:"fail_count"`
	Errors       []AssetImportError `json:"errors"`
}

// AssetCategoryField 分类专属字段模板项（对应字典 asset_category_fields 的 remark）。
// type 仅支持 text/number/select；select 必须携带 options。
type AssetCategoryField struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Unit     string   `json:"unit"`
	Options  []string `json:"options,omitempty"`
}

// AssetImportPreviewRow 导入预览的逐行结果
type AssetImportPreviewRow struct {
	Row          int      `json:"row"`
	Name         string   `json:"name"`
	AssetNo      string   `json:"asset_no"`
	CategoryCode string   `json:"category_code"`
	Valid        bool     `json:"valid"`
	Errors       []string `json:"errors"`
}

// AssetImportPreview 导入预览结果（只解析不写库）
type AssetImportPreview struct {
	Total        int                     `json:"total"`
	ValidCount   int                     `json:"valid_count"`
	InvalidCount int                     `json:"invalid_count"`
	Rows         []AssetImportPreviewRow `json:"rows"`
}

// AssetBatchStatusSkipped 批量状态变更中被跳过的行及原因
type AssetBatchStatusSkipped struct {
	ID      uint   `json:"id"`
	AssetNo string `json:"asset_no"`
	Reason  string `json:"reason"`
}

// AssetBatchStatusResult 批量状态变更结果（逐行独立，单行失败不回滚）
type AssetBatchStatusResult struct {
	SuccessCount int                       `json:"success_count"`
	Skipped      []AssetBatchStatusSkipped `json:"skipped"`
}

// PublicAsset 公开详情最小披露字段（不含原值、SN、购置日期）
type PublicAsset struct {
	Name         string `json:"name"`
	AssetNo      string `json:"asset_no"`
	CategoryCode string `json:"category_code"`
	Spec         string `json:"spec"`
	Status       string `json:"status"`
	OrgName      string `json:"org_name"`
	Location     string `json:"location"`
	PhotoURL     string `json:"photo_url"`
	Tags         string `json:"tags"`
	Remark       string `json:"remark"`
}

// assetImportRow 导入行原始数据（由 xlsx 解析得到）
type assetImportRow struct {
	Name          string
	CategoryCode  string
	Spec          string
	PurchaseDate  string
	OriginalValue string
	Location      string
	UseDept       string
	AssetNo       string
	SN            string
	Tags          string
	Remark        string
}

// resolveOrgID 取当前登录账号所属单位
func resolveOrgID(userID uint) (uint, error) {
	var user models.User
	if err := database.DB.Select("id", "org_id").First(&user, userID).Error; err != nil {
		return 0, errors.New("用户不存在")
	}
	if user.OrgID == 0 {
		return 0, errors.New("当前账号未归属单位，请联系管理员")
	}
	return user.OrgID, nil
}

// checkAssetAccess 校验资产归属：跨单位且非超管返回 ErrAssetForbidden
func checkAssetAccess(asset *models.Asset, orgID uint, isAdmin bool) error {
	if !isAdmin && asset.OrgID != orgID {
		return ErrAssetForbidden
	}
	return nil
}

// buildAssetListQuery 资产列表/导出共用的筛选条件（scopeOrgID>0 时按单位过滤）。
// 列表、导出、报表台账都走这里，保证「导出即当前筛选视图」。
func buildAssetListQuery(scopeOrgID uint, filter AssetListFilter) *gorm.DB {
	query := database.DB.Model(&models.Asset{})
	if scopeOrgID > 0 {
		query = query.Where("org_id = ?", scopeOrgID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.CategoryCode != "" {
		query = query.Where("category_code = ?", filter.CategoryCode)
	}
	// 地点/部门按 ID 等值筛选（design D10）：跨单位按同一 ID 筛选没有语义，
	// 故不在这里推导单位关系，作用域由 scopeOrgID 决定；无 ID（0）时不加条件。
	if filter.LocationID > 0 {
		query = query.Where("location_id = ?", filter.LocationID)
	}
	if filter.DeptID > 0 {
		query = query.Where("dept_id = ?", filter.DeptID)
	}
	if filter.Keyword != "" {
		kw := "%" + filter.Keyword + "%"
		query = query.Where("name LIKE ? OR asset_no LIKE ? OR spec LIKE ? OR sn LIKE ?", kw, kw, kw, kw)
	}
	return query
}

// GetAssetList 资产分页列表（默认本单位，超管可按 org_id 指定）
func GetAssetList(userID uint, isAdmin bool, page, pageSize int, filter AssetListFilter) ([]models.Asset, int64, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, 0, err
	}

	scopeOrgID := orgID
	if isAdmin && filter.OrgID > 0 {
		scopeOrgID = filter.OrgID
	}

	var list []models.Asset
	var total int64
	query := buildAssetListQuery(scopeOrgID, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetAsset 资产详情（跨单位 403）
func GetAsset(id, userID uint, isAdmin bool) (*models.Asset, error) {
	var asset models.Asset
	if err := database.DB.First(&asset, id).Error; err != nil {
		return nil, ErrAssetNotFound
	}
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}
	if err := checkAssetAccess(&asset, orgID, isAdmin); err != nil {
		return nil, err
	}
	return &asset, nil
}

// AssetHistoryNode 资产详情流转节点（前端直接渲染 action_label，无需维护映射表）
type AssetHistoryNode struct {
	Action       string `json:"action"`
	ActionLabel  string `json:"action_label"`
	OperatorName string `json:"operator_name"`
	OperatedAt   string `json:"operated_at"`
	Remark       string `json:"remark"`
}

// AssetDetail 资产详情（档案字段与 history 同级）
type AssetDetail struct {
	models.Asset
	History []AssetHistoryNode `json:"history"`
}

// GetAssetDetail 资产详情 + 流转历史（跨单位 403，与 GetAsset 同权限口径）
func GetAssetDetail(id, userID uint, isAdmin bool) (*AssetDetail, error) {
	asset, err := GetAsset(id, userID, isAdmin)
	if err != nil {
		return nil, err
	}
	history, err := buildAssetHistory(asset)
	if err != nil {
		return nil, err
	}
	return &AssetDetail{Asset: *asset, History: history}, nil
}

// assetHistoryEntry 排序用中间结构
type assetHistoryEntry struct {
	at   time.Time
	node AssetHistoryNode
}

// buildAssetHistory 汇总资产流转历史：登记/状态变更 + 上架单节点 + 调剂流转节点，按时间正序。
//
// 「标记闲置/恢复使用/报废」优先取操作日志（PUT /api/assets/:id/status 的请求体），
// 因为资产表本身只有当前状态与 updated_at，无法还原历次变更；若日志缺失（如历史数据、
// 服务层直接调用），对已上架资产补一条「标记闲置」节点（上架前提必为闲置），操作人留空不编造。
func buildAssetHistory(asset *models.Asset) ([]AssetHistoryNode, error) {
	entries := make([]assetHistoryEntry, 0, 8)
	entries = append(entries, assetHistoryEntry{
		at: asset.CreatedAt,
		node: AssetHistoryNode{
			Action:      "create",
			ActionLabel: "登记入库",
			OperatedAt:  formatHistoryTime(asset.CreatedAt),
		},
	})

	// 状态变更节点：来自操作日志
	statusLogs, err := loadAssetStatusLogs(asset.ID)
	if err != nil {
		return nil, err
	}
	statusUserIDs := make([]uint, 0, len(statusLogs))
	for _, item := range statusLogs {
		statusUserIDs = append(statusUserIDs, item.userID)
	}
	statusUsers := loadUserNameMap(statusUserIDs)
	for _, item := range statusLogs {
		entries = append(entries, assetHistoryEntry{
			at: item.at,
			node: AssetHistoryNode{
				Action:       item.action,
				ActionLabel:  item.label,
				OperatorName: statusUsers[item.userID],
				OperatedAt:   formatHistoryTime(item.at),
			},
		})
	}

	// 上架单节点
	var listings []models.PoolListing
	if err := database.DB.Where("asset_id = ?", asset.ID).Order("id ASC").Find(&listings).Error; err != nil {
		return nil, err
	}
	listingUserIDs := make([]uint, 0, len(listings)*2)
	for _, listing := range listings {
		listingUserIDs = append(listingUserIDs, listing.SubmittedBy, listing.AuditedBy)
	}
	listingUsers := loadUserNameMap(listingUserIDs)

	// 无状态变更日志但已进入过池：补「标记闲置」（上架前提），时间与上架提交同刻、排在其前
	if len(listings) > 0 && !hasIdleNode(statusLogs) {
		entries = append(entries, assetHistoryEntry{
			at: listings[0].CreatedAt,
			node: AssetHistoryNode{
				Action:      "mark_idle",
				ActionLabel: "标记闲置",
				OperatedAt:  formatHistoryTime(listings[0].CreatedAt),
				Remark:      "上架前资产已处于闲置状态",
			},
		})
	}

	for _, listing := range listings {
		entries = append(entries, assetHistoryEntry{
			at: listing.CreatedAt,
			node: AssetHistoryNode{
				Action:       "pool_submit",
				ActionLabel:  "提交上架",
				OperatorName: listingUsers[listing.SubmittedBy],
				OperatedAt:   formatHistoryTime(listing.CreatedAt),
				Remark:       listing.Description,
			},
		})
		if listing.AuditedAt != nil {
			action, label := "pool_audit_pass", "上架审核通过"
			if listing.Status == PoolListingStatusRejected {
				action, label = "pool_audit_reject", "上架审核驳回"
			}
			entries = append(entries, assetHistoryEntry{
				at: *listing.AuditedAt,
				node: AssetHistoryNode{
					Action:       action,
					ActionLabel:  label,
					OperatorName: listingUsers[listing.AuditedBy],
					OperatedAt:   formatHistoryTime(*listing.AuditedAt),
					Remark:       listing.AuditRemark,
				},
			})
		}
		if listing.Status == PoolListingStatusOff {
			entries = append(entries, assetHistoryEntry{
				at: listing.UpdatedAt,
				node: AssetHistoryNode{
					Action:      "pool_off",
					ActionLabel: "下架",
					OperatedAt:  formatHistoryTime(listing.UpdatedAt),
				},
			})
		}
	}

	// 调剂流转节点
	var transfers []models.Transfer
	if err := database.DB.Where("asset_id = ?", asset.ID).Order("id ASC").Find(&transfers).Error; err != nil {
		return nil, err
	}
	transferIDs := make([]uint, 0, len(transfers))
	for _, transfer := range transfers {
		transferIDs = append(transferIDs, transfer.ID)
	}
	if len(transferIDs) > 0 {
		var flows []models.TransferFlow
		if err := database.DB.Where("transfer_id IN ?", transferIDs).
			Order("created_at ASC, id ASC").Find(&flows).Error; err != nil {
			return nil, err
		}
		flowUserIDs := flowOperatorIDs(flows)
		flowUsers := loadUserNameMap(flowUserIDs)
		for _, flow := range flows {
			action, label, ok := transferNodeMeta(flow.Node)
			if !ok {
				continue
			}
			operator := flow.OperatorName
			if operator == "" {
				operator = flowUsers[flow.OperatorID]
			}
			entries = append(entries, assetHistoryEntry{
				at: flow.CreatedAt,
				node: AssetHistoryNode{
					Action:       action,
					ActionLabel:  label,
					OperatorName: operator,
					OperatedAt:   formatHistoryTime(flow.CreatedAt),
					Remark:       flow.Remark,
				},
			})
		}
	}

	// 纯档案资产（无上架、无状态日志）：至少补一条当前状态节点
	if len(listings) == 0 && len(statusLogs) == 0 {
		if node, ok := currentStatusNode(asset); ok {
			entries = append(entries, assetHistoryEntry{at: asset.UpdatedAt, node: node})
		}
	}

	sort.SliceStable(entries, func(i, j int) bool { return entries[i].at.Before(entries[j].at) })
	history := make([]AssetHistoryNode, 0, len(entries))
	for _, entry := range entries {
		history = append(history, entry.node)
	}
	return history, nil
}

// assetStatusLog 由操作日志还原出的状态变更
type assetStatusLog struct {
	at     time.Time
	action string
	label  string
	userID uint
}

// loadAssetStatusLogs 从操作日志中提取该资产的状态变更（PUT /api/assets/{id}/status）
func loadAssetStatusLogs(assetID uint) ([]assetStatusLog, error) {
	var logs []models.OperationLog
	path := fmt.Sprintf("/api/assets/%d/status", assetID)
	if err := database.DB.Where("path = ? AND method = ? AND status = ?", path, "PUT", 1).
		Order("created_at ASC, id ASC").Find(&logs).Error; err != nil {
		return nil, err
	}

	result := make([]assetStatusLog, 0, len(logs))
	for _, log := range logs {
		var body struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal([]byte(log.ReqBody), &body); err != nil {
			continue
		}
		action, label, ok := assetStatusMeta(body.Status)
		if !ok {
			continue
		}
		result = append(result, assetStatusLog{at: log.CreatedAt, action: action, label: label, userID: log.UserID})
	}
	return result, nil
}

// assetStatusMeta 状态值 → 节点动作与中文标签
func assetStatusMeta(status string) (string, string, bool) {
	switch status {
	case AssetStatusIdle:
		return "mark_idle", "标记闲置", true
	case AssetStatusInUse:
		return "restore_in_use", "恢复使用", true
	case AssetStatusScrapped:
		return "scrap", "报废", true
	default:
		return "", "", false
	}
}

// hasIdleNode 是否已存在「标记闲置/恢复使用」节点（避免重复补节点）
func hasIdleNode(logs []assetStatusLog) bool {
	for _, log := range logs {
		if log.action == "mark_idle" || log.action == "restore_in_use" {
			return true
		}
	}
	return false
}

// currentStatusNode 当前状态对应的节点（无历史数据时的兜底展示）。
// 仅覆盖 idle/scrapped：新建资产默认 in_use 并非「恢复使用」，不能凭空生成节点。
func currentStatusNode(asset *models.Asset) (AssetHistoryNode, bool) {
	if asset.Status != AssetStatusIdle && asset.Status != AssetStatusScrapped {
		return AssetHistoryNode{}, false
	}
	action, label, ok := assetStatusMeta(asset.Status)
	if !ok {
		return AssetHistoryNode{}, false
	}
	return AssetHistoryNode{
		Action:      action,
		ActionLabel: label,
		OperatedAt:  formatHistoryTime(asset.UpdatedAt),
	}, true
}

// transferNodeMeta 调剂流转节点 → 节点动作与中文标签
func transferNodeMeta(node string) (string, string, bool) {
	switch node {
	case TransferNodeSubmit:
		return "transfer_submit", "提交调剂申请", true
	case TransferNodeFromConfirm:
		return "transfer_from_confirm", "调出单位确认", true
	case TransferNodeAuditPass:
		return "transfer_audit_pass", "调剂审批通过", true
	case TransferNodeAuditReject:
		return "transfer_audit_reject", "调剂审批驳回", true
	case TransferNodeSign:
		return "transfer_sign", "签收确认", true
	case TransferNodeCancel:
		return "transfer_cancel", "申请人撤回", true
	default:
		return "", "", false
	}
}

// normalizeAssetExtraAttrs 规范化 extra_attrs：空串、非法 JSON、非对象一律降级为 {}（design D2）
func normalizeAssetExtraAttrs(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "{}"
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &obj); err != nil || obj == nil {
		return "{}"
	}
	buf, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(buf)
}

// normalizeAssetPhotos 校验并规范化 photos：JSON 字符串数组、最多 9 项、地址须为 /static/uploads/ 前缀
func normalizeAssetPhotos(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return "[]", nil
	}
	var urls []string
	if err := json.Unmarshal([]byte(raw), &urls); err != nil {
		return "", errors.New("图片列表格式不正确")
	}
	cleaned := make([]string, 0, len(urls))
	for _, item := range urls {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !strings.HasPrefix(item, assetUploadURLPrefix) {
			return "", errors.New("图片地址不合法")
		}
		cleaned = append(cleaned, item)
	}
	if len(cleaned) > AssetPhotosMaxCount {
		return "", errors.New("最多上传 9 张图片")
	}
	buf, err := json.Marshal(cleaned)
	if err != nil {
		return "", errors.New("图片列表格式不正确")
	}
	return string(buf), nil
}

// firstAssetPhoto 取 photos 首图；为空或非法返回空串
func firstAssetPhoto(photos string) string {
	var urls []string
	if err := json.Unmarshal([]byte(photos), &urls); err != nil || len(urls) == 0 {
		return ""
	}
	return urls[0]
}

// jsonTextOf 把 controller 透传的任意形态（字符串/原始 JSON/对象）统一成 JSON 文本
func jsonTextOf(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case json.RawMessage:
		return string(v)
	case nil:
		return ""
	default:
		buf, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(buf)
	}
}

// isArchivedAssetStatus 已归档（调出/报废）资产，禁止编辑与删除（design D15）
func isArchivedAssetStatus(status string) bool {
	return status == AssetStatusTransferred || status == AssetStatusScrapped
}

// resolveAssetPlaceRefs 校验资产要挂载的地点/部门引用，返回记录名称供写快照（design D6/D7）。
//
// 非空 ID 要求：记录存在且 org_id 与资产所属单位一致，否则返回对应错误；
// 刻意不校验 status——已停用记录仍可被沿用（design D10 与开放问题 5），
// 否则管理员停用一个地点后，存量资产就无法再被编辑保存。
func resolveAssetPlaceRefs(orgID uint, locationID, deptID *uint) (locationName, deptName string, err error) {
	if locationID != nil && *locationID > 0 {
		spec, specErr := placeSpecOf(PlaceKindLocation)
		if specErr != nil {
			return "", "", specErr
		}
		var row struct {
			ID    uint
			OrgID uint
			Name  string
		}
		if e := database.DB.Table(spec.Table).
			Select("id, org_id, name").
			Where("id = ?", *locationID).
			Take(&row).Error; e != nil || row.OrgID != orgID {
			return "", "", errors.New("存放地点不属于该资产所属单位")
		}
		locationName = row.Name
	}
	if deptID != nil && *deptID > 0 {
		spec, specErr := placeSpecOf(PlaceKindDepartment)
		if specErr != nil {
			return "", "", specErr
		}
		var row struct {
			ID    uint
			OrgID uint
			Name  string
		}
		if e := database.DB.Table(spec.Table).
			Select("id, org_id, name").
			Where("id = ?", *deptID).
			Take(&row).Error; e != nil || row.OrgID != orgID {
			return "", "", errors.New("使用部门不属于该资产所属单位")
		}
		deptName = row.Name
	}
	return locationName, deptName, nil
}

// resolveAssetOwnerOrg 计算新建资产的归属单位：
//   - 非超管：恒取登录账号单位，忽略传入的 org_id（沿用既有越权口径）；
//   - 超管：传了 org_id 就以它为准，先校验单位启用；未传则退回自身单位。
func resolveAssetOwnerOrg(userID uint, isAdmin bool, requestedOrgID uint) (uint, error) {
	own, err := resolveOrgID(userID)
	if !isAdmin {
		if err != nil {
			return 0, err
		}
		return own, nil
	}
	if requestedOrgID > 0 {
		if err := EnsureOrgEnabled(requestedOrgID); err != nil {
			return 0, err
		}
		return requestedOrgID, nil
	}
	if err != nil {
		return 0, err
	}
	return own, nil
}

// placeIDFromUpdate 读取 updates 中的 *ID 键，返回 (值, 是否出现)。
// nil / 0 归一为 nil，表示清空引用（design D6：出现该键才处理，未出现则不动）。
func placeIDFromUpdate(updates map[string]interface{}, key string) (*uint, bool) {
	raw, ok := updates[key]
	if !ok {
		return nil, false
	}
	switch v := raw.(type) {
	case nil:
		return nil, true
	case uint:
		if v == 0 {
			return nil, true
		}
		id := v
		return &id, true
	case int:
		if v <= 0 {
			return nil, true
		}
		id := uint(v)
		return &id, true
	case *uint:
		if v == nil || *v == 0 {
			return nil, true
		}
		return v, true
	}
	return nil, false
}

// placeNameIndex 名称 → 主数据 ID（一次性载入，供导入按名称挂接，避免逐行查库）
type placeNameIndex map[string]uint

// loadPlaceNameIndex 载入某单位下指定 kind 的全部记录名称索引（design D9：导入只挂接、不建记录）
func loadPlaceNameIndex(kind string, orgID uint) placeNameIndex {
	index := placeNameIndex{}
	if orgID == 0 {
		return index
	}
	spec, err := placeSpecOf(kind)
	if err != nil {
		return index
	}
	var rows []struct {
		ID   uint
		Name string
	}
	if err := database.DB.Table(spec.Table).Select("id, name").Where("org_id = ?", orgID).Scan(&rows).Error; err != nil {
		return index
	}
	for _, row := range rows {
		index[strings.TrimSpace(row.Name)] = row.ID
	}
	return index
}

// lookupPlaceID 按名称在索引里取 ID；空白或未命中返回 nil（未命中只保留文本快照）
func lookupPlaceID(index placeNameIndex, name string) *uint {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	id, ok := index[name]
	if !ok {
		return nil
	}
	return &id
}

// CreateAsset 新增资产：编号唯一、org_id 取登录态、状态默认在用、生成 qr_token
func CreateAsset(asset *models.Asset, userID uint) error {
	return CreateAssetInOrg(asset, userID, false, 0)
}

// CreateAssetInOrg 新增资产（可指定归属单位，供超管跨单位建档）。
// 指定地点/部门时以主数据记录名为准写快照，忽略请求里的文本（design D2/D6）。
func CreateAssetInOrg(asset *models.Asset, userID uint, isAdmin bool, orgID uint) error {
	orgID, err := resolveAssetOwnerOrg(userID, isAdmin, orgID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(asset.Name) == "" {
		return errors.New("资产名称不能为空")
	}
	if strings.TrimSpace(asset.CategoryCode) == "" {
		return errors.New("资产类别不能为空")
	}

	// 地点/部门引用校验：跨单位或不存在的 ID 直接拒绝，可见即错
	locationName, deptName, err := resolveAssetPlaceRefs(orgID, asset.LocationID, asset.DeptID)
	if err != nil {
		return err
	}
	if asset.LocationID != nil && *asset.LocationID > 0 {
		asset.Location = locationName
	} else {
		asset.LocationID = nil
	}
	if asset.DeptID != nil && *asset.DeptID > 0 {
		asset.UseDept = deptName
	} else {
		asset.DeptID = nil
	}

	// 编号为空 → 按字典规则自动生成；非空 → 沿用既有唯一校验
	autoNo := strings.TrimSpace(asset.AssetNo) == ""
	if autoNo {
		no, err := GenerateAssetNo(orgID, asset.CategoryCode)
		if err != nil {
			return err
		}
		asset.AssetNo = no
	} else {
		var count int64
		if err := database.DB.Model(&models.Asset{}).Where("asset_no = ?", asset.AssetNo).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("资产编号已存在")
		}
	}

	asset.ExtraAttrs = normalizeAssetExtraAttrs(asset.ExtraAttrs)
	photos, err := normalizeAssetPhotos(asset.Photos)
	if err != nil {
		return err
	}
	asset.Photos = photos
	// photos 非空时强制首图为主图，兼容既有 photo_url
	if first := firstAssetPhoto(photos); first != "" {
		asset.PhotoURL = first
	}

	token, err := randomHex(16)
	if err != nil {
		return err
	}
	asset.OrgID = orgID
	asset.Status = AssetStatusInUse
	asset.QRToken = token
	return createAssetWithNoRetry(asset, orgID, asset.CategoryCode, autoNo)
}

// createAssetWithNoRetry 写入资产；自动编号撞唯一索引时重新取号重试，最多 5 次。
// CreateAsset 与 ImportAssets 共用，保证两处并发行为一致。
func createAssetWithNoRetry(asset *models.Asset, orgID uint, categoryCode string, autoNo bool) error {
	if !autoNo {
		return database.DB.Create(asset).Error
	}
	for attempt := 0; attempt < 5; attempt++ {
		err := database.DB.Create(asset).Error
		if err == nil {
			return nil
		}
		if !isAssetNoUniqueErr(err) {
			return err
		}
		no, genErr := GenerateAssetNo(orgID, categoryCode)
		if genErr != nil {
			return genErr
		}
		asset.AssetNo = no
		asset.ID = 0 // Create 失败时 GORM 可能已填充主键，重置后才能重试
	}
	return ErrAssetNoConflict
}

// isAssetNoUniqueErr 识别 SQLite/MySQL 的唯一索引冲突（仅用于自动编号重试判定）
func isAssetNoUniqueErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate entry")
}

// UpdateAsset 编辑资产（asset_no/org_id/status/qr_token 不允许通过此接口修改）
func UpdateAsset(id, userID uint, isAdmin bool, updates map[string]interface{}) error {
	asset, err := GetAsset(id, userID, isAdmin)
	if err != nil {
		return err
	}
	if isArchivedAssetStatus(asset.Status) {
		return errors.New("已归档资产不可修改")
	}
	if _, ok := updates["asset_no"]; ok {
		return errors.New("资产编号不可修改")
	}
	delete(updates, "org_id")
	delete(updates, "status")
	delete(updates, "qr_token")

	if raw, ok := updates["extra_attrs"]; ok {
		updates["extra_attrs"] = normalizeAssetExtraAttrs(jsonTextOf(raw))
	}
	if raw, ok := updates["photos"]; ok {
		photos, err := normalizeAssetPhotos(jsonTextOf(raw))
		if err != nil {
			return err
		}
		updates["photos"] = photos
		// photos 非空时强制首图为主图；photos 为空则保留调用方给的 photo_url（老单图数据）
		if first := firstAssetPhoto(photos); first != "" {
			updates["photo_url"] = first
		}
	}

	// location_id / dept_id（design D6）：出现该键才处理——nil/0 清空引用与快照，
	// 正数先校验归属再写 ID，并以记录名覆盖快照（同时删除调用方传的文本键，避免双写分叉）。
	locID, locSet := placeIDFromUpdate(updates, "location_id")
	deptID, deptSet := placeIDFromUpdate(updates, "dept_id")
	if locSet || deptSet {
		locationName, deptName, err := resolveAssetPlaceRefs(asset.OrgID, locID, deptID)
		if err != nil {
			return err
		}
		if locSet {
			delete(updates, "location")
			if locID != nil {
				updates["location_id"] = *locID
				updates["location"] = locationName
			} else {
				updates["location_id"] = nil
				updates["location"] = ""
			}
		}
		if deptSet {
			delete(updates, "use_dept")
			if deptID != nil {
				updates["dept_id"] = *deptID
				updates["use_dept"] = deptName
			} else {
				updates["dept_id"] = nil
				updates["use_dept"] = ""
			}
		}
	}
	if len(updates) == 0 {
		return nil
	}
	return database.DB.Model(asset).Updates(updates).Error
}

// UpdateAssetStatus 手工状态流转：仅 in_use↔idle、in_use/idle→scrapped
func UpdateAssetStatus(id, userID uint, isAdmin bool, status string) error {
	asset, err := GetAsset(id, userID, isAdmin)
	if err != nil {
		return err
	}
	if !isManualAssetTransition(asset.Status, status) {
		return errors.New("当前状态不允许该操作")
	}
	return database.DB.Model(asset).Update("status", status).Error
}

// isManualAssetTransition 判断是否属于允许的人工流转
func isManualAssetTransition(from, to string) bool {
	switch from {
	case AssetStatusInUse:
		return to == AssetStatusIdle || to == AssetStatusScrapped
	case AssetStatusIdle:
		return to == AssetStatusInUse || to == AssetStatusScrapped
	default:
		return false
	}
}

// DeleteAsset 删除资产（已归档拒绝；有上架/调剂引用时拒绝）
func DeleteAsset(id, userID uint, isAdmin bool) error {
	asset, err := GetAsset(id, userID, isAdmin)
	if err != nil {
		return err
	}
	if isArchivedAssetStatus(asset.Status) {
		return errors.New("已归档资产不可删除")
	}

	var listingCount, transferCount int64
	if err := database.DB.Model(&models.PoolListing{}).Where("asset_id = ?", id).Count(&listingCount).Error; err != nil {
		return err
	}
	if err := database.DB.Model(&models.Transfer{}).Where("asset_id = ?", id).Count(&transferCount).Error; err != nil {
		return err
	}
	if listingCount > 0 || transferCount > 0 {
		return errors.New("该资产存在上架或调剂记录，无法删除")
	}
	return database.DB.Delete(asset).Error
}

// GetAssetQRToken 返回资产二维码 token（qr_content 由 controller 按请求 origin 拼装）
func GetAssetQRToken(id, userID uint, isAdmin bool) (string, error) {
	asset, err := GetAsset(id, userID, isAdmin)
	if err != nil {
		return "", err
	}
	return asset.QRToken, nil
}

// GetPublicAssetByToken 免登录公开详情：仅最小披露字段，无效或已报废一律返回不存在
func GetPublicAssetByToken(token string) (*PublicAsset, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrAssetNotFound
	}

	var asset models.Asset
	if err := database.DB.Where("qr_token = ?", token).First(&asset).Error; err != nil {
		return nil, ErrAssetNotFound
	}
	if asset.Status == AssetStatusScrapped {
		return nil, ErrAssetNotFound
	}

	var orgName string
	var org models.Org
	if err := database.DB.Select("name").First(&org, asset.OrgID).Error; err == nil {
		orgName = org.Name
	}

	return &PublicAsset{
		Name:         asset.Name,
		AssetNo:      asset.AssetNo,
		CategoryCode: asset.CategoryCode,
		Spec:         asset.Spec,
		Status:       asset.Status,
		OrgName:      orgName,
		Location:     asset.Location,
		PhotoURL:     asset.PhotoURL,
		Tags:         asset.Tags,
		Remark:       asset.Remark,
	}, nil
}

// GetCategoryFields 解析 asset_category_fields 字典中该类别的字段模板。
// 字典缺失、remark 为空或 JSON 非法时降级返回空数组（design D2），不阻断录入。
func GetCategoryFields(categoryCode string) []AssetCategoryField {
	fields := make([]AssetCategoryField, 0)
	categoryCode = strings.TrimSpace(categoryCode)
	if categoryCode == "" {
		return fields
	}

	var dictType models.DictType
	if err := database.DB.Where("code = ?", assetCategoryFieldsDictCode).First(&dictType).Error; err != nil {
		return fields
	}
	var item models.DictItem
	if err := database.DB.
		Where("dict_type_id = ? AND value = ? AND status = ?", dictType.ID, categoryCode, 1).
		First(&item).Error; err != nil {
		return fields
	}

	raw := strings.TrimSpace(item.Remark)
	if raw == "" {
		return fields
	}
	var parsed []AssetCategoryField
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return fields
	}
	for _, field := range parsed {
		// 过滤非法模板项：缺 key、type 不在允许集合、select 缺 options
		if strings.TrimSpace(field.Key) == "" || !isValidCategoryFieldType(field.Type) {
			continue
		}
		if field.Type == "select" && len(field.Options) == 0 {
			continue
		}
		fields = append(fields, field)
	}
	return fields
}

// isValidCategoryFieldType 模板字段类型白名单
func isValidCategoryFieldType(fieldType string) bool {
	switch fieldType {
	case "text", "number", "select":
		return true
	default:
		return false
	}
}

// MarkIdleByToken 扫码标记闲置：按 qr_token 定位资产，复用单资产状态机
// （UpdateAssetStatus 内部再做单位归属与状态校验，跨单位返回 ErrAssetForbidden）。
func MarkIdleByToken(token string, userID uint, isAdmin bool) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrAssetNotFound
	}
	var asset models.Asset
	if err := database.DB.Where("qr_token = ?", token).First(&asset).Error; err != nil {
		return ErrAssetNotFound
	}
	return UpdateAssetStatus(asset.ID, userID, isAdmin, AssetStatusIdle)
}

// SaveAssetPhoto 校验并保存资产照片，返回可直接访问的 /static/uploads/<file> 路径
func SaveAssetPhoto(filename string, size int64, src io.Reader) (string, error) {
	if size > AssetPhotoMaxSize {
		return "", errors.New("图片大小不能超过 5MB")
	}
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
	default:
		return "", errors.New("仅支持 jpg/png/webp 格式图片")
	}

	if err := os.MkdirAll(assetUploadDir, 0755); err != nil {
		return "", errors.New("创建上传目录失败")
	}
	name, err := randomHex(16)
	if err != nil {
		return "", err
	}
	dstPath := filepath.Join(assetUploadDir, name+ext)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", errors.New("保存图片失败")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(dstPath)
		return "", errors.New("保存图片失败")
	}
	return assetUploadURLPrefix + name + ext, nil
}

// BuildAssetImportTemplate 生成导入模板（列头与导出共用 AssetImportHeaders）
func BuildAssetImportTemplate() (*excelize.File, error) {
	f := excelize.NewFile()
	f.SetSheetName("Sheet1", assetImportTemplateSheet)
	for i, header := range AssetImportHeaders {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			f.Close()
			return nil, err
		}
		if err := f.SetCellValue(assetImportTemplateSheet, cell, header); err != nil {
			f.Close()
			return nil, err
		}
	}
	return f, nil
}

// ExportAssets 导出当前单位资产台账（列头与模板一致）
func ExportAssets(userID uint, isAdmin bool, filter AssetListFilter) (*excelize.File, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}
	scopeOrgID := orgID
	if isAdmin && filter.OrgID > 0 {
		scopeOrgID = filter.OrgID
	}

	var assets []models.Asset
	if err := buildAssetListQuery(scopeOrgID, filter).Order("id ASC").Find(&assets).Error; err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	f.SetSheetName("Sheet1", assetExportSheet)
	for i, header := range AssetImportHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(assetExportSheet, cell, header)
	}
	for idx, asset := range assets {
		row := idx + 2
		values := []interface{}{
			asset.Name, asset.CategoryCode, asset.Spec, asset.PurchaseDate, asset.OriginalValue,
			asset.Location, asset.UseDept, asset.AssetNo, asset.SN, asset.Tags, asset.Remark,
		}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			f.SetCellValue(assetExportSheet, cell, value)
		}
	}
	return f, nil
}

// ImportAssets 解析并导入 .xlsx：合法行入库、非法行返回行号与原因
func ImportAssets(userID uint, filename string, size int64, src io.Reader) (*AssetImportResult, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil {
		return nil, err
	}
	parsed, err := loadAssetImportRows(filename, size, src)
	if err != nil {
		return nil, err
	}

	result := &AssetImportResult{Errors: []AssetImportError{}}
	seen := make(map[string]bool)
	// 地点/部门按名称挂接：名称索引一次性载入，未命中只写文本、不创建主数据（design D9）
	locationIndex := loadPlaceNameIndex(PlaceKindLocation, orgID)
	deptIndex := loadPlaceNameIndex(PlaceKindDepartment, orgID)
	for _, item := range parsed {
		rowErrors := validateAssetImportRow(item.data, seen)
		if len(rowErrors) > 0 {
			result.FailCount++
			result.Errors = append(result.Errors, AssetImportError{Row: item.row, Message: rowErrors[0]})
			continue
		}

		assetNo := strings.TrimSpace(item.data.AssetNo)
		autoNo := assetNo == ""
		categoryCode := strings.TrimSpace(item.data.CategoryCode)
		if autoNo {
			generated, genErr := GenerateAssetNo(orgID, categoryCode)
			if genErr != nil {
				result.FailCount++
				result.Errors = append(result.Errors, AssetImportError{Row: item.row, Message: genErr.Error()})
				continue
			}
			assetNo = generated
		}

		token, err := randomHex(16)
		if err != nil {
			return nil, err
		}
		asset := &models.Asset{
			AssetNo:       assetNo,
			Name:          strings.TrimSpace(item.data.Name),
			CategoryCode:  categoryCode,
			Spec:          strings.TrimSpace(item.data.Spec),
			PurchaseDate:  strings.TrimSpace(item.data.PurchaseDate),
			OriginalValue: parseOriginalValue(item.data.OriginalValue),
			Location:      strings.TrimSpace(item.data.Location),
			UseDept:       strings.TrimSpace(item.data.UseDept),
			LocationID:    lookupPlaceID(locationIndex, item.data.Location),
			DeptID:        lookupPlaceID(deptIndex, item.data.UseDept),
			SN:            strings.TrimSpace(item.data.SN),
			Status:        AssetStatusInUse,
			Tags:          strings.TrimSpace(item.data.Tags),
			OrgID:         orgID,
			QRToken:       token,
			Remark:        strings.TrimSpace(item.data.Remark),
			ExtraAttrs:    "{}",
			Photos:        "[]",
		}
		if err := createAssetWithNoRetry(asset, orgID, categoryCode, autoNo); err != nil {
			message := "写入资产失败"
			if autoNo {
				message = err.Error() // 自动编号失败时给出可读原因（未配置规则 / 生成冲突）
			}
			result.FailCount++
			result.Errors = append(result.Errors, AssetImportError{Row: item.row, Message: message})
			continue
		}
		seen[asset.AssetNo] = true
		result.SuccessCount++
	}
	return result, nil
}

// loadAssetImportRows 读取并解析导入文件（后缀/大小/工作表/行数校验），预览与确认共用。
func loadAssetImportRows(filename string, size int64, src io.Reader) ([]parsedAssetRow, error) {
	if !strings.HasSuffix(strings.ToLower(filename), ".xlsx") {
		return nil, errors.New("仅支持 .xlsx 格式文件")
	}
	if size > AssetImportMaxFileSize {
		return nil, errors.New("文件大小不能超过 10MB")
	}

	xlsxFile, err := excelize.OpenReader(src)
	if err != nil {
		return nil, errors.New("无法解析文件，请使用导入模板")
	}
	defer xlsxFile.Close()

	sheets := xlsxFile.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("文件中没有工作表")
	}
	rows, err := xlsxFile.GetRows(sheets[0])
	if err != nil {
		return nil, errors.New("读取工作表失败")
	}

	parsed := parseAssetImportRows(rows)
	if len(parsed) > AssetImportMaxRows {
		return nil, errors.New("导入行数不能超过 2000 行")
	}
	return parsed, nil
}

// PreviewAssetImport 导入预览：复用与确认导入相同的解析器与行级校验器，只读不写库。
// 保证「预览标红 = 确认时跳过」（design D7）。
func PreviewAssetImport(userID uint, filename string, size int64, src io.Reader) (*AssetImportPreview, error) {
	if _, err := resolveOrgID(userID); err != nil {
		return nil, err
	}
	parsed, err := loadAssetImportRows(filename, size, src)
	if err != nil {
		return nil, err
	}

	preview := &AssetImportPreview{
		Total: len(parsed),
		Rows:  make([]AssetImportPreviewRow, 0, len(parsed)),
	}
	seen := make(map[string]bool)
	for _, item := range parsed {
		rowErrors := validateAssetImportRow(item.data, seen)
		valid := len(rowErrors) == 0
		if valid {
			preview.ValidCount++
			// 与 ImportAssets 一致：仅合法行参与文件内查重
			seen[item.data.AssetNo] = true
		} else {
			preview.InvalidCount++
		}
		preview.Rows = append(preview.Rows, AssetImportPreviewRow{
			Row:          item.row,
			Name:         item.data.Name,
			AssetNo:      item.data.AssetNo,
			CategoryCode: item.data.CategoryCode,
			Valid:        valid,
			Errors:       rowErrors,
		})
	}
	return preview, nil
}

// BatchUpdateAssetStatus 批量变更资产状态：逐行单位归属 + 状态机校验，
// 单行失败进 skipped 且不回滚其他行（design D8）。本期只开放「标记闲置」。
func BatchUpdateAssetStatus(userID uint, isAdmin bool, ids []uint, status string) (*AssetBatchStatusResult, error) {
	if len(ids) == 0 {
		return nil, errors.New("请选择要操作的资产")
	}
	if len(ids) > AssetBatchStatusMaxCount {
		return nil, errors.New("一次最多操作 100 条资产")
	}
	if status != AssetStatusIdle {
		return nil, errors.New("当前仅支持批量标记闲置")
	}
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}

	result := &AssetBatchStatusResult{Skipped: make([]AssetBatchStatusSkipped, 0)}
	for _, id := range ids {
		var asset models.Asset
		if err := database.DB.First(&asset, id).Error; err != nil {
			result.Skipped = append(result.Skipped, AssetBatchStatusSkipped{ID: id, Reason: "资产不存在"})
			continue
		}
		if !isAdmin && asset.OrgID != orgID {
			result.Skipped = append(result.Skipped, AssetBatchStatusSkipped{
				ID: asset.ID, AssetNo: asset.AssetNo, Reason: ErrAssetForbidden.Error(),
			})
			continue
		}
		if !isManualAssetTransition(asset.Status, status) {
			result.Skipped = append(result.Skipped, AssetBatchStatusSkipped{
				ID: asset.ID, AssetNo: asset.AssetNo, Reason: "当前状态不允许该操作",
			})
			continue
		}
		if err := database.DB.Model(&asset).Update("status", status).Error; err != nil {
			result.Skipped = append(result.Skipped, AssetBatchStatusSkipped{
				ID: asset.ID, AssetNo: asset.AssetNo, Reason: "更新状态失败",
			})
			continue
		}
		result.SuccessCount++
	}
	return result, nil
}

// parsedAssetRow 带 sheet 行号的导入行
type parsedAssetRow struct {
	row  int
	data assetImportRow
}

// parseAssetImportRows 跳过表头与全空行，按列序映射为导入行
func parseAssetImportRows(rows [][]string) []parsedAssetRow {
	out := make([]parsedAssetRow, 0, len(rows))
	for i, row := range rows {
		if i == 0 {
			continue // 首行表头
		}
		cell := func(idx int) string {
			if idx < len(row) {
				return strings.TrimSpace(row[idx])
			}
			return ""
		}
		data := assetImportRow{
			Name:          cell(0),
			CategoryCode:  cell(1),
			Spec:          cell(2),
			PurchaseDate:  cell(3),
			OriginalValue: cell(4),
			Location:      cell(5),
			UseDept:       cell(6),
			AssetNo:       cell(7),
			SN:            cell(8),
			Tags:          cell(9),
			Remark:        cell(10),
		}
		if data.Name == "" && data.AssetNo == "" && data.CategoryCode == "" && data.Spec == "" &&
			data.PurchaseDate == "" && data.OriginalValue == "" && data.Location == "" &&
			data.UseDept == "" && data.SN == "" && data.Tags == "" && data.Remark == "" {
			continue
		}
		out = append(out, parsedAssetRow{row: i + 1, data: data})
	}
	return out
}

// validateAssetImportRow 行级校验：名称/编号必填，编号不得重复（库内或文件内），
// 购置日期须为 YYYY-MM-DD、原值须为数字。导入预览与确认导入共用本校验器（design D7）。
func validateAssetImportRow(data assetImportRow, seen map[string]bool) []string {
	messages := make([]string, 0, 3)
	if data.Name == "" {
		messages = append(messages, "资产名称不能为空")
	}
	if data.AssetNo == "" {
		// 空编号由规则自动生成；规则缺失时该行必须标红（预览与确认共用本校验器）
		if !AssetNoRuleConfigured() {
			messages = append(messages, "未配置编码规则，请手动填写资产编号")
		}
	}
	if data.AssetNo != "" {
		if seen[data.AssetNo] {
			messages = append(messages, "资产编号已存在")
		} else {
			var count int64
			if err := database.DB.Model(&models.Asset{}).Where("asset_no = ?", data.AssetNo).Count(&count).Error; err != nil {
				messages = append(messages, "校验资产编号失败")
			} else if count > 0 {
				messages = append(messages, "资产编号已存在")
			}
		}
	}
	if data.PurchaseDate != "" {
		if _, err := time.Parse("2006-01-02", data.PurchaseDate); err != nil {
			messages = append(messages, "购置日期格式应为 YYYY-MM-DD")
		}
	}
	if data.OriginalValue != "" {
		if _, err := strconv.ParseFloat(data.OriginalValue, 64); err != nil {
			messages = append(messages, "原值必须为数字")
		}
	}
	return messages
}

// parseOriginalValue 原值解析，非法或为空按 0 处理
func parseOriginalValue(raw string) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0
	}
	return v
}

// randomHex 生成 n 字节随机数的十六进制串（n=16 即 32 位）
func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.New("生成随机标识失败")
	}
	return hex.EncodeToString(buf), nil
}
