package models

import "time"

type CompanyPlan struct {
	CompanyID uint64    `gorm:"primaryKey" json:"company_id"`
	PlanID    uint      `gorm:"primaryKey" json:"plan_id"`
	Company   Company   `gorm:"foreignKey:CompanyID" json:"company"`
	Plan      Plan      `gorm:"foreignKey:PlanID" json:"plan"`
	StartedAt time.Time `gorm:"not null" json:"started_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
