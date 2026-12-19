package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ltcmate/internal/database"
	"ltcmate/internal/repository"
)

type cliOptions struct {
	command  string
	envFile  string
	sqlFiles []string
}

type daemonInfo struct {
	pid        int
	executable string
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func parseCLI(args []string) (cliOptions, error) {
	if len(args) == 0 {
		return cliOptions{command: "help"}, nil
	}
	command := args[0]
	switch command {
	case "-h", "--help":
		return cliOptions{command: "help"}, nil
	case "start", "stop", "restart", "status", "logs", "init", "serve", "help":
	default:
		return cliOptions{}, fmt.Errorf("未知命令 %q", command)
	}
	if command == "help" {
		return cliOptions{command: command}, nil
	}

	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	envFile := fs.String("env", "", "ltcmate.env 文件路径")
	help := fs.Bool("help", false, "显示帮助")
	if err := fs.Parse(args[1:]); err != nil {
		return cliOptions{}, err
	}
	if *help {
		return cliOptions{command: "help"}, nil
	}
	positional := fs.Args()
	if command != "init" && len(positional) > 0 {
		return cliOptions{}, fmt.Errorf("命令 %s 不接受位置参数", command)
	}
	return cliOptions{command: command, envFile: *envFile, sqlFiles: positional}, nil
}

func writeUsage(w io.Writer) {
	fmt.Fprint(w, `LTCMate 服务控制器

用法:
  ltcmate start [--env FILE]       后台启动服务
  ltcmate stop                     优雅停止服务
  ltcmate restart [--env FILE]     重启服务
  ltcmate status                   查看运行状态
  ltcmate logs                     查看最近 50 行日志
  ltcmate init [--env FILE] FILE... 按顺序执行 sql/schema 下指定 SQL 文件
  ltcmate serve [--env FILE]       前台运行服务（供 systemd 使用）
  ltcmate help                     显示帮助

示例:
  ltcmate start --env ./ltcmate.env
  ltcmate init --env ./ltcmate.env 00_schema.sql 01_seed.sql
`)
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	opts, err := parseCLI(args)
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		writeUsage(stderr)
		return 2
	}
	if opts.command == "help" {
		writeUsage(stdout)
		return 0
	}

	root, executable, err := runtimePaths()
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	configureRuntimePaths(root)
	envFile, err := resolveEnvFile(opts.envFile, root)
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	pidFile := filepath.Join(root, ".run", "ltcmate.pid")
	logFile := filepath.Join(root, ".run", "ltcmate.log")

	switch opts.command {
	case "start":
		if err := startCommand(executable, envFile, pidFile, logFile, stdout); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
	case "stop":
		if err := stopCommand(pidFile, stdout); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
	case "restart":
		if err := stopCommand(pidFile, stdout); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
		if err := startCommand(executable, envFile, pidFile, logFile, stdout); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
	case "status":
		if err := statusCommand(pidFile, stdout); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
	case "logs":
		if err := writeRecentLog(logFile, stdout, 50); errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(stdout, "暂无日志")
		} else if err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
	case "init":
		if len(opts.sqlFiles) == 0 {
			fmt.Fprintln(stderr, "错误: init 至少需要一个 SQL 文件名")
			return 2
		}
		if err := loadOptionalEnv(envFile); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
		if err := initDatabase(opts.sqlFiles); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
		fmt.Fprintf(stdout, "数据库初始化完成: %s\n", strings.Join(opts.sqlFiles, ", "))
	case "serve":
		if err := loadOptionalEnv(envFile); err != nil {
			fmt.Fprintln(stderr, "错误:", err)
			return 1
		}
		runServer()
	}
	return 0
}

func runtimePaths() (string, string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", "", fmt.Errorf("定位可执行文件: %w", err)
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return "", "", fmt.Errorf("解析可执行文件路径: %w", err)
	}
	return filepath.Dir(executable), executable, nil
}

func configureRuntimePaths(root string) {
	if os.Getenv("SQL_DIR") == "" {
		if info, err := os.Stat(filepath.Join(root, "sql", "schema")); err == nil && info.IsDir() {
			_ = os.Setenv("SQL_DIR", filepath.Join(root, "sql"))
		}
	}
	if os.Getenv("FRONTEND_DIST") == "" {
		if _, err := os.Stat(filepath.Join(root, "frontend", "dist", "index.html")); err == nil {
			_ = os.Setenv("FRONTEND_DIST", filepath.Join(root, "frontend", "dist"))
		}
	}
}

func resolveEnvFile(requested, root string) (string, error) {
	if requested != "" {
		path, err := filepath.Abs(requested)
		if err != nil {
			return "", fmt.Errorf("解析 env 文件路径: %w", err)
		}
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			if err == nil {
				err = fmt.Errorf("路径是目录")
			}
			return "", fmt.Errorf("读取 env 文件 %s: %w", path, err)
		}
		return path, nil
	}
	for _, path := range []string{filepath.Join(root, "ltcmate.env"), filepath.Join(root, "deploy", "ltcmate.env")} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", nil
}

func loadOptionalEnv(path string) error {
	if path == "" {
		return nil
	}
	return loadEnvFile(path)
}

func loadEnvFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("打开 env 文件: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || !validEnvKey(key) {
			return fmt.Errorf("%s:%d: 非法环境变量", path, lineNumber)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
			value = value[1 : len(value)-1]
		} else if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			unquoted, err := strconv.Unquote(value)
			if err != nil {
				return fmt.Errorf("%s:%d: 非法双引号值: %w", path, lineNumber, err)
			}
			value = unquoted
		} else if index := strings.Index(value, " #"); index >= 0 {
			value = strings.TrimSpace(value[:index])
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("设置环境变量 %s: %w", key, err)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取 env 文件: %w", err)
	}
	return nil
}

