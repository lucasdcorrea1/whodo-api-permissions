package models

type UserPermission struct {
	UserID       uint64     `gorm:"primaryKey" json:"user_id"`
	PermissionID uint64     `gorm:"primaryKey" json:"permission_id"`
	User         User       `gorm:"foreignKey:UserID" json:"user"`
	Permission   Permission `gorm:"foreignKey:PermissionID" json:"permission"`
}

func (UserPermission) TableName() string {
	return "user_permissions"
}
