package services

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/models"

	"gorm.io/gorm"
)

// 调剂单状态常量（与 design.md 状态机一致）
const (
	TransferStatusPendingFrom  = "pending_from"
	TransferStatusPendingAudit = "pending_audit"
	TransferStatusApproved     = "approved"
	TransferStatusRejected     = "rejected"
	TransferStatusSigned       = "signed"
	TransferStatusCancelled    = "cancelled"
)

// 流转节点常量（写入 transfer_flows.node）
const (
	TransferNodeSubmit      = "submit"
	TransferNodeFromConfirm = "from_confirm"
	TransferNodeAuditPass   = "audit_pass"
	TransferNodeAuditReject = "audit_reject"
	TransferNodeSign        = "sign"
	TransferNodeCancel      = "cancel"
)

// 交付方式（design D1 数据模型：transfers.delivery_method）
const (
	TransferDeliverySelfPickup = "self_pickup"
	TransferDeliveryDelivery   = "delivery"
)

// 工作台分页（design D10：limit 默认 5，≤20）
const (
	transferWorkbenchDefaultLimit = 5
	transferWorkbenchMaxLimit     = 20
)

// 调剂相关哨兵错误
var (
	ErrTransferNotFound  = errors.New("调剂单不存在")
	ErrTransferForbidden = errors.New("无权操作该调剂单")
)

// TransferView 调剂单列表视图
type TransferView struct {
	models.Transfer
	AssetName     string `json:"asset_name"`
	AssetNo       string `json:"asset_no"`
	AssetSpec     string `json:"asset_spec"`
	FromOrgName   string `json:"from_org_name"`
	ToOrgName     string `json:"to_org_name"`
	ApplicantName string `json:"applicant_name"`
	AuditByName   string `json:"audit_by_name"`
	SignByName    string `json:"sign_by_name"`
}

// TransferDetail 调剂单详情（含资产、双方单位与流转历史）
type TransferDetail struct {
	Transfer      models.Transfer       `json:"transfer"`
	Asset         models.Asset          `json:"asset"`
	FromOrgName   string                `json:"from_org_name"`
	ToOrgName     string                `json:"to_org_name"`
	ApplicantName string                `json:"applicant_name"`
	NewAsset      *models.Asset         `json:"new_asset,omitempty"`
	History       []models.TransferFlow `json:"history"`
}

// TransferOrder 调拨单打印数据
type TransferOrder struct {
	OrderNo      string `json:"order_no"`
	TransferNo   string `json:"transfer_no"`
	FromOrgName  string `json:"from_org_name"`
	ToOrgName    string `json:"to_org_name"`
	AssetNo      string `json:"asset_no"`
	AssetName    string `json:"asset_name"`
	AssetSpec    string `json:"asset_spec"`
	CategoryCode string `json:"category_code"`
	Purpose      string `json:"purpose"`
	ReceiveDept  string `json:"receive_dept"`
	Applicant    string `json:"applicant_name"`
	AuditBy      string `json:"audit_by_name"`
	AuditAt      string `json:"audit_at"`
	SignAt       string `json:"sign_at"`
	Status       string `json:"status"`
	// SignPhotoURL 签收照片（可空）
	SignPhotoURL string `json:"sign_photo_url"`
	// QRContent 公开摘要地址，由 controller 按请求 origin 拼装；无 token 时为空
	QRContent string `json:"qr_content"`
	// PublicToken 仅供 controller 组装 QRContent，不下发到响应
	PublicToken string `json:"-"`
}

// TransferWorkbenchGroup 工作台单组：Total 为总数（不受 limit 截断），List 按 limit 截断
type TransferWorkbenchGroup struct {
	Total int64          `json:"total"`
	List  []TransferView `json:"list"`
}

// TransferWorkbenchCounts 四组总数
type TransferWorkbenchCounts struct {
	Pending  int64 `json:"pending"`
	Auditing int64 `json:"auditing"`
	Done     int64 `json:"done"`
	Rejected int64 `json:"rejected"`
}

// TransferWorkbenchGroups 四组卡片
type TransferWorkbenchGroups struct {
	Pending  TransferWorkbenchGroup `json:"pending"`
	Auditing TransferWorkbenchGroup `json:"auditing"`
	Done     TransferWorkbenchGroup `json:"done"`
	Rejected TransferWorkbenchGroup `json:"rejected"`
}

// TransferWorkbench 待办工作台聚合结果
type TransferWorkbench struct {
	Counts TransferWorkbenchCounts `json:"counts"`
	Groups TransferWorkbenchGroups `json:"groups"`
}

// PublicTransferNode 公开摘要节点（不含操作人，避免泄露内部人员信息）
type PublicTransferNode struct {
	Label      string `json:"label"`
	OperatedAt string `json:"operated_at"`
}

