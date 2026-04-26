// migrations.go - Database migration logic for BSSuppliers backend
package config

import (
"log"
"os"
"path/filepath"
"sort"
"strings"
)

// RunMigrations executes all .sql files in ./migrations folder
// Migrations are run every startup and should be idempotent (use IF NOT EXISTS, etc.)
func RunMigrations() {
// Create migration tracking table using GORM
err := DB.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
version VARCHAR(255) PRIMARY KEY
);
`).Error
if err != nil {
log.Fatalf("Failed to create migrations table: %v", err)
}

// Read all .sql files from migrations folder
files, err := filepath.Glob("./migrations/*.sql")
if err != nil {
log.Fatalf("Failed to read migrations folder: %v", err)
}
sort.Strings(files) // ensure order: 001, 002, etc.

// Apply each migration (they should be idempotent)
for _, file := range files {
// Extract version from filename (e.g., "001" from "001_create_admin_users_table.sql")
base := filepath.Base(file)
parts := strings.SplitN(base, "_", 2)
if len(parts) < 1 {
continue
}
version := parts[0]

// Read SQL content
sqlBytes, err := os.ReadFile(file)
if err != nil {
log.Fatalf("Failed to read %s: %v", file, err)
}
sql := string(sqlBytes)

// Execute in transaction using GORM
tx := DB.Begin()
if tx.Error != nil {
log.Fatalf("Failed to begin transaction: %v", tx.Error)
}

if err := tx.Exec(sql).Error; err != nil {
tx.Rollback()
log.Fatalf("Failed to execute migration %s: %v\nSQL:\n%s", file, err, sql)
}

// Record migration (use INSERT OR IGNORE to handle idempotency)
if err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?) ON CONFLICT DO NOTHING", version).Error; err != nil {
tx.Rollback()
log.Fatalf("Failed to record migration %s: %v", file, err)
}

if err := tx.Commit().Error; err != nil {
log.Fatalf("Failed to commit migration %s: %v", file, err)
}

log.Printf("Applied migration: %s", base)
}

log.Println("All migrations applied successfully")
}
