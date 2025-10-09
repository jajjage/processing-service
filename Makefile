# Makefile for database migrations with Atlas
# Variables
DB_URL="postgres://user:password@postgres:5432/app_db?sslmode=disable"
MIGRATIONS_DIR="file://migrations"

## test: run all tests including integration tests (requires DB connection)
test:
	go test -v ./...

## test-short: run only unit tests (excluding integration tests that need DB)
test-short:
	go test -v -short ./...

## test-race: run tests with race detection
test-race:
	go test -v -race ./...

## test-cover: run all tests with coverage
test-cover:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

## migrate/migrate-up: apply all pending migrations
migrate: migrate-up
migrate-up:
	atlas migrate apply --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-down: revert one migration (you need to specify target version)
migrate-down:
	@echo "Atlas doesn't support automatic rollback. Use one of these options:"
	@echo "1. make migrate-to-version VERSION=<previous_version>"
	@echo "2. make migrate-status (to see current version)"
	@echo "3. Create a new migration to undo changes"

## migrate-to-version: migrate to specific version (usage: make migrate-to-version VERSION=20250901000000)
migrate-to-version:
	atlas migrate apply --dir $(MIGRATIONS_DIR) --url $(DB_URL) --to-version $(VERSION)

## migrate-baseline: set baseline version without applying (usage: make migrate-baseline VERSION=20250901000000)  
migrate-baseline:
	atlas migrate set $(VERSION) --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-status: check the current migration status
migrate-status:
	atlas migrate status --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-validate: validate migration files
migrate-validate:
	atlas migrate validate --dir $(MIGRATIONS_DIR)

## migrate-new: create a new migration file
migrate-new:
	@read -p "Enter migration name: " name; \
	atlas migrate new --dir $(MIGRATIONS_DIR) $name

## migrate-hash: update the atlas.sum file with new migration hashes
migrate-hash:
	atlas migrate hash --dir $(MIGRATIONS_DIR)

## migrate-rehash-and-apply: rehash and apply after editing migration files
migrate-rehash-and-apply:
	@echo "Regenerating hash and applying migrations..."
	atlas migrate hash --dir $(MIGRATIONS_DIR)
	atlas migrate apply --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-dev-reset: clean database and apply all migrations (DEVELOPMENT ONLY)
migrate-dev-reset:
	@echo "WARNING: This will drop all tables and reapply migrations!"
	@read -p "Are you sure? This is for development only (y/N): " confirm; \
	if [ "$confirm" = "y" ] || [ "$confirm" = "Y" ]; then \
		echo "Cleaning database..."; \
		atlas schema clean --url $(DB_URL) --auto-approve; \
		echo "Regenerating migration hashes..."; \
		atlas migrate hash --dir $(MIGRATIONS_DIR); \
		echo "Applying all migrations..."; \
		atlas migrate apply --dir $(MIGRATIONS_DIR) --url $(DB_URL); \
		echo "Development reset complete!"; \
	else \
		echo "Operation cancelled."; \
	fi

## migrate-clear-history: clear migration history from database (keeps schema intact)
migrate-clear-history:
	@echo "WARNING: This will clear the migration history but keep your schema!"
	@echo "Use this when Atlas thinks migrations are applied but you want to rerun them."
	@read -p "Are you sure? (y/N): " confirm; \
	if [ "$confirm" = "y" ] || [ "$confirm" = "Y" ]; then \
		echo "Clearing migration history using Atlas commands only..."; \
		echo "Step 1: Setting migration baseline to version 0 (clears history)..."; \
		atlas migrate set --dir $(MIGRATIONS_DIR) --url $(DB_URL) || echo "Migration history cleared or was already empty"; \
		echo "Step 2: Regenerating migration hashes..."; \
		atlas migrate hash --dir $(MIGRATIONS_DIR); \
		echo "Step 3: Checking current status..."; \
		atlas migrate status --dir $(MIGRATIONS_DIR) --url $(DB_URL) || true; \
		echo "Migration history cleared. Run 'make migrate-up' to reapply migrations."; \
	else \
		echo "Operation cancelled."; \
	fi

