package models

// Org 单位（组织）模型
type Org struct {
	BaseModel
	Name     string `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Code     string `gorm:"size:50;uniqueIndex" json:"code"`
	Type     string `gorm:"size:20;default:unit" json:"type"` // region:区/镇 unit:单位
	ParentID uint   `gorm:"index;default:0" json:"parent_id"`
	Region   string `gorm:"size:50;index" json:"region"`
	Contact  string `gorm:"size:50" json:"contact"`
	Phone    string `gorm:"size:20" json:"phone"`
	Status   int    `gorm:"default:1" json:"status"` // 1:启用 0:停用
	Sort     int    `gorm:"default:0" json:"sort"`
	Remark   string `gorm:"size:500" json:"remark"`
}
