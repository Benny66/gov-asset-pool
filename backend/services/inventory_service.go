package services

import (
	"errors"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// 盘点状态与盘点结果常量（与 design.md 状态机一致）
const (
	InventoryStatusOngoing  = "ongoing"
	InventoryStatusFinished = "finished"
	InventoryResultPending  = "pending"
	InventoryResultPresent  = "present"
	InventoryResultMissing  = "missing"
	InventoryResultDamaged  = "damaged"
	inventoryExportSheet    = "盘点清单"
)

// 盘点相关哨兵错误，由 controller 转成对应业务码
var (
	ErrInventoryForbidden = errors.New("无权操作该单位盘点任务")
	ErrInventoryNotFound  = errors.New("盘点任务不存在")
)

// inventoryExportHeaders 盘点清单导出列头
var inventoryExportHeaders = []string{
	"资产编号", "资产名称", "资产类别", "规格型号", "存放地点", "使用部门",
	"盘点结果", "盘点人", "盘点时间", "备注",
}

// InventoryItemView 盘点项 + 资产展示字段
type InventoryItemView struct {
	models.InventoryItem
	AssetName    string `json:"asset_name"`
	AssetNo      string `json:"asset_no"`
	CategoryCode string `json:"category_code"`
	Spec         string `json:"spec"`
	Location     string `json:"location"`
	UseDept      string `json:"use_dept"`
}

// GetInventoryList 盘点任务分页列表（默认本单位，超管可按 org_id 指定）
func GetInventoryList(userID uint, isAdmin bool, page, pageSize int, keyword string, queryOrgID uint) ([]models.InventoryTask, int64, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, 0, err
	}
	scopeOrgID := orgID
	if isAdmin && queryOrgID > 0 {
		scopeOrgID = queryOrgID
	}

	var list []models.InventoryTask
	var total int64
	query := database.DB.Model(&models.InventoryTask{})
	if scopeOrgID > 0 {
		query = query.Where("org_id = ?", scopeOrgID)
	}
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CreateInventoryTask 创建盘点任务并快照本单位资产（每资产一条盘点项，result=pending）
func CreateInventoryTask(userID uint, name, remark string) (*models.InventoryTask, error) {
	if name == "" {
		return nil, errors.New("任务名称不能为空")
	}
	orgID, err := resolveOrgID(userID)
	if err != nil {
		return nil, err
	}

	task := &models.InventoryTask{
		Name:      name,
		OrgID:     orgID,
		Status:    InventoryStatusOngoing,
		CreatedBy: userID,
		Remark:    remark,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var assets []models.Asset
		if err := tx.Where("org_id = ?", orgID).Order("id ASC").Find(&assets).Error; err != nil {
			return err
		}
		task.TotalCount = len(assets)
		if err := tx.Create(task).Error; err != nil {
			return err
		}
		if len(assets) == 0 {
			return nil
		}
		items := make([]models.InventoryItem, 0, len(assets))
		for _, asset := range assets {
			items = append(items, models.InventoryItem{
				TaskID:  task.ID,
				AssetID: asset.ID,
				Result:  InventoryResultPending,
			})
		}
		return tx.CreateInBatches(items, 200).Error
	})
	if err != nil {
		return nil, err
	}
	return task, nil
}

// GetInventoryTask 盘点任务详情（跨单位 403）
func GetInventoryTask(id, userID uint, isAdmin bool) (*models.InventoryTask, error) {
	var task models.InventoryTask
	if err := database.DB.First(&task, id).Error; err != nil {
		return nil, ErrInventoryNotFound
	}
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}
	if !isAdmin && task.OrgID != orgID {
		return nil, ErrInventoryForbidden
	}
	return &task, nil
}

