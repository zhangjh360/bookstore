package main

import (
	"bookstore/api/handlers"
	"bookstore/config"
	"bookstore/middleware"
	"bookstore/models"
	"bookstore/repository"
	"bookstore/services"
	"bookstore/utils"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := config.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate tables
	if err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Book{},
		&models.Address{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.AuditLog{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Seed initial data
	seedData(db)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	auditRepo := repository.NewAuditLogRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	bookRepo := repository.NewBookRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	addressRepo := repository.NewAddressRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, auditRepo, cfg.JWT.Secret, cfg.JWT.ExpirationHours)
	bookService := services.NewBookService(bookRepo, categoryRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	cartService := services.NewCartService(cartRepo, bookRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo, addressRepo, bookRepo, auditRepo)
	auditService := services.NewAuditLogService(auditRepo)
	addressService := services.NewAddressService(addressRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	bookHandler := handlers.NewBookHandler(bookService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	cartHandler := handlers.NewCartHandler(cartService)
	orderHandler := handlers.NewOrderHandler(orderService)
	adminHandler := handlers.NewAdminHandler(orderService, auditService)
	addressHandler := handlers.NewAddressHandler(addressService)

	// Setup Gin
	gin.SetMode(cfg.Server.GinMode)
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	r.Use(middleware.RequestLogger())
	r.Use(middleware.ErrorHandler())

	// API routes
	api := r.Group("/api")
	{
		// Public routes
		api.GET("/books", bookHandler.ListBooks)
		api.GET("/books/:id", bookHandler.GetBook)
		api.GET("/categories", categoryHandler.ListCategories)
		api.GET("/categories/:id", categoryHandler.GetCategory)

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// User routes
			protected.GET("/auth/me", authHandler.GetMe)

			// Cart routes
			cart := protected.Group("/cart")
			{
				cart.GET("", cartHandler.GetCart)
				cart.POST("", cartHandler.AddToCart)
				cart.PUT("/:id", cartHandler.UpdateCartItem)
				cart.DELETE("/:id", cartHandler.RemoveFromCart)
			}

			// Order routes
			orders := protected.Group("/orders")
			{
				orders.GET("", orderHandler.GetMyOrders)
				orders.POST("", orderHandler.CreateOrder)
				orders.GET("/:id", orderHandler.GetOrder)
				orders.POST("/:id/pay", orderHandler.PayOrder)
			}

			// Address routes
			addresses := protected.Group("/addresses")
			{
				addresses.GET("", addressHandler.GetAddresses)
				addresses.GET("/:id", addressHandler.GetAddress)
				addresses.POST("", addressHandler.CreateAddress)
				addresses.PUT("/:id", addressHandler.UpdateAddress)
				addresses.DELETE("/:id", addressHandler.DeleteAddress)
				addresses.PUT("/:id/default", addressHandler.SetDefault)
			}

			// Admin routes
			admin := protected.Group("/admin")
			admin.Use(authHandler.RequireAdmin())
			{
				// Book management
				adminBooks := admin.Group("/books")
				{
					adminBooks.GET("", bookHandler.ListBooks)
					adminBooks.POST("", bookHandler.CreateBook)
					adminBooks.PUT("/:id", bookHandler.UpdateBook)
					adminBooks.DELETE("/:id", bookHandler.DeleteBook)
				}

				// Category management
				adminCategories := admin.Group("/categories")
				{
					adminCategories.GET("", categoryHandler.ListCategories)
					adminCategories.POST("", categoryHandler.CreateCategory)
					adminCategories.PUT("/:id", categoryHandler.UpdateCategory)
					adminCategories.DELETE("/:id", categoryHandler.DeleteCategory)
				}

				// Order management
				adminOrders := admin.Group("/orders")
				{
					adminOrders.GET("", adminHandler.GetAllOrders)
					adminOrders.PUT("/:id/ship", adminHandler.ShipOrder)
					adminOrders.PUT("/:id/cancel", adminHandler.CancelOrder)
				}

				// Audit logs (only super admin)
				auditLogs := admin.Group("/audit-logs")
				auditLogs.Use(authHandler.RequireSuperAdmin())
				{
					auditLogs.GET("", adminHandler.GetAuditLogs)
				}
			}
		}
	}

	// Start server
	addr := ":" + cfg.Server.Port
	fmt.Printf("Server starting on %s\n", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func seedData(db *gorm.DB) {
	log.Println("Seeding initial data...")

	// Check if data already exists
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		log.Println("Data already seeded, skipping...")
		return
	}

	// Create users
	hashedPassword, _ := utils.HashPassword("admin123")
	superAdmin := &models.User{
		Username: "superadmin",
		Email:    "superadmin@bookstore.com",
		Password: hashedPassword,
		Role:     models.RoleSuperAdmin,
	}
	db.Create(superAdmin)

	admin := &models.User{
		Username: "admin",
		Email:    "admin@bookstore.com",
		Password: hashedPassword,
		Role:     models.RoleAdmin,
	}
	db.Create(admin)

	user1 := &models.User{
		Username: "user1",
		Email:    "user1@example.com",
		Password: hashedPassword,
		Role:     models.RoleUser,
	}
	db.Create(user1)

	// Create categories
	categories := []models.Category{
		{Name: "小说", Slug: "fiction", Sort: 1},
		{Name: "技术", Slug: "technology", Sort: 2},
		{Name: "文学", Slug: "literature", Sort: 3},
		{Name: "科幻", Slug: "scifi", Sort: 4},
		{Name: "历史", Slug: "history", Sort: 5},
	}
	db.Create(&categories)

	// Create books
	books := []models.Book{
		{
			Title:       "三体",
			Author:      "刘慈欣",
			ISBN:        "9787536692930",
			Publisher:   "重庆出版社",
			PublishDate: "2008-01-01",
			Pages:       302,
			Price:       23.00,
			Stock:       100,
			Cover:       "/covers/3ti.jpg",
			Description: "地球人类文明和三体文明的信息交流、生死搏杀及两个文明在宇宙中的兴衰历程。",
			CategoryID:  &categories[3].ID,
		},
		{
			Title:       "三体II：黑暗森林",
			Author:      "刘慈欣",
			ISBN:        "9787229030933",
			Publisher:   "重庆出版社",
			PublishDate: "2010-01-01",
			Pages:       470,
			Price:       32.00,
			Stock:       80,
			Cover:       "/covers/3ti2.jpg",
			Description: "面壁者计划启动，人类与三体文明的对抗进入新阶段。",
			CategoryID:  &categories[3].ID,
		},
		{
			Title:       "三体III：死神永生",
			Author:      "刘慈欣",
			ISBN:        "9787229030940",
			Publisher:   "重庆出版社",
			PublishDate: "2010-11-01",
			Pages:       513,
			Price:       38.00,
			Stock:       90,
			Cover:       "/covers/3ti3.jpg",
			Description: "程心的执剑、黑暗森林威慑、曲率驱动、二向箔攻击，人类命运在宇宙中走向终结。",
			CategoryID:  &categories[3].ID,
		},
		{
			Title:       "红楼梦",
			Author:      "曹雪芹",
			ISBN:        "9787020002203",
			Publisher:   "人民文学出版社",
			PublishDate: "1982-01-01",
			Pages:       1600,
			Price:       68.00,
			Stock:       50,
			Cover:       "/covers/hlm.jpg",
			Description: "中国古典四大名著之首，贾宝玉与林黛玉、薛宝钗的爱情悲剧。",
			CategoryID:  &categories[2].ID,
		},
		{
			Title:       "围城",
			Author:      "钱钟书",
			ISBN:        "9787020022478",
			Publisher:   "人民文学出版社",
			PublishDate: "1991-01-01",
			Pages:       359,
			Price:       28.00,
			Stock:       60,
			Cover:       "/covers/wfc.jpg",
			Description: "方鸿渐的生活经历和婚姻悲剧，幽默而深刻地揭示人性。",
			CategoryID:  &categories[0].ID,
		},
		{
			Title:       "活着",
			Author:      "余华",
			ISBN:        "9787506365437",
			Publisher:   "作家出版社",
			PublishDate: "2012-08-01",
			Pages:       191,
			Price:       25.00,
			Stock:       70,
			Cover:       "/covers/hhz.jpg",
			Description: "福贵的一生，经历了中国社会的巨大变迁。",
			CategoryID:  &categories[0].ID,
		},
		{
			Title:       "Go语言圣经",
			Author:      "Alan A. A. Donovan",
			ISBN:        "9787115447504",
			Publisher:   "人民邮电出版社",
			PublishDate: "2017-05-01",
			Pages:       586,
			Price:       99.00,
			Stock:       40,
			Cover:       "/covers/gopl.jpg",
			Description: "The Go Programming Language 中文版，Go 语言学习的权威指南。",
			CategoryID:  &categories[1].ID,
		},
		{
			Title:       "深入理解计算机系统",
			Author:      "Randal E. Bryant",
			ISBN:        "9787111544937",
			Publisher:   "机械工业出版社",
			PublishDate: "2016-11-01",
			Pages:       755,
			Price:       139.00,
			Stock:       30,
			Cover:       "/covers/csapp.jpg",
			Description: "计算机科学领域的经典教材，深入讲解计算机系统的工作原理。",
			CategoryID:  &categories[1].ID,
		},
		{
			Title:       "万历十五年",
			Author:      "黄仁宇",
			ISBN:        "9787101009984",
			Publisher:   "中华书局",
			PublishDate: "2006-08-01",
			Pages:       350,
			Price:       42.00,
			Stock:       55,
			Cover:       "/covers/wln.jpg",
			Description: "从万历十五年的历史截面，揭示中国传统社会的深层结构。",
			CategoryID:  &categories[4].ID,
		},
		{
			Title:       "百年孤独",
			Author:      "加西亚·马尔克斯",
			ISBN:        "9787544291170",
			Publisher:   "南海出版公司",
			PublishDate: "2011-06-01",
			Pages:       360,
			Price:       39.50,
			Stock:       45,
			Cover:       "/covers/bngd.jpg",
			Description: "魔幻现实主义经典作品，布恩迪亚家族七代人的传奇故事。",
			CategoryID:  &categories[0].ID,
		},
		{
			Title:       "解忧杂货店",
			Author:      "东野圭吾",
			ISBN:        "9787544270878",
			Publisher:   "南海出版公司",
			PublishDate: "2014-05-01",
			Pages:       291,
			Price:       35.00,
			Stock:       65,
			Cover:       "/covers/jyzhd.jpg",
			Description: "一间能解忧的杂货店，连接过去与未来的温情故事。",
			CategoryID:  &categories[0].ID,
		},
		{
			Title:       "人类简史",
			Author:      "尤瓦尔·赫拉利",
			ISBN:        "9787508647357",
			Publisher:   "中信出版社",
			PublishDate: "2014-11-01",
			Pages:       440,
			Price:       68.00,
			Stock:       35,
			Cover:       "/covers/rljl.jpg",
			Description: "从认知革命到科学革命，人类发展历史的宏大叙事。",
			CategoryID:  &categories[4].ID,
		},
	}
	db.Create(&books)

	log.Println("Data seeding completed!")
	log.Println("Users:")
	log.Printf("  - Super Admin: username=%s, password=admin123", superAdmin.Username)
	log.Printf("  - Admin: username=%s, password=admin123", admin.Username)
	log.Printf("  - User: username=%s, password=admin123", user1.Username)
}
