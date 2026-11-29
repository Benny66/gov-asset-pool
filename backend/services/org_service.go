package services

import (
	"errors"
	"gov-asset-pool/database"
	"gov-asset-pool/models"
)

// OrgAllResult 启用单位下拉数据（含去重后的地区列表）
type OrgAllResult struct {
	List    []models.Org `json:"list"`
	Regions []string     `json:"regions"`
}

// GetOrgList 分页查询单位列表
func GetOrgList(page, pageSize int, keyword, orgType string, status *int) ([]models.Org, int64, error) {
	var list []models.Org
	var total int64

	query := database.DB.Model(&models.Org{})
	if keyword != "" {
		query = query.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if orgType != "" {
		query = query.Where("type = ?", orgType)
	}
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetOrg 获取单个单位
func GetOrg(id uint) (*models.Org, error) {
	var org models.Org
	if err := database.DB.First(&org, id).Error; err != nil {
		return nil, errors.New("单位不存在")
	}
	return &org, nil
}

// GetAllOrgs 返回启用单位列表与去重地区列表（供下拉筛选）
func GetAllOrgs() (*OrgAllResult, error) {
	var list []models.Org
	if err := database.DB.Where("status = ?", 1).Order("sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}

	regions := make([]string, 0)
	seen := make(map[string]bool)
	for _, org := range list {
		if org.Region == "" || seen[org.Region] {
			continue
		}
		seen[org.Region] = true
		regions = append(regions, org.Region)
	}
	return &OrgAllResult{List: list, Regions: regions}, nil
}

// CreateOrg 创建单位（name/code 全局唯一）
func CreateOrg(org *models.Org) error {
	if org.Name == "" {
		return errors.New("单位名称不能为空")
	}
	if err := checkOrgUnique(org.Name, org.Code, 0); err != nil {
		return err
	}
	if org.Type == "" {
		org.Type = "unit"
	}
	if org.Status != 0 {
		org.Status = 1
	}
	return database.DB.Create(org).Error
}

// UpdateOrg 更新单位（name/code 唯一性排除自身）
func UpdateOrg(id uint, updates map[string]interface{}) error {
	var org models.Org
	if err := database.DB.First(&org, id).Error; err != nil {
		return errors.New("单位不存在")
	}

	name, _ := updates["name"].(string)
	code, _ := updates["code"].(string)
	if err := checkOrgUnique(name, code, id); err != nil {
		return err
	}
	return database.DB.Model(&org).Updates(updates).Error
}

// ToggleOrgStatus 启用/停用单位
func ToggleOrgStatus(id uint, status int) error {
	var org models.Org
	if err := database.DB.First(&org, id).Error; err != nil {
		return errors.New("单位不存在")
	}
	return database.DB.Model(&org).Update("status", status).Error
}

// DeleteOrg 删除单位（仍有启用账号时禁止删除）
func DeleteOrg(id uint) error {
	var org models.Org
	if err := database.DB.First(&org, id).Error; err != nil {
		return errors.New("单位不存在")
	}

	var userCount int64
	if err := database.DB.Model(&models.User{}).
		Where("org_id = ? AND status = ?", id, 1).Count(&userCount).Error; err != nil {
		return err
	}
	if userCount > 0 {
		return errors.New("该单位下仍有账号，无法删除")
	}

	return database.DB.Delete(&org).Error
}

// EnsureOrgEnabled 校验单位存在且处于启用状态（供账号/资产等归属校验复用）
func EnsureOrgEnabled(orgID uint) error {
	if orgID == 0 {
		return errors.New("请选择有效单位")
	}
	var count int64
	if err := database.DB.Model(&models.Org{}).
		Where("id = ? AND status = ?", orgID, 1).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return errors.New("请选择有效单位")
	}
	return nil
}

// checkOrgUnique 校验名称/编码唯一，excludeID 用于更新时排除自身（0 表示不排除）
func checkOrgUnique(name, code string, excludeID uint) error {
	if name != "" {
		var count int64
		q := database.DB.Model(&models.Org{}).Where("name = ?", name)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		if err := q.Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("单位名称已存在")
		}
	}

	if code != "" {
		var count int64
		q := database.DB.Model(&models.Org{}).Where("code = ?", code)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		if err := q.Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("单位编码已存在")
		}
	}
	return nil
}
