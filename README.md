# English Learning Bot 🇬🇧

Telegram bot for learning English with web admin panel.

## Features

### Telegram Bot
- 📚 Lesson chains (sequential learning paths)
- 🎥 Video notes (кружочки) support
- ✅ Quizzes and tests
- 💎 Freemium model
- ⭐ Telegram Stars payments

### Admin Panel
- Lesson management (CRUD)
- Chain builder
- Video upload
- Quiz constructor
- User management
- Analytics dashboard

## Architecture

```
english-bot/
├── backend/          # Go API server
├── bot/              # Go Telegram bot
├── admin/            # React admin panel
├── migrations/       # PostgreSQL migrations
├── docker/           # Docker configs
└── docs/             # Documentation
```

## Tech Stack

- **Backend:** Go 1.22+
- **Bot:** Go + telebot v3
- **Admin:** React + Vite + TailwindCSS
- **Database:** PostgreSQL 16
- **Cache:** Redis
- **Storage:** S3-compatible (for video notes)
- **Deployment:** Coolify

## Getting Started

### Prerequisites

- Go 1.22+
- Node.js 20+
- PostgreSQL 16
- Redis
- Docker (optional)

### Development

```bash
# Backend
cd backend && go run ./cmd/api

# Bot
cd bot && go run ./cmd/bot

# Admin
cd admin && pnpm install && pnpm dev
```

### Environment Variables

See `.env.example` for required environment variables.

## Database Schema

See `docs/SCHEMA.md` for database schema documentation.

## API Documentation

See `docs/API.md` for API endpoints documentation.

## License

MIT