// PublicTransfer 调拨单公开摘要（design D12 最小披露）
type PublicTransfer struct {
	OrderNo     string               `json:"order_no"`
	TransferNo  string               `json:"transfer_no"`
	AssetName   string               `json:"asset_name"`
	FromOrgName string               `json:"from_org_name"`
	ToOrgName   string               `json:"to_org_name"`
	Status      string               `json:"status"`
	StatusLabel string               `json:"status_label"`
	Nodes       []PublicTransferNode `json:"nodes"`
}

// CreateTransfer 提交调剂申请：事务内锁上架单/资产、写单号与流转、通知调出单位。
// deliveryMethod 为空时按自取处理；选择配送时期望交付时间必填（design D1/D15）。
func CreateTransfer(userID, listingID uint, purpose, receiveDept, expectedAt, deliveryMethod string) (*models.Transfer, error) {
	if strings.TrimSpace(purpose) == "" {
		return nil, errors.New("请填写用途")
	}

	deliveryMethod = strings.TrimSpace(deliveryMethod)
	if deliveryMethod == "" {
		deliveryMethod = TransferDeliverySelfPickup
	}
	if deliveryMethod != TransferDeliverySelfPickup && deliveryMethod != TransferDeliveryDelivery {
		return nil, errors.New("无效的交付方式")
	}
	expectedAt = strings.TrimSpace(expectedAt)
	if expectedAt != "" {
		if _, err := time.Parse("2006-01-02", expectedAt); err != nil {
			return nil, errors.New("期望交付时间格式应为 YYYY-MM-DD")
		}
	}
	if deliveryMethod == TransferDeliveryDelivery && expectedAt == "" {
		return nil, errors.New("选择配送时请填写期望交付时间")
	}

	toOrgID, err := resolveOrgID(userID)
	if err != nil {
		return nil, err
	}

	var listing models.PoolListing
	if err := database.DB.First(&listing, listingID).Error; err != nil {
		return nil, ErrPoolListingNotFound
	}
	if listing.Status != PoolListingStatusApproved {
		return nil, errors.New("该资产不在共享池中，无法申请")
	}
	if listing.OrgID == toOrgID {
		return nil, errors.New("不能申请本单位的资产")
	}

	var asset models.Asset
	if err := database.DB.First(&asset, listing.AssetID).Error; err != nil {
		return nil, ErrAssetNotFound
	}

	var transfer *models.Transfer
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		// 先抢上架单（条件更新），防并发双申请
		locked := tx.Model(&models.PoolListing{}).
			Where("id = ? AND status = ?", listing.ID, PoolListingStatusApproved).
			Update("status", PoolListingStatusLocked)
		if locked.Error != nil {
			return locked.Error
		}
		if locked.RowsAffected == 0 {
			return errors.New("该资产已被申请，请选择其他资产")
		}

		moved := tx.Model(&models.Asset{}).
			Where("id = ? AND status = ?", asset.ID, AssetStatusIdle).
			Update("status", AssetStatusTransferring)
		if moved.Error != nil {
			return moved.Error
		}
		if moved.RowsAffected == 0 {
			return errors.New("该资产已被申请，请选择其他资产")
		}

		now := time.Now()
		transferNo, err := nextDailySerial(tx, "transfer_no", now)
		if err != nil {
			return err
		}
		assetLock := fmt.Sprintf("asset:%d", asset.ID)

		transfer = &models.Transfer{
			TransferNo:     transferNo,
			ListingID:      listing.ID,
			AssetID:        asset.ID,
			FromOrgID:      listing.OrgID,
			ToOrgID:        toOrgID,
			ApplicantID:    userID,
			Purpose:        purpose,
			ReceiveDept:    receiveDept,
			Status:         TransferStatusPendingFrom,
			ActiveLock:     &assetLock,
			DeliveryMethod: deliveryMethod,
			ExpectedAt:     expectedAt,
		}
		if err := tx.Create(transfer).Error; err != nil {
			if isUniqueViolation(err) {
				return errors.New("该资产已有进行中的调剂申请")
			}
			return err
		}

		if err := writeTransferFlow(tx, transfer.ID, TransferNodeSubmit, userID, ""); err != nil {
			return err
		}

		// 通知调出单位持有 transfers:confirm 的账号
		if err := SendNoticeByPermissionTx(tx, "transfers:confirm", listing.OrgID,
			"待确认调剂申请",
			"调剂申请 "+transferNo+"（资产「"+asset.Name+"」）待调出单位确认",
			NoticeTypeTransferSubmitted, NoticeRelatedTransfer, transfer.ID); err != nil {
			log.Printf("发送调出确认通知失败 transfer=%d: %v", transfer.ID, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return transfer, nil
}

// ConfirmTransfer 调出单位确认：仅 pending_from，且仅调出单位（超管放行）
func ConfirmTransfer(userID uint, isAdmin bool, transferID uint, remark string) error {
	var transfer models.Transfer
	if err := database.DB.First(&transfer, transferID).Error; err != nil {
		return ErrTransferNotFound
	}
	if err := transferTerminalError(transfer.Status); err != nil {
		return err
	}
	if transfer.Status != TransferStatusPendingFrom {
		return errors.New("当前状态不可确认")
	}
	if !isAdmin {
		orgID, err := resolveOrgID(userID)
		if err != nil {
			return err
		}
		if transfer.FromOrgID != orgID {
			return ErrTransferForbidden
		}
	}

	now := time.Now()
	return database.DB.Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&models.Transfer{}).
			Where("id = ? AND status = ?", transferID, TransferStatusPendingFrom).
			Updates(map[string]interface{}{
				"status":          TransferStatusPendingAudit,
				"from_confirm_by": userID,
				"from_confirm_at": now,
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected == 0 {
			return errors.New("当前状态不可确认")
		}
		if err := writeTransferFlow(tx, transferID, TransferNodeFromConfirm, userID, remark); err != nil {
			return err
		}
		if err := SendNoticeByPermissionTx(tx, "transfers:audit", 0,
			"待审批调剂申请",
			"调剂申请 "+transfer.TransferNo+" 已由调出单位确认，待审核",
			NoticeTypeTransferSubmitted, NoticeRelatedTransfer, transferID); err != nil {
			log.Printf("发送待审批通知失败 transfer=%d: %v", transferID, err)
		}
		return nil
	})
}

// CancelTransfer 申请人撤回：仅 pending_from，恢复上架单 approved、资产 idle
func CancelTransfer(userID uint, transferID uint) error {
	var transfer models.Transfer
	if err := database.DB.First(&transfer, transferID).Error; err != nil {
		return ErrTransferNotFound
	}
	if transfer.ApplicantID != userID {
		return ErrTransferForbidden
	}
	if err := transferTerminalError(transfer.Status); err != nil {
		return err
	}
	if transfer.Status != TransferStatusPendingFrom {
		return errors.New("当前状态不允许撤回")
	}

	return database.DB.Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&models.Transfer{}).
			Where("id = ? AND status = ?", transferID, TransferStatusPendingFrom).
			Updates(map[string]interface{}{
				"status":      TransferStatusCancelled,
				"active_lock": nil,
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected == 0 {
			return errors.New("当前状态不允许撤回")
		}
		if err := releaseTransferAssets(tx, &transfer); err != nil {
			return err
		}
		return writeTransferFlow(tx, transferID, TransferNodeCancel, userID, "申请人撤回")
	})
}

