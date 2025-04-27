package models

import "time"

type ResourceRole struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	ResourceID  uint      `gorm:"not null" json:"resource_id"`
	Resource    Resource  `gorm:"foreignKey:ResourceID" json:"resource"`
	RoleID      uint      `gorm:"not null" json:"role_id"`
	Role        Role      `gorm:"foreignKey:RoleID" json:"role"`
	CreatedBy   uint      `gorm:"not null" json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserResourceRole struct {
	UserID         uint64       `gorm:"primaryKey" json:"user_id"`
	ResourceRoleID uint         `gorm:"primaryKey" json:"resource_role_id"`
	User           User         `gorm:"foreignKey:UserID" json:"user"`
	ResourceRole   ResourceRole `gorm:"foreignKey:ResourceRoleID" json:"resource_role"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}
