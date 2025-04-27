package models

type Permission struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Description string `gorm:"type:varchar(255);not null" json:"description"`
}

type PermissionResource struct {
	PermissionID uint64 `gorm:"primaryKey" json:"permission_id"`
	ResourceID   uint64 `gorm:"primaryKey" json:"resource_id"`
}
