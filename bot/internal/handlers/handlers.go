package handlers

import (
	"context"
	"fmt"
	"strings"

	tele "gopkg.in/telebot.v3"

	"github.com/luvvano/english-bot/bot/internal/services"
)

// Handlers holds all handler instances
type Handlers struct {
	bot *tele.Bot
	svc *services.Services
}

func NewHandlers(bot *tele.Bot, svc *services.Services) *Handlers {
	return &Handlers{
		bot: bot,
		svc: svc,
	}
}

// Start handles /start command
func (h *Handlers) Start(c tele.Context) error {
	user := c.Sender()
	
	// Create or update user
	_, err := h.svc.Users.GetOrCreate(
		context.Background(),
		user.ID,
		user.Username,
		user.FirstName,
		user.LastName,
	)
	if err != nil {
		return c.Send("Sorry, something went wrong. Please try again later.")
	}

	// Welcome message
	msg := fmt.Sprintf(`👋 Welcome to English Learning Bot, %s!

🎯 Learn English through interactive lessons, video notes, and quizzes.

📚 /courses - Browse available courses
📊 /progress - Check your progress
⭐ /subscribe - Get premium access

Let's start learning! 🚀`, user.FirstName)

	// Main menu keyboard
	menu := &tele.ReplyMarkup{}
	menu.Reply(
		menu.Row(
			menu.Text("📚 Courses"),
			menu.Text("📊 My Progress"),
		),
		menu.Row(
			menu.Text("⭐ Premium"),
			menu.Text("❓ Help"),
		),
	)

	return c.Send(msg, menu)
}

// Help handles /help command
func (h *Handlers) Help(c tele.Context) error {
	msg := `📖 **How to use this bot:**

1. Browse courses with /courses
2. Start a course and complete lessons
3. Watch video explanations (кружочки)
4. Take quizzes to test your knowledge
5. Track your progress with /progress

💎 **Premium Features:**
- Access to all courses
- Unlimited lessons per day
- No ads

⭐ Subscribe with /subscribe`

	return c.Send(msg, tele.ModeMarkdown)
}

// Courses handles /courses command
func (h *Handlers) Courses(c tele.Context) error {
	// TODO: Fetch courses from DB
	msg := `📚 **Available Courses:**

🔹 *Beginner English* - Start here!
   10 lessons • Free

🔹 *Grammar Basics* - Essential grammar
   15 lessons • Free

🔹 *Business English* ⭐
   20 lessons • Premium

🔹 *IELTS Preparation* ⭐
   30 lessons • Premium

Select a course to start learning:`

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("Beginner English", "course", "beginner"),
		),
		menu.Row(
			menu.Data("Grammar Basics", "course", "grammar"),
		),
		menu.Row(
			menu.Data("Business English ⭐", "course", "business"),
		),
		menu.Row(
			menu.Data("IELTS Preparation ⭐", "course", "ielts"),
		),
	)

	return c.Send(msg, menu, tele.ModeMarkdown)
}

// Progress handles /progress command
func (h *Handlers) Progress(c tele.Context) error {
	// TODO: Fetch user progress from DB
	msg := `📊 **Your Progress:**

📚 Courses started: 0
✅ Lessons completed: 0
🎯 Tests passed: 0
🔥 Current streak: 0 days

Keep learning! 💪`

	return c.Send(msg, tele.ModeMarkdown)
}

// Subscribe handles /subscribe command
func (h *Handlers) Subscribe(c tele.Context) error {
	msg := `⭐ **Premium Subscription**

Get unlimited access to all courses and features!

💎 **Monthly** - 100 ⭐ Telegram Stars
📅 30 days of premium access

💎 **Yearly** - 1000 ⭐ Telegram Stars
📅 365 days of premium access (save 17%!)

Select a plan:`

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("Monthly - 100 ⭐", "subscribe", "monthly"),
		),
		menu.Row(
			menu.Data("Yearly - 1000 ⭐ (Best Value!)", "subscribe", "yearly"),
		),
	)

	return c.Send(msg, menu, tele.ModeMarkdown)
}