// AuditTransfer 审批：仅 pending_audit；通过置 approved 并生成调拨单号，驳回恢复资产并记录理由
func AuditTransfer(userID uint, transferID uint, action, reason, remark string) (*models.Transfer, error) {
	var transfer models.Transfer
	if err := database.DB.First(&transfer, transferID).Error; err != nil {
		return nil, ErrTransferNotFound
	}
	if err := transferTerminalError(transfer.Status); err != nil {
		return nil, err
	}
	if transfer.Status != TransferStatusPendingAudit {
		return nil, errors.New("当前状态不可审批")
	}

	var approve bool
	switch action {
	case "approve":
		approve = true
	case "reject":
		if strings.TrimSpace(reason) == "" {
			return nil, errors.New("请填写驳回理由")
		}
	default:
		return nil, errors.New("无效的审批动作")
	}

	var asset models.Asset
	if err := database.DB.First(&asset, transfer.AssetID).Error; err != nil {
		return nil, ErrAssetNotFound
	}

	now := time.Now()
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"audit_by":     userID,
			"audit_at":     now,
			"audit_remark": remark,
		}
		if approve {
			orderNo, err := nextDailySerial(tx, "order_no", now)
			if err != nil {
				return err
			}
			updates["status"] = TransferStatusApproved
			updates["order_no"] = orderNo
			// 审批通过时生成公开摘要 token（仅一次；失败不阻断审批，仅记日志）
			if transfer.PublicToken == nil || strings.TrimSpace(*transfer.PublicToken) == "" {
				publicToken, err := randomHex(16)
				if err != nil {
					log.Printf("生成调拨单公开 token 失败 transfer=%d: %v", transferID, err)
				} else {
					updates["public_token"] = publicToken
				}
			}
		} else {
			updates["status"] = TransferStatusRejected
			updates["reject_reason"] = reason
			updates["active_lock"] = nil
		}

		updated := tx.Model(&models.Transfer{}).
			Where("id = ? AND status = ?", transferID, TransferStatusPendingAudit).
			Updates(updates)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected == 0 {
			return errors.New("当前状态不可审批")
		}

		if approve {
			if err := writeTransferFlow(tx, transferID, TransferNodeAuditPass, userID, remark); err != nil {
				return err
			}
			// 通知申请人
			if err := SendNoticeTx(tx, transfer.ApplicantID,
				"调剂申请已通过",
				"调剂申请 "+transfer.TransferNo+" 已审批通过，等待调入方签收",
				NoticeTypeTransferApproved, NoticeRelatedTransfer, transferID); err != nil {
				log.Printf("发送审批通过通知失败 transfer=%d: %v", transferID, err)
			}
			// 通知调入方持有 transfers:sign 的账号
			if err := SendNoticeByPermissionTx(tx, "transfers:sign", transfer.ToOrgID,
				"待签收调拨单",
				"调剂申请 "+transfer.TransferNo+"（资产「"+asset.Name+"」）待签收",
				NoticeTypePendingSign, NoticeRelatedTransfer, transferID); err != nil {
				log.Printf("发送待签收通知失败 transfer=%d: %v", transferID, err)
			}
			return nil
		}

		if err := releaseTransferAssets(tx, &transfer); err != nil {
			return err
		}
		if err := writeTransferFlow(tx, transferID, TransferNodeAuditReject, userID, reason); err != nil {
			return err
		}
		if err := SendNoticeTx(tx, transfer.ApplicantID,
			"调剂申请被驳回",
			"调剂申请 "+transfer.TransferNo+" 被驳回："+reason,
			NoticeTypeTransferRejected, NoticeRelatedTransfer, transferID); err != nil {
			log.Printf("发送驳回通知失败 transfer=%d: %v", transferID, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var updated models.Transfer
	if err := database.DB.First(&updated, transferID).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

// resolveTransferPlaceRef 按名称在指定单位内查地点/部门主数据，返回 (记录ID, 记录名)。
// 文本为空、单位为空、无同名记录或查询报错时一律返回 (nil, "")——调用方据此保留原文、ID 置空。
// 查询限定在 orgID 内是防跨单位误挂的关键：跨单位同名是同名唯一键 (org_id, name) 之下允许的常态。
// 刻意不校验 status：停用记录仍可被沿用（与 resolveAssetPlaceRefs 的既有口径一致）。
func resolveTransferPlaceRef(tx *gorm.DB, kind string, orgID uint, name string) (*uint, string) {
	name = strings.TrimSpace(name)
	if name == "" || orgID == 0 {
		return nil, ""
	}
	spec, err := placeSpecOf(kind)
	if err != nil {
		return nil, ""
	}
	var row struct {
		ID   uint
		Name string
	}
	// org_id 与 name 同时下推到 WHERE：同单位同名多条属异常数据，取 id 最小一条保证结果可复现
	if e := tx.Table(spec.Table).
		Select("id, name").
		Where("org_id = ? AND name = ?", orgID, name).
		Order("id ASC").
		Take(&row).Error; e != nil {
		return nil, ""
	}
	id := row.ID
	return &id, row.Name
}

// SignTransfer 调入方签收：条件更新防并发双击，事务内完成出库 + 新建调入资产 + 关闭上架单，
// 并补记签收照片与公开 token、向调出确认人与审核员推送「已签收」消息（design D12/D15）。
func SignTransfer(userID uint, isAdmin bool, transferID uint, remark, signPhotoURL string) error {
	var transfer models.Transfer
	if err := database.DB.First(&transfer, transferID).Error; err != nil {
		return ErrTransferNotFound
	}
	if err := transferTerminalError(transfer.Status); err != nil {
		return err
	}
	signPhotoURL = strings.TrimSpace(signPhotoURL)
	if signPhotoURL != "" && !strings.HasPrefix(signPhotoURL, assetUploadURLPrefix) {
		return errors.New("签收照片地址不合法")
	}
	if !isAdmin {
		orgID, err := resolveOrgID(userID)
		if err != nil {
			return err
		}
		if transfer.ToOrgID != orgID {
			return ErrTransferForbidden
		}
	}

	var original models.Asset
	if err := database.DB.First(&original, transfer.AssetID).Error; err != nil {
		return ErrAssetNotFound
	}

	now := time.Now()
	return database.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"status":         TransferStatusSigned,
			"sign_by":        userID,
			"sign_at":        now,
			"active_lock":    nil,
			"sign_photo_url": signPhotoURL,
		}
		// 历史单据（审批通过时未生成）在签收时补生成公开 token，失败仅记日志
		if transfer.PublicToken == nil || strings.TrimSpace(*transfer.PublicToken) == "" {
			publicToken, err := randomHex(16)
			if err != nil {
				log.Printf("生成调拨单公开 token 失败 transfer=%d: %v", transferID, err)
			} else {
				updates["public_token"] = publicToken
			}
		}

		// 条件更新抢占签收权：只有 approved 能进入 signed
		claimed := tx.Model(&models.Transfer{}).
			Where("id = ? AND status = ?", transferID, TransferStatusApproved).
			Updates(updates)
		if claimed.Error != nil {
			return claimed.Error
		}
		if claimed.RowsAffected == 0 {
			return errors.New("该调拨单已签收，不可再修改")
		}

		// 原资产：transferring → transferred_out（留在原单位台账）
		out := tx.Model(&models.Asset{}).
			Where("id = ? AND status = ?", original.ID, AssetStatusTransferring).
			Update("status", AssetStatusTransferred)
		if out.Error != nil {
			return out.Error
		}
		if out.RowsAffected == 0 {
			return errors.New("原资产状态不允许出库")
		}

		token, err := randomHex(16)
		if err != nil {
			return err
		}
		// 地点/部门按名称在调入方单位内解析：命中挂调入方记录 ID 并取记录名，未命中保留原文、ID 置空。
		// 解析失败静默降级，签收不得被主数据缺失阻断（design D1/D4/D5）。
		locID, locName := resolveTransferPlaceRef(tx, PlaceKindLocation, transfer.ToOrgID, original.Location)
		deptID, deptName := resolveTransferPlaceRef(tx, PlaceKindDepartment, transfer.ToOrgID, original.UseDept)
		locationSnapshot, deptSnapshot := original.Location, original.UseDept
		if locID != nil {
			locationSnapshot = locName
		}
		if deptID != nil {
			deptSnapshot = deptName
		}

		newAsset := &models.Asset{
			AssetNo:       fmt.Sprintf("%s-T%d", original.AssetNo, transferID),
			Name:          original.Name,
			CategoryCode:  original.CategoryCode,
			Spec:          original.Spec,
			PurchaseDate:  original.PurchaseDate,
			OriginalValue: original.OriginalValue,
			Location:      locationSnapshot,
			UseDept:       deptSnapshot,
			LocationID:    locID,
			DeptID:        deptID,
			SN:            original.SN,
			PhotoURL:      original.PhotoURL,
			Status:        AssetStatusInUse,
			Tags:          original.Tags,
			OrgID:         transfer.ToOrgID,
			SourceAssetID: &original.ID,
			OriginAssetNo: original.AssetNo,
			QRToken:       token,
			Remark:        original.Remark,
			ExtraAttrs:    original.ExtraAttrs,
			Photos:        original.Photos,
		}
		if err := tx.Create(newAsset).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Transfer{}).Where("id = ?", transferID).
			Update("new_asset_id", newAsset.ID).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.PoolListing{}).
			Where("id = ? AND status = ?", transfer.ListingID, PoolListingStatusLocked).
			Update("status", PoolListingStatusClosed).Error; err != nil {
			return err
		}

		if err := writeTransferFlow(tx, transferID, TransferNodeSign, userID, remark); err != nil {
			return err
		}

		// 通知调出单位确认人与审核员「调拨单已签收」（失败只记日志，不回滚签收）
		if err := SendNoticeByPermissionTx(tx, "transfers:confirm", transfer.FromOrgID,
			"调拨单已签收",
			"调拨单 "+transfer.TransferNo+"（资产「"+original.Name+"」）已由调入方签收",
			NoticeTypeTransferSigned, NoticeRelatedTransfer, transferID); err != nil {
			log.Printf("发送签收通知（调出单位）失败 transfer=%d: %v", transferID, err)
		}
		if err := SendNoticeByPermissionTx(tx, "transfers:audit", 0,
			"调拨单已签收",
			"调拨单 "+transfer.TransferNo+"（资产「"+original.Name+"」）已由调入方签收",
			NoticeTypeTransferSigned, NoticeRelatedTransfer, transferID); err != nil {
			log.Printf("发送签收通知（审核员）失败 transfer=%d: %v", transferID, err)
		}
		return nil
	})
}

