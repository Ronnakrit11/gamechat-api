package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/bankaccount"
	"github.com/ronnakrit/chat-api/internal/modules/coursebundle"
	"github.com/ronnakrit/chat-api/internal/modules/customer"
	"github.com/ronnakrit/chat-api/internal/modules/finance"
	"github.com/ronnakrit/chat-api/internal/modules/financecategory"
	"github.com/ronnakrit/chat-api/internal/modules/inventory"
	"github.com/ronnakrit/chat-api/internal/modules/loyalty"
	"github.com/ronnakrit/chat-api/internal/modules/payment"
	"github.com/ronnakrit/chat-api/internal/modules/stockcount"
	"github.com/ronnakrit/chat-api/internal/modules/stockmovement"
	"github.com/ronnakrit/chat-api/internal/storage"
)

func setupERPRoutes(api fiber.Router, db *storage.Postgres, cfg *config.Config) {
	// =============================================
	// ERP Module Routes (Phase 1: Finance & Payments)
	// =============================================

	// Finance Category routes
	finCatRepo := financecategory.NewRepository(db)
	finCatService := financecategory.NewService(finCatRepo)
	finCatHandler := financecategory.NewHandler(finCatService)

	finCatGroup := api.Group("/finance-categories", middleware.Protected(cfg.JWTSecret))
	finCatGroup.Get("/", finCatHandler.List)
	finCatGroup.Post("/", finCatHandler.Create)
	finCatGroup.Get("/:id", finCatHandler.Get)
	finCatGroup.Put("/:id", finCatHandler.Update)
	finCatGroup.Delete("/:id", finCatHandler.Delete)

	// Bank Account routes
	bankAccRepo := bankaccount.NewRepository(db)
	bankAccService := bankaccount.NewService(bankAccRepo)
	bankAccHandler := bankaccount.NewHandler(bankAccService)

	bankAccGroup := api.Group("/bank-accounts", middleware.Protected(cfg.JWTSecret))
	bankAccGroup.Get("/", bankAccHandler.List)
	bankAccGroup.Post("/", bankAccHandler.Create)
	bankAccGroup.Get("/:id", bankAccHandler.Get)
	bankAccGroup.Put("/:id", bankAccHandler.Update)
	bankAccGroup.Delete("/:id", bankAccHandler.Delete)

	// Finance Transaction routes (income & expense)
	finRepo := finance.NewRepository(db)
	finService := finance.NewService(finRepo)
	finHandler := finance.NewHandler(finService)

	finGroup := api.Group("/finance", middleware.Protected(cfg.JWTSecret))
	finGroup.Get("/", finHandler.List)
	finGroup.Post("/", finHandler.Create)
	finGroup.Get("/summary", finHandler.GetSummary)
	finGroup.Get("/dashboard", finHandler.GetDashboard)
	finGroup.Get("/:id", finHandler.Get)
	finGroup.Put("/:id", finHandler.Update)
	finGroup.Delete("/:id", finHandler.Delete)

	// Payment routes
	paymentRepo := payment.NewRepository(db)
	paymentService := payment.NewService(paymentRepo)
	paymentHandler := payment.NewHandler(paymentService)

	paymentGroup := api.Group("/payments", middleware.Protected(cfg.JWTSecret))
	paymentGroup.Get("/", paymentHandler.List)
	paymentGroup.Post("/", paymentHandler.Create)
	paymentGroup.Get("/settlement", paymentHandler.GetDailySettlement)
	paymentGroup.Post("/settlement/close", paymentHandler.CloseSettlement)
	paymentGroup.Get("/:id", paymentHandler.Get)

	// =============================================
	// ERP Module Routes (Phase 2: Inventory & Stock)
	// =============================================

	// Inventory Category routes
	invRepo := inventory.NewRepository(db)
	invService := inventory.NewService(invRepo)
	invHandler := inventory.NewHandler(invService)

	invCatGroup := api.Group("/inventory-categories", middleware.Protected(cfg.JWTSecret))
	invCatGroup.Get("/", invHandler.ListCategories)
	invCatGroup.Post("/", invHandler.CreateCategory)
	invCatGroup.Get("/:id", invHandler.GetCategory)
	invCatGroup.Put("/:id", invHandler.UpdateCategory)
	invCatGroup.Delete("/:id", invHandler.DeleteCategory)

	// Inventory Item routes
	invItemGroup := api.Group("/inventory", middleware.Protected(cfg.JWTSecret))
	invItemGroup.Get("/", invHandler.ListItems)
	invItemGroup.Post("/", invHandler.CreateItem)
	invItemGroup.Get("/dashboard", invHandler.GetDashboard)
	invItemGroup.Get("/:id", invHandler.GetItem)
	invItemGroup.Put("/:id", invHandler.UpdateItem)
	invItemGroup.Delete("/:id", invHandler.DeleteItem)

	// Stock Movement routes
	smRepo := stockmovement.NewRepository(db)
	smService := stockmovement.NewService(smRepo)
	smHandler := stockmovement.NewHandler(smService)

	smGroup := api.Group("/stock-movements", middleware.Protected(cfg.JWTSecret))
	smGroup.Get("/", smHandler.List)
	smGroup.Post("/", smHandler.Create)
	smGroup.Get("/:id", smHandler.Get)

	// Stock Count routes
	scRepo := stockcount.NewRepository(db)
	scService := stockcount.NewService(scRepo)
	scHandler := stockcount.NewHandler(scService)

	scGroup := api.Group("/stock-counts", middleware.Protected(cfg.JWTSecret))
	scGroup.Get("/", scHandler.List)
	scGroup.Post("/", scHandler.Create)
	scGroup.Get("/:id", scHandler.Get)
	scGroup.Post("/:id/complete", scHandler.Complete)

	// =============================================
	// ERP Module Routes (Phase 4: CRM)
	// =============================================

	// CRM Customer routes
	custRepo := customer.NewRepository(db)
	custService := customer.NewService(custRepo)
	custHandler := customer.NewHandler(custService)

	custSegGroup := api.Group("/crm-segments", middleware.Protected(cfg.JWTSecret))
	custSegGroup.Get("/", custHandler.ListSegments)
	custSegGroup.Post("/", custHandler.CreateSegment)
	custSegGroup.Get("/:id", custHandler.GetSegment)
	custSegGroup.Put("/:id", custHandler.UpdateSegment)
	custSegGroup.Delete("/:id", custHandler.DeleteSegment)

	custGroup := api.Group("/crm-customers", middleware.Protected(cfg.JWTSecret))
	custGroup.Get("/", custHandler.List)
	custGroup.Post("/", custHandler.Create)
	custGroup.Get("/dashboard", custHandler.GetDashboard)
	custGroup.Get("/:id", custHandler.Get)
	custGroup.Put("/:id", custHandler.Update)
	custGroup.Delete("/:id", custHandler.Delete)
	custGroup.Post("/:id/tag", custHandler.AddTag)
	custGroup.Delete("/:id/tag", custHandler.RemoveTag)

	actGroup := api.Group("/crm-activities", middleware.Protected(cfg.JWTSecret))
	actGroup.Get("/", custHandler.ListActivities)
	actGroup.Post("/", custHandler.CreateActivity)

	// Loyalty routes
	loyaltyRepo := loyalty.NewRepository(db)
	loyaltyService := loyalty.NewService(loyaltyRepo)
	loyaltyHandler := loyalty.NewHandler(loyaltyService)

	tierGroup := api.Group("/crm-tiers", middleware.Protected(cfg.JWTSecret))
	tierGroup.Get("/", loyaltyHandler.ListTiers)
	tierGroup.Post("/", loyaltyHandler.CreateTier)
	tierGroup.Get("/:id", loyaltyHandler.GetTier)
	tierGroup.Put("/:id", loyaltyHandler.UpdateTier)
	tierGroup.Delete("/:id", loyaltyHandler.DeleteTier)

	loyaltyGroup := api.Group("/crm-loyalty", middleware.Protected(cfg.JWTSecret))
	loyaltyGroup.Get("/", loyaltyHandler.ListTransactions)
	loyaltyGroup.Post("/earn", loyaltyHandler.EarnPoints)
	loyaltyGroup.Post("/redeem", loyaltyHandler.RedeemPoints)
	loyaltyGroup.Post("/adjust", loyaltyHandler.AdjustPoints)

	// =============================================
	// Course Bundle & Doctor Fee Routes
	// =============================================

	cbRepo := coursebundle.NewRepository(db)
	cbService := coursebundle.NewService(cbRepo)
	cbHandler := coursebundle.NewHandler(cbService)

	bundleGroup := api.Group("/course-bundles", middleware.Protected(cfg.JWTSecret))
	bundleGroup.Get("/", cbHandler.ListBundles)
	bundleGroup.Post("/", cbHandler.CreateBundle)
	bundleGroup.Get("/:id", cbHandler.GetBundle)
	bundleGroup.Put("/:id", cbHandler.UpdateBundle)
	bundleGroup.Put("/:id/active", cbHandler.SetBundleActive)
	bundleGroup.Delete("/:id", cbHandler.DeleteBundle)

	purchaseGroup := api.Group("/course-purchases", middleware.Protected(cfg.JWTSecret))
	purchaseGroup.Get("/", cbHandler.ListPurchases)
	purchaseGroup.Post("/", cbHandler.CreatePurchase)
	purchaseGroup.Get("/:id", cbHandler.GetPurchase)
	purchaseGroup.Post("/:id/use", cbHandler.UseCourse)

	usageGroup := api.Group("/course-usage-logs", middleware.Protected(cfg.JWTSecret))
	usageGroup.Get("/", cbHandler.ListUsageLogs)

	feeGroup := api.Group("/doctor-fees", middleware.Protected(cfg.JWTSecret))
	feeGroup.Get("/summary", cbHandler.GetDoctorFeeSummary)
	feeGroup.Get("/details", cbHandler.ListDoctorFeeDetails)
	feeGroup.Post("/pay", cbHandler.PayDoctorFees)
}
