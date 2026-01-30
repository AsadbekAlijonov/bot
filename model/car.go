package model

type Car struct {
	ID             int64  `gorm:"primary_key;AUTO_INCREMENT"`
	CarModel       string `gorm:"size:100;null"`
	IsComfort      bool   `gorm:"default:false"`
	CarNumber      string `gorm:"size:10;null"`
	Conditioner    bool   `gorm:"default:false"`
	FromSeat       bool   `gorm:"default:false"`
	TelegramUserID int64

	User User `gorm:"foreignkey:TelegramUserID;constraint:OnDelete:CASCADE;"`
}
