-- Add profile picture and cover picture columns to admin_users table
ALTER TABLE admin_users
ADD COLUMN IF NOT EXISTS profile_picture_url VARCHAR(500),
ADD COLUMN IF NOT EXISTS cover_picture_url VARCHAR(500),
ADD COLUMN IF NOT EXISTS profile_picture_key VARCHAR(255),
ADD COLUMN IF NOT EXISTS cover_picture_key VARCHAR(255);

-- Create indexes for faster lookups if needed
CREATE INDEX IF NOT EXISTS idx_admin_users_profile_picture_url ON admin_users(profile_picture_url);
CREATE INDEX IF NOT EXISTS idx_admin_users_cover_picture_url ON admin_users(cover_picture_url);
