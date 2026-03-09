package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/appointment"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/greeting"
	"github.com/ronnakrit/chat-api/internal/modules/spabilling"
	"github.com/ronnakrit/chat-api/internal/modules/spabooking"
	"github.com/ronnakrit/chat-api/internal/modules/spabranch"
	"github.com/ronnakrit/chat-api/internal/modules/spamembership"
	"github.com/ronnakrit/chat-api/internal/modules/spareview"
	"github.com/ronnakrit/chat-api/internal/modules/sparoom"
	"github.com/ronnakrit/chat-api/internal/modules/spaservice"
	"github.com/ronnakrit/chat-api/internal/modules/therapist"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// SpaDeps holds cross-service dependencies needed by spa routes.
type SpaDeps struct {
	LineWebhook        *line.WebhookHandler
	GreetingService    *greeting.Service
	AppointmentService *appointment.Service
}

func setupSpaRoutes(api fiber.Router, db *storage.Postgres, cfg *config.Config, deps *SpaDeps) {
	// Spa Branch routes
	spaBranchRepo := spabranch.NewRepository(db)
	spaBranchSvc := spabranch.NewService(spaBranchRepo)
	spaBranchHandler := spabranch.NewHandler(spaBranchSvc)

	spaBranchGroup := api.Group("/spa-branches", middleware.Protected(cfg.JWTSecret))
	spaBranchGroup.Get("/", spaBranchHandler.List)
	spaBranchGroup.Post("/", spaBranchHandler.Create)
	spaBranchGroup.Get("/:id", spaBranchHandler.Get)
	spaBranchGroup.Put("/:id", spaBranchHandler.Update)
	spaBranchGroup.Delete("/:id", spaBranchHandler.Delete)

	// Therapist routes
	therapistRepo := therapist.NewRepository(db)
	therapistService := therapist.NewService(therapistRepo)
	therapistHandler := therapist.NewHandler(therapistService)

	therapistGroup := api.Group("/therapists", middleware.Protected(cfg.JWTSecret))
	therapistGroup.Get("/", therapistHandler.List)
	therapistGroup.Post("/", therapistHandler.Create)
	therapistGroup.Get("/:id", therapistHandler.Get)
	therapistGroup.Put("/:id", therapistHandler.Update)
	therapistGroup.Delete("/:id", therapistHandler.Delete)
	therapistGroup.Get("/:id/schedules", therapistHandler.GetSchedules)
	therapistGroup.Post("/:id/schedules", therapistHandler.SetSchedule)

	// Spa Service routes
	spaServiceRepo := spaservice.NewRepository(db)
	spaServiceSvc := spaservice.NewService(spaServiceRepo)
	spaServiceHandler := spaservice.NewHandler(spaServiceSvc)

	spaServiceGroup := api.Group("/spa-services", middleware.Protected(cfg.JWTSecret))
	spaServiceGroup.Get("/", spaServiceHandler.List)
	spaServiceGroup.Post("/", spaServiceHandler.Create)
	spaServiceGroup.Get("/:id", spaServiceHandler.Get)
	spaServiceGroup.Put("/:id", spaServiceHandler.Update)
	spaServiceGroup.Delete("/:id", spaServiceHandler.Delete)

	// Spa Room routes
	spaRoomRepo := sparoom.NewRepository(db)
	spaRoomSvc := sparoom.NewService(spaRoomRepo)
	spaRoomHandler := sparoom.NewHandler(spaRoomSvc)

	spaRoomGroup := api.Group("/spa-rooms", middleware.Protected(cfg.JWTSecret))
	spaRoomGroup.Get("/", spaRoomHandler.List)
	spaRoomGroup.Post("/", spaRoomHandler.Create)
	spaRoomGroup.Get("/:id", spaRoomHandler.Get)
	spaRoomGroup.Put("/:id", spaRoomHandler.Update)
	spaRoomGroup.Delete("/:id", spaRoomHandler.Delete)

	// Spa Booking routes
	spaBookingRepo := spabooking.NewRepository(db)
	spaBookingSvc := spabooking.NewService(spaBookingRepo)
	spaBookingHandler := spabooking.NewHandler(spaBookingSvc)
	deps.GreetingService.SetSpaBookingService(spaBookingSvc)

	// Set LINE webhook appointment action handler (confirm/reject from patient)
	// Tries appointment first, then spa booking if not found
	deps.LineWebhook.SetAppointmentAction(func(tenantID, recordID, action string) error {
		if err := deps.AppointmentService.UpdateStatus(tenantID, recordID, action); err == nil {
			return nil
		}
		return spaBookingSvc.UpdateStatus(tenantID, recordID, action)
	})

	spaBookingGroup := api.Group("/spa-bookings", middleware.Protected(cfg.JWTSecret))
	spaBookingGroup.Get("/", spaBookingHandler.List)
	spaBookingGroup.Post("/", spaBookingHandler.Create)
	spaBookingGroup.Get("/today-stats", spaBookingHandler.GetTodayStats)
	spaBookingGroup.Get("/dashboard", spaBookingHandler.GetDashboardStats)
	spaBookingGroup.Get("/:id", spaBookingHandler.Get)
	spaBookingGroup.Put("/:id", spaBookingHandler.Update)
	spaBookingGroup.Put("/:id/status", spaBookingHandler.UpdateStatus)
	spaBookingGroup.Delete("/:id", spaBookingHandler.Delete)

	// Spa Billing routes
	spaBillingRepo := spabilling.NewRepository(db)
	spaBillingSvc := spabilling.NewService(spaBillingRepo)
	spaBillingHandler := spabilling.NewHandler(spaBillingSvc)

	spaBillingGroup := api.Group("/spa-billing", middleware.Protected(cfg.JWTSecret))
	spaBillingGroup.Get("/", spaBillingHandler.List)
	spaBillingGroup.Post("/", spaBillingHandler.Create)
	spaBillingGroup.Get("/:id", spaBillingHandler.Get)
	spaBillingGroup.Post("/:id/pay", spaBillingHandler.Pay)

	// Spa Membership routes
	spaMembershipRepo := spamembership.NewRepository(db)
	spaMembershipSvc := spamembership.NewService(spaMembershipRepo)
	spaMembershipHandler := spamembership.NewHandler(spaMembershipSvc)

	spaMembershipGroup := api.Group("/spa-memberships", middleware.Protected(cfg.JWTSecret))
	spaMembershipGroup.Get("/", spaMembershipHandler.ListMemberships)
	spaMembershipGroup.Post("/", spaMembershipHandler.CreateMembership)
	spaMembershipGroup.Get("/:id", spaMembershipHandler.GetMembership)
	spaMembershipGroup.Put("/:id", spaMembershipHandler.UpdateMembership)
	spaMembershipGroup.Delete("/:id", spaMembershipHandler.DeleteMembership)

	// Spa Member Package routes
	spaPackageGroup := api.Group("/spa-packages", middleware.Protected(cfg.JWTSecret))
	spaPackageGroup.Get("/", spaMembershipHandler.ListPackages)
	spaPackageGroup.Post("/", spaMembershipHandler.CreatePackage)
	spaPackageGroup.Get("/:id", spaMembershipHandler.GetPackage)
	spaPackageGroup.Post("/:id/use", spaMembershipHandler.UsePackage)
	spaPackageGroup.Get("/:id/usage", spaMembershipHandler.ListUsage)

	// Spa Review routes
	spaReviewRepo := spareview.NewRepository(db)
	spaReviewSvc := spareview.NewService(spaReviewRepo)
	spaReviewHandler := spareview.NewHandler(spaReviewSvc)

	spaReviewGroup := api.Group("/spa-reviews", middleware.Protected(cfg.JWTSecret))
	spaReviewGroup.Get("/", spaReviewHandler.List)
	spaReviewGroup.Post("/", spaReviewHandler.Create)
	spaReviewGroup.Get("/stats", spaReviewHandler.GetStats)
}
