package models

// StorageLocation 存放地点主数据（表 storage_locations）
//
// 与 Department 分两张表而非「一张表 + kind」：两者后续扩展方向不同（地点要地址/容量，
// 部门要层级/负责人），合表后任何一方扩展都得拆表（见 design D1）。
// 同一单位下名称唯一：复合唯一索引 uniq_storage_location_org_name。
type StorageLocation struct {
	BaseModel
	OrgID  uint   `gorm:"index;not null;uniqueIndex:uniq_storage_location_org_name,priority:1" json:"org_id"`
	Name   string `gorm:"size:100;not null;uniqueIndex:uniq_storage_location_org_name,priority:2" json:"name"`
	Status int    `gorm:"default:1" json:"status"` // 1:启用 0:停用
	Remark string `gorm:"size:500" json:"remark"`
}

// Department 部门主数据（表 departments）
//
// 字段与 StorageLocation 同构；同一单位下名称唯一：复合唯一索引 uniq_department_org_name。
type Department struct {
	BaseModel
	OrgID  uint   `gorm:"index;not null;uniqueIndex:uniq_department_org_name,priority:1" json:"org_id"`
	Name   string `gorm:"size:100;not null;uniqueIndex:uniq_department_org_name,priority:2" json:"name"`
	Status int    `gorm:"default:1" json:"status"` // 1:启用 0:停用
	Remark string `gorm:"size:500" json:"remark"`
}
