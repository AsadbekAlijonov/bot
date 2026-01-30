package dialog

import (
	"gopkg.in/telebot.v4"
	"t.go/btn"
	"t.go/constans"
	"t.go/database"
	"t.go/model"
)

func CarDataDialog(ctx telebot.Context) error {

	userID := ctx.Sender().ID
	text := ctx.Text()
	switch model.Stage[userID] {
	case constans.StageQAGetCarInfo1:
		if ok := saveCarModelToDB(userID, text); ok {
			menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
			btnYes := menu.Text("HA")
			btnNo := menu.Text("YO'Q")
			menu.Reply(menu.Row(btnYes, btnNo))
			return ctx.Send("Mashinagiz comfortmi:", menu)
		}
	case constans.StageQAGetCarInfo2:
		if ok := saveIsComfortToDB(userID, text); ok {
			model.Stage[userID] = constans.StageQAGetCarInfo3
			removeKeyboard := &telebot.ReplyMarkup{RemoveKeyboard: true}
			return ctx.Send("Mashinagiz raqamini yozing:(40Z777ZZ)", removeKeyboard)
		}
	case constans.StageQAGetCarInfo3:
		if ok := saveCarNumberToDB(userID, text); ok {
			model.Stage[userID] = constans.StageQAGetCarInfo4
			menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
			btnYes := menu.Text("HA")
			btnNo := menu.Text("YO'Q")
			menu.Reply(menu.Row(btnYes, btnNo))
			return ctx.Send("Mashinagizda konditsaner bormi:", menu)
		}
	case constans.StageQAGetCarInfo4:
		if ok := saveConditionerToDB(userID, text); ok {

			model.Stage[userID] = constans.StageDriverMenuHome
			return ctx.Send("Bosh saxifa:", btn.DriverMenuAds())
		}
	}
	return nil
}
func saveCarModelToDB(userID int64, carmodel string) bool {
	var car model.Car
	car.TelegramUserID = userID
	car.CarModel = carmodel
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&car).Error; err != nil {
		database.DB.Create(&car)
	} else {
		database.DB.Save(&car)

	}
	model.Stage[userID] = constans.StageQAGetCarInfo2
	return true
}

func saveIsComfortToDB(userID int64, comfort string) bool {
	var car model.Car
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&car).Error; err == nil {
		if comfort == "HA" {
			car.IsComfort = true
		} else {
			car.IsComfort = false
		}
		database.DB.Save(&car)
		return true
	}
	return false
}

func saveCarNumberToDB(userID int64, carnumber string) bool {
	var car model.Car
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&car).Error; err == nil {
		car.CarNumber = carnumber
		database.DB.Save(&car)
		return true
	}

	return false
}

func saveConditionerToDB(userID int64, conditioner string) bool {
	var car model.Car
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&car).Error; err == nil {
		if conditioner == "HA" {
			car.Conditioner = true
		} else {
			car.Conditioner = false
		}
		database.DB.Save(&car)
		return true
	}
	return false
}
