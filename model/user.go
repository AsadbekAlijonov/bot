package model

import "time"

type User struct {
	ID              int    `gorm:"primary_key;AUTO_INCREMENT"`
	TelegramUserID  int64  `gorm:"nut null; unique"`
	FirstName       string `gorm:"type:varchar(30);nut null"`
	LastName        string `gorm:"type:varchar(30); null"`
	Age             int    `gorm:"type:int;null"`
	Phone           string `gorm:"type:varchar(20);null"`
	TelegramContact string `gorm:"type:varchar(25);nut null; unique;"`
	IsDriver        bool   `gorm:"default:false"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}