// transferTerminalError 终态（已签收）单据不可再修改，返回明确的 400 中文提示（design D15）
func transferTerminalError(status string) error {
	if status == TransferStatusSigned {
		return errors.New("该调拨单已签收，不可再修改")
	}
	return nil
}

// GetTransferList 调剂单列表（scope=mine/todo_from/todo_audit/todo_sign/all）
func GetTransferList(userID uint, isAdmin bool, page, pageSize int, scope, status string) ([]TransferView, int64, error) {
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, 0, err
	}

	query := database.DB.Model(&models.Transfer{})
	switch scope {
	case "mine":
		query = query.Where("applicant_id = ?", userID)
	case "todo_from":
		query = query.Where("status = ? AND from_org_id = ?", TransferStatusPendingFrom, orgID)
	case "todo_audit":
		query = query.Where("status = ?", TransferStatusPendingAudit)
	case "todo_sign":
		query = query.Where("status = ? AND to_org_id = ?", TransferStatusApproved, orgID)
	default:
		if !isAdmin && orgID > 0 {
			query = query.Where("from_org_id = ? OR to_org_id = ?", orgID, orgID)
		}
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var transfers []models.Transfer
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&transfers).Error; err != nil {
		return nil, 0, err
	}
	if len(transfers) == 0 {
		return []TransferView{}, total, nil
	}
	return buildTransferViews(transfers), total, nil
}

