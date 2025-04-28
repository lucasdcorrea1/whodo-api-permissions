package usecases

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

type PermissionUseCase interface {
	CreatePermission(permission *models.Permission) error
	UpdatePermission(permission *models.Permission) error
	FindPermissionByID(id uint64) (*models.Permission, error)
	AddResourceToPermission(permissionID uint64, resourceID uint64) error
	RemoveResourceFromPermission(permissionID uint64, resourceID uint64) error
	// ListResourcesByPermission(permissionID uint64) ([]models.Resource, error)
	ListAllPermissions() ([]models.Permission, error)
}

type permissionUseCase struct {
	permissionRepo repository.PermissionRepository
}

func NewPermissionUseCase(permissionRepo repository.PermissionRepository) PermissionUseCase {
	return &permissionUseCase{permissionRepo: permissionRepo}
}

func (uc *permissionUseCase) ListAllPermissions() ([]models.Permission, error) {
	return uc.permissionRepo.ListAllPermissions()
}

func (uc *permissionUseCase) CreatePermission(permission *models.Permission) error {
	return uc.permissionRepo.CreatePermission(permission)
}

func (uc *permissionUseCase) UpdatePermission(permission *models.Permission) error {
	return uc.permissionRepo.UpdatePermission(permission)
}

func (uc *permissionUseCase) FindPermissionByID(id uint64) (*models.Permission, error) {
	return uc.permissionRepo.FindPermissionByID(id)
}

func (uc *permissionUseCase) AddResourceToPermission(permissionID uint64, resourceID uint64) error {
	return uc.permissionRepo.AddResourceToPermission(permissionID, resourceID)
}

func (uc *permissionUseCase) RemoveResourceFromPermission(permissionID uint64, resourceID uint64) error {
	return uc.permissionRepo.RemoveResourceFromPermission(permissionID, resourceID)
}

// func (uc *permissionUseCase) ListResourcesByPermission(permissionID uint64) ([]models.Resource, error) {
// 	return uc.permissionRepo.ListResourcesByPermission(permissionID)
// }
