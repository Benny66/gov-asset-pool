package controllers

import (
	"encoding/json"
	"errors"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"gov-asset-pool/models"
	"gov-asset-pool/services"
	"gov-asset-pool/utils"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

const assetXLSXContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// GetAssetList 资产列表
func GetAssetList(c *gin.Context) {
	page, pageSize := utils.GetPageParams(c.Query("page"), c.Query("page_size"))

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
	if !parseAssetPlaceFilter(c, &filter) {
		return
	}

	list, total, err := services.GetAssetList(c.GetUint("userID"), c.GetBool("isAdmin"), page, pageSize, filter)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.SuccessPage(c, list, total, page, pageSize)
}

// parseAssetPlaceFilter 解析地点/部门筛选参数（列表与导出共用，保证两端口径一致）。
// 0 视为不筛选；负数或非数字返回 400，避免静默变成「全部」造成误读。
func parseAssetPlaceFilter(c *gin.Context, filter *services.AssetListFilter) bool {
	if raw := c.Query("location_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 location_id")
			return false
		}
		filter.LocationID = uint(v)
	}
	if raw := c.Query("dept_id"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			utils.Fail(c, 400, "无效的 dept_id")
			return false
		}
		filter.DeptID = uint(v)
	}
	return true
}

// parseNullablePlaceID 解析 PUT 请求里的 location_id / dept_id（design D6）：
// "null" 或 0 → (nil, nil) 表示清空；正整数 → (值, nil)；其余返回错误。
func parseNullablePlaceID(raw json.RawMessage) (*uint, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	v, err := strconv.Atoi(trimmed)
	if err != nil || v < 0 {
		return nil, errors.New("无效的引用 ID")
	}
	if v == 0 {
		return nil, nil
	}
	id := uint(v)
	return &id, nil
}

// GetAsset 资产详情
func GetAsset(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	asset, err := services.GetAssetDetail(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, asset)
}

