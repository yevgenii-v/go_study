package main

import (
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	envErr := godotenv.Load("../../.env")
	if envErr != nil {
		fmt.Println("Не вдалось прочитати .env або файл відсутній:", envErr)
		return
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")

	if token == "" {
		fmt.Println("Помилка: не задано TELEGRAM_BOT_TOKEN")
		return
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		fmt.Println("Помилка підключення:", err)
		return
	}

	fmt.Println("Бот підключений:", bot.Self.UserName)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		message := update.Message

		fmt.Printf("%s: %s\n", message.From.UserName, message.Text)
		fmt.Printf("Chat ID: %d\n\n", message.Chat.ID)
	}
}
