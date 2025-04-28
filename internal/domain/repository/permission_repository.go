package repository

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

type PermissionRepository interface {
	CreatePermission(permission *models.Permission) error
	UpdatePermission(permission *models.Permission) error
	DeletePermission(id uint64) error
	FindPermissionByID(id uint64) (*models.Permission, error)
	AddResourceToPermission(permissionID uint64, resourceID uint64) error
	RemoveResourceFromPermission(permissionID uint64, resourceID uint64) error
	ListAllPermissions() ([]models.Permission, error)
}
