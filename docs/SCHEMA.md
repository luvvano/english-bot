# Database Schema

## Entity Relationship

```
users ──────────────────┬──────────── subscriptions
  │                     │                   │
  │                     │                   │
  └──── user_progress ──┼──────────── chains
                        │                   │
                        │                   │
                        └───────────── lessons
                                           │
                                           │
                                       tests
                                           │
                                           │
                                       questions
```

## Tables

### users
Telegram users who interact with the bot.

| Column | Type | Description |
|--------|------|-------------|
| id | BIGSERIAL | Primary key |
| telegram_id | BIGINT | Telegram user ID (unique) |
| username | VARCHAR(255) | Telegram username |
| first_name | VARCHAR(255) | User's first name |
| last_name | VARCHAR(255) | User's last name |
| language_code | VARCHAR(10) | Preferred language |
| is_premium | BOOLEAN | Has active premium subscription |
| premium_until | TIMESTAMP | Premium expiration date |
| created_at | TIMESTAMP | Account creation date |
| updated_at | TIMESTAMP | Last update date |

### plans
Subscription plans available for purchase.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| name | VARCHAR(100) | Plan name |
| description | TEXT | Plan description |
| price_stars | INTEGER | Price in Telegram Stars |
| duration_days | INTEGER | Subscription duration |
| features | JSONB | Plan features |
| is_active | BOOLEAN | Plan is available |
| created_at | TIMESTAMP | Creation date |

### subscriptions
User subscription history.

| Column | Type | Description |
|--------|------|-------------|
| id | BIGSERIAL | Primary key |
| user_id | BIGINT | Reference to users |
| plan_id | INTEGER | Reference to plans |
| telegram_payment_id | VARCHAR(255) | Telegram payment reference |
| started_at | TIMESTAMP | Subscription start |
| expires_at | TIMESTAMP | Subscription end |
| status | VARCHAR(50) | active/expired/cancelled |
| created_at | TIMESTAMP | Record creation date |

### chains
Learning paths / course chains.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| title | VARCHAR(255) | Chain title |
| description | TEXT | Chain description |
| slug | VARCHAR(100) | URL-friendly identifier |
| cover_image_url | TEXT | Cover image URL |
| difficulty | VARCHAR(50) | beginner/intermediate/advanced |
| is_premium | BOOLEAN | Requires premium |
| is_published | BOOLEAN | Visible to users |
| sort_order | INTEGER | Display order |
| created_at | TIMESTAMP | Creation date |
| updated_at | TIMESTAMP | Last update date |

### lessons
Individual lessons within chains.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| chain_id | INTEGER | Reference to chains |
| title | VARCHAR(255) | Lesson title |
| description | TEXT | Lesson description |
| content | TEXT | Markdown content |
| video_note_url | TEXT | Video note URL |
| video_note_file_id | VARCHAR(255) | Telegram file_id |
| sort_order | INTEGER | Display order |
| is_premium | BOOLEAN | Requires premium |
| is_published | BOOLEAN | Visible to users |
| created_at | TIMESTAMP | Creation date |
| updated_at | TIMESTAMP | Last update date |

### tests
Quizzes attached to lessons.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| lesson_id | INTEGER | Reference to lessons |
| title | VARCHAR(255) | Test title |
| description | TEXT | Test description |
| pass_score | INTEGER | Percentage to pass |
| time_limit_seconds | INTEGER | Time limit (null = unlimited) |
| sort_order | INTEGER | Display order |
| created_at | TIMESTAMP | Creation date |
| updated_at | TIMESTAMP | Last update date |

### questions
Test questions.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| test_id | INTEGER | Reference to tests |
| question_text | TEXT | Question content |
| question_type | VARCHAR(50) | single/multiple/text |
| options | JSONB | Answer options array |
| explanation | TEXT | Explanation shown after |
| points | INTEGER | Points for correct answer |
| sort_order | INTEGER | Display order |
| created_at | TIMESTAMP | Creation date |

### user_progress
Tracks user progress through chains.

| Column | Type | Description |
|--------|------|-------------|
| id | BIGSERIAL | Primary key |
| user_id | BIGINT | Reference to users |
| chain_id | INTEGER | Reference to chains |
| current_lesson_id | INTEGER | Current lesson |
| completed_lessons | INTEGER[] | Array of completed lesson IDs |
| started_at | TIMESTAMP | When user started chain |
| completed_at | TIMESTAMP | When user completed chain |

### test_attempts
Records of test attempts.

| Column | Type | Description |
|--------|------|-------------|
| id | BIGSERIAL | Primary key |
| user_id | BIGINT | Reference to users |
| test_id | INTEGER | Reference to tests |
| score | INTEGER | Points scored |
| max_score | INTEGER | Maximum possible points |
| percentage | INTEGER | Score percentage |
| passed | BOOLEAN | Met pass threshold |
| answers | JSONB | User's answers |
| started_at | TIMESTAMP | Attempt start |
| completed_at | TIMESTAMP | Attempt completion |

### admins
Admin panel users.

| Column | Type | Description |
|--------|------|-------------|
| id | SERIAL | Primary key |
| email | VARCHAR(255) | Login email (unique) |
| password_hash | VARCHAR(255) | Bcrypt hash |
| name | VARCHAR(255) | Display name |
| role | VARCHAR(50) | admin/editor |
| is_active | BOOLEAN | Can login |
| last_login_at | TIMESTAMP | Last login time |
| created_at | TIMESTAMP | Creation date |

### events
Analytics events for tracking.

| Column | Type | Description |
|--------|------|-------------|
| id | BIGSERIAL | Primary key |
| user_id | BIGINT | Reference to users (nullable) |
| event_type | VARCHAR(100) | Event type identifier |
| event_data | JSONB | Event payload |
| created_at | TIMESTAMP | Event timestamp |
