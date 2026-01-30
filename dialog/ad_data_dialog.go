package dialog

import (
	"fmt"
	"gopkg.in/telebot.v4"
	"t.go/btn"
	"t.go/constans"
	"t.go/database"
	"t.go/model"
)

func AdsDataDialog(ctx telebot.Context) error {
	userID := ctx.Sender().ID
	text := ctx.Text()
	switch model.Stage[userID] {
	case constans.StageQAAdsInfo1:
		if ok := saveFrom(userID, text); ok {
			model.Stage[userID] = constans.StageQAAdsInfo2
			return ctx.Send("Qayerga borasiz:")
		}
	case constans.StageQAAdsInfo2:
		if ok := saveTo(userID, text); ok {
			model.Stage[userID] = constans.StageQAAdsInfo3
			return ctx.Send("Boradigan vaqtingizdi yozing:")
		}
	case constans.StageQAAdsInfo3:
		if ok := savePrice(userID, text); ok {
			model.Stage[userID] = constans.StageQAAdsInfo4
			return ctx.Send("Yolkiro narxini yozing:")
		}
	case constans.StageQAAdsInfo4:
		if ok := savePrice(userID, text); ok {
			model.Stage[userID] = constans.StageQAAdsInfo5
			return ctx.Send(
				fmt.Sprintf("Tekshiring: %s", checkInfo(userID)),
				btn.DriverMenuConfirm(),
			)
		}
	}
	return nil
}

func saveFrom(userID int64, from string) bool {

	var ads model.Ads
	ads.TelegramUserID = userID
	ads.From = from

	if err := database.DB.Where("telegram_user_id = ?", userID).First(&ads).Error; err != nil {
		database.DB.Create(&ads)
	} else {
		database.DB.Save(&ads)
	}

	model.Stage[userID] = constans.StageQAAdsInfo2
	return true
}

func saveTo(userID int64, to string) bool {

	var ads model.Ads
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&ads).Error; err == nil {
		ads.To = to
		database.DB.Save(&ads)
	}
	return true
}

func saveWhen(userID int64, when string) bool {

	var ads model.Ads
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&ads).Error; err == nil {
		ads.LeaveTime = when
		database.DB.Save(&ads)
	}
	return true
}

func savePrice(userID int64, price string) bool {

	var ads model.Ads
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&ads).Error; err == nil {
		ads.Price = price
		database.DB.Save(&ads)
	}
	return true
}

func checkInfo(userID int64) string {

	var ads model.Ads
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&ads).Error; err != nil {
		return ""
	}

	var user model.User
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&user).Error; err != nil {
		return ""
	}

	var car model.Car
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&car).Error; err != nil {
		return ""
	}

	driverInfo := fmt.Sprintf("\n\nHaydovchi: %s \n", user.LastName)
	driverInfo += fmt.Sprintf("Yoshi: %d \n", user.Age)
	driverInfo += fmt.Sprintf("Telefoni: %s \n", user.Phone)

	carInfo := fmt.Sprintf("Avtomobil: %s \n", car.CarModel)
	comfort := "YO`Q"
	if car.IsComfort {
		comfort = "HA"
	}
	carInfo += fmt.Sprintf("Kamfort: %s \n", comfort)
	carInfo += fmt.Sprintf("Raqami: %s \n", car.CarNumber)
	conditioner := "YO`Q"
	if car.Conditioner {
		conditioner = "HA"
	}
	carInfo += fmt.Sprintf("Kondisaner: %s \n", conditioner)

	adsInfo := fmt.Sprintf("Qayerdan: %s \n", ads.From)
	adsInfo += fmt.Sprintf("Qayerga: %s \n", ads.To)
	adsInfo += fmt.Sprintf("Ketish vaqti: %s \n", ads.LeaveTime)
	adsInfo += fmt.Sprintf("Narxi: %s \n", ads.Price)

	msg := fmt.Sprintf("%s \n%s \n%s", driverInfo, carInfo, adsInfo)
	return msg
}
