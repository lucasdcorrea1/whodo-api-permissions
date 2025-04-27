package models

import "time"

type Plan struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null;unique" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PlanResource struct {
	PlanID     uint64 `gorm:"primaryKey" json:"plan_id"`
	ResourceID uint64 `gorm:"primaryKey" json:"resource_id"`
}
