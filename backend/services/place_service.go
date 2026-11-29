package services

import (
	"errors"
	"fmt"
	"gov-asset-pool/database"
	"gov-asset-pool/models"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 地点/部门（place-department 主数据）服务层。
// 两张表字段同构（见 models/place.go 与 design D1），故此处用 kind 区分表名，
// 查询/写入逻辑共用一套；资产侧通过 location_id / dept_id 引用（design D2）。
const (
	// PlaceKindLocation 存放地点（表 storage_locations）
	PlaceKindLocation = "location"
	// PlaceKindDepartment 使用部门（表 departments）
	PlaceKindDepartment = "department"
)

// PlaceItem 地点/部门通用出参（两张表同构，共用同一 DTO，前端两 tab 复用同一套渲染）
type PlaceItem struct {
	ID        uint      `json:"id"`
	OrgID     uint      `json:"org_id"`
	Name      string    `json:"name"`
	Status    int       `json:"status"` // 1:启用 0:停用
	Remark    string    `json:"remark"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PlaceUpdateInput 更新入参；字段为 nil 表示不修改（与既有 UpdateOrg 的「非空才更新」同口径）
type PlaceUpdateInput struct {
	Name   *string
	Status *int
	Remark *string
}

// placeSpec 描述一个 kind 对应的表名、中文名，以及资产表上对应的快照列/引用列
type placeSpec struct {
	Table      string // 主数据表名
	Label      string // 中文名，用于拼错误文案
	NameColumn string // assets 上的兼容快照列（location / use_dept）
	RefColumn  string // assets 上的引用列（location_id / dept_id）
}

// placeSpecOf 按 kind 取表规格，未知 kind 返回错误（不 panic，交由上层转 400）
func placeSpecOf(kind string) (placeSpec, error) {
	switch kind {
	case PlaceKindLocation:
		return placeSpec{Table: "storage_locations", Label: "地点", NameColumn: "location", RefColumn: "location_id"}, nil
	case PlaceKindDepartment:
		return placeSpec{Table: "departments", Label: "部门", NameColumn: "use_dept", RefColumn: "dept_id"}, nil
	}
	return placeSpec{}, errors.New("未知的地点/部门类型")
}

// ResolvePlaceOrgID 取登录账号的归属单位（导出包装：controller 需要，resolveOrgID 在本包内未导出）
func ResolvePlaceOrgID(userID uint) (uint, error) {
	return resolveOrgID(userID)
}

// GetPlaceList 分页查询某单位下的地点/部门：按名称模糊、按状态过滤，id ASC 排序
func GetPlaceList(kind string, page, pageSize, orgID uint, keyword string, status *int) ([]PlaceItem, int64, error) {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return nil, 0, err
	}
	// 兜底分页参数：uint 下 page-1 会下溢，必须先夹住
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 10
	}

	query := database.DB.Table(spec.Table).Where("org_id = ?", orgID)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	list := make([]PlaceItem, 0)
	if err := query.
		Select("id, org_id, name, status, remark, created_at, updated_at").
		Order("id ASC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Scan(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetPlaceOptions 返回某单位下启用状态的地点/部门，供资产表单与列表筛选下拉使用
func GetPlaceOptions(kind string, orgID uint) ([]PlaceItem, error) {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return nil, err
	}
	list := make([]PlaceItem, 0)
	if err := database.DB.Table(spec.Table).
		Select("id, org_id, name, status").
		Where("org_id = ? AND status = ?", orgID, 1).
		Order("id ASC").
		Scan(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// CreatePlace 新建地点/部门：名称 TRIM 后非空，(org_id, name) 唯一
func CreatePlace(kind string, orgID uint, name string, status int, remark string) (*PlaceItem, error) {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return nil, err
	}
	if orgID == 0 {
		return nil, errors.New("请选择有效单位")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%s名称不能为空", spec.Label)
	}
	if status != 0 && status != 1 {
		status = 1
	}
	if err := checkPlaceUnique(spec, orgID, name, 0); err != nil {
		return nil, err
	}

	var id uint
	switch kind {
	case PlaceKindLocation:
		record := models.StorageLocation{OrgID: orgID, Name: name, Status: status, Remark: remark}
		if err := database.DB.Create(&record).Error; err != nil {
			return nil, err
		}
		id = record.ID
	case PlaceKindDepartment:
		record := models.Department{OrgID: orgID, Name: name, Status: status, Remark: remark}
		if err := database.DB.Create(&record).Error; err != nil {
			return nil, err
		}
		id = record.ID
	}
	return getPlaceItem(spec, id)
}

// UpdatePlace 更新地点/部门；name 变化时在同一事务内同步刷新资产快照（design D8）。
// 不同步会出现「列表显示旧名、按 ID 筛选命中新名」的矛盾，导出也会带旧名上报。
func UpdatePlace(kind string, id, orgID uint, input PlaceUpdateInput) (*PlaceItem, error) {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return nil, err
	}

	var current PlaceItem
	if err := database.DB.Table(spec.Table).
		Select("id, org_id, name, status, remark").
		Where("id = ?", id).
		Take(&current).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("记录不存在")
		}
		return nil, err
	}
	if orgID != 0 && current.OrgID != orgID {
		return nil, errors.New("记录不属于该单位")
	}

	updates := map[string]interface{}{}
	newName := current.Name
	if input.Name != nil {
		newName = strings.TrimSpace(*input.Name)
		if newName == "" {
			return nil, fmt.Errorf("%s名称不能为空", spec.Label)
		}
		if newName != current.Name {
			if err := checkPlaceUnique(spec, current.OrgID, newName, id); err != nil {
				return nil, err
			}
		}
		updates["name"] = newName
	}
	if input.Status != nil {
		if *input.Status != 0 && *input.Status != 1 {
			return nil, errors.New("状态必须为 0 或 1")
		}
		updates["status"] = *input.Status
	}
	if input.Remark != nil {
		updates["remark"] = *input.Remark
	}
	if len(updates) == 0 {
		return &current, nil
	}

	if err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(spec.Table).Where("id = ?", id).Updates(updates).Error; err != nil {
			return err
		}
		if newName == current.Name {
			return nil
		}
		// 同一事务内同步资产快照：assets.location = 新名称 WHERE location_id = id（部门同理）
		return tx.Model(&models.Asset{}).
			Where(spec.RefColumn+" = ?", id).
			Update(spec.NameColumn, newName).Error
	}); err != nil {
		return nil, err
	}
	return getPlaceItem(spec, id)
}

// TogglePlaceStatus 启用/停用地点/部门
func TogglePlaceStatus(kind string, id uint, status int) error {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return err
	}
	if status != 0 && status != 1 {
		return errors.New("状态必须为 0 或 1")
	}

	result := database.DB.Table(spec.Table).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	// MySQL 下新值与原值相同时 RowsAffected 为 0，需再确认记录是否真的不存在
	if result.RowsAffected == 0 {
		var count int64
		if err := database.DB.Table(spec.Table).Where("id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return errors.New("记录不存在")
		}
	}
	return nil
}

// DeletePlace 删除地点/部门；已被资产引用时拒绝删除（design D7：拒绝而非级联置空）
func DeletePlace(kind string, id uint) error {
	spec, err := placeSpecOf(kind)
	if err != nil {
		return err
	}

	var exists int64
	if err := database.DB.Table(spec.Table).Where("id = ?", id).Count(&exists).Error; err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("记录不存在")
	}

	var refCount int64
	if err := database.DB.Model(&models.Asset{}).Where(spec.RefColumn+" = ?", id).Count(&refCount).Error; err != nil {
		return err
	}
	if refCount > 0 {
		return fmt.Errorf("该%s已被资产引用，无法删除，可改为停用", spec.Label)
	}

	switch kind {
	case PlaceKindLocation:
		return database.DB.Delete(&models.StorageLocation{}, id).Error
	case PlaceKindDepartment:
		return database.DB.Delete(&models.Department{}, id).Error
	}
	return errors.New("未知的地点/部门类型")
}

// checkPlaceUnique 校验 (org_id, name) 唯一；excludeID 用于更新时排除自身（0 表示不排除）
func checkPlaceUnique(spec placeSpec, orgID uint, name string, excludeID uint) error {
	var count int64
	query := database.DB.Table(spec.Table).Where("org_id = ? AND name = ?", orgID, name)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("该单位下%s名称已存在", spec.Label)
	}
	return nil
}

// getPlaceItem 按 ID 读取单条记录
func getPlaceItem(spec placeSpec, id uint) (*PlaceItem, error) {
	var item PlaceItem
	if err := database.DB.Table(spec.Table).
		Select("id, org_id, name, status, remark, created_at, updated_at").
		Where("id = ?", id).
		Take(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("记录不存在")
		}
		return nil, err
	}
	return &item, nil
}
