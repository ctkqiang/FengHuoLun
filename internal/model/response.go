package model

import "time"

type Response struct {
	Id             uint          `gorm:"primaryKey;autoIncrement" json:"id"`
	IdentityNumber string        `gorm:"type:varchar(20);not null;uniqueIndex:idx_identity_number" json:"identity_number"`
	IdentityRegion string        `gorm:"type:varchar(255)" json:"identity_region"`
	Name           string        `gorm:"type:varchar(255);not null;index:idx_name" json:"name"`
	Level          CriminalLevel `gorm:"type:varchar(50)" json:"level"`
	Gender         Gender        `gorm:"type:varchar(10)" json:"gender"`
	CreatedAt      time.Time     `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt      time.Time     `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (Response) TableName() string {
	return "WANTED_PERSON"
}
