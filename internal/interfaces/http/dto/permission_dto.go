package dto

type CreatePermissionDTO struct {
	Name        string `json:"name" example:"admin"`
	Description string `json:"description" example:"Administrador"`
}

type UpdatePermissionDTO struct {
	Name        string `json:"name" example:"admin"`
	Description string `json:"description" example:"Administrador"`
}

type AddResourceToPermissionDTO struct {
	PermissionID uint64 `json:"permission_id" example:"1"`
	ResourceID   uint64 `json:"resource_id" example:"1"`
}

type RemoveResourceFromPermissionDTO struct {
	PermissionID uint64 `json:"permission_id" example:"1"`
	ResourceID   uint64 `json:"resource_id" example:"1"`
}
