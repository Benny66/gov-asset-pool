package services

import (
	"errors"
	"log"
	"time"

	"gov-asset-pool/database"
	"gov-asset-pool/internal/noticecat"
	"gov-asset-pool/models"

	"gorm.io/gorm"
)

// 站内消息类型常量（与 design.md 数据模型 notices.type 一致）
const (
	NoticeTypeTransferSubmitted = noticecat.TypeTransferSubmitted
	NoticeTypeTransferApproved  = noticecat.TypeTransferApproved
	NoticeTypeTransferRejected  = noticecat.TypeTransferRejected
	NoticeTypePendingSign       = noticecat.TypePendingSign
	NoticeTypePoolAudited       = noticecat.TypePoolAudited
	NoticeTypeTransferSigned    = noticecat.TypeTransferSigned
)

// 消息分类常量（design D11：notices.category）
const (
	NoticeCategoryTodo   = noticecat.Todo
	NoticeCategoryResult = noticecat.Result
	NoticeCategorySign   = noticecat.Sign
)

// NoticeScopePending 未读数口径：仅统计待处理（todo + sign）
const NoticeScopePending = "pending"

// noticeCategoryByType 消息类型 → 分类；未知类型归 result。
// 映射的单一真相在 internal/noticecat，database 启动回填复用同一实现。
func noticeCategoryByType(noticeType string) string {
	return noticecat.ByType(noticeType)
}

// 消息关联业务对象类型（related_type）
const (
	NoticeRelatedTransfer    = "transfer"
	NoticeRelatedPoolListing = "pool_listing"
)

// ErrNoticeNotFound 消息不存在或不属于当前账号（统一按不存在处理，避免越权探测）
var ErrNoticeNotFound = errors.New("消息不存在")

// SendNoticeTx 在指定事务内写入一条站内消息。
// tx 传 nil 时使用全局连接（用于事务外的通知）；传业务事务时消息与业务同生共死。
func SendNoticeTx(tx *gorm.DB, userID uint, title, content, noticeType, relatedType string, relatedID uint) error {
	if userID == 0 {
		return nil
	}
	db := tx
	if db == nil {
		db = database.DB
	}
	notice := &models.Notice{
		UserID:      userID,
		Title:       title,
		Content:     content,
		Type:        noticeType,
		RelatedType: relatedType,
		RelatedID:   relatedID,
		Category:    noticeCategoryByType(noticeType),
	}
	return db.Create(notice).Error
}

// SendNoticeByPermissionTx 按权限码给启用账号批量发消息（orgID=0 表示不限单位；超管一并纳入）。
// 与 SendNoticeTx 一样可传业务事务，保证业务回滚时消息不落库。
// 返回写入过程中遇到的第一个错误，调用方按 design「消息失败只记日志、不阻断主流程」处理。
func SendNoticeByPermissionTx(tx *gorm.DB, permissionCode string, orgID uint,
	title, content, noticeType, relatedType string, relatedID uint) error {
	db := tx
	if db == nil {
		db = database.DB
	}

	roleIDs := db.Table("role_permissions").
		Select("role_permissions.role_id").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("permissions.code = ?", permissionCode)
	userIDs := db.Table("user_roles").Select("user_id").Where("role_id IN (?)", roleIDs)

	query := db.Model(&models.User{}).Where("status = ?", 1)
	if orgID > 0 {
		query = query.Where("org_id = ?", orgID)
	}
	query = query.Where("is_admin = ? OR id IN (?)", true, userIDs)

	var users []models.User
	if err := query.Select("id").Find(&users).Error; err != nil {
		return err
	}

	var firstErr error
	category := noticeCategoryByType(noticeType)
	for _, user := range users {
		notice := &models.Notice{
			UserID:      user.ID,
			Title:       title,
			Content:     content,
			Type:        noticeType,
			RelatedType: relatedType,
			RelatedID:   relatedID,
			Category:    category,
		}
		if err := db.Create(notice).Error; err != nil {
			log.Printf("发送站内消息失败 user=%d code=%s: %v", user.ID, permissionCode, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// GetNoticeList 本人消息分页（isRead 为 nil 时不过滤；category 为空时不过滤分类）
func GetNoticeList(userID uint, page, pageSize int, isRead *bool, category string) ([]models.Notice, int64, error) {
	var list []models.Notice
	var total int64

	query := database.DB.Model(&models.Notice{}).Where("user_id = ?", userID)
	if isRead != nil {
		query = query.Where("is_read = ?", *isRead)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetNoticeUnreadCount 本人未读数：scope=pending 时只统计 todo + sign（design D11），
// 其他取值（含空）保持一期语义统计全部未读，供消息中心展示。
func GetNoticeUnreadCount(userID uint, scope string) (int64, error) {
	query := database.DB.Model(&models.Notice{}).
		Where("user_id = ? AND is_read = ?", userID, false)
	if scope == NoticeScopePending {
		query = query.Where("category IN ?", noticecat.PendingCategories())
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// MarkNoticeRead 单条已读（仅本人；非本人按不存在返回）
func MarkNoticeRead(userID, id uint) error {
	var notice models.Notice
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&notice).Error; err != nil {
		return ErrNoticeNotFound
	}
	if notice.IsRead {
		return nil
	}
	return database.DB.Model(&notice).Updates(map[string]interface{}{
		"is_read": true,
		"read_at": time.Now(),
	}).Error
}

// MarkAllNoticesRead 本人全部已读
func MarkAllNoticesRead(userID uint) error {
	return database.DB.Model(&models.Notice{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": time.Now(),
		}).Error
}
