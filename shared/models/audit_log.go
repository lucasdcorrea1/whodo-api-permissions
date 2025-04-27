package models

import "time"

type AuditAction string

const (
	AuditActionCreate AuditAction = "create"
	AuditActionUpdate AuditAction = "update"
	AuditActionDelete AuditAction = "delete"
)

type AuditLog struct {
	ID         uint64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint64      `gorm:"not null" json:"user_id"`
	User       User        `gorm:"foreignKey:UserID" json:"user"`
	Action     AuditAction `gorm:"type:varchar(20);not null" json:"action"`
	EntityType string      `gorm:"type:varchar(100);not null" json:"entity_type"`
	EntityID   string      `gorm:"type:varchar(100);not null" json:"entity_id"`
	OldValues  string      `gorm:"type:text" json:"old_values"`
	NewValues  string      `gorm:"type:text" json:"new_values"`
	CreatedAt  time.Time   `json:"created_at"`
}
