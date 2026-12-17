package router

import (
	"context"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"landing-page-pkl/internal/config"
	"landing-page-pkl/internal/database"
	"landing-page-pkl/internal/handler"
	"landing-page-pkl/internal/middleware"
	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
	"landing-page-pkl/internal/repository/memory"
	"landing-page-pkl/internal/service"
)

// New merakit seluruh rute aplikasi: halaman publik, API status, health check,
// autentikasi staf, file statis, dan handler 404. Template dibaca dari filesystem
// yang diberikan agar tetap memakai aset hasil embed di produksi.
func New(content fs.FS, staticFS fs.FS, db *database.DB, cfg config.Config) (*gin.Engine, error) {
	tmpl, err := template.New("root").Funcs(template.FuncMap{
		"seq": func(n int) []int {
			out := make([]int, 0, n)
			for i := 1; i <= n; i++ {
				out = append(out, i)
			}
			return out
		},
	}).ParseFS(content, "web/templates/*/*.html")
	if err != nil {
		return nil, err
	}

	router := gin.New()
	// Tidak memakai proxy tepercaya karena aplikasi tidak butuh ClientIP;
	// ini mencegah header X-Forwarded-For dipalsukan.
	_ = router.SetTrustedProxies(nil)
	router.Use(gin.Recovery(), logRequests(), securityHeaders())
	router.SetHTMLTemplate(tmpl)

	// File statis di-cache 1 jam lewat middleware khusus kelompok rute ini.
	router.Group("/static", cacheStatic()).StaticFS("/", http.FS(staticFS))

	public := handler.NewPublicHandler()
	api := handler.NewAPIHandler(db)

	userRepo := repository.NewUserRepository(db)
	var userStore service.UserStore
	var staffStore service.StaffStore
	if db == nil {
		// Lapis pengaman kedua: staf demo tidak boleh pernah aktif di produksi.
		if cfg.IsVercel {
			return nil, errors.New("database wajib tersedia di produksi; staf demo tidak boleh dipakai")
		}
		demoUsers := repository.NewDemoUserRepository()
		userStore = demoUsers
		staffStore = demoUsers
		log.Println("database nonaktif: login memakai staf demo in-memory")
	} else {
		userStore = userRepo
		staffStore = userRepo
	}
	authService := service.NewAuthService(userStore, cfg.SessionSecret)
	authHandler := handler.NewAuthHandler(authService, cfg.IsVercel)

	// Produksi memakai PostgreSQL; store in-memory hanya untuk lokal tanpa database.
	var posStore service.POSStore
	var adminStore service.AdminStore
	if db != nil {
		posStore = repository.NewPostgresPOSStore(db)
		adminStore = repository.NewPostgresAdminStore(db)
	} else {
		store := memory.NewStore()
		posStore = store
		adminStore = store
		log.Println("database nonaktif: menu dan pesanan disimpan in-memory")
	}
	posService := service.NewPOSService(posStore)
	adminService := service.NewAdminService(adminStore, staffStore)
	kasirHandler := handler.NewKasirHandler(posService)
	kdsHandler := handler.NewKDSHandler(posService)
	posAPI := handler.NewPOSHandler(posService)
	adminHandler := handler.NewAdminHandler(adminService)
	mediaHandler := handler.NewMediaHandler(posService)

	if db != nil {
		if err := backfillMenuImages(context.Background(), posStore, content); err != nil {
			log.Printf("backfill gambar menu dilewati: %v", err)
		}
	}

	router.GET("/", public.Index)
	router.GET("/api/status", public.Status)
	router.GET("/healthz", api.Healthz)
	router.GET("/media/menu/:id", mediaHandler.MenuImage)

	auth := router.Group("/")
	auth.Use(middleware.CSRF(cfg.IsVercel))
	auth.GET("/login", authHandler.LoginPage)
	auth.POST("/login", authHandler.Login)
	auth.POST("/logout", authHandler.Logout)

	// Halaman /staff lama dialihkan ke dashboard admin (untuk bookmark lama).
	router.GET("/staff", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/admin")
	})

	// Layar operasional staf: wajib sesi valid + peran tertentu.
	staff := router.Group("/")
	staff.Use(middleware.CSRF(cfg.IsVercel), middleware.Auth(authService))
	staff.GET("/kasir", middleware.RequireRole(model.RoleKasir), kasirHandler.Index)
	staff.GET("/kasir/pesanan", middleware.RequireRole(model.RoleKasir, model.RoleAdmin), kasirHandler.Pesanan)
	staff.GET("/kasir/riwayat", middleware.RequireRole(model.RoleKasir, model.RoleAdmin), kasirHandler.Riwayat)
	staff.GET("/kds/bar", middleware.RequireRole(model.RoleBarista, model.RoleAdmin), kdsHandler.Index(model.StationBar))
	staff.GET("/kds/dapur", middleware.RequireRole(model.RoleKoki, model.RoleAdmin), kdsHandler.Index(model.StationDapur))
	staff.GET("/admin", middleware.RequireRole(model.RoleAdmin), adminHandler.Dashboard)
	staff.GET("/admin/menu", middleware.RequireRole(model.RoleAdmin), adminHandler.MenuPage)
	staff.GET("/admin/staf", middleware.RequireRole(model.RoleAdmin), adminHandler.StaffPage)
	staff.GET("/admin/laporan", middleware.RequireRole(model.RoleAdmin), adminHandler.ReportPage)

	// API JSON untuk layar kasir, KDS, dan admin.
	staff.GET("/api/menu", middleware.RequireRole(model.RoleKasir, model.RoleBarista, model.RoleKoki, model.RoleAdmin), posAPI.Menu)
	staff.POST("/api/orders", middleware.RequireRole(model.RoleKasir, model.RoleAdmin), posAPI.CreateOrder)
	staff.GET("/api/orders", middleware.RequireRole(model.RoleKasir, model.RoleAdmin), posAPI.Orders)
	staff.GET("/api/kds", middleware.RequireRole(model.RoleBarista, model.RoleKoki, model.RoleAdmin), posAPI.KDS)
	staff.POST("/api/kds/items/:id/status", middleware.RequireRole(model.RoleBarista, model.RoleKoki, model.RoleAdmin), posAPI.UpdateItemStatus)
	staff.POST("/api/orders/:id/status", middleware.RequireRole(model.RoleKasir, model.RoleAdmin), posAPI.FinishOrder)
	staff.POST("/api/orders/:id/refund", middleware.RequireRole(model.RoleAdmin, model.RoleKasir, model.RoleBarista, model.RoleKoki), posAPI.RefundOrder)

	admin := staff.Group("/api/admin", middleware.RequireRole(model.RoleAdmin))
	admin.GET("/summary", adminHandler.Summary)
	admin.GET("/menu", adminHandler.AdminMenu)
	admin.POST("/menu", adminHandler.CreateMenu)
	admin.PATCH("/menu/:id", adminHandler.UpdateMenu)
	admin.POST("/menu/:id/status", adminHandler.SetMenuStatus)
	admin.POST("/menu/:id/image", adminHandler.UploadMenuImage)
	admin.DELETE("/menu/:id/image", adminHandler.DeleteMenuImage)
	admin.GET("/categories", adminHandler.Categories)
	admin.POST("/categories", adminHandler.CreateCategory)
	admin.PATCH("/categories/:id", adminHandler.UpdateCategory)
	admin.DELETE("/categories/:id", adminHandler.DeleteCategory)
	admin.GET("/users", adminHandler.Users)
	admin.POST("/users", adminHandler.CreateUser)
	admin.PATCH("/users/:id", adminHandler.UpdateUser)
	admin.POST("/users/:id/pin", adminHandler.ResetPIN)
	admin.GET("/reports", adminHandler.Report)
	admin.GET("/reports/export.csv", adminHandler.ExportReport)

	// Pertahankan respons 404 bawaan Gin agar perilaku situs tidak berubah.
	router.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "404 page not found")
	})

	return router, nil
}

