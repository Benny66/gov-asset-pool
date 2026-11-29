package services

import (
	"errors"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"

	"github.com/xuri/excelize/v2"
)

const reportExportSheet = "台账"

// 报表导出列头
var (
	reportAssetHeaders = []string{
		"资产编号", "名称", "类别", "规格", "状态", "所属单位",
		"存放地点", "使用部门", "购置日期", "原值", "标签", "备注",
	}
	reportTransferHeaders = []string{
		"调剂单号", "资产编号", "资产名称", "调出单位", "调入单位", "申请人",
		"状态", "提交时间", "审批时间", "签收时间",
	}
)

// DashboardDistribution 资产分布（三类计数）
type DashboardDistribution struct {
	InUse          int64 `json:"in_use"`
	Idle           int64 `json:"idle"`
	TransferredOut int64 `json:"transferred_out"`
}

// DashboardTransferSummary 本期调剂汇总（仅统计已签收）
type DashboardTransferSummary struct {
	OutCount int64  `json:"out_count"`
	InCount  int64  `json:"in_count"`
	Start    string `json:"start"`
	End      string `json:"end"`
}

// ReportDashboard 单位看板数据
type ReportDashboard struct {
	Distribution    DashboardDistribution    `json:"distribution"`
	IdleAssets      []models.Asset           `json:"idle_assets"`
	TransferSummary DashboardTransferSummary `json:"transfer_summary"`
}

// GetReportDashboard 本单位看板：资产分布 + 闲置清单 + 本期调剂汇总
func GetReportDashboard(userID uint, isAdmin bool, queryOrgID uint, start, end string) (*ReportDashboard, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}
	scopeOrgID := orgID
	if isAdmin && queryOrgID > 0 {
		scopeOrgID = queryOrgID
	}

	startTime, endTime, err := parseReportPeriod(start, end)
	if err != nil {
		return nil, err
	}

	// 分布：三类状态计数
	var distribution DashboardDistribution
	statusCount := func(status string) int64 {
		var count int64
		database.DB.Model(&models.Asset{}).
			Where("org_id = ? AND status = ?", scopeOrgID, status).Count(&count)
		return count
	}
	distribution.InUse = statusCount(AssetStatusInUse)
	distribution.Idle = statusCount(AssetStatusIdle)
	distribution.TransferredOut = statusCount(AssetStatusTransferred)

	// 闲置清单
	var idleAssets []models.Asset
	if err := database.DB.Where("org_id = ? AND status = ?", scopeOrgID, AssetStatusIdle).
		Order("id DESC").Find(&idleAssets).Error; err != nil {
		return nil, err
	}

	// 本期调剂汇总：只统计 signed，以 signed_at 落在区间。
	// 时间参数按 "2006-01-02 15:04:05" 传字符串：SQLite 驱动把 time.Time 写成带时区的 RFC3339，
	// 直接绑 time.Time 会因「T/空格」分隔符差异导致文本比较区间失效。
	periodStart, periodEnd := formatPeriodBound(startTime), formatPeriodBound(endTime)
	var outCount, inCount int64
	if err := database.DB.Model(&models.Transfer{}).
		Where("status = ? AND from_org_id = ? AND sign_at BETWEEN ? AND ?",
			TransferStatusSigned, scopeOrgID, periodStart, periodEnd).Count(&outCount).Error; err != nil {
		return nil, err
	}
	if err := database.DB.Model(&models.Transfer{}).
		Where("status = ? AND to_org_id = ? AND sign_at BETWEEN ? AND ?",
			TransferStatusSigned, scopeOrgID, periodStart, periodEnd).Count(&inCount).Error; err != nil {
		return nil, err
	}

	return &ReportDashboard{
		Distribution: distribution,
		IdleAssets:   idleAssets,
		TransferSummary: DashboardTransferSummary{
			OutCount: outCount,
			InCount:  inCount,
			Start:    startTime.Format("2006-01-02"),
			End:      endTime.Format("2006-01-02"),
		},
	}, nil
}

