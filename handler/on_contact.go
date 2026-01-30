package handler

import (
	"fmt"
	"gopkg.in/telebot.v4"
	"t.go/constans"
	"t.go/database"
	"t.go/model"
)

func OnContact(context telebot.Context) error {
	userID := context.Sender().ID
	firstname := context.Sender().FirstName
	telegramPhoneNumber := context.Message().Contact.PhoneNumber

	var user model.User

	user.TelegramUserID = userID
	user.FirstName = firstname
	user.TelegramContact = telegramPhoneNumber

	database.DB.Create(&user)

	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
	btnD := menu.Text(constans.RoleDriver)
	btnP := menu.Text(constans.RolePassenger)
	menu.Reply(menu.Row(btnD, btnP))
	msg := fmt.Sprintf("Siz haydovchimisiz yoki Yolovchimisiz?")

	return context.Send(msg, menu)
}
