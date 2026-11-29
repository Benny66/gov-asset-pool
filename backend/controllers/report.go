package controllers

import (
	"strconv"
	"time"

	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetReportDashboard 本单位统计看板
func GetReportDashboard(c *gin.Context) {
	var orgID uint
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		orgID = uint(v)
	}

	data, err := services.GetReportDashboard(c.GetUint("userID"), c.GetBool("isAdmin"),
		orgID, c.Query("start"), c.Query("end"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, data)
}

// ExportReportAssets 资产总台账导出
func ExportReportAssets(c *gin.Context) {
	filter := services.AssetListFilter{
		Keyword:      c.Query("keyword"),
		Status:       c.Query("status"),
		CategoryCode: c.Query("category_code"),
	}
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		filter.OrgID = uint(v)
	}

	f, err := services.ExportAssetLedger(c.GetUint("userID"), c.GetBool("isAdmin"), filter)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	defer f.Close()
	serveAssetXLSX(c, reportExportFilename("资产总台账"), f)
}

// ExportReportTransfers 调剂记录台账导出（含驳回/撤回，keyword 匹配单号或资产名）
func ExportReportTransfers(c *gin.Context) {
	var orgID uint
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		orgID = uint(v)
	}

	f, err := services.ExportTransferLedger(c.GetUint("userID"), c.GetBool("isAdmin"), orgID,
		c.Query("start"), c.Query("end"), c.Query("status"), c.Query("keyword"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	defer f.Close()
	serveAssetXLSX(c, reportExportFilename("公物仓调剂台账"), f)
}

// ExportReportIdleAssets 闲置资产清单导出
func ExportReportIdleAssets(c *gin.Context) {
	var orgID uint
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		orgID = uint(v)
	}

	f, err := services.ExportIdleAssetLedger(c.GetUint("userID"), c.GetBool("isAdmin"), orgID)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	defer f.Close()
	serveAssetXLSX(c, reportExportFilename("闲置资产清单"), f)
}

// reportExportFilename 导出文件名：YYYY-MM-DD_业务名称.xlsx（design：文件名带日期）
func reportExportFilename(businessName string) string {
	return time.Now().Format("2006-01-02") + "_" + businessName + ".xlsx"
}