// buildTransferViews 批量组装调剂单列表视图（资产/单位/人员名称），列表与工作台共用
func buildTransferViews(transfers []models.Transfer) []TransferView {
	if len(transfers) == 0 {
		return []TransferView{}
	}

	assetIDs := make([]uint, 0, len(transfers))
	orgIDs := make([]uint, 0, len(transfers)*2)
	userIDs := make([]uint, 0, len(transfers)*3)
	for _, transfer := range transfers {
		assetIDs = append(assetIDs, transfer.AssetID)
		orgIDs = append(orgIDs, transfer.FromOrgID, transfer.ToOrgID)
		userIDs = append(userIDs, transfer.ApplicantID, transfer.AuditBy, transfer.SignBy)
	}
	assetMap := loadAssetMap(assetIDs)
	orgMap := loadOrgNameMap(orgIDs)
	userMap := loadUserNameMap(userIDs)

	views := make([]TransferView, 0, len(transfers))
	for _, transfer := range transfers {
		view := TransferView{Transfer: transfer}
		if asset, ok := assetMap[transfer.AssetID]; ok {
			view.AssetName = asset.Name
			view.AssetNo = asset.AssetNo
			view.AssetSpec = asset.Spec
		}
		view.FromOrgName = orgMap[transfer.FromOrgID]
		view.ToOrgName = orgMap[transfer.ToOrgID]
		view.ApplicantName = userMap[transfer.ApplicantID]
		view.AuditByName = userMap[transfer.AuditBy]
		view.SignByName = userMap[transfer.SignBy]
		views = append(views, view)
	}
	return views
}

