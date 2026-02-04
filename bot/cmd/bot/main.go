package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	tele "gopkg.in/telebot.v3"

	"github.com/luvvano/english-bot/bot/internal/handlers"
	"github.com/luvvano/english-bot/bot/internal/services"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize services
	svc := services.NewServices(pool)

	// Create bot
	pref := tele.Settings{
		Token:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	// Initialize handlers
	h := handlers.NewHandlers(bot, svc)

	// Register handlers
	bot.Handle("/start", h.Start)
	bot.Handle("/help", h.Help)
	bot.Handle("/courses", h.Courses)
	bot.Handle("/progress", h.Progress)
	bot.Handle("/subscribe", h.Subscribe)
	
	// Reply keyboard handlers
	bot.Handle("📚 Courses", h.Courses)
	bot.Handle("📊 My Progress", h.Progress)
	bot.Handle("⭐ Premium", h.Subscribe)
	bot.Handle("❓ Help", h.Help)
	
	// Callback handlers
	bot.Handle(tele.OnCallback, h.OnCallback)
	
	// Payment handlers (Telegram Stars)
	bot.Handle(tele.OnCheckout, h.OnPreCheckout)
	bot.Handle(tele.OnPayment, h.OnPayment)

	// Start bot in goroutine
	go func() {
		log.Println("Bot started")
		bot.Start()
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down bot...")
	bot.Stop()
	log.Println("Bot stopped")
}