// CreateAsset 新增资产（org_id 与 qr_token 由服务端生成）
func CreateAsset(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
		// asset_no 允许为空：空串由 service 按编码规则自动生成
		AssetNo       string  `json:"asset_no"`
		CategoryCode  string  `json:"category_code" binding:"required"`
		Spec          string  `json:"spec"`
		PurchaseDate  string  `json:"purchase_date"`
		OriginalValue float64 `json:"original_value"`
		Location      string  `json:"location"`
		UseDept       string  `json:"use_dept"`
		SN            string  `json:"sn"`
		PhotoURL      string  `json:"photo_url"`
		Tags          string  `json:"tags"`
		Remark        string  `json:"remark"`
		// OrgID 仅超管生效：非超管传他单位时返回 403（design D11）
		OrgID *uint `json:"org_id"`
		// LocationID / DeptID 为地点/部门主数据引用，非空时以记录名为准写快照（design D6）
		LocationID *uint `json:"location_id"`
		DeptID     *uint `json:"dept_id"`
		// extra_attrs/photos 允许前端传对象/数组或 JSON 串，统一交给 service 校验规范化
		ExtraAttrs json.RawMessage `json:"extra_attrs"`
		Photos     json.RawMessage `json:"photos"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	requestedOrgID := uint(0)
	if req.OrgID != nil {
		requestedOrgID = *req.OrgID
	}
	if !c.GetBool("isAdmin") && requestedOrgID > 0 {
		own, err := services.ResolvePlaceOrgID(c.GetUint("userID"))
		if err != nil {
			failAssetErr(c, err)
			return
		}
		if requestedOrgID != own {
			utils.Forbidden(c, "无权操作该单位")
			return
		}
	}

	asset := &models.Asset{
		Name:          req.Name,
		AssetNo:       req.AssetNo,
		CategoryCode:  req.CategoryCode,
		Spec:          req.Spec,
		PurchaseDate:  req.PurchaseDate,
		OriginalValue: req.OriginalValue,
		Location:      req.Location,
		UseDept:       req.UseDept,
		LocationID:    req.LocationID,
		DeptID:        req.DeptID,
		SN:            req.SN,
		PhotoURL:      req.PhotoURL,
		Tags:          req.Tags,
		Remark:        req.Remark,
		ExtraAttrs:    string(req.ExtraAttrs),
		Photos:        string(req.Photos),
	}
	if err := services.CreateAssetInOrg(asset, c.GetUint("userID"), c.GetBool("isAdmin"), requestedOrgID); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, asset)
}

// UpdateAsset 编辑资产（asset_no 不可修改）
func UpdateAsset(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	var req struct {
		Name          string          `json:"name"`
		CategoryCode  string          `json:"category_code"`
		Spec          string          `json:"spec"`
		PurchaseDate  string          `json:"purchase_date"`
		OriginalValue *float64        `json:"original_value"`
		Location      string          `json:"location"`
		UseDept       string          `json:"use_dept"`
		SN            string          `json:"sn"`
		PhotoURL      string          `json:"photo_url"`
		Tags          string          `json:"tags"`
		Remark        string          `json:"remark"`
		ExtraAttrs    json.RawMessage `json:"extra_attrs"`
		Photos        json.RawMessage `json:"photos"`
		// location_id / dept_id 用 RawMessage 区分「未传」与「显式 null」（design D6）：
		// len(raw) == 0 表示未传（不动原值）；"null" 或 0 表示清空
		LocationID json.RawMessage `json:"location_id"`
		DeptID     json.RawMessage `json:"dept_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.CategoryCode != "" {
		updates["category_code"] = req.CategoryCode
	}
	if req.Spec != "" {
		updates["spec"] = req.Spec
	}
	if req.PurchaseDate != "" {
		updates["purchase_date"] = req.PurchaseDate
	}
	if req.OriginalValue != nil {
		updates["original_value"] = *req.OriginalValue
	}
	if req.Location != "" {
		updates["location"] = req.Location
	}
	if req.UseDept != "" {
		updates["use_dept"] = req.UseDept
	}
	if req.SN != "" {
		updates["sn"] = req.SN
	}
	if req.PhotoURL != "" {
		updates["photo_url"] = req.PhotoURL
	}
	if req.Tags != "" {
		updates["tags"] = req.Tags
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}
	if len(req.ExtraAttrs) > 0 {
		updates["extra_attrs"] = string(req.ExtraAttrs)
	}
	if len(req.Photos) > 0 {
		updates["photos"] = string(req.Photos)
	}
	if len(req.LocationID) > 0 {
		id, err := parseNullablePlaceID(req.LocationID)
		if err != nil {
			utils.Fail(c, 400, "无效的 location_id")
			return
		}
		if id == nil {
			updates["location_id"] = nil
		} else {
			updates["location_id"] = *id
		}
	}
	if len(req.DeptID) > 0 {
		id, err := parseNullablePlaceID(req.DeptID)
		if err != nil {
			utils.Fail(c, 400, "无效的 dept_id")
			return
		}
		if id == nil {
			updates["dept_id"] = nil
		} else {
			updates["dept_id"] = *id
		}
	}

	if err := services.UpdateAsset(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"), updates); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// UpdateAssetStatus 资产状态流转
func UpdateAssetStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: status 不能为空")
		return
	}

	if err := services.UpdateAssetStatus(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"), req.Status); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// DeleteAsset 删除资产
func DeleteAsset(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	if err := services.DeleteAsset(uint(id), c.GetUint("userID"), c.GetBool("isAdmin")); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// DownloadAssetImportTemplate 下载资产导入模板
func DownloadAssetImportTemplate(c *gin.Context) {
	f, err := services.BuildAssetImportTemplate()
	if err != nil {
		utils.Fail(c, 500, "生成模板失败")
		return
	}
	defer f.Close()
	serveAssetXLSX(c, "资产导入模板.xlsx", f)
}

// ExportAssets 导出本单位资产台账
func ExportAssets(c *gin.Context) {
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
	if !parseAssetPlaceFilter(c, &filter) {
		return
	}

	f, err := services.ExportAssets(c.GetUint("userID"), c.GetBool("isAdmin"), filter)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	defer f.Close()
	serveAssetXLSX(c, "资产台账.xlsx", f)
}

// ImportAssets 批量导入资产（行级报错，整体仍返回 200）
func ImportAssets(c *gin.Context) {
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

	result, err := services.ImportAssets(c.GetUint("userID"), header.Filename, header.Size, src)
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, result)
}

// UploadAssetPhoto 上传资产照片，返回可访问路径
func UploadAssetPhoto(c *gin.Context) {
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

// GetAssetQRToken 返回二维码 token 与可扫描内容
func GetAssetQRToken(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Fail(c, 400, "无效的资产ID")
		return
	}

	token, err := services.GetAssetQRToken(uint(id), c.GetUint("userID"), c.GetBool("isAdmin"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, gin.H{
		"qr_token":   token,
		"qr_content": buildPublicAssetURL(c, token),
	})
}

// GetPublicAssetByToken 免登录资产公开详情（最小披露）
func GetPublicAssetByToken(c *gin.Context) {
	asset, err := services.GetPublicAssetByToken(c.Param("token"))
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, asset)
}

// GetAssetCategoryFields 分类专属字段模板（字典缺失/模板非法时返回空数组，仍为 code=200）
func GetAssetCategoryFields(c *gin.Context) {
	categoryCode := strings.TrimSpace(c.Query("category_code"))
	if categoryCode == "" {
		utils.Fail(c, 400, "请指定资产类别")
		return
	}
	fields := services.GetCategoryFields(categoryCode)
	utils.Success(c, gin.H{"category_code": categoryCode, "fields": fields})
}

// PreviewAssetImport 导入预览：只解析并做行级校验，不写库
func PreviewAssetImport(c *gin.Context) {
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

	preview, err := services.PreviewAssetImport(c.GetUint("userID"), header.Filename, header.Size, src)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, preview)
}