// ExportAssetLedger 资产总台账导出（与 GET /assets 同一套筛选逻辑）
func ExportAssetLedger(userID uint, isAdmin bool, filter AssetListFilter) (*excelize.File, error) {
	assets, err := listAssetsForReport(userID, isAdmin, filter)
	if err != nil {
		return nil, err
	}

	orgIDs := make([]uint, 0, len(assets))
	for _, asset := range assets {
		orgIDs = append(orgIDs, asset.OrgID)
	}
	orgMap := loadOrgNameMap(orgIDs)

	f := excelize.NewFile()
	f.SetSheetName("Sheet1", reportExportSheet)
	dataStyle, err := styleHeaderRow(f, reportAssetHeaders)
	if err != nil {
		return nil, err
	}
	for idx, asset := range assets {
		values := []interface{}{
			asset.AssetNo, asset.Name, asset.CategoryCode, asset.Spec, asset.Status, orgMap[asset.OrgID],
			asset.Location, asset.UseDept, asset.PurchaseDate, asset.OriginalValue, asset.Tags, asset.Remark,
		}
		writeRow(f, idx+2, values, dataStyle)
	}
	return f, nil
}

// ExportIdleAssetLedger 闲置资产清单导出（本单位 idle，列头与资产台账一致）
func ExportIdleAssetLedger(userID uint, isAdmin bool, queryOrgID uint) (*excelize.File, error) {
	filter := AssetListFilter{Status: AssetStatusIdle, OrgID: queryOrgID}
	return ExportAssetLedger(userID, isAdmin, filter)
}

// ExportTransferLedger 调剂记录台账导出（含驳回/撤回，按提交时间区间过滤）。
// keyword 同时匹配调剂单号与资产名称，与列表筛选口径一致。
func ExportTransferLedger(userID uint, isAdmin bool, queryOrgID uint, start, end, status, keyword string) (*excelize.File, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}
	scopeOrgID := orgID
	if isAdmin && queryOrgID > 0 {
		scopeOrgID = queryOrgID
	}

	startTime, endTime, err := parseReportPeriod(start, end)
	if err != nil {
		return nil, err
	}

	query := database.DB.Model(&models.Transfer{}).
		Where("created_at BETWEEN ? AND ?", formatPeriodBound(startTime), formatPeriodBound(endTime))
	if !isAdmin && scopeOrgID > 0 {
		query = query.Where("from_org_id = ? OR to_org_id = ?", scopeOrgID, scopeOrgID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		assetIDs := database.DB.Model(&models.Asset{}).Select("id").Where("name LIKE ?", kw)
		query = query.Where("transfer_no LIKE ? OR asset_id IN (?)", kw, assetIDs)
	}

	var transfers []models.Transfer
	if err := query.Order("id ASC").Find(&transfers).Error; err != nil {
		return nil, err
	}

	assetIDs := make([]uint, 0, len(transfers))
	orgIDs := make([]uint, 0, len(transfers)*2)
	userIDs := make([]uint, 0, len(transfers))
	for _, transfer := range transfers {
		assetIDs = append(assetIDs, transfer.AssetID)
		orgIDs = append(orgIDs, transfer.FromOrgID, transfer.ToOrgID)
		userIDs = append(userIDs, transfer.ApplicantID)
	}
	assetMap := loadAssetMap(assetIDs)
	orgMap := loadOrgNameMap(orgIDs)
	userMap := loadUserNameMap(userIDs)

	f := excelize.NewFile()
	f.SetSheetName("Sheet1", reportExportSheet)
	dataStyle, err := styleHeaderRow(f, reportTransferHeaders)
	if err != nil {
		return nil, err
	}
	for idx, transfer := range transfers {
		asset := assetMap[transfer.AssetID]
		auditAt := ""
		if transfer.AuditAt != nil {
			auditAt = formatHistoryTime(*transfer.AuditAt)
		}
		signAt := ""
		if transfer.SignAt != nil {
			signAt = formatHistoryTime(*transfer.SignAt)
		}
		values := []interface{}{
			transfer.TransferNo, asset.AssetNo, asset.Name,
			orgMap[transfer.FromOrgID], orgMap[transfer.ToOrgID], userMap[transfer.ApplicantID],
			transferStatusLabel(transfer.Status), formatHistoryTime(transfer.CreatedAt), auditAt, signAt,
		}
		writeRow(f, idx+2, values, dataStyle)
	}
	return f, nil
}

