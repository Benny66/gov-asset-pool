package controllers

import (
	"strconv"

	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetPoolItems 共享池检索（仅 approved 上架单）
func GetPoolItems(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	filter := services.PoolItemFilter{
		CategoryCode: c.Query("category_code"),
		Region:       c.Query("region"),
		Condition:    c.Query("condition"),
		Keyword:      c.Query("keyword"),
	}
	if raw := c.Query("org_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 org_id")
			return
		}
		filter.OrgID = uint(v)
	}

	list, total, err := services.GetPoolItems(page, pageSize, filter)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetPoolRecommendations 共享池智能推荐（?limit=6，默认 6，最大 12）
func GetPoolRecommendations(c *gin.Context) {
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 limit")
			return
		}
		limit = v
	}

	result, err := services.RecommendPoolItems(c.GetUint("userID"), limit)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, result)
}

// GetPoolItemDetail 共享池资产详情（档案 + 按时间正序 history）
func GetPoolItemDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	detail, err := services.GetPoolItemDetail(uint(id))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, detail)
}

// GetPoolListingList 上架单列表（scope=mine/pending/all）
func GetPoolListingList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	list, total, err := services.GetPoolListingList(c.GetUint("userID"), c.GetBool("isAdmin"),
		page, pageSize, c.Query("scope"), c.Query("status"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// CreatePoolListing 提交上架申请
func CreatePoolListing(c *gin.Context) {
	var req struct {
		AssetID     uint   `json:"asset_id" binding:"required"`
		Condition   string `json:"condition"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	listing, err := services.CreatePoolListing(c.GetUint("userID"), req.AssetID, req.Condition, req.Description)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, listing)
}

// AuditPoolListing 上架一级审核
func AuditPoolListing(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的上架单ID")
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: action 不能为空")
		return
	}

	if err := services.AuditPoolListing(c.GetUint("userID"), uint(id), req.Action, req.Remark); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// OffPoolListing 下架
func OffPoolListing(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的上架单ID")
		return
	}

	if err := services.OffPoolListing(c.GetUint("userID"), c.GetBool("isAdmin"), uint(id)); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}
