-- Add last_activity column for streak tracking
-- Version: 002_add_last_activity

-- Add last_activity column to users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_activity TIMESTAMP;

-- Create index for efficient streak queries
CREATE INDEX IF NOT EXISTS idx_users_last_activity ON users(last_activity);

-- Update existing users to have their last_activity set to updated_at or created_at
UPDATE users 
SET last_activity = COALESCE(updated_at, created_at) 
WHERE last_activity IS NULL;
