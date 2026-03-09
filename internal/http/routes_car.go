package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/car"
	"github.com/ronnakrit/chat-api/internal/modules/carbooking"
	"github.com/ronnakrit/chat-api/internal/modules/carcustomer"
	"github.com/ronnakrit/chat-api/internal/modules/carpart"
	"github.com/ronnakrit/chat-api/internal/modules/showroom"
	"github.com/ronnakrit/chat-api/internal/storage"
)

func setupCarRoutes(api fiber.Router, db *storage.Postgres, cfg *config.Config) {
	// =============================================
	// Car Showroom & Service Center Routes
	// =============================================

	showroomRepo := showroom.NewRepository(db)
	showroomService := showroom.NewService(showroomRepo)
	showroomHandler := showroom.NewHandler(showroomService)

	showroomGroup := api.Group("/showrooms", middleware.Protected(cfg.JWTSecret))
	showroomGroup.Get("/", showroomHandler.List)
	showroomGroup.Post("/", showroomHandler.Create)
	showroomGroup.Get("/:id", showroomHandler.Get)
	showroomGroup.Put("/:id", showroomHandler.Update)
	showroomGroup.Delete("/:id", showroomHandler.Delete)

	carRepo := car.NewRepository(db)
	carService := car.NewService(carRepo)
	carHandler := car.NewHandler(carService)

	carGroup := api.Group("/cars", middleware.Protected(cfg.JWTSecret))
	carGroup.Get("/", carHandler.List)
	carGroup.Post("/", carHandler.Create)
	carGroup.Get("/:id", carHandler.Get)
	carGroup.Put("/:id", carHandler.Update)
	carGroup.Delete("/:id", carHandler.Delete)
	carGroup.Put("/:id/status", carHandler.UpdateStatus)

	carPartRepo := carpart.NewRepository(db)
	carPartService := carpart.NewService(carPartRepo)
	carPartHandler := carpart.NewHandler(carPartService)

	carPartGroup := api.Group("/car-parts", middleware.Protected(cfg.JWTSecret))
	carPartGroup.Get("/", carPartHandler.List)
	carPartGroup.Post("/", carPartHandler.Create)
	carPartGroup.Get("/:id", carPartHandler.Get)
	carPartGroup.Put("/:id", carPartHandler.Update)
	carPartGroup.Delete("/:id", carPartHandler.Delete)
	carPartGroup.Post("/:id/adjust-stock", carPartHandler.AdjustStock)

	carCustRepo := carcustomer.NewRepository(db)
	carCustService := carcustomer.NewService(carCustRepo)
	carCustHandler := carcustomer.NewHandler(carCustService)

	carCustGroup := api.Group("/car-customers", middleware.Protected(cfg.JWTSecret))
	carCustGroup.Get("/", carCustHandler.List)
	carCustGroup.Post("/", carCustHandler.Create)
	carCustGroup.Get("/:id", carCustHandler.Get)
	carCustGroup.Put("/:id", carCustHandler.Update)
	carCustGroup.Delete("/:id", carCustHandler.Delete)

	carBookRepo := carbooking.NewRepository(db)
	carBookService := carbooking.NewService(carBookRepo)
	carBookHandler := carbooking.NewHandler(carBookService)

	carBookGroup := api.Group("/car-bookings", middleware.Protected(cfg.JWTSecret))
	carBookGroup.Get("/", carBookHandler.ListBookings)
	carBookGroup.Post("/", carBookHandler.CreateBooking)
	carBookGroup.Get("/:id", carBookHandler.GetBooking)
	carBookGroup.Put("/:id/status", carBookHandler.UpdateBookingStatus)

	serviceJobGroup := api.Group("/service-jobs", middleware.Protected(cfg.JWTSecret))
	serviceJobGroup.Get("/", carBookHandler.ListJobs)
	serviceJobGroup.Post("/", carBookHandler.CreateJob)
	serviceJobGroup.Get("/:id", carBookHandler.GetJob)
	serviceJobGroup.Put("/:id/status", carBookHandler.UpdateJobStatus)
	serviceJobGroup.Post("/:id/items", carBookHandler.AddJobItem)
	serviceJobGroup.Delete("/:id/items/:itemId", carBookHandler.DeleteJobItem)

	carDashGroup := api.Group("/car-dashboard", middleware.Protected(cfg.JWTSecret))
	carDashGroup.Get("/", carBookHandler.GetDashboard)
}
