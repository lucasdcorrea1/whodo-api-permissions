package dto

type CreateResourceDTO struct {
	Name        string `json:"name" example:"admin"`
	Description string `json:"description" example:"Administrador"`
}

type UpdateResourceDTO struct {
	Name        string `json:"name" example:"admin"`
	Description string `json:"description" example:"Administrador"`
}

type AddPermissionToResourceDTO struct {
	ResourceID   uint64 `json:"resource_id" example:"1"`
	PermissionID uint64 `json:"permission_id" example:"1"`
}

type RemovePermissionFromResourceDTO struct {
	ResourceID   uint64 `json:"resource_id" example:"1"`
	PermissionID uint64 `json:"permission_id" example:"1"`
}