// listAssetsForReport 报表口径的资产查询（与 GetAssetList 共用同一 where 构造，不分页）
func listAssetsForReport(userID uint, isAdmin bool, filter AssetListFilter) ([]models.Asset, error) {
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
	return assets, nil
}

// parseReportPeriod 解析 YYYY-MM-DD 区间：缺省 start 取当月首日，缺省 end 取今日 23:59:59
func parseReportPeriod(start, end string) (time.Time, time.Time, error) {
	now := time.Now()
	startTime := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endTime := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())

	if start != "" {
		parsed, err := time.ParseInLocation("2006-01-02", start, now.Location())
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("开始日期格式应为 YYYY-MM-DD")
		}
		startTime = parsed
	}
	if end != "" {
		parsed, err := time.ParseInLocation("2006-01-02", end, now.Location())
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("结束日期格式应为 YYYY-MM-DD")
		}
		endTime = parsed.Add(24*time.Hour - time.Second)
	}
	if endTime.Before(startTime) {
		return time.Time{}, time.Time{}, errors.New("结束日期不能早于开始日期")
	}
	return startTime, endTime, nil
}

// formatPeriodBound 把时间格式化为可与 SQLite 文本列直接比较的字符串（同 D14 日期风格）
func formatPeriodBound(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// styleHeaderRow 写表头并设置打印可用样式：加粗、浅灰底色、居中、四边细边框、
// 按内容估算列宽、表头行高 22（design D5：导出即上报，不要求用户手工调格式）。
// 返回数据区样式 ID（垂直居中 + 细边框），供 writeRow 复用，避免每行重复创建样式。
func styleHeaderRow(f *excelize.File, headers []string) (int, error) {
	border := []excelize.Border{
		{Type: "left", Color: "#C9CDD4", Style: 1},
		{Type: "right", Color: "#C9CDD4", Style: 1},
		{Type: "top", Color: "#C9CDD4", Style: 1},
		{Type: "bottom", Color: "#C9CDD4", Style: 1},
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#F2F3F5"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    border,
	})
	if err != nil {
		return 0, err
	}
	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: false},
		Border:    border,
	})
	if err != nil {
		return 0, err
	}

	for i, header := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return 0, err
		}
		if err := f.SetCellValue(reportExportSheet, cell, header); err != nil {
			return 0, err
		}
		if err := f.SetCellStyle(reportExportSheet, cell, cell, headerStyle); err != nil {
			return 0, err
		}
		column, err := excelize.ColumnNumberToName(i + 1)
		if err != nil {
			return 0, err
		}
		if err := f.SetColWidth(reportExportSheet, column, column, headerColumnWidth(header)); err != nil {
			return 0, err
		}
	}
	if err := f.SetRowHeight(reportExportSheet, 1, 22); err != nil {
		return 0, err
	}
	return dataStyle, nil
}

// headerColumnWidth 按表头文字估算列宽（中文按 2 个字符宽），留 6 字符余量，限制在 10–40
func headerColumnWidth(header string) float64 {
	width := 0
	for _, r := range header {
		if r > 127 {
			width += 2
		} else {
			width++
		}
	}
	width += 6
	if width < 10 {
		width = 10
	}
	if width > 40 {
		width = 40
	}
	return float64(width)
}

// writeRow 写一行数据（套用数据区样式，保证打印对齐）
func writeRow(f *excelize.File, row int, values []interface{}, styleID int) {
	for col, value := range values {
		cell, _ := excelize.CoordinatesToCellName(col+1, row)
		f.SetCellValue(reportExportSheet, cell, value)
		if styleID > 0 {
			f.SetCellStyle(reportExportSheet, cell, cell, styleID)
		}
	}
}

// transferStatusLabel 调剂单状态中文名（台账导出用）
func transferStatusLabel(status string) string {
	switch status {
	case TransferStatusPendingFrom:
		return "待调出确认"
	case TransferStatusPendingAudit:
		return "待审核"
	case TransferStatusApproved:
		return "待签收"
	case TransferStatusSigned:
		return "已签收"
	case TransferStatusRejected:
		return "已驳回"
	case TransferStatusCancelled:
		return "已撤回"
	default:
		return status
	}
}
