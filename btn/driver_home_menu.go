package btn

import "gopkg.in/telebot.v4"

func DriverMenuHome() *telebot.ReplyMarkup {
	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}

	btnAds := menu.Text("📜 E`lonlar")
	btnSettings := menu.Text("⚙️ Sozlamalar")
	btnAvto := menu.Text("🚗 Avto")
	btnHelp := menu.Text("❓ Yordam")

	menu.Reply(
		menu.Row(btnAds, btnAvto),
		menu.Row(btnSettings, btnHelp),
	)
	return menu
}
