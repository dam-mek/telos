// Command telos-bot — Telegram-бот Telos: длинный поллинг, кнопочный UI поверх REST API.
// Публичный URL не нужен; бот живёт рядом с API (PLAN_UI_DEPLOY §3).
//
// Окружение:
//
//	TELEGRAM_BOT_TOKEN — токен от BotFather (обязателен)
//	TELOS_CHAT_ID      — ваш chat_id, whitelist (обязателен)
//	TELOS_API_URL      — адрес API (по умолчанию http://localhost:8080)
//	TELOS_API_TOKEN    — Bearer-токен API (тот же, что у telos-api; пусто — без auth)
//	TELOS_ACCOUNT      — id счёта (по умолчанию 1)
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"telos/internal/bot"
)

func main() {
	tgToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if tgToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN не задан")
	}
	chatID, err := strconv.ParseInt(os.Getenv("TELOS_CHAT_ID"), 10, 64)
	if err != nil {
		log.Fatal("TELOS_CHAT_ID не задан или не число (ваш chat_id — whitelist бота)")
	}

	apiURL := os.Getenv("TELOS_API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}
	account := 1
	if v := os.Getenv("TELOS_ACCOUNT"); v != "" {
		account, err = strconv.Atoi(v)
		if err != nil {
			log.Fatal("TELOS_ACCOUNT не число")
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	b := bot.New(
		bot.NewTG(tgToken),
		bot.NewAPI(apiURL, os.Getenv("TELOS_API_TOKEN"), account),
		chatID,
		log.Default(),
	)
	if err := b.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("бот остановлен: %v", err)
	}
	log.Print("telos-bot: выключен")
}