// GetTransferWorkbench 待办工作台（design D10）：按权限码 + 单位聚合四组。
//
// 口径：
//   - pending（待我处理）：审核员=全部 pending_audit；有确认权=本单位 pending_from；
//     有签收权=本单位 approved；超管按审核员口径（仅 pending_audit）
//   - auditing（审核中）：我提交的 pending_from/pending_audit，排除已落入我的待办的行
//   - done（已完成）：我提交的或我单位为调入方的 signed
//   - rejected（已驳回）：同 done 范围但状态为 rejected；cancelled 不进看板
func GetTransferWorkbench(userID uint, isAdmin bool, limit int) (*TransferWorkbench, error) {
	if limit <= 0 {
		limit = transferWorkbenchDefaultLimit
	}
	if limit > transferWorkbenchMaxLimit {
		limit = transferWorkbenchMaxLimit
	}
	orgID, err := resolveOrgID(userID)
	if err != nil && !isAdmin {
		return nil, err
	}

	canAudit := userHasPermission(userID, "transfers:audit")
	canConfirm := userHasPermission(userID, "transfers:confirm")
	canSign := userHasPermission(userID, "transfers:sign")
	if isAdmin {
		// 超管按审核员口径，不把本单位确认/待签收混入待办
		canAudit, canConfirm, canSign = true, false, false
	}

	pendingScope := func() *gorm.DB {
		conds := make([]string, 0, 3)
		args := make([]interface{}, 0, 4)
		if canAudit {
			conds = append(conds, "status = ?")
			args = append(args, TransferStatusPendingAudit)
		}
		if canConfirm {
			conds = append(conds, "(status = ? AND from_org_id = ?)")
			args = append(args, TransferStatusPendingFrom, orgID)
		}
		if canSign {
			conds = append(conds, "(status = ? AND to_org_id = ?)")
			args = append(args, TransferStatusApproved, orgID)
		}
		query := database.DB.Model(&models.Transfer{})
		if len(conds) == 0 {
			return query.Where("1 = 0")
		}
		return query.Where(strings.Join(conds, " OR "), args...)
	}

	auditingScope := func() *gorm.DB {
		query := database.DB.Model(&models.Transfer{}).Where("applicant_id = ?", userID)
		if canAudit {
			// pending_audit 已计入「待我处理」，审核中不再重复展示
			return query.Where("status = ?", TransferStatusPendingFrom)
		}
		return query.Where("status IN ?", []string{TransferStatusPendingFrom, TransferStatusPendingAudit})
	}

	doneScope := func() *gorm.DB {
		return scopeApplicantOrToOrg(
			database.DB.Model(&models.Transfer{}).Where("status = ?", TransferStatusSigned), userID, orgID)
	}
	rejectedScope := func() *gorm.DB {
		return scopeApplicantOrToOrg(
			database.DB.Model(&models.Transfer{}).Where("status = ?", TransferStatusRejected), userID, orgID)
	}

	loadGroup := func(scope func() *gorm.DB) (TransferWorkbenchGroup, error) {
		var total int64
		if err := scope().Count(&total).Error; err != nil {
			return TransferWorkbenchGroup{}, err
		}
		var transfers []models.Transfer
		if err := scope().Order("id DESC").Limit(limit).Find(&transfers).Error; err != nil {
			return TransferWorkbenchGroup{}, err
		}
		return TransferWorkbenchGroup{Total: total, List: buildTransferViews(transfers)}, nil
	}

	workbench := &TransferWorkbench{}
	if workbench.Groups.Pending, err = loadGroup(pendingScope); err != nil {
		return nil, err
	}
	if workbench.Groups.Auditing, err = loadGroup(auditingScope); err != nil {
		return nil, err
	}
	if workbench.Groups.Done, err = loadGroup(doneScope); err != nil {
		return nil, err
	}
	if workbench.Groups.Rejected, err = loadGroup(rejectedScope); err != nil {
		return nil, err
	}
	workbench.Counts = TransferWorkbenchCounts{
		Pending:  workbench.Groups.Pending.Total,
		Auditing: workbench.Groups.Auditing.Total,
		Done:     workbench.Groups.Done.Total,
		Rejected: workbench.Groups.Rejected.Total,
	}
	return workbench, nil
}

