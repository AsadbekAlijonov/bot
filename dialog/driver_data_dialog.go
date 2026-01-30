package dialog

import (
	"gopkg.in/telebot.v4"
	"log"
	"strconv"
	"t.go/constans"
	"t.go/database"
	"t.go/model"
)

func DriverDataDialog(ctx telebot.Context) error {
	userID := ctx.Sender().ID
	text := ctx.Text()

	switch model.Stage[userID] {
	case constans.StageQAGetDriverInfo1:
		if ok := saveLastNameToDB(userID, text); ok {
			return ctx.Send("Yoshingizdi yozing:(35)")
		}
	case constans.StageQAGetDriverInfo2:
		if ok := saveAgeToDB(userID, text); ok {
			return ctx.Send("Telefon raqmingizdi yozing:")
		}
	case constans.StageQAGetDriverInfo3:
		if ok := savePhoneToDB(userID, text); ok {
			model.Stage[userID] = constans.StageQAGetCarInfo1
			return ctx.Send("Mashinagiz malumotrlarini kiriting:(Modeli Cobalt)")

		}
	}
	return nil
}
func saveLastNameToDB(userID int64, lastname string) bool {
	var user model.User
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&user).Error; err != nil {
		log.Println(err)
		return false
	}
	user.LastName = lastname

	if err := database.DB.Save(&user).Error; err != nil {
		log.Println(err)
		return false
	}
	model.Stage[userID] = constans.StageQAGetDriverInfo2
	return true
}
func saveAgeToDB(userID int64, age string) bool {
	var user model.User
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&user).Error; err != nil {
		log.Println(err)
		return false
	}
	userAge, err := strconv.Atoi(age)
	if err != nil {
		log.Println(err)
		return false
	}
	user.Age = userAge
	if err := database.DB.Save(&user).Error; err != nil {
		log.Println(err)
		return false
	}
	model.Stage[userID] = constans.StageQAGetDriverInfo3
	return true
}
func savePhoneToDB(userID int64, phone string) bool {
	var user model.User
	if err := database.DB.Where("telegram_user_id = ?", userID).First(&user).Error; err != nil {
		log.Println(err)
		return false
	}
	user.Phone = phone

	if err := database.DB.Save(&user).Error; err != nil {
		log.Println(err)
	}
	return true
}
