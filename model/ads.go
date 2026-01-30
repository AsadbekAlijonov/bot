package model

import "time"

type Ads struct {
	ID int `gorm:"primary_key;AUTO_INCREMENT"`

	From      string
	To        string
	LeaveTime string
	Price     string

	CarID int64
	Car   Car `gorm:"foreignkey:CarID;constraint:OnDelete:CASCADE;"`

	TelegramUserID int64
	User           User `gorm:"foreignkey:TelegramUserID;constraint:OnDelete:CASCADE;"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
