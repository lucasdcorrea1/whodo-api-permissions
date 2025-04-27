package models

type RolePermission struct {
	RoleID       uint       `gorm:"primaryKey;autoIncrement" json:"role_id"`
	PermissionID uint       `gorm:"primaryKey;autoIncrement" json:"permission_id"`
	Permission   Permission `gorm:"foreignKey:PermissionID" json:"permission"`
	Role         Role       `gorm:"foreignKey:RoleID" json:"role"`
}
