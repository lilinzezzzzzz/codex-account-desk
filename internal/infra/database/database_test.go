package database_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lilinzezzzzzz/codex-account-desk/internal/entity"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/infra/database"
	"github.com/lilinzezzzzzz/codex-account-desk/internal/model"
)

func TestOpenInitializesEmptyDatabase(t *testing.T) {
	db := openTestDatabase(t)
	defer closeTestDatabase(t, db)

	assertTableExists(t, db, "accounts")
	assertTableExists(t, db, "usage_snapshots")
	assertTableExists(t, db, "schema_migrations")
	assertColumnExists(t, db, "accounts", "plan_auto_renew")
	assertColumnExists(t, db, "accounts", "plan_date")

	var version int
	if err := db.GORM().Model(&model.SchemaMigration{}).Select("MAX(version)").Scan(&version).Error; err != nil {
		t.Fatalf("read schema version: %v", err)
	}
	if version != 1 {
		t.Fatalf("schema version = %d, want 1", version)
	}

	var foreignKeys int
	if err := db.GORM().Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error; err != nil {
		t.Fatalf("read foreign_keys pragma: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, want 1", foreignKeys)
	}

	var journalMode string
	if err := db.GORM().Raw("PRAGMA journal_mode").Scan(&journalMode).Error; err != nil {
		t.Fatalf("read journal_mode pragma: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}
}

func TestOpenRunsMigrationsOnlyOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")

	first, err := database.Open(context.Background(), database.Config{Path: path})
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	closeTestDatabase(t, first)

	second, err := database.Open(context.Background(), database.Config{Path: path})
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	defer closeTestDatabase(t, second)

	var count int64
	if err := second.GORM().Model(&model.SchemaMigration{}).Count(&count).Error; err != nil {
		t.Fatalf("count schema migrations: %v", err)
	}
	if count != 1 {
		t.Fatalf("schema migration rows = %d, want 1", count)
	}
}

func TestPlanDefaultsAndConstraints(t *testing.T) {
	db := openTestDatabase(t)
	defer closeTestDatabase(t, db)
	if err := db.GORM().Exec(`INSERT INTO accounts(provider_id, account_id, storage_id, label, created_at, updated_at)
		VALUES ('codex', 'default', 'default', 'Default', 1, 1)`).Error; err != nil {
		t.Fatal(err)
	}
	var account model.Account
	if err := db.GORM().First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if !account.PlanAutoRenew || account.PlanDate != nil {
		t.Fatalf("unexpected default plan: %+v", account)
	}
	for _, statement := range []string{
		"UPDATE accounts SET plan_auto_renew = NULL",
		"UPDATE accounts SET plan_auto_renew = 2",
		"UPDATE accounts SET plan_date = 0",
		"UPDATE accounts SET plan_date = -1",
	} {
		if err := db.GORM().Exec(statement).Error; err == nil {
			t.Fatalf("expected constraint violation: %s", statement)
		}
	}
}

func TestOpenRejectsIncompatibleAccountSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incompatible.db")
	db, err := database.Open(context.Background(), database.Config{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.GORM().Exec("ALTER TABLE accounts DROP COLUMN plan_date").Error; err != nil {
		t.Fatal(err)
	}
	closeTestDatabase(t, db)
	reopened, err := database.Open(context.Background(), database.Config{Path: path})
	if err == nil {
		closeTestDatabase(t, reopened)
		t.Fatal("expected incompatible schema error")
	}
	if !strings.Contains(err.Error(), "initialize a new data directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOpenRejectsSchemaTooNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := database.Open(context.Background(), database.Config{Path: path})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := db.GORM().Create(&model.SchemaMigration{Version: 999, AppliedAt: 1}).Error; err != nil {
		t.Fatalf("insert future schema version: %v", err)
	}
	closeTestDatabase(t, db)

	_, err = database.Open(context.Background(), database.Config{Path: path})
	if err == nil {
		t.Fatal("Open() error = nil, want schema too new error")
	}
	var appErr *entity.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("Open() error = %v, want AppError", err)
	}
	if appErr.ErrorCode() != entity.ErrorCodeSchemaTooNew {
		t.Fatalf("ErrorCode() = %q, want %q", appErr.ErrorCode(), entity.ErrorCodeSchemaTooNew)
	}
}

func TestDSNUsesFileURIWithRequiredPragmas(t *testing.T) {
	dsn := database.DSN("/tmp/account manager/state.db")

	required := []string{
		"file:///tmp/account%20manager/state.db?",
		"_pragma=foreign_keys%281%29",
		"_pragma=journal_mode%28WAL%29",
		"_pragma=synchronous%28FULL%29",
		"_pragma=busy_timeout%285000%29",
	}
	for _, fragment := range required {
		if !strings.Contains(dsn, fragment) {
			t.Fatalf("DSN = %q, missing %q", dsn, fragment)
		}
	}
}

func openTestDatabase(t *testing.T) *database.DB {
	t.Helper()

	db, err := database.Open(context.Background(), database.Config{
		Path: filepath.Join(t.TempDir(), "state.db"),
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return db
}

func closeTestDatabase(t *testing.T, db *database.DB) {
	t.Helper()

	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func assertTableExists(t *testing.T, db *database.DB, tableName string) {
	t.Helper()

	if !db.GORM().Migrator().HasTable(tableName) {
		t.Fatalf("table %s does not exist", tableName)
	}
}

func assertColumnExists(t *testing.T, db *database.DB, tableName string, columnName string) {
	t.Helper()

	if !db.GORM().Migrator().HasColumn(tableName, columnName) {
		t.Fatalf("column %s.%s does not exist", tableName, columnName)
	}
}
