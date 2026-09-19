// Package testdb runs isolated PostgreSQL databases; it never connects to the application database.
package testdb

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open starts PostgreSQL in t.TempDir and stops it on cleanup. PostgreSQL binaries
// must be on PATH (CI: prepend pg_config --bindir). Missing binaries fail, not skip.
func Open(t *testing.T, models ...any) *gorm.DB {
	t.Helper()
	initdb, err := exec.LookPath("initdb")
	if err != nil {
		t.Fatalf("testdb.Open: initdb unavailable: %v", err)
	}
	pgctl, err := exec.LookPath("pg_ctl")
	if err != nil {
		t.Fatalf("testdb.Open: pg_ctl unavailable: %v", err)
	}
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	run := func(name string, args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
		if out, err := cmd.CombinedOutput(); err != nil {
			serverLog, _ := os.ReadFile(filepath.Join(dir, "postgres.log"))
			t.Fatalf("testdb.Open %s %v: %v\n%s\n%s", name, args, err, out, serverLog)
		}
	}
	run(initdb, "-D", data, "-U", "ltc_test", "--auth-local=trust", "--auth-host=trust", "--no-locale", "-E", "UTF8")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("testdb.Open allocate port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	run(pgctl, "-D", data, "-l", filepath.Join(dir, "postgres.log"), "-o", fmt.Sprintf("-h 127.0.0.1 -p %d -k '' -F", port), "-w", "start")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(ctx, pgctl, "-D", data, "-m", "immediate", "-w", "stop").CombinedOutput(); err != nil {
			t.Errorf("testdb.Open stop: %v\n%s", err, out)
		}
	})
	db, err := gorm.Open(postgres.Open(fmt.Sprintf("host=127.0.0.1 port=%d user=ltc_test dbname=postgres sslmode=disable", port)), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("testdb.Open connect: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("testdb.Open DB: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if len(models) > 0 {
		if err := db.AutoMigrate(models...); err != nil {
			t.Fatalf("testdb.Open migrate: %v", err)
		}
	}
	return db
}
