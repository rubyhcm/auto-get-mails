package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TelegramNotifier struct {
	BotToken string
	ChatID   string
	client   *http.Client
}

type sendMessageReq struct {
	ChatID                string `json:"chat_id"`
	Text                  string `json:"text"`
	DisableWebPagePreview bool   `json:"disable_web_page_preview"`
	ParseMode             string `json:"parse_mode"`
}

func New(botToken, chatID string) *TelegramNotifier {
	return &TelegramNotifier{
		BotToken: botToken,
		ChatID:   chatID,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (n *TelegramNotifier) SendMessage(text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.BotToken)

	body := sendMessageReq{
		ChatID:                n.ChatID,
		Text:                  text,
		DisableWebPagePreview: false,
		ParseMode:             "HTML",
	}

	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := n.client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func FormatAnnouncement(title, url, date, summary string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<b>📢 %s</b>\n", html.EscapeString(title)))
	b.WriteString(fmt.Sprintf("📅 %s\n", html.EscapeString(date)))

	summary = strings.TrimSpace(summary)
	if len(summary) > 300 {
		summary = summary[:300] + "..."
	}
	if summary != "" {
		b.WriteString(fmt.Sprintf("\n%s\n", html.EscapeString(summary)))
	}

	b.WriteString(fmt.Sprintf("\n🔗 <a href=\"%s\">Xem chi tiết</a>", url))
	return b.String()
}

func FormatEmail(from, subject, date, body, messageID string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<b>✉️ %s</b>\n", html.EscapeString(subject)))
	b.WriteString(fmt.Sprintf("👤 %s\n", html.EscapeString(from)))
	b.WriteString(fmt.Sprintf("📅 %s\n", html.EscapeString(date)))

	body = strings.TrimSpace(body)
	if len(body) > 300 {
		body = body[:300] + "..."
	}
	if body != "" {
		b.WriteString(fmt.Sprintf("\n%s\n", html.EscapeString(body)))
	}

	if messageID != "" {
		link := fmt.Sprintf("https://mail.google.com/mail/u/0/#search/rfc822msgid%%3A%s", url.QueryEscape(messageID))
		b.WriteString(fmt.Sprintf("\n🔗 <a href=\"%s\">Mở trong Gmail</a>", link))
	} else {
		b.WriteString("\n🔗 <a href=\"https://mail.google.com/\">Mở Gmail</a>")
	}

	return b.String()
}
