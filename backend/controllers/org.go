package controllers

import (
	"gov-asset-pool/models"
	"gov-asset-pool/services"
	"gov-asset-pool/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetOrgList 单位列表
func GetOrgList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	keyword := c.Query("keyword")
	orgType := c.Query("type")

	var status *int
	if raw := c.Query("status"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || (v != 0 && v != 1) {
			utils.Fail(c, 400, "参数错误: status 必须为 0 或 1")
			return
		}
		status = &v
	}

	list, total, err := services.GetOrgList(page, pageSize, keyword, orgType, status)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetAllOrgs 启用单位下拉（含去重地区列表）
func GetAllOrgs(c *gin.Context) {
	result, err := services.GetAllOrgs()
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, result)
}

// GetOrg 单位详情
func GetOrg(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的单位ID")
		return
	}

	org, err := services.GetOrg(uint(id))
	if err != nil {
		utils.Fail(c, 404, err.Error())
		return
	}
	utils.Success(c, org)
}

// CreateOrg 创建单位
func CreateOrg(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Code     string `json:"code"`
		Type     string `json:"type"`
		ParentID uint   `json:"parent_id"`
		Region   string `json:"region"`
		Contact  string `json:"contact"`
		Phone    string `json:"phone"`
		Status   int    `json:"status"`
		Sort     int    `json:"sort"`
		Remark   string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	status := req.Status
	if status == 0 {
		status = 1
	}
	org := &models.Org{
		Name:     req.Name,
		Code:     req.Code,
		Type:     req.Type,
		ParentID: req.ParentID,
		Region:   req.Region,
		Contact:  req.Contact,
		Phone:    req.Phone,
		Status:   status,
		Sort:     req.Sort,
		Remark:   req.Remark,
	}
	if err := services.CreateOrg(org); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, org)
}

// UpdateOrg 更新单位
func UpdateOrg(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的单位ID")
		return
	}

	var req struct {
		Name     string `json:"name"`
		Code     string `json:"code"`
		Type     string `json:"type"`
		ParentID *uint  `json:"parent_id"`
		Region   string `json:"region"`
		Contact  string `json:"contact"`
		Phone    string `json:"phone"`
		Status   *int   `json:"status"`
		Sort     *int   `json:"sort"`
		Remark   string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Code != "" {
		updates["code"] = req.Code
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.ParentID != nil {
		updates["parent_id"] = *req.ParentID
	}
	if req.Region != "" {
		updates["region"] = req.Region
	}
	if req.Contact != "" {
		updates["contact"] = req.Contact
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}

	if err := services.UpdateOrg(uint(id), updates); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}

// ToggleOrgStatus 启用/停用单位
func ToggleOrgStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的单位ID")
		return
	}

	var req struct {
		Status int `json:"status" binding:"oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: status 必须为 0 或 1")
		return
	}

	if err := services.ToggleOrgStatus(uint(id), req.Status); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}

// DeleteOrg 删除单位
func DeleteOrg(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的单位ID")
		return
	}

	if err := services.DeleteOrg(uint(id)); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, nil)
}
