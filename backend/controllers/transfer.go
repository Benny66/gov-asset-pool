package controllers

import (
	"strconv"
	"strings"

	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
)

// GetTransferList 调剂单列表（scope=mine/todo_from/todo_audit/todo_sign/all）
func GetTransferList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

	list, total, err := services.GetTransferList(c.GetUint("userID"), c.GetBool("isAdmin"),
		page, pageSize, c.Query("scope"), c.Query("status"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// GetTransferDetail 调剂单详情（含流转 history）
func GetTransferDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	detail, err := services.GetTransferDetail(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, detail)
}

// CreateTransfer 提交调剂申请（交付方式与期望交付时间可选，配送时期望时间必填）
func CreateTransfer(c *gin.Context) {
	var req struct {
		ListingID      uint   `json:"listing_id" binding:"required"`
		Purpose        string `json:"purpose" binding:"required"`
		ReceiveDept    string `json:"receive_dept"`
		ExpectedAt     string `json:"expected_at"`
		DeliveryMethod string `json:"delivery_method"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	transfer, err := services.CreateTransfer(c.GetUint("userID"), req.ListingID, req.Purpose,
		req.ReceiveDept, req.ExpectedAt, req.DeliveryMethod)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, transfer)
}

// ConfirmTransfer 调出单位确认
func ConfirmTransfer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	var req struct {
		Action string `json:"action"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := services.ConfirmTransfer(c.GetUint("userID"), c.GetBool("isAdmin"), uint(id), req.Remark); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// AuditTransfer 调剂审批（approve/reject）
func AuditTransfer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"`
		Reason string `json:"reason"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: action 不能为空")
		return
	}

	transfer, err := services.AuditTransfer(c.GetUint("userID"), uint(id), req.Action, req.Reason, req.Remark)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, transfer)
}

// SignTransfer 调入方签收（可附签收照片）
func SignTransfer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	var req struct {
		Remark       string `json:"remark"`
		SignPhotoURL string `json:"sign_photo_url"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	if err := services.SignTransfer(c.GetUint("userID"), c.GetBool("isAdmin"), uint(id),
		req.Remark, req.SignPhotoURL); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// UploadTransferSignPhoto 上传签收照片（复用资产照片校验，挂 transfers:sign）
func UploadTransferSignPhoto(c *gin.Context) {
	header, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, 400, "请上传文件")
		return
	}
	src, err := header.Open()
	if err != nil {
		utils.Fail(c, 500, "读取文件失败")
		return
	}
	defer src.Close()

	photoURL, err := services.SaveAssetPhoto(header.Filename, header.Size, src)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, gin.H{"url": photoURL})
}

// GetTransferWorkbench 待办工作台（四组卡片 + 各组总数）
func GetTransferWorkbench(c *gin.Context) {
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 limit")
			return
		}
		limit = v
	}

	workbench, err := services.GetTransferWorkbench(c.GetUint("userID"), c.GetBool("isAdmin"), limit)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, workbench)
}

// CancelTransfer 申请人撤回
func CancelTransfer(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	if err := services.CancelTransfer(c.GetUint("userID"), uint(id)); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// GetTransferOrder 调拨单打印数据（含公开摘要地址与签收照片）
func GetTransferOrder(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的调剂单ID")
		return
	}

	order, err := services.GetTransferOrder(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	// 无 public_token（历史单据）时 qr_content 为空，前端不展示二维码
	if order.PublicToken != "" {
		if origin := transferOrigin(c); origin != "" {
			order.QRContent = origin + "/public/transfer/" + order.PublicToken
		}
	}
	utils.Success(c, order)
}

// GetPublicTransferByToken 调拨单公开摘要（免登录，最小披露）
func GetPublicTransferByToken(c *gin.Context) {
	summary, err := services.GetPublicTransferByToken(c.Param("token"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, summary)
}

// transferOrigin 取请求来源地址：Origin 头优先，退回请求自身 scheme + host（同源请求不带 Origin）
func transferOrigin(c *gin.Context) string {
	if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
		return strings.TrimRight(origin, "/")
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	}
	if host := strings.TrimSpace(c.Request.Host); host != "" {
		return scheme + "://" + host
	}
	return ""
}
