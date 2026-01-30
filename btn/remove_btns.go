package btn

import "gopkg.in/telebot.v4"

func RemoveBtn() *telebot.ReplyMarkup {
	return &telebot.ReplyMarkup{RemoveKeyboard: true}
}
