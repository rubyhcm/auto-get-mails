package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/ruby/auto-get-mails/internal/email"
	"github.com/ruby/auto-get-mails/internal/notifier"
	"github.com/ruby/auto-get-mails/internal/scraper"
	"github.com/ruby/auto-get-mails/internal/store"
)

func main() {
	godotenv.Load()

	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	if botToken == "" || chatID == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID must be set")
	}

	pollInterval := 5 * time.Minute
	if intervalStr := os.Getenv("POLL_INTERVAL"); intervalStr != "" {
		d, err := time.ParseDuration(intervalStr)
		if err == nil {
			pollInterval = d
		}
	}

	storePath := os.Getenv("STORE_PATH")
	if storePath == "" {
		storePath = "data/seen.json"
	}

	gmailUser := os.Getenv("GMAIL_USER")
	gmailPass := os.Getenv("GMAIL_APP_PASSWORD")

	annStore, err := store.New(storePath)
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}

	bot := notifier.New(botToken, chatID)

	log.Printf("Starting UIT bot (poll interval: %v)", pollInterval)
	if gmailUser != "" && gmailPass != "" {
		log.Printf("Email monitoring enabled for: %s", gmailUser)
	}

	sendStartupMessage(bot, gmailUser != "")

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	poll(bot, annStore, gmailUser, gmailPass)

	for {
		select {
		case <-ticker.C:
			poll(bot, annStore, gmailUser, gmailPass)
		case sig := <-sigCh:
			log.Printf("Received signal %v, shutting down", sig)
			return
		}
	}
}

func poll(bot *notifier.TelegramNotifier, annStore *store.Store, gmailUser, gmailPass string) {
	log.Println("Starting poll cycle...")
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Println("Checking for new announcements...")
		announcements, err := scraper.FetchAll()
		if err != nil {
			log.Printf("Error fetching announcements: %v", err)
			return
		}

		newCount := 0
		for _, a := range announcements {
			if annStore.IsNew(a.ID) {
				log.Printf("New announcement: %s (ID: %d)", a.Title, a.ID)

				msg := notifier.FormatAnnouncement(
					a.Title,
					a.URL,
					a.Date.Format("02/01/2006 15:04"),
					a.Summary,
				)

				if err := bot.SendMessage(msg); err != nil {
					log.Printf("Failed to send notification: %v", err)
					continue
				}

				annStore.MarkSeen(a.ID)
				newCount++
			}
		}

		if newCount == 0 {
			log.Println("No new announcements")
		} else {
			if err := annStore.Save(); err != nil {
				log.Printf("Failed to save store: %v", err)
			}
		}
	}()

	if gmailUser != "" && gmailPass != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			log.Println("Checking for unread emails...")
			emails, err := email.FetchUnread(gmailUser, gmailPass)
			if err != nil {
				log.Printf("Error fetching emails: %v", err)
				return
			}

			for _, e := range emails {
				msg := notifier.FormatEmail(e.From, e.Subject, e.Date.Format("02/01/2006 15:04"), e.Body, e.MessageID)
				if err := bot.SendMessage(msg); err != nil {
					log.Printf("Failed to send email notification: %v", err)
				}
			}
		}()
	}

	wg.Wait()
	log.Println("Poll cycle completed.")
}

func sendStartupMessage(bot *notifier.TelegramNotifier, hasEmail bool) {
	msg := fmt.Sprintf(
		"🤖 <b>UIT Bot đã khởi động</b>\n\n✅ Theo dõi thông báo: %s\n",
		"sdh.uit.edu.vn/thong-bao-chung",
	)
	if hasEmail {
		msg += "✅ Theo dõi email Gmail\n"
	} else {
		msg += "❌ Email: chưa cấu hình (bỏ qua)\n"
	}
	msg += fmt.Sprintf("🕐 %s", time.Now().Format("02/01/2006 15:04:05"))

	if err := bot.SendMessage(msg); err != nil {
		log.Printf("Failed to send startup message: %v", err)
	}
}