// scopeApplicantOrToOrg 我提交的或我单位为调入方的单据
func scopeApplicantOrToOrg(query *gorm.DB, userID, orgID uint) *gorm.DB {
	if orgID > 0 {
		return query.Where("(applicant_id = ? OR to_org_id = ?)", userID, orgID)
	}
	return query.Where("applicant_id = ?", userID)
}

// GetTransferDetail 调剂单详情（申请人与双方单位、超管、审核员可见）
func GetTransferDetail(id, userID uint, isAdmin bool) (*TransferDetail, error) {
	var transfer models.Transfer
	if err := database.DB.First(&transfer, id).Error; err != nil {
		return nil, ErrTransferNotFound
	}
	if err := checkTransferAccess(&transfer, userID, isAdmin); err != nil {
		return nil, err
	}

	var asset models.Asset
	if err := database.DB.First(&asset, transfer.AssetID).Error; err != nil {
		return nil, ErrAssetNotFound
	}

	detail := &TransferDetail{
		Transfer:      transfer,
		Asset:         asset,
		FromOrgName:   loadOrgNameMap([]uint{transfer.FromOrgID})[transfer.FromOrgID],
		ToOrgName:     loadOrgNameMap([]uint{transfer.ToOrgID})[transfer.ToOrgID],
		ApplicantName: loadUserNameMap([]uint{transfer.ApplicantID})[transfer.ApplicantID],
	}

	if transfer.NewAssetID != nil {
		var newAsset models.Asset
		if err := database.DB.First(&newAsset, *transfer.NewAssetID).Error; err == nil {
			detail.NewAsset = &newAsset
		}
	}

	var flows []models.TransferFlow
	if err := database.DB.Where("transfer_id = ?", id).Order("created_at ASC, id ASC").Find(&flows).Error; err != nil {
		return nil, err
	}
	detail.History = flows
	return detail, nil
}

// GetTransferOrder 调拨单打印数据（审批通过后才有单号）
func GetTransferOrder(id, userID uint, isAdmin bool) (*TransferOrder, error) {
	detail, err := GetTransferDetail(id, userID, isAdmin)
	if err != nil {
		return nil, err
	}
	transfer := detail.Transfer
	if transfer.OrderNo == "" {
		return nil, errors.New("调拨单尚未生成")
	}

	order := &TransferOrder{
		OrderNo:      transfer.OrderNo,
		TransferNo:   transfer.TransferNo,
		FromOrgName:  detail.FromOrgName,
		ToOrgName:    detail.ToOrgName,
		AssetNo:      detail.Asset.AssetNo,
		AssetName:    detail.Asset.Name,
		AssetSpec:    detail.Asset.Spec,
		CategoryCode: detail.Asset.CategoryCode,
		Purpose:      transfer.Purpose,
		ReceiveDept:  transfer.ReceiveDept,
		Applicant:    detail.ApplicantName,
		Status:       transfer.Status,
		SignPhotoURL: transfer.SignPhotoURL,
	}
	if transfer.PublicToken != nil {
		order.PublicToken = strings.TrimSpace(*transfer.PublicToken)
	}
	if transfer.AuditBy > 0 {
		order.AuditBy = loadUserNameMap([]uint{transfer.AuditBy})[transfer.AuditBy]
	}
	if transfer.AuditAt != nil {
		order.AuditAt = formatHistoryTime(*transfer.AuditAt)
	}
	if transfer.SignAt != nil {
		order.SignAt = formatHistoryTime(*transfer.SignAt)
	}
	return order, nil
}

