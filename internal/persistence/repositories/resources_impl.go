package repositories

import (
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

type resourceRepository struct{}

func NewResourceRepository() repository.ResourceRepository {
	return &resourceRepository{}
}

func (r *resourceRepository) CreateResource(resource *models.Resource) error {
	db := database.GetDB()
	return db.Create(resource).Error
}

func (r *resourceRepository) FindResourceByID(id uint64) (*models.Resource, error) {
	db := database.GetDB()
	var resource models.Resource
	if err := db.First(&resource, id).Error; err != nil {
		return nil, err
	}
	return &resource, nil
}

func (r *resourceRepository) AddPermissionToResource(resourceID uint64, permissionID uint64) error {
	db := database.GetDB()
	resourcePermission := &models.ResourcePermission{
		ResourceID:   resourceID,
		PermissionID: permissionID,
	}
	return db.Create(resourcePermission).Error
}

func (r *resourceRepository) RemovePermissionFromResource(resourceID uint64, permissionID uint64) error {
	db := database.GetDB()
	return db.Where("resource_id = ? AND permission_id = ?", resourceID, permissionID).Delete(&models.ResourcePermission{}).Error
}

func (r *resourceRepository) ListPermissionsByResource(resourceID uint64) ([]models.Permission, error) {
	db := database.GetDB()
	var permissions []models.Permission
	err := db.Joins("JOIN resource_permissions ON permissions.id = resource_permissions.permission_id").
		Where("resource_permissions.resource_id = ?", resourceID).
		Find(&permissions).Error
	return permissions, err
}

func (r *resourceRepository) UpdateResource(resource *models.Resource) error {
	db := database.GetDB()
	return db.Save(resource).Error
}

func (r *resourceRepository) DeleteResource(id uint64) error {
	db := database.GetDB()
	return db.Delete(&models.Resource{}, id).Error
}

func (r *resourceRepository) ListAll() ([]models.Resource, error) {
	db := database.GetDB()
	var resources []models.Resource
	if err := db.Preload("Permissions").Preload("Profile").Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (r *resourceRepository) AddResourceToPermission(permissionID uint64, resourceID uint64) error {
	db := database.GetDB()
	resourcePermission := &models.ResourcePermission{
		ResourceID:   resourceID,
		PermissionID: permissionID,
	}
	return db.Create(resourcePermission).Error
}

func (r *resourceRepository) RemoveResourceFromPermission(permissionID uint64, resourceID uint64) error {
	db := database.GetDB()
	return db.Where("permission_id = ? AND resource_id = ?", permissionID, resourceID).Delete(&models.ResourcePermission{}).Error
}

func (r *resourceRepository) ListResourcesByPermission(permissionID uint64) ([]models.Resource, error) {
	db := database.GetDB()
	var resources []models.Resource
	err := db.Joins("JOIN permission_resources ON resources.id = permission_resources.resource_id").
		Where("permission_resources.permission_id = ?", permissionID).
		Find(&resources).Error
	return resources, err
}

func (r *resourceRepository) FindByPlanID(planID uint) ([]models.Resource, error) {
	db := database.GetDB()
	var resources []models.Resource
	if err := db.Where("plan_id = ?", planID).Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (r *resourceRepository) FindResourcesByPlanID(planID uint) ([]models.Resource, error) {
	db := database.GetDB()
	var resources []models.Resource
	if err := db.Joins("JOIN plan_resources ON resources.id = plan_resources.resource_id").
		Where("plan_resources.plan_id = ?", planID).
		Find(&resources).Error; err != nil {
		return nil, err
	}
	return resources, nil
}

func (r *resourceRepository) FindPermissionsByResourceID(resourceID uint64) ([]models.Permission, error) {
	db := database.GetDB()
	var permissions []models.Permission
	if err := db.Joins("JOIN resource_permissions ON permissions.id = resource_permissions.permission_id").
		Where("resource_permissions.resource_id = ?", resourceID).
		Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}
