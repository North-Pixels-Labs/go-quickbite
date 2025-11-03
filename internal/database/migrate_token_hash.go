package database

import (
	"log"
)

// MigrateTokenHash migrates token columns to token_hash
// This is a one-time migration for the security improvement
func MigrateTokenHash() error {
	log.Println("Migrating tokens to hashed storage...")

	// Check if old columns exist and migrate
	var columnExists bool

	// Check refresh_tokens table
	err := DB.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'refresh_tokens' AND column_name = 'token'
		)
	`).Scan(&columnExists).Error

	if err != nil {
		return err
	}

	if columnExists {
		log.Println("Migrating refresh_tokens table...")

		// Drop old data (tokens need to be re-issued anyway since we can't hash existing ones)
		if err := DB.Exec("TRUNCATE TABLE refresh_tokens CASCADE").Error; err != nil {
			log.Printf("Warning: Could not truncate refresh_tokens: %v", err)
		}

		// Drop old column and add new one
		if err := DB.Exec("ALTER TABLE refresh_tokens DROP COLUMN IF EXISTS token").Error; err != nil {
			return err
		}

		if err := DB.Exec("ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS token_hash VARCHAR(64) NOT NULL DEFAULT ''").Error; err != nil {
			return err
		}

		// Add unique constraint
		if err := DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash)").Error; err != nil {
			return err
		}

		// Remove default after adding constraint
		if err := DB.Exec("ALTER TABLE refresh_tokens ALTER COLUMN token_hash DROP DEFAULT").Error; err != nil {
			return err
		}

		log.Println("✓ refresh_tokens table migrated")
	}

	// Check token_blacklist table
	err = DB.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'token_blacklist' AND column_name = 'token'
		)
	`).Scan(&columnExists).Error

	if err != nil {
		return err
	}

	if columnExists {
		log.Println("Migrating token_blacklist table...")

		// Drop old data
		if err := DB.Exec("TRUNCATE TABLE token_blacklist CASCADE").Error; err != nil {
			log.Printf("Warning: Could not truncate token_blacklist: %v", err)
		}

		// Drop old column and add new one
		if err := DB.Exec("ALTER TABLE token_blacklist DROP COLUMN IF EXISTS token").Error; err != nil {
			return err
		}

		if err := DB.Exec("ALTER TABLE token_blacklist ADD COLUMN IF NOT EXISTS token_hash VARCHAR(64) NOT NULL DEFAULT ''").Error; err != nil {
			return err
		}

		// Add unique constraint
		if err := DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_token_blacklist_token_hash ON token_blacklist(token_hash)").Error; err != nil {
			return err
		}

		// Remove default after adding constraint
		if err := DB.Exec("ALTER TABLE token_blacklist ALTER COLUMN token_hash DROP DEFAULT").Error; err != nil {
			return err
		}

		log.Println("✓ token_blacklist table migrated")
	}

	log.Println("Token hash migration completed successfully")
	log.Println("⚠️  All existing tokens have been invalidated - users must re-login")

	return nil
}