// GetPublicTransferByToken 调拨单公开摘要：免登录、最小披露（design D12）。
// 仅返回单号、资产名、双方单位、状态与节点时间，不含原值/SN/用途/备注/操作人。
func GetPublicTransferByToken(token string) (*PublicTransfer, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrTransferNotFound
	}
	var transfer models.Transfer
	if err := database.DB.Where("public_token = ?", token).First(&transfer).Error; err != nil {
		return nil, ErrTransferNotFound
	}

	assetName := ""
	var asset models.Asset
	if err := database.DB.Select("id", "name").First(&asset, transfer.AssetID).Error; err == nil {
		assetName = asset.Name
	}
	orgMap := loadOrgNameMap([]uint{transfer.FromOrgID, transfer.ToOrgID})

	var flows []models.TransferFlow
	if err := database.DB.Where("transfer_id = ?", transfer.ID).
		Order("created_at ASC, id ASC").Find(&flows).Error; err != nil {
		return nil, err
	}
	nodes := make([]PublicTransferNode, 0, len(flows))
	for _, flow := range flows {
		_, label, ok := transferNodeMeta(flow.Node)
		if !ok {
			continue
		}
		nodes = append(nodes, PublicTransferNode{
			Label:      label,
			OperatedAt: flow.CreatedAt.Format("2006-01-02 15:04"),
		})
	}

	return &PublicTransfer{
		OrderNo:     transfer.OrderNo,
		TransferNo:  transfer.TransferNo,
		AssetName:   assetName,
		FromOrgName: orgMap[transfer.FromOrgID],
		ToOrgName:   orgMap[transfer.ToOrgID],
		Status:      transfer.Status,
		StatusLabel: transferStatusLabel(transfer.Status),
		Nodes:       nodes,
	}, nil
}

// checkTransferAccess 申请人 / 调出单位 / 调入单位 / 审核员 / 超管可读
func checkTransferAccess(transfer *models.Transfer, userID uint, isAdmin bool) error {
	if isAdmin || transfer.ApplicantID == userID {
		return nil
	}
	orgID, err := resolveOrgID(userID)
	if err == nil && (transfer.FromOrgID == orgID || transfer.ToOrgID == orgID) {
		return nil
	}
	if userHasPermission(userID, "transfers:audit") {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrTransferForbidden
}

// releaseTransferAssets 退回上架单与资产（驳回/撤回共用）：listing locked→approved，asset transferring→idle
func releaseTransferAssets(tx *gorm.DB, transfer *models.Transfer) error {
	if err := tx.Model(&models.PoolListing{}).
		Where("id = ? AND status = ?", transfer.ListingID, PoolListingStatusLocked).
		Update("status", PoolListingStatusApproved).Error; err != nil {
		return err
	}
	return tx.Model(&models.Asset{}).
		Where("id = ? AND status = ?", transfer.AssetID, AssetStatusTransferring).
		Update("status", AssetStatusIdle).Error
}

// writeTransferFlow 写一条流转节点（操作人姓名快照）
func writeTransferFlow(tx *gorm.DB, transferID uint, node string, operatorID uint, remark string) error {
	return tx.Create(&models.TransferFlow{
		TransferID:   transferID,
		Node:         node,
		OperatorID:   operatorID,
		OperatorName: userDisplayNameTx(tx, operatorID),
		Remark:       remark,
	}).Error
}

// userDisplayNameTx 在事务连接内取用户显示名（RealName 优先，回退 Username）。
// 必须走 tx：单连接场景下用全局连接会在事务内取新连接而死锁。
func userDisplayNameTx(tx *gorm.DB, userID uint) string {
	if userID == 0 {
		return ""
	}
	var user models.User
	if err := tx.Select("id", "real_name", "username").First(&user, userID).Error; err != nil {
		return ""
	}
	if user.RealName != "" {
		return user.RealName
	}
	return user.Username
}

// userHasPermission 判断账号是否拥有权限码（超管视为拥有全部）
func userHasPermission(userID uint, code string) bool {
	var user models.User
	if err := database.DB.Select("id", "is_admin").First(&user, userID).Error; err != nil {
		return false
	}
	if user.IsAdmin {
		return true
	}
	var count int64
	database.DB.Table("user_roles").
		Joins("JOIN role_permissions ON role_permissions.role_id = user_roles.role_id").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("user_roles.user_id = ? AND permissions.code = ?", userID, code).
		Count(&count)
	return count > 0
}

// nextDailySerial 生成 DB{yyyyMMdd}{4位序号}，在事务内取当日已有最大值 +1
func nextDailySerial(tx *gorm.DB, column string, at time.Time) (string, error) {
	prefix := "DB" + at.Format("20060102")
	var maxSeq int
	sql := fmt.Sprintf(
		"SELECT COALESCE(MAX(CAST(SUBSTR(%s, %d) AS INTEGER)), 0) FROM transfers WHERE %s LIKE ?",
		column, len(prefix)+1, column)
	row := tx.Raw(sql, prefix+"%").Row()
	if err := row.Scan(&maxSeq); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", prefix, maxSeq+1), nil
}

// isUniqueViolation 判断是否唯一索引冲突（SQLite/MySQL 两种错误文案）
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate entry")
}
