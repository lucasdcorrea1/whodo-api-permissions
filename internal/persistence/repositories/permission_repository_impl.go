package repositories

import (
	dbhandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

type permissionRepository struct{}

func NewPermissionRepository() repository.PermissionRepository {
	return &permissionRepository{}
}

func (r *permissionRepository) Create(permission *models.Permission) error {
	db := dbhandler.GetDB()
	return db.Create(permission).Error
}

func (r *permissionRepository) ListAllPermissions() ([]models.Permission, error) {
	db := dbhandler.GetDB()
	var permissions []models.Permission
	return permissions, db.Find(&permissions).Error
}

func (r *permissionRepository) FindByID(id uint64) (*models.Permission, error) {
	db := dbhandler.GetDB()
	var permission models.Permission
	if err := db.Preload("Roles").Preload("Profile").First(&permission, id).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) CreatePermission(permission *models.Permission) error {
	db := dbhandler.GetDB()
	return db.Create(permission).Error
}

func (r *permissionRepository) UpdatePermission(permission *models.Permission) error {
	db := dbhandler.GetDB()
	return db.Save(permission).Error
}

func (r *permissionRepository) DeletePermission(id uint64) error {
	db := dbhandler.GetDB()
	return db.Delete(&models.Permission{}, id).Error
}

func (r *permissionRepository) FindPermissionByID(id uint64) (*models.Permission, error) {
	db := dbhandler.GetDB()
	var permission models.Permission
	if err := db.First(&permission, id).Error; err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *permissionRepository) ListAll() ([]models.Permission, error) {
	db := dbhandler.GetDB()
	var permissions []models.Permission
	if err := db.Preload("Roles").Preload("Profile").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *permissionRepository) AddResourceToPermission(permissionID uint64, resourceID uint64) error {
	db := dbhandler.GetDB()
	permissionResource := &models.PermissionResource{
		PermissionID: permissionID,
		ResourceID:   resourceID,
	}
	return db.Create(permissionResource).Error
}

func (r *permissionRepository) RemoveResourceFromPermission(permissionID uint64, resourceID uint64) error {
	db := dbhandler.GetDB()
	return db.Where("permission_id = ? AND resource_id = ?", permissionID, resourceID).Delete(&models.PermissionResource{}).Error
}

// func (r *permissionRepository) ListResourcesByPermission(permissionID uint64) ([]models.Resource, error) {
// 	db := dbhandler.GetDB()
// 	var resources []models.Resource
// 	err := db.Joins("JOIN resource_permissions ON resources.id = resource_permissions.resource_id").
// 		Where("resource_permissions.permission_id = ?", permissionID).
// 		Find(&resources).Error
// 	return resources, err
// }
