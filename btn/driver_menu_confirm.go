package btn

import "gopkg.in/telebot.v4"

func DriverMenuConfirm() *telebot.ReplyMarkup {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}

	btnYes := menu.Text("✅ To'g'ri")
	btnNo := menu.Text("❌ Noto'g'ri")

	menu.Reply(menu.Row(btnYes, btnNo))
	return menu
}
