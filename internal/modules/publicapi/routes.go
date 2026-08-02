package publicapi

import (
	"github.com/gofiber/fiber/v2"
	"github.com/ronnakrit/chat-api/internal/modules/integration"
	"github.com/ronnakrit/chat-api/internal/storage"
)

// SetupRoutes registers all /api/v1/* public API routes.
func SetupRoutes(app *fiber.App, db *storage.Postgres) {
	h := NewHandler(db)
	integrationRepo := integration.NewRepository(db)

	v1 := app.Group("/api/v1")

	// Audit logger for all v1 requests
	v1.Use(AuditLogger(db))

	// --- Patients ---
	patients := v1.Group("/patients", PublicAPIKeyAuth(integrationRepo, "patients:read"))
	patients.Get("/", h.ListPatients)
	patients.Get("/:id", h.GetPatient)
	patientsW := v1.Group("/patients", PublicAPIKeyAuth(integrationRepo, "patients:write"))
	patientsW.Post("/", h.CreatePatient)
	patientsW.Put("/:id", h.UpdatePatient)
	patientsW.Delete("/:id", h.DeletePatient)

	// --- Doctors ---
	doctors := v1.Group("/doctors", PublicAPIKeyAuth(integrationRepo, "doctors:read"))
	doctors.Get("/", h.ListDoctors)
	doctors.Get("/:id", h.GetDoctor)
	doctorsW := v1.Group("/doctors", PublicAPIKeyAuth(integrationRepo, "doctors:write"))
	doctorsW.Post("/", h.CreateDoctor)
	doctorsW.Put("/:id", h.UpdateDoctor)
	doctorsW.Delete("/:id", h.DeleteDoctor)

	// --- Appointments ---
	appts := v1.Group("/appointments", PublicAPIKeyAuth(integrationRepo, "appointments:read"))
	appts.Get("/", h.ListAppointments)
	appts.Get("/:id", h.GetAppointment)
	apptsW := v1.Group("/appointments", PublicAPIKeyAuth(integrationRepo, "appointments:write"))
	apptsW.Post("/", h.CreateAppointment)
	apptsW.Put("/:id", h.UpdateAppointment)
	apptsW.Delete("/:id", h.DeleteAppointment)

	// --- OPD Visits ---
	opd := v1.Group("/opd-visits", PublicAPIKeyAuth(integrationRepo, "opd:read"))
	opd.Get("/", h.ListOPDVisits)
	opd.Get("/:id", h.GetOPDVisit)
	opd.Get("/:id/labs", h.ListLabResults)
	opdW := v1.Group("/opd-visits", PublicAPIKeyAuth(integrationRepo, "opd:write"))
	opdW.Post("/", h.CreateOPDVisit)
	opdW.Put("/:id", h.UpdateOPDVisit)
	opdW.Delete("/:id", h.DeleteOPDVisit)
	opdW.Post("/:id/labs", h.CreateLabResult)

	// --- Treatments ---
	tx := v1.Group("/treatments", PublicAPIKeyAuth(integrationRepo, "treatments:read"))
	tx.Get("/", h.ListTreatments)
	tx.Get("/:id", h.GetTreatment)
	txW := v1.Group("/treatments", PublicAPIKeyAuth(integrationRepo, "treatments:write"))
	txW.Post("/", h.CreateTreatment)
	txW.Put("/:id", h.UpdateTreatment)
	txW.Delete("/:id", h.DeleteTreatment)

	// --- Medications ---
	meds := v1.Group("/medications", PublicAPIKeyAuth(integrationRepo, "medications:read"))
	meds.Get("/", h.ListMedications)
	meds.Get("/:id", h.GetMedication)
	medsW := v1.Group("/medications", PublicAPIKeyAuth(integrationRepo, "medications:write"))
	medsW.Post("/", h.CreateMedication)
	medsW.Put("/:id", h.UpdateMedication)
	medsW.Delete("/:id", h.DeleteMedication)

	// --- Clinics ---
	clinics := v1.Group("/clinics", PublicAPIKeyAuth(integrationRepo, "clinics:read"))
	clinics.Get("/", h.ListClinics)
	clinics.Get("/:id", h.GetClinic)
	clinicsW := v1.Group("/clinics", PublicAPIKeyAuth(integrationRepo, "clinics:write"))
	clinicsW.Post("/", h.CreateClinic)
	clinicsW.Put("/:id", h.UpdateClinic)
	clinicsW.Delete("/:id", h.DeleteClinic)

	// --- Clinic Services ---
	svc := v1.Group("/clinic-services", PublicAPIKeyAuth(integrationRepo, "clinic-services:read"))
	svc.Get("/", h.ListClinicServices)
	svc.Get("/:id", h.GetClinicService)
	svcW := v1.Group("/clinic-services", PublicAPIKeyAuth(integrationRepo, "clinic-services:write"))
	svcW.Post("/", h.CreateClinicService)
	svcW.Put("/:id", h.UpdateClinicService)
	svcW.Delete("/:id", h.DeleteClinicService)

	// --- Examination Rooms ---
	rooms := v1.Group("/examination-rooms", PublicAPIKeyAuth(integrationRepo, "examination-rooms:read"))
	rooms.Get("/", h.ListExaminationRooms)
	roomsW := v1.Group("/examination-rooms", PublicAPIKeyAuth(integrationRepo, "examination-rooms:write"))
	roomsW.Post("/", h.CreateExaminationRoom)
	roomsW.Put("/:id", h.UpdateExaminationRoom)
	roomsW.Delete("/:id", h.DeleteExaminationRoom)

	// --- Finance ---
	fin := v1.Group("/finance", PublicAPIKeyAuth(integrationRepo, "finance:read"))
	fin.Get("/", h.ListFinanceTransactions)
	fin.Get("/:id", h.GetFinanceTransaction)
	finW := v1.Group("/finance", PublicAPIKeyAuth(integrationRepo, "finance:write"))
	finW.Post("/", h.CreateFinanceTransaction)
	finW.Put("/:id", h.UpdateFinanceTransaction)
	finW.Delete("/:id", h.DeleteFinanceTransaction)

	// --- Finance Categories ---
	finCat := v1.Group("/finance-categories", PublicAPIKeyAuth(integrationRepo, "finance:read"))
	finCat.Get("/", h.ListFinanceCategories)

	// --- Payments ---
	pay := v1.Group("/payments", PublicAPIKeyAuth(integrationRepo, "payments:read"))
	pay.Get("/", h.ListPayments)
	pay.Get("/:id", h.GetPayment)
	payW := v1.Group("/payments", PublicAPIKeyAuth(integrationRepo, "payments:write"))
	payW.Post("/", h.CreatePayment)

	// --- Bank Accounts ---
	bank := v1.Group("/bank-accounts", PublicAPIKeyAuth(integrationRepo, "finance:read"))
	bank.Get("/", h.ListBankAccounts)

	// --- Inventory ---
	inv := v1.Group("/inventory", PublicAPIKeyAuth(integrationRepo, "inventory:read"))
	inv.Get("/", h.ListInventoryItems)
	inv.Get("/:id", h.GetInventoryItem)
	invW := v1.Group("/inventory", PublicAPIKeyAuth(integrationRepo, "inventory:write"))
	invW.Post("/", h.CreateInventoryItem)
	invW.Put("/:id", h.UpdateInventoryItem)
	invW.Delete("/:id", h.DeleteInventoryItem)

	// --- Stock Movements ---
	sm := v1.Group("/stock-movements", PublicAPIKeyAuth(integrationRepo, "stock:read"))
	sm.Get("/", h.ListStockMovements)
	smW := v1.Group("/stock-movements", PublicAPIKeyAuth(integrationRepo, "stock:write"))
	smW.Post("/", h.CreateStockMovement)

	// --- CRM Customers ---
	crm := v1.Group("/crm-customers", PublicAPIKeyAuth(integrationRepo, "crm:read"))
	crm.Get("/", h.ListCRMCustomers)
	crm.Get("/:id", h.GetCRMCustomer)
	crmW := v1.Group("/crm-customers", PublicAPIKeyAuth(integrationRepo, "crm:write"))
	crmW.Post("/", h.CreateCRMCustomer)
	crmW.Put("/:id", h.UpdateCRMCustomer)
	crmW.Delete("/:id", h.DeleteCRMCustomer)

	// --- CRM Segments ---
	seg := v1.Group("/crm-segments", PublicAPIKeyAuth(integrationRepo, "crm:read"))
	seg.Get("/", h.ListCRMSegments)

	// --- CRM Activities ---
	act := v1.Group("/crm-activities", PublicAPIKeyAuth(integrationRepo, "crm:read"))
	act.Get("/", h.ListCRMActivities)
	actW := v1.Group("/crm-activities", PublicAPIKeyAuth(integrationRepo, "crm:write"))
	actW.Post("/", h.CreateCRMActivity)

	// --- Loyalty Tiers ---
	tiers := v1.Group("/crm-tiers", PublicAPIKeyAuth(integrationRepo, "loyalty:read"))
	tiers.Get("/", h.ListLoyaltyTiers)

	// --- Loyalty Transactions ---
	loy := v1.Group("/crm-loyalty", PublicAPIKeyAuth(integrationRepo, "loyalty:read"))
	loy.Get("/", h.ListLoyaltyTransactions)

	// --- Course Bundles ---
	cb := v1.Group("/course-bundles", PublicAPIKeyAuth(integrationRepo, "courses:read"))
	cb.Get("/", h.ListCourseBundles)
	cb.Get("/:id", h.GetCourseBundle)

	// --- Course Purchases ---
	cp := v1.Group("/course-purchases", PublicAPIKeyAuth(integrationRepo, "courses:read"))
	cp.Get("/", h.ListCoursePurchases)
	cp.Get("/:id", h.GetCoursePurchase)

	// --- Course Usage Logs ---
	cu := v1.Group("/course-usage-logs", PublicAPIKeyAuth(integrationRepo, "courses:read"))
	cu.Get("/", h.ListCourseUsageLogs)

	// --- Doctor Fees ---
	df := v1.Group("/doctor-fees", PublicAPIKeyAuth(integrationRepo, "courses:read"))
	df.Get("/summary", h.GetDoctorFeeSummary)

	// --- Cars ---
	cars := v1.Group("/cars", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	cars.Get("/", h.ListCars)
	cars.Get("/:id", h.GetCar)
	carsW := v1.Group("/cars", PublicAPIKeyAuth(integrationRepo, "cars:write"))
	carsW.Post("/", h.CreateCar)
	carsW.Put("/:id", h.UpdateCar)
	carsW.Delete("/:id", h.DeleteCar)

	// --- Car Parts ---
	parts := v1.Group("/car-parts", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	parts.Get("/", h.ListCarParts)

	// --- Car Bookings ---
	bk := v1.Group("/car-bookings", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	bk.Get("/", h.ListCarBookings)

	// --- Service Jobs ---
	sj := v1.Group("/service-jobs", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	sj.Get("/", h.ListServiceJobs)
	sj.Get("/:id", h.GetServiceJob)

	// --- Showrooms ---
	sr := v1.Group("/showrooms", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	sr.Get("/", h.ListShowrooms)

	// --- Car Customers ---
	cc := v1.Group("/car-customers", PublicAPIKeyAuth(integrationRepo, "cars:read"))
	cc.Get("/", h.ListCarCustomers)
}
