package models

import "time"

// Asset 资产档案模型
type Asset struct {
	BaseModel
	AssetNo       string  `gorm:"size:64;not null;uniqueIndex" json:"asset_no"`
	Name          string  `gorm:"size:100;not null" json:"name"`
	CategoryCode  string  `gorm:"size:50;index" json:"category_code"`
	Spec          string  `gorm:"size:200" json:"spec"`
	PurchaseDate  string  `gorm:"size:20" json:"purchase_date"`
	OriginalValue float64 `json:"original_value"`
	Location      string  `gorm:"size:200" json:"location"`
	UseDept       string  `gorm:"size:100" json:"use_dept"`
	// LocationID 引用 place-department 主数据（storage_locations）；location 为兼容快照（见 design D2）
	LocationID *uint `gorm:"index" json:"location_id"`
	// DeptID 引用 place-department 主数据（departments）；use_dept 为兼容快照（见 design D2）
	DeptID        *uint  `gorm:"index" json:"dept_id"`
	SN            string `gorm:"size:100" json:"sn"`
	PhotoURL      string `gorm:"size:500" json:"photo_url"`
	Status        string `gorm:"size:20;index;default:in_use" json:"status"`
	Tags          string `gorm:"size:200" json:"tags"`
	OrgID         uint   `gorm:"index;not null" json:"org_id"`
	SourceAssetID *uint  `gorm:"index" json:"source_asset_id"`
	OriginAssetNo string `gorm:"size:64;index" json:"origin_asset_no"`
	QRToken       string `gorm:"size:64;uniqueIndex" json:"qr_token"`
	Remark        string `gorm:"size:500" json:"remark"`
	// ExtraAttrs 分类专属字段 JSON 对象（空串按 {} 处理，见 design D2）
	ExtraAttrs string `gorm:"type:text" json:"extra_attrs"`
	// Photos 有序图片 URL JSON 数组，最多 9 项；photo_url 恒等于首项（见 design D3）
	Photos string `gorm:"type:text" json:"photos"`
}

// PoolListing 公物仓上架单模型
type PoolListing struct {
	BaseModel
	AssetID       uint       `gorm:"index;not null" json:"asset_id"`
	OrgID         uint       `gorm:"index" json:"org_id"`
	Status        string     `gorm:"size:20;index;default:pending" json:"status"`
	ActiveAssetID *uint      `gorm:"uniqueIndex" json:"active_asset_id"`
	Condition     string     `gorm:"size:50" json:"condition"`
	Description   string     `gorm:"size:500" json:"description"`
	SubmittedBy   uint       `json:"submitted_by"`
	AuditedBy     uint       `json:"audited_by"`
	AuditRemark   string     `gorm:"size:500" json:"audit_remark"`
	AuditedAt     *time.Time `json:"audited_at"`
	Remark        string     `gorm:"size:500" json:"remark"`
}

// Transfer 调剂单模型
type Transfer struct {
	BaseModel
	TransferNo    string     `gorm:"size:64;uniqueIndex" json:"transfer_no"`
	ListingID     uint       `gorm:"index" json:"listing_id"`
	AssetID       uint       `gorm:"index;not null" json:"asset_id"`
	FromOrgID     uint       `gorm:"index" json:"from_org_id"`
	ToOrgID       uint       `gorm:"index" json:"to_org_id"`
	ApplicantID   uint       `gorm:"index" json:"applicant_id"`
	Purpose       string     `gorm:"size:500;not null" json:"purpose"`
	ReceiveDept   string     `gorm:"size:100" json:"receive_dept"`
	Status        string     `gorm:"size:20;index" json:"status"`
	ActiveLock    *string    `gorm:"size:64;uniqueIndex" json:"active_lock"`
	FromConfirmBy uint       `json:"from_confirm_by"`
	FromConfirmAt *time.Time `json:"from_confirm_at"`
	AuditBy       uint       `json:"audit_by"`
	AuditAt       *time.Time `json:"audit_at"`
	AuditRemark   string     `gorm:"size:500" json:"audit_remark"`
	RejectReason  string     `gorm:"size:500" json:"reject_reason"`
	SignBy        uint       `json:"sign_by"`
	SignAt        *time.Time `json:"sign_at"`
	OrderNo       string     `gorm:"size:64" json:"order_no"`
	NewAssetID    *uint      `json:"new_asset_id"`
	Remark        string     `gorm:"size:500" json:"remark"`
	// 交付方式：self_pickup 自取 / delivery 配送（见 design D1 数据模型）
	DeliveryMethod string `gorm:"size:20;default:self_pickup" json:"delivery_method"`
	// ExpectedAt 期望交付日期 YYYY-MM-DD（配送必填）
	ExpectedAt string `gorm:"size:20" json:"expected_at"`
	// SignPhotoURL 签收照片地址（可空）
	SignPhotoURL string `gorm:"size:500" json:"sign_photo_url"`
	// PublicToken 调拨单公开摘要 token：审批通过时生成、签收缺失补生成；历史单为 NULL
	PublicToken *string `gorm:"size:64;uniqueIndex" json:"public_token"`
}

// TransferFlow 调剂流转节点模型
type TransferFlow struct {
	BaseModel
	TransferID   uint   `gorm:"index;not null" json:"transfer_id"`
	Node         string `gorm:"size:30" json:"node"`
	OperatorID   uint   `json:"operator_id"`
	OperatorName string `gorm:"size:50" json:"operator_name"`
	Remark       string `gorm:"size:500" json:"remark"`
}

// Notice 站内消息模型
type Notice struct {
	BaseModel
	UserID      uint       `gorm:"not null;index;index:idx_notices_user_read,priority:1" json:"user_id"`
	Title       string     `gorm:"size:200;not null" json:"title"`
	Content     string     `gorm:"size:500" json:"content"`
	Type        string     `gorm:"size:30;index" json:"type"`
	RelatedType string     `gorm:"size:30" json:"related_type"`
	RelatedID   uint       `json:"related_id"`
	IsRead      bool       `gorm:"default:false;index;index:idx_notices_user_read,priority:2" json:"is_read"`
	ReadAt      *time.Time `json:"read_at"`
	// Category 消息分类：todo 待办 / result 审批结果 / sign 签收提醒（见 design D11）
	Category string `gorm:"size:20;index;default:''" json:"category"`
}

// InventoryTask 盘点任务模型
type InventoryTask struct {
	BaseModel
	Name         string     `gorm:"size:100;not null" json:"name"`
	OrgID        uint       `gorm:"index" json:"org_id"`
	Status       string     `gorm:"size:20;default:ongoing" json:"status"`
	TotalCount   int        `json:"total_count"`
	CheckedCount int        `json:"checked_count"`
	CreatedBy    uint       `json:"created_by"`
	FinishedAt   *time.Time `json:"finished_at"`
	Remark       string     `gorm:"size:500" json:"remark"`
}

// InventoryItem 盘点项模型
type InventoryItem struct {
	BaseModel
	TaskID    uint       `gorm:"not null;index;index:idx_inventory_task_asset,priority:1" json:"task_id"`
	AssetID   uint       `gorm:"not null;index;index:idx_inventory_task_asset,priority:2" json:"asset_id"`
	Result    string     `gorm:"size:20;default:pending" json:"result"`
	CheckedBy uint       `json:"checked_by"`
	CheckedAt *time.Time `json:"checked_at"`
	Remark    string     `gorm:"size:500" json:"remark"`
}
