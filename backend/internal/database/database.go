package database

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Config holds database connection parameters
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string

	// 连接调优（启动常量，可用 env 覆盖，见 deploy/ltcmate.env）
	ConnectTimeout  int           // DB_CONNECT_TIMEOUT（秒）
	MaxOpenConns    int           // DB_MAX_OPEN_CONNS
	MaxIdleConns    int           // DB_MAX_IDLE_CONNS
	ConnMaxLifetime time.Duration // DB_CONN_MAX_LIFETIME（秒）
}

// DefaultConfig returns config from environment or sensible defaults.
// 凭证修复(P0):移除硬编码公网 IP 与明文密码 fallback。
// 数据库密码必须经 DB_PASSWORD 环境变量注入(ltcmate.sh 会自动加载 deploy/ltcmate.env);
// 未配置时快速失败并给出指引,不再回退到源码内置凭证。
func DefaultConfig() Config {
	return Config{
		Host:     getEnv("DB_HOST", "127.0.0.1"),
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "ltcmate"),
		Password: os.Getenv("DB_PASSWORD"), // 无 fallback:强制显式注入
		DBName:   getEnv("DB_NAME", "ltcmate"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),

		ConnectTimeout:  getEnvInt("DB_CONNECT_TIMEOUT", 5),
		MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 15),
		ConnMaxLifetime: time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME", 3600)) * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getEnvInt reads an integer env var with a fallback default; invalid values
// are logged and fall back to the default (fail-safe, keeps the service bootable).
func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
		log.Printf("[DB] 忽略非法整数 %s=%q，回退默认值 %d", key, v, fallback)
	}
	return fallback
}

// DSN builds the PostgreSQL connection string
func (c Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s connect_timeout=%d TimeZone=Asia/Shanghai",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode, c.ConnectTimeout,
	)
}

// Connect establishes the database connection
func Connect(cfg Config) (*gorm.DB, error) {
	if cfg.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD 未配置:请设置环境变量或创建 deploy/ltcmate.env(参考 deploy/ltcmate.env.example);出于安全考虑,源码不再内置数据库凭证")
	}
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	// 空闲连接数覆盖前端整页刷新的并发请求量（fetchAll ~11 并发），
	// 避免突发新建连接被远端限流导致 15s 超时（表现为批量 401）
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	log.Printf("[DB] Connected to PostgreSQL %s:%s/%s", cfg.Host, cfg.Port, cfg.DBName)
	return db, nil
}
