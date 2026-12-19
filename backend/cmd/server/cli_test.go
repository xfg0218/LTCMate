package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseCLI(t *testing.T) {
	tests := []struct {
		args      []string
		command   string
		envFile   string
		sqlFiles  []string
		wantError bool
	}{
		{args: nil, command: "help"},
		{args: []string{"start", "--env", "/tmp/ltcmate.env"}, command: "start", envFile: "/tmp/ltcmate.env"},
		{args: []string{"restart", "--env", "ltcmate.env"}, command: "restart", envFile: "ltcmate.env"},
		{args: []string{"logs"}, command: "logs"},
		{args: []string{"init", "--env", "ltcmate.env", "00_schema.sql", "01_seed.sql"}, command: "init", envFile: "ltcmate.env", sqlFiles: []string{"00_schema.sql", "01_seed.sql"}},
		{args: []string{"unknown"}, wantError: true},
	}
	for _, tt := range tests {
		opts, err := parseCLI(tt.args)
		if gotError := err != nil; gotError != tt.wantError {
			t.Errorf("parseCLI(%v) error = %v, want error presence %t", tt.args, err, tt.wantError)
			continue
		}
		if err != nil {
			continue
		}
		if opts.command != tt.command || opts.envFile != tt.envFile || strings.Join(opts.sqlFiles, ",") != strings.Join(tt.sqlFiles, ",") {
			t.Errorf("parseCLI(%v) = %+v, want command=%q env=%q sql=%v", tt.args, opts, tt.command, tt.envFile, tt.sqlFiles)
		}
	}
}

func TestLoadEnvFilePreservesExistingEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ltcmate.env")
	content := "# comment\nexport LTCMATE_CLI_NEW='from file'\nLTCMATE_CLI_EXISTING=from-file\nLTCMATE_CLI_QUOTED=\"value with spaces\"\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"LTCMATE_CLI_NEW", "LTCMATE_CLI_QUOTED"} {
		old, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, old)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
	t.Setenv("LTCMATE_CLI_EXISTING", "from-shell")

	if err := loadEnvFile(path); err != nil {
		t.Fatalf("loadEnvFile(%q) = %v, want nil", path, err)
	}
	if got := os.Getenv("LTCMATE_CLI_NEW"); got != "from file" {
		t.Errorf("loadEnvFile new value = %q, want %q", got, "from file")
	}
	if got := os.Getenv("LTCMATE_CLI_EXISTING"); got != "from-shell" {
		t.Errorf("loadEnvFile existing value = %q, want %q", got, "from-shell")
	}
	if got := os.Getenv("LTCMATE_CLI_QUOTED"); got != "value with spaces" {
		t.Errorf("loadEnvFile quoted value = %q, want %q", got, "value with spaces")
	}
}

func TestDaemonLifecycle(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "server.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntrap 'exit 0' TERM INT\nwhile :; do sleep 1; done\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	pidFile := filepath.Join(dir, "ltcmate.pid")
	logFile := filepath.Join(dir, "ltcmate.log")

	pid, err := startDaemon(script, nil, pidFile, logFile)
	if err != nil {
		t.Fatalf("startDaemon() = %v, want nil", err)
	}
	t.Cleanup(func() { _, _ = stopDaemon(pidFile, 3*time.Second) })
	gotPID, running, err := daemonStatus(pidFile)
	if err != nil || !running || gotPID != pid {
		t.Fatalf("daemonStatus() = (%d, %t, %v), want (%d, true, nil)", gotPID, running, err, pid)
	}
	stopped, err := stopDaemon(pidFile, 3*time.Second)
	if err != nil || !stopped {
		t.Fatalf("stopDaemon() = (%t, %v), want (true, nil)", stopped, err)
	}
	if _, err := os.Stat(pidFile); !os.IsNotExist(err) {
		t.Errorf("stopDaemon() pid file error = %v, want not exist", err)
	}
}

func TestWriteRecentLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ltcmate.log")
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = "line-" + strconv.Itoa(i)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeRecentLog(path, &out, 50); err != nil {
		t.Fatalf("writeRecentLog() = %v, want nil", err)
	}
	if strings.Contains(out.String(), "line-9\n") || !strings.Contains(out.String(), "line-10\n") || !strings.Contains(out.String(), "line-59\n") {
		t.Errorf("writeRecentLog() output has wrong range:\n%s", out.String())
	}
}

func TestWriteUsage(t *testing.T) {
	var out bytes.Buffer
	writeUsage(&out)
	for _, command := range []string{"start", "stop", "restart", "status", "logs", "init", "help"} {
		if !strings.Contains(out.String(), command) {
			t.Errorf("writeUsage() missing command %q", command)
		}
	}
}
