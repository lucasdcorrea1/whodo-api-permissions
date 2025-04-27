package usecases

import (
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-permissions/shared/models"
)

type ResourceUseCase interface {
	CreateResource(resource *models.Resource) error
	UpdateResource(resource *models.Resource) error
	FindResourceByID(id uint64) (*models.Resource, error)
	AddPermissionToResource(resourceID uint64, permissionID uint64) error
	RemovePermissionFromResource(resourceID uint64, permissionID uint64) error
	ListPermissionsByResource(resourceID uint64) ([]models.Permission, error)
	ListResourcesByPermission(permissionID uint64) ([]models.Resource, error)
}

type resourceUseCase struct {
	resourceRepo repository.ResourceRepository
}

func NewResourceUseCase(resourceRepo repository.ResourceRepository) ResourceUseCase {
	return &resourceUseCase{resourceRepo: resourceRepo}
}

func (uc *resourceUseCase) CreateResource(resource *models.Resource) error {
	return uc.resourceRepo.CreateResource(resource)
}

func (uc *resourceUseCase) UpdateResource(resource *models.Resource) error {
	return uc.resourceRepo.UpdateResource(resource)
}

func (uc *resourceUseCase) FindResourceByID(id uint64) (*models.Resource, error) {
	return uc.resourceRepo.FindResourceByID(id)
}

func (uc *resourceUseCase) AddPermissionToResource(resourceID uint64, permissionID uint64) error {
	return uc.resourceRepo.AddPermissionToResource(resourceID, permissionID)
}

func (uc *resourceUseCase) RemovePermissionFromResource(resourceID uint64, permissionID uint64) error {
	return uc.resourceRepo.RemovePermissionFromResource(resourceID, permissionID)
}

func (uc *resourceUseCase) ListPermissionsByResource(resourceID uint64) ([]models.Permission, error) {
	return uc.resourceRepo.ListPermissionsByResource(resourceID)
}

func (uc *resourceUseCase) ListResourcesByPermission(permissionID uint64) ([]models.Resource, error) {
	return uc.resourceRepo.ListResourcesByPermission(permissionID)
}
