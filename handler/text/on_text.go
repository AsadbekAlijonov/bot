package text

import (
	"fmt"
	"gopkg.in/telebot.v4"
	"t.go/btn"
	"t.go/constans"
	"t.go/dialog"
	"t.go/model"
)

func OnText(context telebot.Context) error {
	sender := context.Sender()
	userID := context.Sender().ID
	text := context.Text()

	switch model.Stage[userID] {
	case constans.StageQAGetDriverInfo1, constans.StageQAGetDriverInfo2, constans.StageQAGetDriverInfo3:
		return dialog.DriverDataDialog(context)

	case constans.StageQAGetCarInfo1, constans.StageQAGetCarInfo2, constans.StageQAGetCarInfo3, constans.StageQAGetCarInfo4:
		return dialog.CarDataDialog(context)

	case constans.StageQAAdsInfo1, constans.StageQAAdsInfo2, constans.StageQAAdsInfo3, constans.StageQAAdsInfo4:
		return dialog.AdsDataDialog(context)

	}
	if text == "📜 E`lonlar" {
		return context.Send("📜 E`lonlar", btn.DriverMenuAds())
	}
	if text == "➕ Yangi e`lon berish" {
		model.Stage[userID] = constans.StageQAAdsInfo1
		return context.Send("Qayerdan yo'lga chiqasiz:", btn.RemoveBtn())
	}

	if text == constans.TextStart {
		menu := &telebot.ReplyMarkup{ResizeKeyboard: true}
		btnContact := menu.Contact("📱 Kontaktni ulashish")
		menu.Reply(menu.Row(btnContact))
		msg := fmt.Sprintf("Salom %s, Bizga telegram raqamingizni yuboring", sender.FirstName)
		return context.Send(msg, menu)
	}

	if text == constans.RolePassenger {

	}

	if text == constans.RoleDriver {
		model.Stage[userID] = constans.StageQAGetDriverInfo1
		removeKeyboard := &telebot.ReplyMarkup{RemoveKeyboard: true}
		return context.Send("Familiyangizdi yozing", removeKeyboard)
	}

	return context.Send(text)
}