// BatchUpdateAssetStatus 批量变更资产状态（逐行独立，单行失败不回滚其他行）
func BatchUpdateAssetStatus(c *gin.Context) {
	var req struct {
		IDs    []uint `json:"ids"`
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if len(req.IDs) == 0 {
		utils.Fail(c, 400, "请选择要操作的资产")
		return
	}
	if len(req.IDs) > services.AssetBatchStatusMaxCount {
		utils.Fail(c, 400, "一次最多操作 100 条资产")
		return
	}
	if strings.TrimSpace(req.Status) == "" {
		utils.Fail(c, 400, "status 不能为空")
		return
	}

	result, err := services.BatchUpdateAssetStatus(c.GetUint("userID"), c.GetBool("isAdmin"), req.IDs, req.Status)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, result)
}

// MarkAssetIdleByToken 扫码标记闲置（按 qr_token 定位资产，跨单位由服务层返回 403）
func MarkAssetIdleByToken(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	if token == "" {
		utils.Fail(c, 400, "无效的资产二维码")
		return
	}
	if err := services.MarkIdleByToken(token, c.GetUint("userID"), c.GetBool("isAdmin")); err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, nil)
}

// serveAssetXLSX 把 excelize 文件写入缓冲区并以下载形式返回。
// Content-Disposition 同时给出 filename（ASCII 兜底）与 filename*（UTF-8），中文不乱码。
func serveAssetXLSX(c *gin.Context, filename string, f *excelize.File) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		utils.Fail(c, 500, "生成文件失败")
		return
	}
	c.Header("Content-Disposition",
		`attachment; filename="`+asciiFallbackFilename(filename)+`"; filename*=UTF-8''`+url.PathEscape(filename))
	c.Data(200, assetXLSXContentType, buf.Bytes())
}

// asciiFallbackFilename 生成只含 ASCII 的兜底文件名（去掉中文等非 ASCII 字符，保留扩展名）
func asciiFallbackFilename(filename string) string {
	ext := filepath.Ext(filename)
	var b strings.Builder
	for _, r := range strings.TrimSuffix(filename, ext) {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else if r < 128 {
			b.WriteByte('_')
		}
	}
	base := strings.Trim(b.String(), "_")
	if base == "" {
		base = "export"
	}
	return base + ext
}

// GetAssetNoRule 读取已保存的资产编码规则（含预览）
func GetAssetNoRule(c *gin.Context) {
	view, err := services.GetAssetNoRuleView(c.GetUint("userID"), c.Query("category_code"))
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, view)
}

// UpdateAssetNoRule 保存资产编码规则（校验失败返回 400 与中文原因）
func UpdateAssetNoRule(c *gin.Context) {
	var req struct {
		Template string                 `json:"template"`
		Params   services.AssetNoParams `json:"params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := services.SaveAssetNoRule(req.Template, req.Params); err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	view, err := services.GetAssetNoRuleView(c.GetUint("userID"), c.Query("category_code"))
	if err != nil {
		utils.Fail(c, 400, err.Error())
		return
	}
	utils.Success(c, view)
}

// PreviewAssetNoRule 对「尚未保存的草稿」做纯计算预览，不写库。
// 失败也返回 code=200（前端据 error 字段展示「模板暂不可预览」），避免预览输入被全局错误弹窗打断。
func PreviewAssetNoRule(c *gin.Context) {
	var req struct {
		Template     string                 `json:"template"`
		Params       services.AssetNoParams `json:"params"`
		CategoryCode string                 `json:"category_code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	no, err := services.PreviewAssetNo(req.Template, req.Params, c.GetUint("userID"), req.CategoryCode)
	if err != nil {
		utils.Success(c, gin.H{"preview": "", "error": err.Error()})
		return
	}
	utils.Success(c, gin.H{"preview": no, "error": ""})
}

// GetNextAssetNo 预览下一个可用编码（只读估算，不占号）
func GetNextAssetNo(c *gin.Context) {
	cat := strings.TrimSpace(c.Query("category_code"))
	if cat == "" {
		utils.Fail(c, 400, "category_code 不能为空")
		return
	}
	no, err := services.GenerateAssetNo(c.GetUint("userID"), cat)
	if err != nil {
		failAssetErr(c, err)
		return
	}
	utils.Success(c, gin.H{"asset_no": no})
}

// failAssetErr 资产/盘点错误统一映射：403 越权、404 不存在、其余 400
func failAssetErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrAssetForbidden), errors.Is(err, services.ErrInventoryForbidden),
		errors.Is(err, services.ErrPoolForbidden), errors.Is(err, services.ErrTransferForbidden):
		utils.Forbidden(c, err.Error())
	case errors.Is(err, services.ErrAssetNotFound), errors.Is(err, services.ErrInventoryNotFound),
		errors.Is(err, services.ErrPoolListingNotFound), errors.Is(err, services.ErrTransferNotFound):
		utils.Fail(c, 404, err.Error())
	default:
		utils.Fail(c, 400, err.Error())
	}
}

// buildPublicAssetURL 按请求 origin 拼装公开详情地址
func buildPublicAssetURL(c *gin.Context, token string) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	}
	return scheme + "://" + c.Request.Host + "/public/asset/" + token
}
