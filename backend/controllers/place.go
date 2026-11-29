package controllers

import (
	"errors"
	"gov-asset-pool/services"
	"gov-asset-pool/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// errPlaceForbidden 非超管访问他单位数据（design D4：写入类接口显式 403，不做静默忽略）
var errPlaceForbidden = errors.New("无权操作该单位")

// placeKind 从当前路由推断地点/部门类型。
// /places/locations 与 /places/departments 共用同一套处理器，避免 6 个动作各写两份。
func placeKind(c *gin.Context) (string, bool) {
	path := c.FullPath()
	switch {
	case strings.Contains(path, "/departments"):
		return services.PlaceKindDepartment, true
	case strings.Contains(path, "/locations"):
		return services.PlaceKindLocation, true
	}
	return "", false
}

// parseOrgIDQuery 解析查询里的 org_id；空串视为未指定（返回 0）
func parseOrgIDQuery(raw string) (uint, bool) {
	if strings.TrimSpace(raw) == "" {
		return 0, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, false
	}
	return uint(v), true
}

// resolvePlaceScopeOrg 计算本次请求作用到哪个单位（design D4 / D10）：
//   - 非超管：恒取登录账号的单位；请求显式指定他单位 org_id 时返回 errPlaceForbidden；
//   - 超管：以请求的 org_id 为准，未传则回落到自身单位。
func resolvePlaceScopeOrg(c *gin.Context, requested uint) (uint, error) {
	own, err := services.ResolvePlaceOrgID(c.GetUint("userID"))
	if !c.GetBool("isAdmin") {
		if err != nil {
			return 0, err
		}
		if requested != 0 && requested != own {
			return 0, errPlaceForbidden
		}
		return own, nil
	}
	if requested != 0 {
		return requested, nil
	}
	if err != nil {
		return 0, err
	}
	return own, nil
}

// resolvePlaceWriteOrg 写操作（更新）的单位口径：
//   - 非超管：恒本单位，请求里出现他单位 org_id 时返回 errPlaceForbidden（与查询同口径）；
//   - 超管：仅在显式传 org_id 时限定单位，未传则不限定（返回 0，服务层按「记录自身单位」处理）。
// 这样超管改他单位记录时不必额外回传 org_id，也不会误改到别的单位。
func resolvePlaceWriteOrg(c *gin.Context, requested uint) (uint, error) {
	if !c.GetBool("isAdmin") {
		own, err := services.ResolvePlaceOrgID(c.GetUint("userID"))
		if err != nil {
			return 0, err
		}
		if requested != 0 && requested != own {
			return 0, errPlaceForbidden
		}
		return own, nil
	}
	return requested, nil
}

// failPlace 统一处理地点/部门服务层的错误：越权走 403，其余走 400
func failPlace(c *gin.Context, err error) {
	if errors.Is(err, errPlaceForbidden) {
		utils.Forbidden(c, errPlaceForbidden.Error())
		return
	}
	utils.Fail(c, 400, err.Error())
}

// GetPlaceList 地点/部门列表
func GetPlaceList(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}

	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))
	var status *int
	if raw := c.Query("status"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || (v != 0 && v != 1) {
			utils.Fail(c, 400, "参数错误: status 必须为 0 或 1")
			return
		}
		status = &v
	}
	requested, ok := parseOrgIDQuery(c.Query("org_id"))
	if !ok {
		utils.Fail(c, 400, "参数错误: org_id 必须为正整数")
		return
	}
	orgID, err := resolvePlaceScopeOrg(c, requested)
	if err != nil {
		failPlace(c, err)
		return
	}

	list, total, err := services.GetPlaceList(kind, uint(page), uint(pageSize), orgID, c.Query("keyword"), status)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetPlaceOptions 启用状态的地点/部门下拉（仅要求登录，不挂权限码：见 design D4）
func GetPlaceOptions(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}
	requested, ok := parseOrgIDQuery(c.Query("org_id"))
	if !ok {
		utils.Fail(c, 400, "参数错误: org_id 必须为正整数")
		return
	}
	orgID, err := resolvePlaceScopeOrg(c, requested)
	if err != nil {
		failPlace(c, err)
		return
	}

	list, err := services.GetPlaceOptions(kind, orgID)
	if err != nil {
		utils.Fail(c, 500, err.Error())
		return
	}
	utils.Success(c, list)
}

// CreatePlace 新建地点/部门
func CreatePlace(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}

	var req struct {
		OrgID  uint   `json:"org_id"`
		Name   string `json:"name"`
		Status int    `json:"status"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	orgID, err := resolvePlaceScopeOrg(c, req.OrgID)
	if err != nil {
		failPlace(c, err)
		return
	}

	item, err := services.CreatePlace(kind, orgID, req.Name, req.Status, req.Remark)
	if err != nil {
		failPlace(c, err)
		return
	}
	utils.Success(c, item)
}

// UpdatePlace 更新地点/部门（改名时服务层同步刷新资产快照）
func UpdatePlace(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的记录ID")
		return
	}

	var req struct {
		OrgID  uint    `json:"org_id"`
		Name   *string `json:"name"`
		Status *int    `json:"status"`
		Remark *string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	orgID, err := resolvePlaceWriteOrg(c, req.OrgID)
	if err != nil {
		failPlace(c, err)
		return
	}

	item, err := services.UpdatePlace(kind, uint(id), orgID, services.PlaceUpdateInput{
		Name:   req.Name,
		Status: req.Status,
		Remark: req.Remark,
	})
	if err != nil {
		failPlace(c, err)
		return
	}
	utils.Success(c, item)
}

// TogglePlaceStatus 启用/停用地点/部门
func TogglePlaceStatus(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的记录ID")
		return
	}

	var req struct {
		Status int `json:"status" binding:"oneof=0 1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: status 必须为 0 或 1")
		return
	}

	if err := services.TogglePlaceStatus(kind, uint(id), req.Status); err != nil {
		failPlace(c, err)
		return
	}
	utils.Success(c, nil)
}

// DeletePlace 删除地点/部门（被资产引用时拒绝）
func DeletePlace(c *gin.Context) {
	kind, ok := placeKind(c)
	if !ok {
		utils.Fail(c, 400, "未知的地点/部门类型")
		return
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的记录ID")
		return
	}

	if err := services.DeletePlace(kind, uint(id)); err != nil {
		failPlace(c, err)
		return
	}
	utils.Success(c, nil)
}