// backfillMenuImages menyalin foto seed dari aset embed ke tabel menu_images
// untuk menu yang masih menunjuk path statis. Idempoten: hanya mengisi yang
// belum punya foto database, sehingga aman dijalankan tiap start.
func backfillMenuImages(ctx context.Context, store service.POSStore, content fs.FS) error {
	saver, ok := store.(interface {
		BackfillMenuImage(ctx context.Context, gambarURL, mime string, data []byte) error
	})
	if !ok {
		return nil
	}

	dir := "web/static/img/MenuItem"
	entries, err := fs.ReadDir(content, dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		path := dir + "/" + entry.Name()
		data, err := fs.ReadFile(content, path)
		if err != nil {
			log.Printf("backfill gambar %s: %v", path, err)
			continue
		}
		mime := http.DetectContentType(data)
		if err := saver.BackfillMenuImage(ctx, "/static/img/MenuItem/"+entry.Name(), mime, data); err != nil {
			return err
		}
	}
	return nil
}

// securityHeaders menambahkan header keamanan dasar ke semua respons.
func securityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

// logRequests mencatat metode, path, dan lama pemrosesan tiap request.
func logRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		mulai := time.Now()
		c.Next()
		log.Printf("%s %s (%s)", c.Request.Method, c.Request.URL.Path, time.Since(mulai).Round(time.Microsecond))
	}
}

// cacheStatic memberi cache 1 jam untuk file statis (css, js, gambar).
func cacheStatic() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=3600")
		c.Next()
	}
}
