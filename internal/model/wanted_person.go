package model

import (
	"time"
)

type WantedPerson struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Category    string    `gorm:"type:varchar(255);not null;index:idx_category" json:"category"`
	CategoryURL string    `gorm:"type:varchar(255);not null" json:"category_url"`
	Description string    `gorm:"type:longtext" json:"description"`
	IDNumber    string    `gorm:"type:varchar(20);not null;uniqueIndex:idx_id_number" json:"id_number"`
	Link        string    `gorm:"type:varchar(255);not null" json:"link"`
	Name        string    `gorm:"type:varchar(255);not null;index:idx_name" json:"name"`
	Title       string    `gorm:"type:varchar(255);not null" json:"title"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (WantedPerson) TableName() string {
	return "wanted_persons"
}
