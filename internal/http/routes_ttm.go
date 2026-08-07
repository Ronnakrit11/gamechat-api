package http

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/ttm"
	"github.com/ronnakrit/chat-api/internal/storage"
)

func setupTTMRoutes(api fiber.Router, db *storage.Postgres, cfg *config.Config) {
	repo := ttm.NewRepository(db)
	service := ttm.NewService(repo)
	handler := ttm.NewHandler(service)

	// ---- Records (เวชระเบียนแพทย์แผนไทย) ----
	records := api.Group("/ttm/records", middleware.Protected(cfg.JWTSecret))
	records.Get("/", handler.ListRecords)
	records.Post("/", handler.CreateRecord)
	records.Get("/:id", handler.GetRecord)
	records.Put("/:id", handler.UpdateRecord)
	records.Delete("/:id", handler.DeleteRecord)
	records.Get("/:id/images", handler.ListRecordImages)
	records.Post("/:id/images", handler.AddRecordImage)
	records.Delete("/:id/images/:imageId", handler.DeleteRecordImage)

	// ---- Treatment Types ----
	ttGroup := api.Group("/ttm/treatment-types", middleware.Protected(cfg.JWTSecret))
	ttGroup.Get("/", handler.ListTreatmentTypes)
	ttGroup.Post("/", handler.CreateTreatmentType)
	ttGroup.Put("/:id", handler.UpdateTreatmentType)
	ttGroup.Delete("/:id", handler.DeleteTreatmentType)

	// ---- Treatments (การรักษา) ----
	treatments := api.Group("/ttm/treatments", middleware.Protected(cfg.JWTSecret))
	treatments.Get("/", handler.ListTreatments)
	treatments.Post("/", handler.CreateTreatment)
	treatments.Get("/:id", handler.GetTreatment)
	treatments.Put("/:id", handler.UpdateTreatment)
	treatments.Delete("/:id", handler.DeleteTreatment)

	// ---- Herbs (ฐานข้อมูลสมุนไพร / คลังยาสมุนไพร) ----
	herbs := api.Group("/ttm/herbs", middleware.Protected(cfg.JWTSecret))
	herbs.Get("/", handler.ListHerbs)
	herbs.Post("/", handler.CreateHerb)
	herbs.Put("/:id", handler.UpdateHerb)
	herbs.Delete("/:id", handler.DeleteHerb)
	herbs.Get("/low-stock", handler.ListLowStockHerbs)
	herbs.Get("/expiring", handler.ListExpiringHerbs)
	herbs.Post("/:id/adjust-stock", handler.AdjustHerbStock)

	// ---- Formulas (สูตรยาสมุนไพร) ----
	formulas := api.Group("/ttm/formulas", middleware.Protected(cfg.JWTSecret))
	formulas.Get("/", handler.ListFormulas)
	formulas.Post("/", handler.CreateFormula)
	formulas.Get("/:id", handler.GetFormula)
	formulas.Put("/:id", handler.UpdateFormula)
	formulas.Delete("/:id", handler.DeleteFormula)

	// ---- Prescriptions (การจ่ายยา) ----
	prescriptions := api.Group("/ttm/prescriptions", middleware.Protected(cfg.JWTSecret))
	prescriptions.Get("/", handler.ListPrescriptions)
	prescriptions.Post("/", handler.CreatePrescription)
	prescriptions.Get("/:id", handler.GetPrescription)
	prescriptions.Put("/:id/status", handler.UpdatePrescriptionStatus)

	// ---- Packages (แพ็กเกจการรักษา) ----
	packages := api.Group("/ttm/packages", middleware.Protected(cfg.JWTSecret))
	packages.Get("/", handler.ListPackages)
	packages.Post("/", handler.CreatePackage)
	packages.Get("/:id", handler.GetPackage)
	packages.Put("/:id", handler.UpdatePackage)
	packages.Delete("/:id", handler.DeletePackage)

	// ---- Package Purchases ----
	purchases := api.Group("/ttm/package-purchases", middleware.Protected(cfg.JWTSecret))
	purchases.Get("/", handler.ListPurchases)
	purchases.Post("/", handler.CreatePurchase)
	purchases.Get("/:id", handler.GetPurchase)
	purchases.Post("/:id/use", handler.UsePackageSession)

	// ---- Package Usage Logs ----
	usageLogs := api.Group("/ttm/package-usage-logs", middleware.Protected(cfg.JWTSecret))
	usageLogs.Get("/", handler.ListUsageLogs)

	// ---- Appointments (นัดหมาย) ----
	appointments := api.Group("/ttm/appointments", middleware.Protected(cfg.JWTSecret))
	appointments.Get("/", handler.ListAppointments)
	appointments.Post("/", handler.CreateAppointment)
	appointments.Get("/:id", handler.GetAppointment)
	appointments.Put("/:id", handler.UpdateAppointment)
	appointments.Put("/:id/status", handler.UpdateAppointmentStatus)
	appointments.Delete("/:id", handler.DeleteAppointment)

	// ---- Assessments (แบบประเมิน) ----
	assessments := api.Group("/ttm/assessments", middleware.Protected(cfg.JWTSecret))
	assessments.Get("/", handler.ListAssessments)
	assessments.Post("/", handler.CreateAssessment)
	assessments.Get("/compare", handler.CompareAssessments)
	assessments.Get("/:id", handler.GetAssessment)
	assessments.Put("/:id", handler.UpdateAssessment)
	assessments.Delete("/:id", handler.DeleteAssessment)
}
