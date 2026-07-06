// Package bot — Telegram-бот Telos: равноправный клиент REST API (не ходит в БД).
// Telegram Bot API вызывается голым net/http без внешних зависимостей (длинный поллинг,
// публичный URL не нужен — PLAN_UI_DEPLOY §3).
package bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// pollTimeout — таймаут длинного поллинга getUpdates, сек.
const pollTimeout = 50

// TG — минимальный клиент Telegram Bot API.
type TG struct {
	base string // https://api.telegram.org/bot<token>
	http *http.Client
}

func NewTG(token string) *TG {
	return &TG{
		base: "https://api.telegram.org/bot" + token,
		// Таймаут клиента должен переживать длинный поллинг.
		http: &http.Client{Timeout: (pollTimeout + 10) * time.Second},
	}
}

// ─────────────── типы Bot API (только используемые поля) ───────────────

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

type ReplyKeyboardMarkup struct {
	Keyboard       [][]KeyboardButton `json:"keyboard"`
	ResizeKeyboard bool               `json:"resize_keyboard"`
	IsPersistent   bool               `json:"is_persistent"`
}

type KeyboardButton struct {
	Text string `json:"text"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

// ─────────────── вызовы ───────────────

// call выполняет метод Bot API; ответ Telegram разворачивается из конверта {ok, result}.
func (t *TG) call(method string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("telegram %s: marshal: %w", method, err)
	}
	resp, err := t.http.Post(t.base+"/"+method, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("telegram %s: %w", method, err)
	}
	defer resp.Body.Close()

	var envelope struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("telegram %s: decode: %w", method, err)
	}
	if !envelope.OK {
		return fmt.Errorf("telegram %s: %s", method, envelope.Description)
	}
	if out != nil {
		if err := json.Unmarshal(envelope.Result, out); err != nil {
			return fmt.Errorf("telegram %s: decode result: %w", method, err)
		}
	}
	return nil
}

// GetUpdates блокируется до pollTimeout сек, пока не появятся события после offset.
func (t *TG) GetUpdates(offset int64) ([]Update, error) {
	var updates []Update
	err := t.call("getUpdates", map[string]any{
		"offset":          offset,
		"timeout":         pollTimeout,
		"allowed_updates": []string{"message", "callback_query"},
	}, &updates)
	return updates, err
}

// SendMessage шлёт текст; markup — ReplyKeyboardMarkup, InlineKeyboardMarkup или nil.
func (t *TG) SendMessage(chatID int64, text string, markup any) (Message, error) {
	payload := map[string]any{"chat_id": chatID, "text": text}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	var msg Message
	err := t.call("sendMessage", payload, &msg)
	return msg, err
}

// EditMessage меняет текст и inline-клавиатуру существующего сообщения (визард без спама в чат).
func (t *TG) EditMessage(chatID, messageID int64, text string, markup *InlineKeyboardMarkup) error {
	payload := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return t.call("editMessageText", payload, nil)
}

// EditMarkup меняет только inline-клавиатуру сообщения (текст не трогает).
func (t *TG) EditMarkup(chatID, messageID int64, markup *InlineKeyboardMarkup) error {
	return t.call("editMessageReplyMarkup", map[string]any{
		"chat_id": chatID, "message_id": messageID, "reply_markup": markup,
	}, nil)
}

// AnswerCallback подтверждает нажатие inline-кнопки (убирает «часики» у клиента).
func (t *TG) AnswerCallback(callbackID, text string) error {
	payload := map[string]any{"callback_query_id": callbackID}
	if text != "" {
		payload["text"] = text
	}
	return t.call("answerCallbackQuery", payload, nil)
}