func validEnvKey(key string) bool {
	if key == "" || !isEnvKeyStart(key[0]) {
		return false
	}
	for i := 1; i < len(key); i++ {
		if !isEnvKeyStart(key[i]) && (key[i] < '0' || key[i] > '9') {
			return false
		}
	}
	return true
}

func isEnvKeyStart(value byte) bool {
	return value == '_' || value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

func initDatabase(files []string) error {
	db, err := database.Connect(database.DefaultConfig())
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	return repository.InitializeSQLFiles(db, files)
}

func startCommand(executable, envFile, pidFile, logFile string, stdout io.Writer) error {
	args := []string{"serve"}
	if envFile != "" {
		args = append(args, "--env", envFile)
	}
	pid, err := startDaemon(executable, args, pidFile, logFile)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "LTCMate 已启动，PID %d，日志 %s\n", pid, logFile)
	return nil
}

func stopCommand(pidFile string, stdout io.Writer) error {
	stopped, err := stopDaemon(pidFile, 15*time.Second)
	if err != nil {
		return err
	}
	if stopped {
		fmt.Fprintln(stdout, "LTCMate 已停止")
	} else {
		fmt.Fprintln(stdout, "LTCMate 未运行")
	}
	return nil
}

func statusCommand(pidFile string, stdout io.Writer) error {
	pid, running, err := daemonStatus(pidFile)
	if err != nil {
		return err
	}
	if running {
		fmt.Fprintf(stdout, "LTCMate 运行中，PID %d\n", pid)
	} else {
		fmt.Fprintln(stdout, "LTCMate 已停止")
	}
	return nil
}

func writeRecentLog(path string, w io.Writer, limit int) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if limit <= 0 {
		return nil
	}

	lines := make([]string, limit)
	count := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines[count%limit] = scanner.Text()
		count++
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	start := 0
	if count > limit {
		start = count % limit
	}
	length := min(count, limit)
	for i := 0; i < length; i++ {
		if _, err := fmt.Fprintln(w, lines[(start+i)%limit]); err != nil {
			return err
		}
	}
	return nil
}

func startDaemon(executable string, args []string, pidFile, logFile string) (int, error) {
	if pid, running, err := daemonStatus(pidFile); err != nil {
		return 0, err
	} else if running {
		return 0, fmt.Errorf("LTCMate 已运行，PID %d", pid)
	}
	if err := os.MkdirAll(filepath.Dir(pidFile), 0o755); err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
		return 0, err
	}
	logFileHandle, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return 0, err
	}
	defer logFileHandle.Close()

	executable, err = filepath.Abs(executable)
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(executable, args...)
	cmd.Stdout = logFileHandle
	cmd.Stderr = logFileHandle
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	info := fmt.Sprintf("pid=%d\nexecutable=%s\n", cmd.Process.Pid, executable)
	if err := os.WriteFile(pidFile, []byte(info), 0o644); err != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		return 0, err
	}
	pid := cmd.Process.Pid
	if err := cmd.Process.Release(); err != nil {
		_ = os.Remove(pidFile)
		return 0, err
	}
	return pid, nil
}

func stopDaemon(pidFile string, timeout time.Duration) (bool, error) {
	info, running, err := readDaemon(pidFile)
	if err != nil {
		return false, err
	}
	if !running {
		_ = os.Remove(pidFile)
		return false, nil
	}
	process, err := os.FindProcess(info.pid)
	if err != nil {
		return false, err
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		return false, err
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !processAlive(info.pid) {
			_ = os.Remove(pidFile)
			return true, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false, fmt.Errorf("等待 PID %d 退出超时", info.pid)
}

func daemonStatus(pidFile string) (int, bool, error) {
	info, running, err := readDaemon(pidFile)
	return info.pid, running, err
}

func readDaemon(pidFile string) (daemonInfo, bool, error) {
	raw, err := os.ReadFile(pidFile)
	if errors.Is(err, os.ErrNotExist) {
		return daemonInfo{}, false, nil
	}
	if err != nil {
		return daemonInfo{}, false, err
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, found := strings.Cut(line, "=")
		if found {
			values[key] = value
		}
	}
	pid, err := strconv.Atoi(values["pid"])
	if err != nil || pid <= 1 || values["executable"] == "" {
		return daemonInfo{}, false, fmt.Errorf("PID 文件 %s 内容无效", pidFile)
	}
	info := daemonInfo{pid: pid, executable: values["executable"]}
	if !processAlive(pid) {
		return info, false, nil
	}
	matches, err := processMatches(info)
	if err != nil {
		return daemonInfo{}, false, err
	}
	if !matches {
		return daemonInfo{}, false, fmt.Errorf("拒绝操作 PID %d：进程与记录的可执行文件不匹配", pid)
	}
	return info, true, nil
}

func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	if err != nil && !errors.Is(err, syscall.EPERM) {
		return false
	}
	output, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "stat=").Output()
	if err != nil {
		return false
	}
	state := strings.TrimSpace(string(output))
	return state != "" && !strings.HasPrefix(state, "Z")
}

func processMatches(info daemonInfo) (bool, error) {
	output, err := exec.Command("ps", "-p", strconv.Itoa(info.pid), "-o", "command=").Output()
	if err != nil {
		if !processAlive(info.pid) {
			return false, nil
		}
		return false, fmt.Errorf("核验 PID %d: %w", info.pid, err)
	}
	command := string(output)
	return strings.Contains(command, info.executable) || strings.Contains(command, filepath.Base(info.executable)), nil
}
