package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"ltcmate/internal/auth"
	"ltcmate/internal/crypto"
	"ltcmate/internal/database"
	"ltcmate/internal/handler"
	"ltcmate/internal/repository"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// resolveDistDir locates the built frontend (frontend/dist) relative to a few
// likely working directories, or via the FRONTEND_DIST env var.
func resolveDistDir() string {
	if env := os.Getenv("FRONTEND_DIST"); env != "" {
		if _, err := os.Stat(filepath.Join(env, "index.html")); err == nil {
			return env
		}
	}
	for _, c := range []string{"../frontend/dist", "./frontend/dist", "../../frontend/dist"} {
		if _, err := os.Stat(filepath.Join(c, "index.html")); err == nil {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

func main() {
	// 初始化 AES 加密模块（字段级加密）
	crypto.Init()

	// P0-4 凭据治理：JWT 签名密钥必须经 LTC_JWT_SECRET 注入，拒绝使用回退密钥启动
	if !auth.JWTSecretExternalized() {
		log.Fatal("[安全] 未设置 LTC_JWT_SECRET：JWT 回退密钥已禁用，请在 deploy/ltcmate.env 配置后启动")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	// CORS for the Vite dev server (:5173) and built static host
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:3000",
			"http://127.0.0.1:3000",
			"http://localhost:8080",
			"http://127.0.0.1:8080",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 就绪状态：数据库初始化（连接/迁移/种子）放到后台 goroutine，
	// 期间外层引擎已监听端口——页面与 /health 立即可用，/api 统一返回 503 提示。
	ready := &atomic.Bool{}
	apiEngine := &atomic.Pointer[gin.Engine]{}

	// Health check（未就绪时返回 starting，便于 start.sh/运维判断初始化进度）
	r.GET("/health", func(c *gin.Context) {
		if ready.Load() {
			c.JSON(200, gin.H{"status": "ok", "service": "ltcmate"})
			return
		}
		c.JSON(200, gin.H{"status": "starting", "service": "ltcmate", "ready": false, "message": "服务初始化中"})
	})

	// Serve the built frontend SPA from frontend/dist（启动后立即可用）
	// 缓存策略（修复"点击菜单无响应"类旧包问题）：
	//   · /assets/* 为内容哈希产物 → 长缓存 immutable
	//   · index.html 为 SPA 入口 → 禁缓存，每次导航取最新，避免浏览器滞留旧包
	if distDir := resolveDistDir(); distDir != "" {
		assetsServer := http.FileServer(http.Dir(filepath.Join(distDir, "assets")))
		r.GET("/assets/*filepath", func(c *gin.Context) {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
			http.StripPrefix("/assets", assetsServer).ServeHTTP(c.Writer, c.Request)
		})
		r.StaticFile("/favicon.svg", filepath.Join(distDir, "favicon.svg"))
		r.StaticFile("/favicon.ico", filepath.Join(distDir, "favicon.svg"))
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
				return
			}
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Pragma", "no-cache")
			c.File(filepath.Join(distDir, "index.html"))
		})
		log.Printf("Serving frontend from %s", distDir)
	} else {
		log.Println("Frontend dist not found; serving API only.")
	}

	// /api 门控：初始化完成前返回 503 + 明确文案（避免前端显示"用户名或密码错误"等误导提示），
	// 完成后转发到内部引擎（路由在就绪前一次性注册完毕，运行期不再动态注册）。
	r.Any("/api/*path", func(c *gin.Context) {
		inner := apiEngine.Load()
		if inner == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"code":    http.StatusServiceUnavailable,
				"message": "服务正在初始化（数据库连接/结构同步中），请稍候 1-2 分钟后重试",
			})
			return
		}
		inner.ServeHTTP(c.Writer, c.Request)
	})

	go func() {
		// Database connection
		db, err := database.Connect(database.DefaultConfig())
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		log.Println("Database connection established")

		// Initialize repository with database (auto-migrates + seeds if empty)
		repo := repository.NewRepository(db)

		// API routes（内部引擎不带 Logger，外层统一记录访问日志）
		h := handler.NewHandler(repo)
		inner := gin.New()
		inner.Use(gin.Recovery())
		h.RegisterRoutes(inner)
		inner.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		})

		apiEngine.Store(inner)
		ready.Store(true)
		log.Println("[Boot] API ready")

		// 营销自动化调度器：公海回收/评分衰减/培育推进/MQL扫描（增量4 获客线）
		h.StartMarketingScheduler()

		// CRM 调度器：阶段停留预警（#108）/客户流失预警（#84）（阶段三/四补强）
		h.StartCRMScheduler()

		// AR 回款调度器：分级提醒/催收升级/坏账标记/账龄预警（增量3，A9-03~06）
		h.StartARScheduler()

		// 交付调度器：里程碑/SPI·CPI 预警/周五自动周报/风险规则引擎（增量4，A10）
		h.StartDeliveryScheduler()

		// 任务到期提醒调度器：五档到期/逾期提醒（Sprint11）
		h.StartTaskScheduler()

		// 留存调度器：SLA升级/健康预警/服务报告/季度调研/续约自动化/回访提醒（增量5，A11/A12）
		h.StartRetentionScheduler()

		// 获客调度器：活动自动导入/生命周期判定/赢回检测（增量6，阶段12）
		h.StartAcquisitionScheduler()
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("LTCMate server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
