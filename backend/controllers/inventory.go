package controllers

import (
	"net/url"
	"strconv"

	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetInventoryList 盘点任务列表
func GetInventoryList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	var orgID uint
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		orgID = uint(v)
	}

	list, total, err := services.GetInventoryList(c.GetUint("userID"), c.GetBool("isAdmin"),
		page, pageSize, c.Query("keyword"), orgID)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// CreateInventory 创建盘点任务（快照本单位资产）
func CreateInventory(c *gin.Context) {
	var req struct {
		Name   string `json:"name" binding:"required"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	task, err := services.CreateInventoryTask(c.GetUint("userID"), req.Name, req.Remark)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, task)
}

// GetInventory 盘点任务详情 + 盘点项分页
func GetInventory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的盘点任务ID")
		return
	}
	taskID := uint(id)
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	task, err := services.GetInventoryTask(taskID, c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}

	items, total, err := services.GetInventoryItemList(taskID, c.GetUint("userID"), c.GetBool("isAdmin"),
		page, pageSize, c.Query("keyword"), c.Query("result"))
	if err != nil {
		failAssetErr(c, err)
		return
	}

	utils.Success(c, gin.H{
		"task": task,
		"items": gin.H{
			"list":      items,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// UpdateInventoryItem 标记盘点项结果
func UpdateInventoryItem(c *gin.Context) {
	taskID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的盘点任务ID")
		return
	}
	itemID, err := strconv.Atoi(c.Param("itemId"))
	if err != nil {
		utils.Fail(c, 400, "无效的盘点项ID")
		return
	}

	var req struct {
		Result string `json:"result" binding:"required"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: result 不能为空")
		return
	}

	if err := services.MarkInventoryItem(uint(taskID), uint(itemID), c.GetUint("userID"),
		c.GetBool("isAdmin"), req.Result, req.Remark); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// FinishInventory 结束盘点任务
func FinishInventory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的盘点任务ID")
		return
	}

	if err := services.FinishInventoryTask(uint(id), c.GetUint("userID"), c.GetBool("isAdmin")); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// ExportInventory 导出盘点清单
func ExportInventory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的盘点任务ID")
		return
	}

	f, err := services.ExportInventoryTask(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	defer f.Close()

	// 文件名固定，前端按 Content-Disposition 落盘；中文用 RFC5987 编码
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape("盘点清单.xlsx"))
	buf, err := f.WriteToBuffer()
	if err != nil {
		utils.Fail(c, 500, "生成文件失败")
		return
	}
	c.Data(200, assetXLSXContentType, buf.Bytes())
}
