package handlers

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tele "gopkg.in/telebot.v3"

	"github.com/luvvano/english-bot/bot/internal/models"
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

// getUserID gets internal user ID and updates activity
func (h *Handlers) getUserID(c tele.Context) (int64, error) {
	ctx := context.Background()
	user := c.Sender()
	
	userID, err := h.svc.Users.GetOrCreate(ctx, user.ID, user.Username, user.FirstName, user.LastName)
	if err != nil {
		return 0, err
	}
	
	// Update last activity for streak tracking
	_ = h.svc.Users.UpdateLastActivity(ctx, userID)
	
	return userID, nil
}

// Start handles /start command
func (h *Handlers) Start(c tele.Context) error {
	ctx := context.Background()
	user := c.Sender()
	
	// Create or update user
	_, err := h.svc.Users.GetOrCreate(ctx, user.ID, user.Username, user.FirstName, user.LastName)
	if err != nil {
		return c.Send("Sorry, something went wrong. Please try again later.")
	}

	// Check for deep link
	payload := c.Message().Payload
	if payload != "" {
		if strings.HasPrefix(payload, "chain_") {
			chainIDStr := strings.TrimPrefix(payload, "chain_")
			chainID, _ := strconv.Atoi(chainIDStr)
			if chainID > 0 {
				return h.showChainDetails(c, chainID)
			}
		}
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
	msg := `📖 *How to use this bot:*

1️⃣ Browse courses with /courses
2️⃣ Start a course and complete lessons
3️⃣ Watch video explanations (кружочки)
4️⃣ Take quizzes to test your knowledge
5️⃣ Track your progress with /progress

💎 *Premium Features:*
• Access to all courses
• Unlimited lessons per day
• No ads

⭐ Subscribe with /subscribe`

	return c.Send(msg, tele.ModeMarkdown)
}

// Courses handles /courses command
func (h *Handlers) Courses(c tele.Context) error {
	ctx := context.Background()
	
	// Get user ID for activity tracking
	_, _ = h.getUserID(c)
	
	chains, err := h.svc.Chains.GetPublishedChains(ctx)
	if err != nil {
		return c.Send("❌ Failed to load courses. Please try again.")
	}

	if len(chains) == 0 {
		return c.Send("📚 No courses available yet. Check back soon!")
	}

	// Build message
	var sb strings.Builder
	sb.WriteString("📚 *Available Courses:*\n\n")

	menu := &tele.ReplyMarkup{}
	var rows []tele.Row

	for _, chain := range chains {
		// Format difficulty
		diffIcon := "🟢"
		switch chain.Difficulty {
		case "intermediate":
			diffIcon = "🟡"
		case "advanced":
			diffIcon = "🔴"
		}

		// Premium badge
		premiumBadge := ""
		if chain.IsPremium {
			premiumBadge = " ⭐"
		}

		// Description
		desc := ""
		if chain.Description.Valid && chain.Description.String != "" {
			desc = chain.Description.String
			if len(desc) > 50 {
				desc = desc[:47] + "..."
			}
		}

		sb.WriteString(fmt.Sprintf("%s *%s*%s\n", diffIcon, chain.Title, premiumBadge))
		sb.WriteString(fmt.Sprintf("   📖 %d lessons\n", chain.LessonsCount))
		if desc != "" {
			sb.WriteString(fmt.Sprintf("   _%s_\n", desc))
		}
		sb.WriteString("\n")

		// Button
		btnText := chain.Title
		if chain.IsPremium {
			btnText += " ⭐"
		}
		rows = append(rows, menu.Row(
			menu.Data(btnText, "chain", strconv.Itoa(chain.ID)),
		))
	}

	sb.WriteString("\n_Select a course to start learning:_")

	menu.Inline(rows...)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

// Progress handles /progress command
func (h *Handlers) Progress(c tele.Context) error {
	ctx := context.Background()
	
	userID, err := h.getUserID(c)
	if err != nil {
		return c.Send("❌ Failed to load progress. Please try again.")
	}

	// Get overall stats
	stats, err := h.svc.Progress.GetOverallStats(ctx, userID)
	if err != nil {
		return c.Send("❌ Failed to load statistics. Please try again.")
	}

	// Get streak
	streakDays, _ := h.svc.Users.GetStreakDays(ctx, userID)

	// Get active courses
	progresses, _ := h.svc.Progress.GetAllUserProgress(ctx, userID)

	var sb strings.Builder
	sb.WriteString("📊 *Your Progress:*\n\n")

	// Overall stats
	sb.WriteString(fmt.Sprintf("📚 Courses started: %d\n", len(progresses)))
	sb.WriteString(fmt.Sprintf("✅ Lessons completed: %d\n", stats.CompletedLessons))
	sb.WriteString(fmt.Sprintf("🎯 Tests passed: %d/%d\n", stats.PassedTests, stats.TotalTests))
	sb.WriteString(fmt.Sprintf("🔥 Current streak: %d days\n", streakDays))

	// Course-specific progress
	if len(progresses) > 0 {
		sb.WriteString("\n📖 *Your Courses:*\n")
		for _, p := range progresses {
			icon := "📘"
			if p.IsComplete {
				icon = "✅"
			}
			sb.WriteString(fmt.Sprintf("\n%s *%s*\n", icon, p.ChainTitle))
			sb.WriteString(fmt.Sprintf("   Progress: %d/%d (%d%%)\n", p.CompletedLessons, p.TotalLessons, p.Percentage))
			
			// Progress bar
			filled := p.Percentage / 10
			empty := 10 - filled
			sb.WriteString("   ")
			for i := 0; i < filled; i++ {
				sb.WriteString("▓")
			}
			for i := 0; i < empty; i++ {
				sb.WriteString("░")
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\nKeep learning! 💪")

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("📚 Browse Courses", "courses", "list"),
		),
	)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

// Subscribe handles /subscribe command
func (h *Handlers) Subscribe(c tele.Context) error {
	ctx := context.Background()
	
	userID, _ := h.getUserID(c)
	isPremium, _ := h.svc.Users.HasPremiumAccess(ctx, userID)

	if isPremium {
		user, _ := h.svc.Users.GetByTelegramID(ctx, c.Sender().ID)
		var expiresText string
		if user != nil && user.PremiumUntil.Valid {
			expiresText = fmt.Sprintf("\n📅 Active until: %s", user.PremiumUntil.Time.Format("02 Jan 2006"))
		}

		return c.Send(fmt.Sprintf(`✨ *You're already a Premium member!*%s

Thank you for your support! 💎

Enjoy unlimited access to all courses and features!`, expiresText), tele.ModeMarkdown)
	}

	msg := `⭐ *Premium Subscription*

Get unlimited access to all courses and features!

💎 *Monthly* - 100 ⭐ Telegram Stars
📅 30 days of premium access

💎 *Yearly* - 1000 ⭐ Telegram Stars
📅 365 days of premium access _(save 17%!)_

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
	
	if len(parts) < 1 {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid action"})
	}

	action := parts[0]
	var param string
	if len(parts) > 1 {
		param = parts[1]
	}

	switch action {
	case "chain":
		return h.handleChainSelect(c, param)
	case "lesson":
		return h.handleLessonSelect(c, param)
	case "quiz":
		return h.handleQuizStart(c, param)
	case "question":
		return h.handleQuestion(c, parts)
	case "answer":
		return h.handleAnswer(c, parts)
	case "subscribe":
		return h.handleSubscribe(c, param)
	case "courses":
		return h.handleCoursesCallback(c)
	case "premium_prompt":
		return h.handlePremiumPrompt(c)
	case "complete_lesson":
		return h.handleCompleteLesson(c, param)
	case "next_lesson":
		return h.handleNextLesson(c, param)
	default:
		return c.Respond(&tele.CallbackResponse{Text: "Unknown action"})
	}
}

func (h *Handlers) handleCoursesCallback(c tele.Context) error {
	c.Respond(&tele.CallbackResponse{})
	return h.Courses(c)
}

func (h *Handlers) handleChainSelect(c tele.Context, chainIDStr string) error {
	ctx := context.Background()
	
	chainID, err := strconv.Atoi(chainIDStr)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid course"})
	}

	return h.showChainDetails(c, chainID)
}

func (h *Handlers) showChainDetails(c tele.Context, chainID int) error {
	ctx := context.Background()
	
	userID, err := h.getUserID(c)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error loading user"})
	}

	chain, err := h.svc.Chains.GetChain(ctx, chainID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Course not found"})
	}

	// Check premium access
	if chain.IsPremium {
		isPremium, _ := h.svc.Users.HasPremiumAccess(ctx, userID)
		if !isPremium {
			return h.showPremiumRequired(c, chain.Title)
		}
	}

	// Start tracking progress
	_ = h.svc.Progress.StartChain(ctx, userID, chainID)

	// Get lessons with progress
	lessons, err := h.svc.Lessons.GetLessonsForChainWithProgress(ctx, chainID, userID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Failed to load lessons"})
	}

	c.Respond(&tele.CallbackResponse{Text: "Loading course..."})

	// Build message
	var sb strings.Builder
	
	diffIcon := "🟢"
	switch chain.Difficulty {
	case "intermediate":
		diffIcon = "🟡"
	case "advanced":
		diffIcon = "🔴"
	}

	sb.WriteString(fmt.Sprintf("📚 *%s* %s\n\n", chain.Title, diffIcon))
	
	if chain.Description.Valid && chain.Description.String != "" {
		sb.WriteString(fmt.Sprintf("_%s_\n\n", chain.Description.String))
	}

	sb.WriteString(fmt.Sprintf("📖 %d lessons\n\n", len(lessons)))
	sb.WriteString("*Lessons:*\n")

	menu := &tele.ReplyMarkup{}
	var rows []tele.Row

	for i, lesson := range lessons {
		// Status icon
		statusIcon := "◽️"
		if lesson.IsCompleted {
			statusIcon = "✅"
		}

		// Premium badge
		premiumBadge := ""
		if lesson.IsPremium {
			premiumBadge = " ⭐"
		}

		sb.WriteString(fmt.Sprintf("%s %d. %s%s\n", statusIcon, i+1, lesson.Title, premiumBadge))

		// Button text
		btnText := fmt.Sprintf("%d. %s", i+1, lesson.Title)
		if lesson.IsCompleted {
			btnText = "✅ " + btnText
		}
		if lesson.IsPremium {
			btnText += " ⭐"
		}
		
		rows = append(rows, menu.Row(
			menu.Data(btnText, "lesson", strconv.Itoa(lesson.ID)),
		))
	}

	rows = append(rows, menu.Row(
		menu.Data("« Back to Courses", "courses", "list"),
	))

	menu.Inline(rows...)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

func (h *Handlers) showPremiumRequired(c tele.Context, itemName string) error {
	msg := fmt.Sprintf(`🔒 *Premium Content*

"%s" is available for Premium subscribers only.

Get unlimited access to all courses and features with Premium!

💎 Monthly - 100 ⭐
💎 Yearly - 1000 ⭐ _(save 17%!)_`, itemName)

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("⭐ Get Premium", "subscribe", "show"),
		),
		menu.Row(
			menu.Data("« Back to Courses", "courses", "list"),
		),
	)

	c.Respond(&tele.CallbackResponse{Text: "Premium required"})
	return c.Send(msg, menu, tele.ModeMarkdown)
}

func (h *Handlers) handleLessonSelect(c tele.Context, lessonIDStr string) error {
	ctx := context.Background()
	
	lessonID, err := strconv.Atoi(lessonIDStr)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid lesson"})
	}

	userID, err := h.getUserID(c)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error loading user"})
	}

	lesson, err := h.svc.Lessons.GetLesson(ctx, lessonID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Lesson not found"})
	}

	// Check premium access
	if lesson.IsPremium {
		isPremium, _ := h.svc.Users.HasPremiumAccess(ctx, userID)
		if !isPremium {
			return h.showPremiumRequired(c, lesson.Title)
		}
	}

	c.Respond(&tele.CallbackResponse{Text: "Loading lesson..."})

	// Send video note if available
	if lesson.VideoNoteFileID.Valid && lesson.VideoNoteFileID.String != "" {
		// Try to send using cached file_id
		videoNote := &tele.VideoNote{
			File: tele.File{FileID: lesson.VideoNoteFileID.String},
		}
		_, err := h.bot.Send(c.Recipient(), videoNote)
		if err != nil {
			// If file_id doesn't work, try URL
			if lesson.VideoNoteURL.Valid && lesson.VideoNoteURL.String != "" {
				h.sendVideoNoteFromURL(c, lesson)
			}
		}
	} else if lesson.VideoNoteURL.Valid && lesson.VideoNoteURL.String != "" {
		h.sendVideoNoteFromURL(c, lesson)
	}

	// Build lesson content
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📖 *Lesson: %s*\n\n", lesson.Title))

	if lesson.Description.Valid && lesson.Description.String != "" {
		sb.WriteString(fmt.Sprintf("_%s_\n\n", lesson.Description.String))
	}

	if lesson.Content.Valid && lesson.Content.String != "" {
		sb.WriteString(lesson.Content.String)
		sb.WriteString("\n\n")
	}

	// Check if there's a test for this lesson
	test, testErr := h.svc.Lessons.GetTestForLesson(ctx, lessonID)

	// Check if lesson is completed
	isCompleted, _ := h.svc.Lessons.IsLessonCompleted(ctx, userID, lessonID)

	menu := &tele.ReplyMarkup{}
	var rows []tele.Row

	// Test button
	if testErr == nil && test != nil {
		rows = append(rows, menu.Row(
			menu.Data(fmt.Sprintf("📝 Take Quiz (%d questions)", test.QuestionsCount), "quiz", strconv.Itoa(test.ID)),
		))
	}

	// Complete lesson button
	if !isCompleted {
		rows = append(rows, menu.Row(
			menu.Data("✅ Mark as Complete", "complete_lesson", lessonIDStr),
		))
	} else {
		sb.WriteString("✅ _Lesson completed!_\n")
	}

	// Next lesson button
	nextLesson, err := h.svc.Lessons.GetNextLesson(ctx, lesson.ChainID, lessonID)
	if err == nil && nextLesson != nil {
		rows = append(rows, menu.Row(
			menu.Data("➡️ Next Lesson", "next_lesson", strconv.Itoa(nextLesson.ID)),
		))
	}

	// Back button
	rows = append(rows, menu.Row(
		menu.Data("« Back to Course", "chain", strconv.Itoa(lesson.ChainID)),
	))

	menu.Inline(rows...)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

func (h *Handlers) sendVideoNoteFromURL(c tele.Context, lesson *models.Lesson) {
	// Note: Telegram requires video notes to be circular and max 1 minute
	// This is a simplified implementation - in production you might need to
	// download and process the video first
	videoNote := &tele.VideoNote{
		File: tele.FromURL(lesson.VideoNoteURL.String),
	}
	
	msg, err := h.bot.Send(c.Recipient(), videoNote)
	if err == nil && msg.VideoNote != nil && msg.VideoNote.FileID != "" {
		// Cache the file_id for future use
		_ = h.svc.Lessons.UpdateVideoNoteFileID(context.Background(), lesson.ID, msg.VideoNote.FileID)
	}
}

func (h *Handlers) handleCompleteLesson(c tele.Context, lessonIDStr string) error {
	ctx := context.Background()
	
	lessonID, err := strconv.Atoi(lessonIDStr)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid lesson"})
	}

	userID, err := h.getUserID(c)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error"})
	}

	err = h.svc.Lessons.MarkComplete(ctx, userID, lessonID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Failed to mark complete"})
	}

	c.Respond(&tele.CallbackResponse{Text: "✅ Lesson completed!"})
	
	// Refresh the lesson view
	return h.handleLessonSelect(c, lessonIDStr)
}

func (h *Handlers) handleNextLesson(c tele.Context, lessonIDStr string) error {
	return h.handleLessonSelect(c, lessonIDStr)
}

func (h *Handlers) handleQuizStart(c tele.Context, testIDStr string) error {
	ctx := context.Background()
	
	testID, err := strconv.Atoi(testIDStr)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid quiz"})
	}

	_, err = h.getUserID(c)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error"})
	}

	test, questions, err := h.svc.Tests.GetTestWithQuestions(ctx, testID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Quiz not found"})
	}

	if len(questions) == 0 {
		return c.Respond(&tele.CallbackResponse{Text: "No questions in this quiz"})
	}

	c.Respond(&tele.CallbackResponse{Text: "Starting quiz..."})

	// Show quiz intro
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📝 *Quiz: %s*\n\n", test.Title))
	
	if test.Description.Valid && test.Description.String != "" {
		sb.WriteString(fmt.Sprintf("_%s_\n\n", test.Description.String))
	}

	sb.WriteString(fmt.Sprintf("❓ Questions: %d\n", len(questions)))
	sb.WriteString(fmt.Sprintf("🎯 Pass score: %d%%\n", test.PassScore))
	
	if test.TimeLimitSeconds.Valid {
		minutes := test.TimeLimitSeconds.Int32 / 60
		sb.WriteString(fmt.Sprintf("⏱ Time limit: %d min\n", minutes))
	}

	sb.WriteString("\nReady to start?")

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("🚀 Start Quiz", "question", fmt.Sprintf("%d|0|", testID)),
		),
		menu.Row(
			menu.Data("« Back", "lesson", strconv.Itoa(test.LessonID)),
		),
	)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

func (h *Handlers) handleQuestion(c tele.Context, parts []string) error {
	// parts: question|testID|questionIndex|previousAnswers
	if len(parts) < 3 {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid data"})
	}

	ctx := context.Background()
	
	testID, _ := strconv.Atoi(parts[1])
	questionIndex, _ := strconv.Atoi(parts[2])
	
	// Parse previous answers
	var answers string
	if len(parts) > 3 {
		answers = parts[3]
	}

	_, questions, err := h.svc.Tests.GetTestWithQuestions(ctx, testID)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error loading quiz"})
	}

	if questionIndex >= len(questions) {
		// All questions answered, show results
		return h.submitQuiz(c, testID, answers)
	}

	question := questions[questionIndex]

	c.Respond(&tele.CallbackResponse{})

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("❓ *Question %d/%d*\n\n", questionIndex+1, len(questions)))
	sb.WriteString(question.QuestionText)
	sb.WriteString("\n\n")

	menu := &tele.ReplyMarkup{}
	var rows []tele.Row

	for i, opt := range question.Options {
		optLetter := string(rune('A' + i))
		btnText := fmt.Sprintf("%s. %s", optLetter, opt.Text)
		
		// answer data: answer|testID|questionIndex|questionID|answerIndex|previousAnswers
		answerData := fmt.Sprintf("%d|%d|%d|%d|%s", testID, questionIndex, question.ID, i, answers)
		rows = append(rows, menu.Row(
			menu.Data(btnText, "answer", answerData),
		))
	}

	menu.Inline(rows...)

	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

func (h *Handlers) handleAnswer(c tele.Context, parts []string) error {
	// parts: answer|testID|questionIndex|questionID|answerIndex|previousAnswers
	if len(parts) < 5 {
		return c.Respond(&tele.CallbackResponse{Text: "Invalid data"})
	}

	testID, _ := strconv.Atoi(parts[1])
	questionIndex, _ := strconv.Atoi(parts[2])
	questionID, _ := strconv.Atoi(parts[3])
	answerIndex, _ := strconv.Atoi(parts[4])
	
	// Build answers string: q1:a1,q2:a2,...
	var answers string
	if len(parts) > 5 {
		answers = parts[5]
	}
	
	if answers != "" {
		answers += ","
	}
	answers += fmt.Sprintf("%d:%d", questionID, answerIndex)

	// Move to next question
	nextIndex := questionIndex + 1
	return h.handleQuestion(c, []string{"question", strconv.Itoa(testID), strconv.Itoa(nextIndex), answers})
}

func (h *Handlers) submitQuiz(c tele.Context, testID int, answersStr string) error {
	ctx := context.Background()

	userID, err := h.getUserID(c)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Error"})
	}

	// Parse answers string into map
	answers := make(map[int][]int)
	if answersStr != "" {
		for _, pair := range strings.Split(answersStr, ",") {
			parts := strings.Split(pair, ":")
			if len(parts) == 2 {
				qID, _ := strconv.Atoi(parts[0])
				aIdx, _ := strconv.Atoi(parts[1])
				answers[qID] = append(answers[qID], aIdx)
			}
		}
	}

	result, err := h.svc.Tests.SubmitAttempt(ctx, userID, testID, answers)
	if err != nil {
		return c.Respond(&tele.CallbackResponse{Text: "Failed to submit quiz"})
	}

	// Get test for lesson ID
	test, _ := h.svc.Tests.GetTest(ctx, testID)

	// Build result message
	var sb strings.Builder
	
	if result.Passed {
		sb.WriteString("🎉 *Congratulations!*\n\n")
	} else {
		sb.WriteString("📊 *Quiz Results*\n\n")
	}

	sb.WriteString(fmt.Sprintf("Score: %d/%d (%d%%)\n", result.Score, result.MaxScore, result.Percentage))
	
	// Visual score bar
	filled := result.Percentage / 10
	empty := 10 - filled
	for i := 0; i < filled; i++ {
		sb.WriteString("🟩")
	}
	for i := 0; i < empty; i++ {
		sb.WriteString("⬜️")
	}
	sb.WriteString("\n\n")

	if result.Passed {
		sb.WriteString("✅ *PASSED!*\n\n")
		sb.WriteString("Great job! Keep up the good work! 💪")
	} else {
		sb.WriteString("❌ *Not passed*\n\n")
		sb.WriteString("Don't give up! Review the lesson and try again.")
	}

	menu := &tele.ReplyMarkup{}
	var rows []tele.Row

	if !result.Passed {
		rows = append(rows, menu.Row(
			menu.Data("🔄 Try Again", "quiz", strconv.Itoa(testID)),
		))
	}

	if test != nil {
		// Mark lesson as complete if passed
		if result.Passed {
			_ = h.svc.Lessons.MarkComplete(ctx, userID, test.LessonID)
			
			// Get next lesson
			lesson, _ := h.svc.Lessons.GetLesson(ctx, test.LessonID)
			if lesson != nil {
				nextLesson, err := h.svc.Lessons.GetNextLesson(ctx, lesson.ChainID, test.LessonID)
				if err == nil && nextLesson != nil {
					rows = append(rows, menu.Row(
						menu.Data("➡️ Next Lesson", "lesson", strconv.Itoa(nextLesson.ID)),
					))
				}
			}
		}
		
		rows = append(rows, menu.Row(
			menu.Data("« Back to Lesson", "lesson", strconv.Itoa(test.LessonID)),
		))
	}

	menu.Inline(rows...)

	c.Respond(&tele.CallbackResponse{Text: fmt.Sprintf("Score: %d%%", result.Percentage)})
	return c.Send(sb.String(), menu, tele.ModeMarkdown)
}

func (h *Handlers) handlePremiumPrompt(c tele.Context) error {
	return h.Subscribe(c)
}

func (h *Handlers) handleSubscribe(c tele.Context, plan string) error {
	if plan == "show" {
		return h.Subscribe(c)
	}

	// Prepare payment
	var title, description string
	var amount int
	var durationDays int

	switch plan {
	case "monthly":
		title = "Monthly Premium"
		description = "30 days of premium access to all courses"
		amount = 100 // Telegram Stars
		durationDays = 30
	case "yearly":
		title = "Yearly Premium"
		description = "365 days of premium access to all courses"
		amount = 1000
		durationDays = 365
	default:
		return c.Respond(&tele.CallbackResponse{Text: "Invalid plan"})
	}

	// Create invoice
	invoice := &tele.Invoice{
		Title:       title,
		Description: description,
		Payload:     fmt.Sprintf("premium_%s_%d_%d", plan, c.Sender().ID, durationDays),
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

// OnPreCheckout handles pre-checkout queries
func (h *Handlers) OnPreCheckout(c tele.Context) error {
	// Accept all pre-checkout queries
	return c.Accept()
}

// OnPayment handles successful payments
func (h *Handlers) OnPayment(c tele.Context) error {
	ctx := context.Background()
	payment := c.Message().Payment
	
	// Parse payload to get plan details
	// Format: premium_plan_userID_durationDays
	parts := strings.Split(payment.Payload, "_")
	if len(parts) < 4 {
		return c.Send("Payment received but failed to process. Please contact support.")
	}

	durationDays, _ := strconv.Atoi(parts[3])
	if durationDays == 0 {
		durationDays = 30 // Default to monthly
	}

	// Get user ID
	userID, err := h.getUserID(c)
	if err != nil {
		return c.Send("Payment received but failed to process. Please contact support.")
	}

	// Activate premium
	err = h.svc.Users.ActivatePremium(ctx, userID, durationDays)
	if err != nil {
		return c.Send("Payment received but failed to activate premium. Please contact support.")
	}

	// Create subscription record
	_, _ = h.svc.DB.Exec(ctx, `
		INSERT INTO subscriptions (user_id, telegram_payment_id, expires_at, status)
		SELECT id, $2, CURRENT_TIMESTAMP + ($3 || ' days')::interval, 'active'
		FROM users WHERE id = $1
	`, userID, payment.TelegramChargeID, durationDays)

	msg := fmt.Sprintf(`🎉 *Payment Successful!*

Thank you for subscribing to Premium!

💎 Amount: %d ⭐
📅 Duration: %d days
✨ Your premium access is now active!

Enjoy unlimited learning! 🚀`, payment.Total, durationDays)

	menu := &tele.ReplyMarkup{}
	menu.Inline(
		menu.Row(
			menu.Data("📚 Browse All Courses", "courses", "list"),
		),
	)

	return c.Send(msg, menu, tele.ModeMarkdown)
}

// models.Lesson alias for video note handling
type Lesson = models.Lesson