## migrate-nuclear-reset: completely reset database and migration state (DESTRUCTIVE)
migrate-nuclear-reset:
	@echo "WARNING: NUCLEAR OPTION - This will:"
	@echo "  1. Drop ALL database objects (tables, views, functions, etc.)"
	@echo "  2. Clear migration history completely"
	@echo "  3. Regenerate migration hashes"
	@echo "  4. Apply all migrations from scratch"
	@echo ""
	@read -p "Are you absolutely sure? This cannot be undone! (type 'NUCLEAR' to confirm): " confirm; \
	if [ "$confirm" = "NUCLEAR" ]; then \
		echo "🚀 Initiating nuclear reset using Atlas commands only..."; \
		echo "Step 1: Dropping all database objects..."; \
		atlas schema clean --url $(DB_URL) --auto-approve || true; \
		echo "Step 2: Clearing migration history (set to baseline 0)..."; \
		atlas migrate set 0 --dir $(MIGRATIONS_DIR) --url $(DB_URL) || true; \
		echo "Step 3: Regenerating migration hashes..."; \
		atlas migrate hash --dir $(MIGRATIONS_DIR); \
		echo "Step 4: Checking migration status..."; \
		atlas migrate status --dir $(MIGRATIONS_DIR) --url $(DB_URL) || true; \
		echo "Step 5: Applying all migrations from scratch..."; \
		atlas migrate apply --dir $(MIGRATIONS_DIR) --url $(DB_URL); \
		echo "☢️  Nuclear reset complete! Database rebuilt from scratch."; \
	else \
		echo "Operation cancelled. (You must type 'NUCLEAR' exactly to confirm)"; \
	fi

## migrate-edit-workflow: helper for when you've edited a migration file
migrate-edit-workflow:
	@echo "Migration edit workflow:"
	@echo "1. If migration was NOT yet applied: make migrate-rehash-and-apply"
	@echo "2. If migration WAS applied: make migrate-dev-reset (dev) or make migrate-new (prod)"
	@echo "3. If Atlas is confused about state: make migrate-clear-history"
	@echo "4. If everything is broken: make migrate-nuclear-reset"
	@echo ""
	@echo "Current migration status:"
	@atlas migrate status --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-set-version: set the database's current migration version (use with caution)
# Example: make migrate-set-version VERSION=20250901000000
migrate-set-version:
	atlas migrate set $(VERSION) --dir $(MIGRATIONS_DIR) --url $(DB_URL)

## migrate-diff: generate a new migration based on schema diff
# Example: make migrate-diff NAME=add_users_table
migrate-diff:
	@read -p "Enter migration name: " name; \
	atlas migrate diff $name --dir $(MIGRATIONS_DIR) --to $(DB_URL)

## migrate-lint: lint migration files
migrate-lint:
	atlas migrate lint --dir $(MIGRATIONS_DIR) --dev-url $(DB_URL)

## db-inspect: inspect current database schema
db-inspect:
	atlas schema inspect --url $(DB_URL)

## db-clean: drop all tables (destructive operation)
db-clean:
	@echo "WARNING: This will drop all tables!"
	@read -p "Are you sure? (y/N): " confirm; \
	if [ "$confirm" = "y" ] || [ "$confirm" = "Y" ]; then \
		atlas schema clean --url $(DB_URL) --auto-approve; \
	else \
		echo "Operation cancelled."; \
	fi

## migrate-debug: show detailed migration state for debugging
migrate-debug:
	@echo "=== MIGRATION DEBUG INFO ==="
	@echo "Migration directory: $(MIGRATIONS_DIR)"
	@echo "Database URL: $(DB_URL)"
	@echo ""
	@echo "--- Migration files in directory ---"
	@ls -la migrations/ 2>/dev/null || echo "No migrations directory found"
	@echo ""
	@echo "--- Atlas sum file ---"
	@cat migrations/atlas.sum 2>/dev/null || echo "No atlas.sum file found"
	@echo ""
	@echo "--- Current migration status ---"
	@atlas migrate status --dir $(MIGRATIONS_DIR) --url $(DB_URL) || echo "Failed to get migration status"
	@echo ""
	@echo "--- Database schema inspection ---"
	@atlas schema inspect --url $(DB_URL) 2>/dev/null | head -20 || echo "Failed to inspect schema"

## help: show this help
help:
	@echo "Available commands:"
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/^##//g'
	@echo ""
	@echo "Common workflows:"
	@echo "  After editing a migration file: make migrate-edit-workflow"
	@echo "  Development reset: make migrate-dev-reset"
	@echo "  Clear migration history only: make migrate-clear-history"
	@echo "  Nuclear option (complete reset): make migrate-nuclear-reset"
	@echo "  Debug migration issues: make migrate-debug"
	@echo "  Check what changed: make migrate-status"
	@echo "  Run tests: make test"
	@echo "  Run tests with coverage: make test-cover"

.PHONY: migrate migrate-up migrate-down migrate-to-version migrate-baseline migrate-status migrate-validate migrate-new migrate-hash migrate-rehash-and-apply migrate-dev-reset migrate-edit-workflow migrate-clear-history migrate-nuclear-reset migrate-set-version migrate-diff migrate-lint db-inspect db-clean migrate-debug help