// GetInventoryItemList 盘点项分页（支持 keyword 匹配资产名称/编号与 result 过滤）
func GetInventoryItemList(taskID, userID uint, isAdmin bool, page, pageSize int, keyword, result string) ([]InventoryItemView, int64, error) {
	if _, err := GetInventoryTask(taskID, userID, isAdmin); err != nil {
		return nil, 0, err
	}

	query := database.DB.Model(&models.InventoryItem{}).Where("task_id = ?", taskID)
	if result != "" {
		query = query.Where("result = ?", result)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		assetIDs := database.DB.Model(&models.Asset{}).Select("id").
			Where("name LIKE ? OR asset_no LIKE ?", kw, kw)
		query = query.Where("asset_id IN (?)", assetIDs)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []models.InventoryItem
	if err := query.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	views := make([]InventoryItemView, 0, len(items))
	if len(items) == 0 {
		return views, total, nil
	}

	assetIDs := make([]uint, 0, len(items))
	for _, item := range items {
		assetIDs = append(assetIDs, item.AssetID)
	}
	var assets []models.Asset
	if err := database.DB.Where("id IN ?", assetIDs).Find(&assets).Error; err != nil {
		return nil, 0, err
	}
	assetMap := make(map[uint]models.Asset, len(assets))
	for _, asset := range assets {
		assetMap[asset.ID] = asset
	}

	for _, item := range items {
		view := InventoryItemView{InventoryItem: item}
		if asset, ok := assetMap[item.AssetID]; ok {
			view.AssetName = asset.Name
			view.AssetNo = asset.AssetNo
			view.CategoryCode = asset.CategoryCode
			view.Spec = asset.Spec
			view.Location = asset.Location
			view.UseDept = asset.UseDept
		}
		views = append(views, view)
	}
	return views, total, nil
}

// MarkInventoryItem 勾选标记盘点结果（仅 ongoing 任务可改，checked_count 按已标记数重算）
func MarkInventoryItem(taskID, itemID, userID uint, isAdmin bool, result, remark string) error {
	task, err := GetInventoryTask(taskID, userID, isAdmin)
	if err != nil {
		return err
	}
	if task.Status != InventoryStatusOngoing {
		return errors.New("盘点任务已结束，不可修改")
	}
	switch result {
	case InventoryResultPresent, InventoryResultMissing, InventoryResultDamaged:
	default:
		return errors.New("无效的盘点结果")
	}

	var item models.InventoryItem
	if err := database.DB.Where("id = ? AND task_id = ?", itemID, taskID).First(&item).Error; err != nil {
		return errors.New("盘点项不存在")
	}

	updates := map[string]interface{}{
		"result":     result,
		"checked_by": userID,
		"checked_at": time.Now(),
	}
	if remark != "" {
		updates["remark"] = remark
	}
	if err := database.DB.Model(&item).Updates(updates).Error; err != nil {
		return err
	}

	// 以「已标记条数」回写，天然避免同一盘点项重复累加
	var checkedCount int64
	if err := database.DB.Model(&models.InventoryItem{}).
		Where("task_id = ? AND result <> ?", taskID, InventoryResultPending).
		Count(&checkedCount).Error; err != nil {
		return err
	}
	return database.DB.Model(&models.InventoryTask{}).
		Where("id = ?", taskID).Update("checked_count", checkedCount).Error
}

// FinishInventoryTask 结束盘点（ongoing → finished）
func FinishInventoryTask(taskID, userID uint, isAdmin bool) error {
	task, err := GetInventoryTask(taskID, userID, isAdmin)
	if err != nil {
		return err
	}
	if task.Status != InventoryStatusOngoing {
		return errors.New("当前状态不允许该操作")
	}
	return database.DB.Model(task).Updates(map[string]interface{}{
		"status":      InventoryStatusFinished,
		"finished_at": time.Now(),
	}).Error
}

// ExportInventoryTask 导出盘点清单（含资产档案字段与盘点结果）
func ExportInventoryTask(taskID, userID uint, isAdmin bool) (*excelize.File, error) {
	if _, err := GetInventoryTask(taskID, userID, isAdmin); err != nil {
		return nil, err
	}

	var items []models.InventoryItem
	if err := database.DB.Where("task_id = ?", taskID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}

	assetIDs := make([]uint, 0, len(items))
	for _, item := range items {
		assetIDs = append(assetIDs, item.AssetID)
	}
	assetMap := make(map[uint]models.Asset, len(assetIDs))
	if len(assetIDs) > 0 {
		var assets []models.Asset
		if err := database.DB.Where("id IN ?", assetIDs).Find(&assets).Error; err != nil {
			return nil, err
		}
		for _, asset := range assets {
			assetMap[asset.ID] = asset
		}
	}

	operatorNames := make(map[uint]string)
	operatorIDs := make([]uint, 0)
	for _, item := range items {
		if item.CheckedBy > 0 {
			operatorIDs = append(operatorIDs, item.CheckedBy)
		}
	}
	if len(operatorIDs) > 0 {
		var users []models.User
		if err := database.DB.Select("id", "real_name", "username").
			Where("id IN ?", operatorIDs).Find(&users).Error; err != nil {
			return nil, err
		}
		for _, user := range users {
			name := user.RealName
			if name == "" {
				name = user.Username
			}
			operatorNames[user.ID] = name
		}
	}

	f := excelize.NewFile()
	f.SetSheetName("Sheet1", inventoryExportSheet)
	for i, header := range inventoryExportHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(inventoryExportSheet, cell, header)
	}

	for idx, item := range items {
		asset := assetMap[item.AssetID]
		checkedAt := ""
		if item.CheckedAt != nil {
			checkedAt = item.CheckedAt.Format("2006-01-02 15:04:05")
		}
		values := []interface{}{
			asset.AssetNo, asset.Name, asset.CategoryCode, asset.Spec, asset.Location, asset.UseDept,
			inventoryResultLabel(item.Result), operatorNames[item.CheckedBy], checkedAt, item.Remark,
		}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, idx+2)
			f.SetCellValue(inventoryExportSheet, cell, value)
		}
	}

	return f, nil
}

// inventoryResultLabel 盘点结果中文标签（导出用）
func inventoryResultLabel(result string) string {
	switch result {
	case InventoryResultPresent:
		return "在册"
	case InventoryResultMissing:
		return "盘亏"
	case InventoryResultDamaged:
		return "损坏"
	case InventoryResultPending:
		return "未盘点"
	default:
		return result
	}
}
