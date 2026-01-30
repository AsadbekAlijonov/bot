package main

import (
	"gopkg.in/telebot.v4"
	"log"
	"t.go/database"
	"t.go/handler"
	"t.go/handler/text"
	"time"
)

func main() {

	database.InitDB()

	settings := telebot.Settings{
		Token: "8552225191:AAHtJEjxRzWq35OHr3JTRfYPKvFFgBF_-9o",
		Poller: &telebot.LongPoller{
			Timeout: 10 * time.Second,
		},
	}

	b, err := telebot.NewBot(settings)
	if err != nil {
		log.Fatal(err)
	}

	b.Handle(telebot.OnText, text.OnText)
	b.Handle(telebot.OnContact, handler.OnContact)
	b.Start()
}
