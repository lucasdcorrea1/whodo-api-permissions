package models

import (
	"time"
)

type ResourceRolePermission struct {
	ID             uint      `gorm:"primaryKey"`
	ResourceRoleID uint      `gorm:"not null"`
	PermissionID   uint      `gorm:"not null"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}