// OnCallback handles inline button callbacks
func (h *Handlers) OnCallback(c tele.Context) error {
	data := c.Callback().Data
	parts := strings.Split(data, "|")
	
	if len(parts) < 2 {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid action"})
	}

	action := parts[0]
	param := parts[1]

	switch action {
	case "course":
		return h.handleCourseSelect(c, param)
	case "lesson":
		return h.handleLessonSelect(c, param)
	case "subscribe":
		return h.handleSubscribe(c, param)
	case "answer":
		return h.handleAnswer(c, param)
	default:
		return c.Respond(&tele.CallbackResponse{Text: "Unknown action"})
	}
}

func (h *Handlers) handleCourseSelect(c tele.Context, courseSlug string) error {
	// TODO: Check if premium required and user has access
	// TODO: Show course lessons
	
	c.Respond(&tele.CallbackResponse{Text: "Loading course..."})
	
	msg := fmt.Sprintf(`📚 **Course: %s**

Lessons:
1. Introduction
2. Basic Vocabulary
3. Simple Grammar
...

Select a lesson to start:`, courseSlug)

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("1. Introduction", "lesson", "1"),
		),
		menu.Row(
			menu.Data("2. Basic Vocabulary", "lesson", "2"),
		),
		menu.Row(
			menu.Data("3. Simple Grammar", "lesson", "3"),
		),
		menu.Row(
			menu.Data("« Back to Courses", "course", "list"),
		),
	)

	return c.Edit(msg, menu, tele.ModeMarkdown)
}

func (h *Handlers) handleLessonSelect(c tele.Context, lessonID string) error {
	// TODO: Fetch lesson from DB
	// TODO: Send video note if available
	// TODO: Send lesson content
	
	c.Respond(&tele.CallbackResponse{Text: "Loading lesson..."})
	
	msg := `📖 **Lesson 1: Introduction**

Welcome to your first English lesson!

In this lesson, you'll learn:
• Basic greetings
• How to introduce yourself
• Common phrases

Let's start with a video explanation:`

	// TODO: Send actual video note here
	// c.Send(&tele.VideoNote{...})

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("📝 Take Quiz", "quiz", lessonID),
		),
		menu.Row(
			menu.Data("➡️ Next Lesson", "lesson", "2"),
		),
		menu.Row(
			menu.Data("« Back", "course", "beginner"),
		),
	)

	return c.Edit(msg, menu, tele.ModeMarkdown)
}

func (h *Handlers) handleSubscribe(c tele.Context, plan string) error {
	// Prepare payment
	var title, description string
	var amount int

	switch plan {
	case "monthly":
		title = "Monthly Premium"
		description = "30 days of premium access"
		amount = 100 // Telegram Stars
	case "yearly":
		title = "Yearly Premium"
		description = "365 days of premium access"
		amount = 1000
	default:
		return c.Respond(&tele.CallbackResponse{Text: "Invalid plan"})
	}

	// Create invoice
	invoice := &tele.Invoice{
		Title:       title,
		Description: description,
		Payload:     fmt.Sprintf("premium_%s_%d", plan, c.Sender().ID),
		Currency:    "XTR", // Telegram Stars
		Prices: []tele.Price{
			{Label: title, Amount: amount},
		},
	}

	_, err := h.bot.Send(c.Sender(), invoice)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Failed to create payment"})
	}

	return c.Respond(&tele.CallbackResponse{Text: "Payment created!"})
}

func (h *Handlers) handleAnswer(c tele.Context, answerData string) error {
	// TODO: Process quiz answer
	return c.Respond(&tele.CallbackResponse{Text: "Answer recorded!"})
}

// OnPreCheckout handles pre-checkout queries
func (h *Handlers) OnPreCheckout(c tele.Context) error {
	// Accept all pre-checkout queries
	return c.Accept()
}

// OnPayment handles successful payments
func (h *Handlers) OnPayment(c tele.Context) error {
	payment := c.Message().Payment
	
	// TODO: Update user subscription in DB
	// 1. Parse payload to get plan
	// 2. Calculate expiration date
	// 3. Update user is_premium and premium_until
	// 4. Create subscription record

	msg := fmt.Sprintf(`🎉 **Payment Successful!**

Thank you for subscribing to Premium!

💎 Amount: %d ⭐
📅 Your premium access is now active

Enjoy unlimited learning! 🚀`, payment.Total)

	return c.Send(msg, tele.ModeMarkdown)
}
