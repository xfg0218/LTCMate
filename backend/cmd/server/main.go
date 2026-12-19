package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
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

// corsOrigins 返回 CORS 白名单：读取 CORS_ORIGINS（逗号或空格分隔）。
// 默认白名单不内置于源码：systemd 部署由 deploy/ltcmate.service 的
// Environment= 提供（可被 EnvironmentFile 同名变量覆盖），
// ltcmate.sh 开发路径由 deploy/ltcmate.env 提供。
func corsOrigins() []string {
	if env := strings.TrimSpace(os.Getenv("CORS_ORIGINS")); env != "" {
		if parts := strings.FieldsFunc(env, func(r rune) bool { return r == ',' || r == ' ' }); len(parts) > 0 {
			return parts
		}
	}
	log.Println("[安全] 未设置 CORS_ORIGINS：跨域请求将被拒绝（同源静态托管不受影响）")
	return nil
}

func runServer() {
	// 初始化 AES 加密模块（字段级加密）
	crypto.Init()

	// P0-4 凭据治理：JWT 签名密钥必须经 LTC_JWT_SECRET 注入，拒绝使用回退密钥启动
	if !auth.JWTSecretExternalized() {
		log.Fatal("[安全] 未设置 LTC_JWT_SECRET：JWT 回退密钥已禁用，请在 deploy/ltcmate.env 配置后启动")
	}

	// P0-4 凭据治理对齐：AES 密钥建议经 LTC_AES_KEY 注入（警告而非拒绝，避免破坏存量加密数据）
	if !crypto.AESKeyExternalized() {
		log.Println("[安全警告] 未设置 LTC_AES_KEY：字段级加密使用源码内置回退密钥，生产环境强烈建议配置")
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	// CORS for the Vite dev server (:5173) and built static host
	// 白名单经 CORS_ORIGINS 配置（systemd: ltcmate.service Environment=；开发: deploy/ltcmate.env）
	r.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins(),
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

	// Health check（未就绪时返回 starting，便于 ltcmate.sh/运维判断初始化进度）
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

		// PL2 健康度调度器：四维健康度自动计算（进度/范围/质量/商业）
		h.StartHealthScheduler()

		// PL2 阶段门/验收逾期升级调度器：自动标记 overdue + 3天/7天分级升级
		h.StartGateOverdueScheduler()

		// 任务到期提醒调度器：五档到期/逾期提醒（Sprint11）
		h.StartTaskScheduler()

		// 留存调度器：SLA升级/健康预警/服务报告/季度调研/续约自动化/回访提醒（增量5，A11/A12）
		h.StartRetentionScheduler()

		// 获客调度器：活动自动导入/生命周期判定/赢回检测（增量6，阶段12）
		h.StartAcquisitionScheduler()

		log.Println("[Boot] All schedulers started")
	}()

	// 监听端口必须经 PORT 配置（开发: deploy/ltcmate.env；systemd: ltcmate.service
	// Environment= / EnvironmentFile），源码不内置默认值
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		log.Fatal("[配置] 未设置 PORT：请在 deploy/ltcmate.env 配置监听端口后启动")
	}

	// 创建 HTTP server
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// 优雅退出：监听信号，停止调度器和 HTTP server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("[Shutdown] Received shutdown signal")
		// 停止所有调度器
		handler.StopAllSchedulers()
		// 优雅关闭 HTTP server（10 秒超时）
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("[Shutdown] Server forced to shutdown: %v", err)
		}
		log.Println("[Shutdown] Server exited")
	}()

	log.Printf("LTCMate server starting on :%s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
