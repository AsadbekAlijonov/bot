package btn

import "gopkg.in/telebot.v4"

func DriverMenuAds() *telebot.ReplyMarkup {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}

	btnMyAds := menu.Text("📜 Mening e`lonlarim")
	btnNewAds := menu.Text("➕ Yangi e`lon berish")

	menu.Reply(
		menu.Row(btnNewAds),
		menu.Row(btnMyAds),
	)
	return menu
}
