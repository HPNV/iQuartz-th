package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"stockflow/backend/migration"
)

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()

	host := envOr("TEST_DB_HOST", envOr("DB_HOST", "localhost"))
	port := envOr("TEST_DB_PORT", envOr("DB_PORT", "5433"))
	user := envOr("TEST_DB_USER", envOr("DB_USER", "stockflow"))
	password := envOr("TEST_DB_PASSWORD", envOr("DB_PASSWORD", "stockflow"))
	name := envOr("TEST_DB_NAME", "stockflow_test")

	ensureTestDatabase(t, host, port, user, password, name)

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, name,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Skipf("skipping database tests: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := migration.AutoMigrate(db, migrationDir(t)); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	if _, err := db.Exec(`
		TRUNCATE sales_order_items, sales_orders, stock_movements, products, idempotency_keys
		RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate test tables: %v", err)
	}

	return db
}

func ensureTestDatabase(t *testing.T, host, port, user, password, name string) {
	t.Helper()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		host, port, user, password,
	)

	admin, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Skipf("skipping database tests: %v", err)
	}
	defer func() { _ = admin.Close() }()

	var exists bool
	if err := admin.Get(&exists, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name); err != nil {
		t.Fatalf("look up test database: %v", err)
	}
	if exists {
		return
	}

	if _, err := admin.Exec(fmt.Sprintf("CREATE DATABASE %q", name)); err != nil {
		t.Skipf("skipping database tests, cannot create %s: %v", name, err)
	}
}

func migrationDir(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the migration directory")
	}

	return filepath.Join(filepath.Dir(file), "..", "migration")
}

func insertProduct(t *testing.T, db *sqlx.DB, sku string, price int64, stock int) int {
	t.Helper()

	var id int
	err := db.Get(&id, `
		INSERT INTO products (sku, name, price, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING id`, sku, "Test "+sku, price, stock)
	if err != nil {
		t.Fatalf("insert product %s: %v", sku, err)
	}

	return id
}

func productStock(t *testing.T, db *sqlx.DB, productID int) int {
	t.Helper()

	var stock int
	if err := db.Get(&stock, "SELECT stock FROM products WHERE id = $1", productID); err != nil {
		t.Fatalf("read stock of product %d: %v", productID, err)
	}

	return stock
}

func countRows(t *testing.T, db *sqlx.DB, query string, args ...any) int {
	t.Helper()

	var count int
	if err := db.Get(&count, query, args...); err != nil {
		t.Fatalf("count rows: %v", err)
	}

	return count
}
