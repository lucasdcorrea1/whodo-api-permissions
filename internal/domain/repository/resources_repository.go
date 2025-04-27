package repository

import "gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"

type ResourceRepository interface {
	CreateResource(resource *models.Resource) error
	UpdateResource(resource *models.Resource) error
	DeleteResource(id uint64) error
	FindResourceByID(id uint64) (*models.Resource, error)
	FindByPlanID(planID uint) ([]models.Resource, error)
	AddPermissionToResource(resourceID uint64, permissionID uint64) error
	RemovePermissionFromResource(resourceID uint64, permissionID uint64) error
	ListPermissionsByResource(resourceID uint64) ([]models.Permission, error)
	ListResourcesByPermission(permissionID uint64) ([]models.Resource, error)
	FindResourcesByPlanID(planID uint) ([]models.Resource, error)
	FindPermissionsByResourceID(resourceID uint64) ([]models.Permission, error)
}
