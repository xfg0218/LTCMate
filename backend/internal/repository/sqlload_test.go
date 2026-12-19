package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ltcmate/internal/testdb"
)

func TestSQLBootstrapFiles(t *testing.T) {
	db := testdb.Open(t)
	schemaDir := filepath.Join("..", "..", "..", "sql", "schema")

	for _, name := range []string{"00_schema.sql", "01_seed.sql"} {
		path := filepath.Join(schemaDir, name)
		if err := execSQLFile(db, path, map[string]bool{}); err != nil {
			t.Fatalf("execSQLFile(%s): %v", name, err)
		}
	}
	if err := execSQLFile(db, filepath.Join(schemaDir, "01_seed.sql"), map[string]bool{}); err != nil {
		t.Fatalf("rerun seed: %v", err)
	}

	var tableCount int64
	if err := db.Raw("SELECT count(*) FROM pg_tables WHERE schemaname = 'public'").Scan(&tableCount).Error; err != nil {
		t.Fatal(err)
	}
	if tableCount != 201 {
		t.Fatalf("table count = %d, want 201", tableCount)
	}

	var users, menus, roles int64
	db.Table("users").Count(&users)
	db.Table("menus").Count(&menus)
	db.Table("roles").Count(&roles)
	if users != 8 || menus != 96 || roles != 14 {
		t.Fatalf("seed counts users=%d menus=%d roles=%d", users, menus, roles)
	}

	var removed, costEntries *string
	if err := db.Raw("SELECT to_regclass('public.cost_budgets')::text").Scan(&removed).Error; err != nil {
		t.Fatal(err)
	}
	if removed != nil {
		t.Fatalf("cost_budgets unexpectedly exists: %s", *removed)
	}
	if err := db.Raw("SELECT to_regclass('public.cost_entries')::text").Scan(&costEntries).Error; err != nil {
		t.Fatal(err)
	}
	if costEntries == nil {
		t.Fatal("cost_entries is missing")
	}
}

func TestInitializeSQLFiles(t *testing.T) {
	db := testdb.Open(t)
	root := t.TempDir()
	schemaDir := filepath.Join(root, "schema")
	if err := os.Mkdir(schemaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"00_test.sql": "CREATE TABLE cli_init_test (id integer PRIMARY KEY);",
		"01_test.sql": "INSERT INTO cli_init_test (id) VALUES (1);",
	} {
		if err := os.WriteFile(filepath.Join(schemaDir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SQL_DIR", root)

	if err := InitializeSQLFiles(db, []string{"00_test.sql", "01_test.sql"}); err != nil {
		t.Fatalf("InitializeSQLFiles(valid files) = %v, want nil", err)
	}
	var count int64
	if err := db.Table("cli_init_test").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("InitializeSQLFiles(valid files).count = %d, want 1", count)
	}

	for _, name := range []string{"../outside.sql", "not-sql.txt"} {
		err := InitializeSQLFiles(db, []string{name})
		if err == nil || !strings.Contains(err.Error(), "非法 SQL 文件名") {
			t.Errorf("InitializeSQLFiles(%q) = %v, want illegal filename error", name, err)
		}
	}
}
