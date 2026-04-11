package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"tire-storage/internal/config"
	"tire-storage/internal/handler"
	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/internal/storage"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

func main() {
	// Handle CLI subcommand: create-admin
	if len(os.Args) > 1 && os.Args[1] == "create-admin" {
		createAdmin()
		return
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := storage.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := storage.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create stores
	searchStore := storage.NewSearchStore(db)
	orderStore := storage.NewOrderStore(db, searchStore)
	userStore := storage.NewUserStore(db)
	auditStore := storage.NewAuditStore(db)
	settingsStore := storage.NewSettingsStore(db)

	// Create session store
	sessionStore := middleware.NewSessionStore(cfg.SessionSecret, cfg.SecureCookie)

	// Create login limiter
	loginLimiter := middleware.NewLoginLimiter()

	// Create handler
	h := &handler.Handler{
		OrderStore:    orderStore,
		UserStore:     userStore,
		AuditStore:    auditStore,
		SettingsStore: settingsStore,
		SearchStore:   searchStore,
		SessionStore:  sessionStore,
		LoginLimiter:  loginLimiter,
		Config:        cfg,
	}

	// Setup Echo
	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())
	e.Use(middleware.SecurityHeaders())
	e.Use(middleware.RateLimiter(100, 1*time.Minute))

	// Static files
	e.Static("/static", "static")

	// Public routes (no auth required)
	public := e.Group("")
	public.Use(middleware.CSRFMiddleware(sessionStore))
	public.GET("/login", h.LoginPage)
	public.POST("/login", h.LoginSubmit)
	public.GET("/privacy-policy", h.PrivacyPolicy)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Authenticated routes
	auth := e.Group("")
	auth.Use(middleware.RequireAuth(sessionStore))
	auth.Use(middleware.CSRFMiddleware(sessionStore))
	auth.Use(middleware.AuditMiddleware(auditStore))

	auth.POST("/logout", h.Logout)
	auth.GET("/orders", h.OrdersList)
	auth.GET("/orders/new", h.OrderNew)
	auth.POST("/orders", h.OrderCreate)
	auth.GET("/orders/:id/edit", h.OrderEdit)
	auth.POST("/orders/:id", h.OrderUpdate)
	auth.POST("/orders/:id/status", h.OrderUpdateStatus)
	auth.POST("/orders/:id/delete", h.OrderDelete)
	auth.GET("/orders/:id/print", h.OrderPrint)

	// Super admin routes
	admin := e.Group("")
	admin.Use(middleware.RequireAuth(sessionStore))
	admin.Use(middleware.CSRFMiddleware(sessionStore))
	admin.Use(middleware.RequireSuperAdmin())
	admin.Use(middleware.AuditMiddleware(auditStore))

	admin.GET("/users", h.UsersList)
	admin.GET("/users/new", h.UserNew)
	admin.POST("/users", h.UserCreate)
	admin.GET("/users/:id/edit", h.UserEdit)
	admin.POST("/users/:id", h.UserUpdate)
	admin.POST("/users/:id/deactivate", h.UserDeactivate)
	admin.POST("/users/:id/activate", h.UserActivate)
	admin.GET("/settings", h.SettingsPage)
	admin.POST("/settings", h.SettingsSave)
	admin.GET("/audit-log", h.AuditLog)

	// Redirect root to orders
	e.GET("/", func(c echo.Context) error {
		return c.Redirect(302, "/orders")
	})

	// --- JSON API routes (for React SPA frontend) ---
	// No CSRF middleware: session cookie with SameSite=Strict provides CSRF protection
	// for same-origin JSON requests.
	requireAuth := middleware.RequireAuthJSON(sessionStore)
	requireSuperAdmin := middleware.RequireSuperAdminJSON()

	api := e.Group("/api")
	api.POST("/login", h.APILogin)

	apiAuth := api.Group("", requireAuth)
	apiAuth.POST("/logout", h.APILogout)
	apiAuth.GET("/me", h.APIMe)
	apiAuth.GET("/orders", h.APIOrdersList)
	apiAuth.POST("/orders", h.APIOrderCreate)
	apiAuth.GET("/orders/:id", h.APIOrderGet)
	apiAuth.PUT("/orders/:id", h.APIOrderUpdate)
	apiAuth.PATCH("/orders/:id/status", h.APIOrderUpdateStatus)
	apiAuth.DELETE("/orders/:id", h.APIOrderDelete)

	apiAdmin := apiAuth.Group("", requireSuperAdmin)
	apiAdmin.GET("/users", h.APIUsersList)
	apiAdmin.POST("/users", h.APIUserCreate)
	apiAdmin.PUT("/users/:id", h.APIUserUpdate)
	apiAdmin.PATCH("/users/:id/deactivate", h.APIUserDeactivate)
	apiAdmin.PATCH("/users/:id/activate", h.APIUserActivate)
	apiAdmin.GET("/settings", h.APISettingsGet)
	apiAdmin.PUT("/settings", h.APISettingsSave)
	apiAdmin.GET("/audit-log", h.APIAuditList)

	log.Printf("Starting server on :%s", cfg.Port)
	log.Fatal(e.Start(":" + cfg.Port))
}

// createAdmin prompts for username and password and creates a super_admin user.
func createAdmin() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := storage.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := storage.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Логин: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)
	if username == "" {
		log.Fatal("Логин не может быть пустым")
	}

	fmt.Print("Пароль (мин. 8 символов): ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)
	if len(password) < 8 {
		log.Fatal("Пароль должен быть не менее 8 символов")
	}

	userStore := storage.NewUserStore(db)

	user := &model.User{
		Username: username,
		Role:     "super_admin",
		IsActive: true,
	}

	if err := userStore.Create(user, password); err != nil {
		log.Fatalf("Ошибка создания пользователя: %v", err)
	}

	fmt.Printf("Суперадминистратор '%s' успешно создан (ID: %d)\n", user.Username, user.ID)
}
