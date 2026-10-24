package http

import (
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/ronnakrit/chat-api/internal/config"
	"github.com/ronnakrit/chat-api/internal/http/middleware"
	"github.com/ronnakrit/chat-api/internal/modules/allergyalert"
	"github.com/ronnakrit/chat-api/internal/modules/appointment"
	"github.com/ronnakrit/chat-api/internal/modules/booking"
	"github.com/ronnakrit/chat-api/internal/modules/channel/line"
	"github.com/ronnakrit/chat-api/internal/modules/clinic"
	"github.com/ronnakrit/chat-api/internal/modules/clinicbooking"
	"github.com/ronnakrit/chat-api/internal/modules/clinicservice"
	"github.com/ronnakrit/chat-api/internal/modules/consentform"
	"github.com/ronnakrit/chat-api/internal/modules/doctor"
	"github.com/ronnakrit/chat-api/internal/modules/examinationroom"
	"github.com/ronnakrit/chat-api/internal/modules/facechart"
	"github.com/ronnakrit/chat-api/internal/modules/greeting"
	"github.com/ronnakrit/chat-api/internal/modules/labreport"
	"github.com/ronnakrit/chat-api/internal/modules/medcertificate"
	"github.com/ronnakrit/chat-api/internal/modules/medication"
	"github.com/ronnakrit/chat-api/internal/modules/message"
	"github.com/ronnakrit/chat-api/internal/modules/opdvisit"
	"github.com/ronnakrit/chat-api/internal/modules/patient"
	"github.com/ronnakrit/chat-api/internal/modules/referral"
	"github.com/ronnakrit/chat-api/internal/modules/treatment"
	"github.com/ronnakrit/chat-api/internal/modules/visitphoto"
	"github.com/ronnakrit/chat-api/internal/realtime"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// ClinicDeps holds cross-service dependencies needed by clinic routes.
type ClinicDeps struct {
	LineService     *line.Service
	BookingService  *booking.Service
	GreetingService *greeting.Service
	MessageRepo     *message.Repository
	Hub             *realtime.Hub
}

// ClinicResult holds services created by clinic routes that other domains need.
type ClinicResult struct {
	AppointmentService *appointment.Service
}

func setupClinicRoutes(ctx context.Context, api fiber.Router, inboxGroup fiber.Router, db *storage.Postgres, cfg *config.Config, deps *ClinicDeps) *ClinicResult {
	// Patient routes
	patientRepo := patient.NewRepository(db)
	patientService := patient.NewService(patientRepo)
	patientHandler := patient.NewHandler(patientService)

	patientHandler.SetDoctorPatientIDs(func(tenantID, doctorID string) (map[string]bool, error) {
		rows, err := db.DB.Query(`
			SELECT patient_id::text FROM appointments WHERE tenant_id::text = $1 AND doctor_id::text = $2 AND patient_id IS NOT NULL
			UNION
			SELECT patient_id::text FROM opd_visits WHERE tenant_id::text = $1 AND doctor_id::text = $2`, tenantID, doctorID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		ids := map[string]bool{}
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				ids[id] = true
			}
		}
		return ids, nil
	})

	// DoctorScope also covers the nested routes under these prefixes
	// (/patients/:id/alerts|timeline, /opd-visits/:id/labs|face-charts|photos)
	patientGroup := api.Group("/patients", middleware.Protected(cfg.JWTSecret), middleware.DoctorScope(db))
	patientGroup.Get("/", patientHandler.List)
	patientGroup.Post("/", patientHandler.Create)
	patientGroup.Get("/:id", patientHandler.Get)
	patientGroup.Put("/:id", patientHandler.Update)
	patientGroup.Delete("/:id", patientHandler.Delete)
	patientGroup.Post("/:id/conversations/:conversationId", patientHandler.LinkConversation)
	patientGroup.Delete("/:id/conversations/:conversationId", patientHandler.UnlinkConversation)

	// Patient lookup by conversation (used in chat panel)
	inboxGroup.Get("/:id/patient", patientHandler.GetByConversation)

	// Clinic (Branch) routes
	clinicRepo := clinic.NewRepository(db)
	clinicService := clinic.NewService(clinicRepo)
	clinicHandler := clinic.NewHandler(clinicService)

	clinicGroup := api.Group("/clinics", middleware.Protected(cfg.JWTSecret))
	clinicGroup.Get("/", clinicHandler.List)
	clinicGroup.Post("/", clinicHandler.Create)
	clinicGroup.Get("/:id", clinicHandler.Get)
	clinicGroup.Put("/:id", clinicHandler.Update)
	clinicGroup.Delete("/:id", clinicHandler.Delete)
	clinicGroup.Get("/:id/doctors", clinicHandler.ListDoctors)
	clinicGroup.Post("/:id/doctors/:doctorId", clinicHandler.AddDoctor)
	clinicGroup.Delete("/:id/doctors/:doctorId", clinicHandler.RemoveDoctor)
	clinicGroup.Get("/:id/patients", clinicHandler.ListPatients)
	clinicGroup.Post("/:id/patients/:patientId", clinicHandler.AddPatient)
	clinicGroup.Delete("/:id/patients/:patientId", clinicHandler.RemovePatient)

	// Doctor routes
	doctorRepo := doctor.NewRepository(db)
	doctorService := doctor.NewService(doctorRepo)
	doctorHandler := doctor.NewHandler(doctorService)

	doctorGroup := api.Group("/doctors", middleware.Protected(cfg.JWTSecret))
	doctorGroup.Get("/", doctorHandler.List)
	doctorGroup.Post("/", doctorHandler.Create)
	doctorGroup.Get("/:id", doctorHandler.Get)
	doctorGroup.Put("/:id", doctorHandler.Update)
	doctorGroup.Delete("/:id", doctorHandler.Delete)

	// Clinic Service routes
	clinicServiceRepo := clinicservice.NewRepository(db)
	clinicServiceSvc := clinicservice.NewService(clinicServiceRepo)
	clinicServiceHandler := clinicservice.NewHandler(clinicServiceSvc)

	clinicServiceGroup := api.Group("/clinic-services", middleware.Protected(cfg.JWTSecret))
	clinicServiceGroup.Get("/", clinicServiceHandler.List)
	clinicServiceGroup.Post("/", clinicServiceHandler.Create)
	clinicServiceGroup.Get("/:id", clinicServiceHandler.Get)
	clinicServiceGroup.Put("/:id", clinicServiceHandler.Update)
	clinicServiceGroup.Delete("/:id", clinicServiceHandler.Delete)

	// Examination Room routes
	examinationRoomRepo := examinationroom.NewRepository(db)
	examinationRoomSvc := examinationroom.NewService(examinationRoomRepo)
	examinationRoomHandler := examinationroom.NewHandler(examinationRoomSvc)

	examinationRoomGroup := api.Group("/examination-rooms", middleware.Protected(cfg.JWTSecret))
	examinationRoomGroup.Get("/", examinationRoomHandler.List)
	examinationRoomGroup.Post("/", examinationRoomHandler.Create)
	examinationRoomGroup.Get("/:id", examinationRoomHandler.Get)
	examinationRoomGroup.Put("/:id", examinationRoomHandler.Update)
	examinationRoomGroup.Delete("/:id", examinationRoomHandler.Delete)

	// Appointment routes
	appointmentRepo := appointment.NewRepository(db)
	appointmentService := appointment.NewService(appointmentRepo)
	appointmentStatsService := appointment.NewStatsService(db)
	appointmentHandler := appointment.NewHandlerWithStats(appointmentService, appointmentStatsService)

	// Wire appointment notification service (Google Calendar + LINE Flex confirm/reject)
	appointmentNotifySvc := appointment.NewNotificationService(db, deps.BookingService, deps.LineService, deps.MessageRepo, deps.Hub)
	appointmentService.SetNotificationService(appointmentNotifySvc)
	deps.GreetingService.SetAppointmentService(appointmentService)

	// Slot capacity / deposit settings and the bot's slot + deposit booking engine
	clinicBookingService := clinicbooking.NewService(clinicbooking.NewRepository(db), appointmentService)
	deps.GreetingService.SetClinicBookingService(clinicBookingService)
	clinicBookingHandler := clinicbooking.NewHandler(clinicBookingService)
	clinicBookingGroup := api.Group("/clinic-booking", middleware.Protected(cfg.JWTSecret))
	clinicBookingGroup.Get("/settings", clinicBookingHandler.GetSettings)
	clinicBookingGroup.Put("/settings", clinicBookingHandler.SaveSettings)
	clinicBookingGroup.Get("/items", clinicBookingHandler.ListItems)
	clinicBookingGroup.Put("/items/:type/:id", clinicBookingHandler.SaveItemConfig)
	clinicBookingGroup.Get("/reservations", clinicBookingHandler.ListReservations)

	appointmentGroup := api.Group("/appointments", middleware.Protected(cfg.JWTSecret), middleware.DoctorScope(db))
	appointmentGroup.Get("/", appointmentHandler.List)
	appointmentGroup.Post("/", appointmentHandler.Create)
	appointmentGroup.Get("/today-stats", appointmentHandler.GetTodayStats)
	appointmentGroup.Get("/dashboard-stats", appointmentHandler.GetDashboardStats)
	appointmentGroup.Get("/dashboard-stats-by-clinic", appointmentHandler.GetDashboardStatsByClinic)
	appointmentGroup.Get("/:id", appointmentHandler.Get)
	appointmentGroup.Put("/:id", appointmentHandler.Update)
	appointmentGroup.Put("/:id/status", appointmentHandler.UpdateStatus)
	appointmentGroup.Delete("/:id", appointmentHandler.Delete)

	// Treatment routes
	treatmentRepo := treatment.NewRepository(db)
	treatmentService := treatment.NewService(treatmentRepo)
	billingService := treatment.NewBillingService(db)
	treatmentHandler := treatment.NewHandlerWithBilling(treatmentService, billingService)

	treatmentGroup := api.Group("/treatments", middleware.Protected(cfg.JWTSecret))
	treatmentGroup.Get("/", treatmentHandler.ListByPatient)
	treatmentGroup.Post("/", treatmentHandler.Create)
	treatmentGroup.Get("/:id", treatmentHandler.Get)
	treatmentGroup.Put("/:id", treatmentHandler.Update)
	treatmentGroup.Delete("/:id", treatmentHandler.Delete)
	treatmentGroup.Get("/:id/images", treatmentHandler.ListImages)
	treatmentGroup.Post("/:id/images", treatmentHandler.AddImage)
	treatmentGroup.Delete("/:id/images/:imageId", treatmentHandler.DeleteImage)
	treatmentGroup.Post("/:id/invoice", treatmentHandler.GenerateInvoice)

	// Medication routes
	medicationRepo := medication.NewRepository(db)
	medicationService := medication.NewService(medicationRepo)
	medicationHandler := medication.NewHandler(medicationService)

	medicationGroup := api.Group("/medications", middleware.Protected(cfg.JWTSecret))
	medicationGroup.Get("/", medicationHandler.ListMedications)
	medicationGroup.Post("/", medicationHandler.CreateMedication)
	medicationGroup.Get("/low-stock", medicationHandler.ListLowStock)
	medicationGroup.Get("/:id", medicationHandler.GetMedication)
	medicationGroup.Put("/:id", medicationHandler.UpdateMedication)
	medicationGroup.Delete("/:id", medicationHandler.DeleteMedication)
	medicationGroup.Post("/:id/adjust-stock", medicationHandler.AdjustStock)

	// Prescription routes
	prescriptionGroup := api.Group("/prescriptions", middleware.Protected(cfg.JWTSecret))
	prescriptionGroup.Get("/", medicationHandler.ListPrescriptionsByPatient)
	prescriptionGroup.Post("/", medicationHandler.CreatePrescription)
	prescriptionGroup.Get("/:id", medicationHandler.GetPrescription)
	prescriptionGroup.Post("/:id/dispense", medicationHandler.DispensePrescription)

	// Appointment reminder background worker
	appointmentReminderService := appointment.NewReminderService(db, deps.LineService, deps.MessageRepo, deps.Hub)
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Appointment reminder worker stopped")
				return
			case <-ticker.C:
				appointmentReminderService.ProcessReminders()
			}
		}
	}()

	// =============================================
	// EMR / OPD Paperless System Routes
	// =============================================

	// Allergy Alerts
	alertRepo := allergyalert.NewRepository(db)
	alertService := allergyalert.NewService(alertRepo)
	alertHandler := allergyalert.NewHandler(alertService)

	alertGroup := api.Group("/patients/:patientId/alerts", middleware.Protected(cfg.JWTSecret))
	alertGroup.Get("/", alertHandler.List)
	alertGroup.Post("/", alertHandler.Create)
	alertGroup.Put("/:alertId", alertHandler.Update)
	alertGroup.Delete("/:alertId", alertHandler.Delete)

	// OPD Visits
	opdRepo := opdvisit.NewRepository(db)
	opdService := opdvisit.NewService(opdRepo)
	opdHandler := opdvisit.NewHandler(opdService)

	opdGroup := api.Group("/opd-visits", middleware.Protected(cfg.JWTSecret), middleware.DoctorScope(db))
	opdGroup.Get("/", opdHandler.List)
	opdGroup.Post("/", opdHandler.Create)
	opdGroup.Get("/:id", opdHandler.Get)
	opdGroup.Put("/:id", opdHandler.Update)
	opdGroup.Delete("/:id", opdHandler.Delete)
	opdGroup.Put("/:id/status", opdHandler.UpdateStatus)
	opdGroup.Post("/:id/complete", opdHandler.Complete)
	opdGroup.Get("/:id/services", opdHandler.ListServiceItems)
	opdGroup.Post("/:id/services", opdHandler.AddServiceItem)
	opdGroup.Delete("/:id/services/:itemId", opdHandler.DeleteServiceItem)

	// Patient Timeline
	timelineGroup := api.Group("/patients/:patientId/timeline", middleware.Protected(cfg.JWTSecret))
	timelineGroup.Get("/", opdHandler.Timeline)

	// Lab Results (nested under OPD visits)
	labRepo := labreport.NewRepository(db)
	labService := labreport.NewService(labRepo)
	labHandler := labreport.NewHandler(labService)

	labGroup := api.Group("/opd-visits/:id/labs", middleware.Protected(cfg.JWTSecret))
	labGroup.Get("/", labHandler.ListByVisit)
	labGroup.Post("/", labHandler.Create)
	labGroup.Put("/:labId", labHandler.Update)
	labGroup.Delete("/:labId", labHandler.Delete)

	// Face Charts (nested under OPD visits)
	fcRepo := facechart.NewRepository(db)
	fcService := facechart.NewService(fcRepo)
	fcHandler := facechart.NewHandler(fcService)

	fcGroup := api.Group("/opd-visits/:id/face-charts", middleware.Protected(cfg.JWTSecret))
	fcGroup.Get("/", fcHandler.ListByVisit)
	fcGroup.Post("/", fcHandler.Create)
	fcGroup.Put("/:chartId", fcHandler.Update)
	fcGroup.Delete("/:chartId", fcHandler.Delete)

	// Before/after treatment photos (nested under OPD visits)
	photoHandler := visitphoto.NewHandler(visitphoto.NewRepository(db))
	photoGroup := api.Group("/opd-visits/:id/photos", middleware.Protected(cfg.JWTSecret))
	photoGroup.Get("/", photoHandler.List)
	photoGroup.Post("/", photoHandler.Create)
	photoGroup.Delete("/:photoId", photoHandler.Delete)

	// Medical Certificates
	mcRepo := medcertificate.NewRepository(db)
	if err := mcRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] medcertificate table: %v", err)
	}
	mcService := medcertificate.NewService(mcRepo)
	mcHandler := medcertificate.NewHandler(mcService)

	mcGroup := api.Group("/medical-certificates", middleware.Protected(cfg.JWTSecret))
	mcGroup.Get("/", mcHandler.List)
	mcGroup.Post("/", mcHandler.Create)
	mcGroup.Get("/:id", mcHandler.Get)
	mcGroup.Delete("/:id", mcHandler.Delete)

	// Referrals
	refRepo := referral.NewRepository(db)
	if err := refRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] referrals table: %v", err)
	}
	refService := referral.NewService(refRepo)
	refHandler := referral.NewHandler(refService)

	refGroup := api.Group("/referrals", middleware.Protected(cfg.JWTSecret))
	refGroup.Get("/", refHandler.List)
	refGroup.Post("/", refHandler.Create)
	refGroup.Get("/:id", refHandler.Get)
	refGroup.Delete("/:id", refHandler.Delete)

	// Consent Forms
	cfRepo := consentform.NewRepository(db)
	if err := cfRepo.EnsureTable(); err != nil {
		log.Printf("[WARN] consent_forms table: %v", err)
	}
	cfService := consentform.NewService(cfRepo)
	cfHandler := consentform.NewHandler(cfService)

	cfGroup := api.Group("/consent-forms", middleware.Protected(cfg.JWTSecret))
	cfGroup.Get("/", cfHandler.List)
	cfGroup.Post("/", cfHandler.Create)
	cfGroup.Get("/:id", cfHandler.Get)
	cfGroup.Delete("/:id", cfHandler.Delete)

	return &ClinicResult{
		AppointmentService: appointmentService,
	}
}
