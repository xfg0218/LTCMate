package repository

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
)

// shouldLoadSQL 决定是否在启动时加载并执行 sql/ 目录下的建表+种子脚本。
// 由 env INIT_SQL 控制：1/true/yes/on 启用；否则禁用（走 GORM AutoMigrate + 空库种子路径）。
func (r *Repository) shouldLoadSQL() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("INIT_SQL"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// sqlRootDir 定位 sql 脚本根目录：优先 SQL_DIR 环境变量，否则按常见工作目录探测。
func sqlRootDir() string {
	if d := os.Getenv("SQL_DIR"); d != "" {
		return d
	}
	for _, c := range []string{"./sql", "../sql", "../../sql", "sql"} {
		if _, err := os.Stat(filepath.Join(c, "schema", "00_schema.sql")); err == nil {
			return c
		}
	}
	return ""
}

// loadSQLFiles 依次执行最终态 DDL 与幂等初始化数据。
func (r *Repository) loadSQLFiles() {
	if err := InitializeSQLFiles(r.db, []string{"00_schema.sql", "01_seed.sql"}); err != nil {
		log.Printf("[SQL] sql/ 初始化失败: %v", err)
		return
	}
	log.Printf("[SQL] sql/ 初始化完成（DDL + seed）")
}

// InitializeSQLFiles 按给定顺序执行 sql/schema 下显式指定的 SQL 文件。
func InitializeSQLFiles(db *gorm.DB, names []string) error {
	root := sqlRootDir()
	if root == "" {
		return fmt.Errorf("未找到 sql 目录（可用 SQL_DIR 指定路径）")
	}
	for _, name := range names {
		if name == "" || filepath.Base(name) != name || strings.ToLower(filepath.Ext(name)) != ".sql" {
			return fmt.Errorf("非法 SQL 文件名 %q：仅允许 sql/schema 下的 .sql 文件", name)
		}
		if err := execSQLFile(db, filepath.Join(root, "schema", name), map[string]bool{}); err != nil {
			return err
		}
	}
	return nil
}

// execSQLFile 展开 \ir 包含并剔除 psql 输出指令后，在同一连接中原子执行文件。
func execSQLFile(db *gorm.DB, path string, visited map[string]bool) error {
	text, err := loadSQLText(path, visited)
	if err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if err := db.Exec(text).Error; err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// loadSQLText 读取文件，递归展开 \ir 相对包含，剔除 -- 注释与 \echo，返回纯 SQL 文本。
func loadSQLText(path string, visited map[string]bool) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if visited[abs] {
		return "", fmt.Errorf("SQL 循环包含: %s", abs)
	}
	visited[abs] = true

	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	base := filepath.Dir(path)

	var b strings.Builder
	for _, line := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(line)
		switch {
		case t == "":
			continue
		case strings.HasPrefix(t, `\echo`):
			continue
		case strings.HasPrefix(t, `\ir`):
			inc := strings.Trim(strings.TrimSpace(strings.TrimPrefix(t, `\ir`)), `'"`)
			sub, err := loadSQLText(filepath.Join(base, inc), visited)
			if err != nil {
				return "", err
			}
			b.WriteString(sub)
			b.WriteByte('\n')
		case strings.HasPrefix(t, "--"):
			continue
		default:
			b.WriteString(stripLineComment(line))
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}

// stripLineComment 截断行内 -- 注释（仅当 -- 位于单引号字符串之外）。
func stripLineComment(line string) string {
	inQ := false
	for i := 0; i+1 < len(line); i++ {
		switch line[i] {
		case '\'':
			if inQ && line[i+1] == '\'' {
				i++ // 字符串内的转义 ''
				continue
			}
			inQ = !inQ
		case '-':
			if !inQ && line[i+1] == '-' {
				return line[:i]
			}
		}
	}
	return line
}
