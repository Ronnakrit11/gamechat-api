package ttm

import "fmt"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ==================== Records ====================

func (s *Service) CreateRecord(rec *TTMRecord) error {
	if err := s.repo.CreateRecord(rec); err != nil {
		return fmt.Errorf("create ttm record: %w", err)
	}
	return nil
}

func (s *Service) GetRecord(tenantID, id string) (*TTMRecord, error) {
	rec, err := s.repo.GetRecord(tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get ttm record %s: %w", id, err)
	}
	return rec, nil
}

func (s *Service) ListRecords(tenantID, date, patientID string) ([]*TTMRecord, error) {
	list, err := s.repo.ListRecords(tenantID, date, patientID)
	if err != nil {
		return nil, fmt.Errorf("list ttm records: %w", err)
	}
	return list, nil
}

func (s *Service) UpdateRecord(rec *TTMRecord) error {
	if err := s.repo.UpdateRecord(rec); err != nil {
		return fmt.Errorf("update ttm record %s: %w", rec.ID, err)
	}
	return nil
}

func (s *Service) DeleteRecord(tenantID, id string) error {
	if err := s.repo.DeleteRecord(tenantID, id); err != nil {
		return fmt.Errorf("delete ttm record %s: %w", id, err)
	}
	return nil
}

func (s *Service) AddRecordImage(img *TTMRecordImage) error {
	if err := s.repo.AddRecordImage(img); err != nil {
		return fmt.Errorf("add record image: %w", err)
	}
	return nil
}

func (s *Service) ListRecordImages(recordID string) ([]TTMRecordImage, error) {
	imgs, err := s.repo.ListRecordImages(recordID)
	if err != nil {
		return nil, fmt.Errorf("list record images: %w", err)
	}
	return imgs, nil
}

func (s *Service) DeleteRecordImage(id string) error {
	if err := s.repo.DeleteRecordImage(id); err != nil {
		return fmt.Errorf("delete record image %s: %w", id, err)
	}
	return nil
}

// ==================== Treatment Types ====================

func (s *Service) CreateTreatmentType(tt *TTMTreatmentType) error {
	return s.repo.CreateTreatmentType(tt)
}
func (s *Service) ListTreatmentTypes(tenantID string) ([]*TTMTreatmentType, error) {
	return s.repo.ListTreatmentTypes(tenantID)
}
func (s *Service) UpdateTreatmentType(tt *TTMTreatmentType) error {
	return s.repo.UpdateTreatmentType(tt)
}
func (s *Service) DeleteTreatmentType(tenantID, id string) error {
	return s.repo.DeleteTreatmentType(tenantID, id)
}

// ==================== Treatments ====================

func (s *Service) CreateTreatment(t *TTMTreatment) error {
	return s.repo.CreateTreatment(t)
}
func (s *Service) GetTreatment(tenantID, id string) (*TTMTreatment, error) {
	return s.repo.GetTreatment(tenantID, id)
}
func (s *Service) ListTreatments(tenantID, patientID, recordID string) ([]*TTMTreatment, error) {
	return s.repo.ListTreatments(tenantID, patientID, recordID)
}
func (s *Service) UpdateTreatment(t *TTMTreatment) error {
	return s.repo.UpdateTreatment(t)
}
func (s *Service) DeleteTreatment(tenantID, id string) error {
	return s.repo.DeleteTreatment(tenantID, id)
}

// ==================== Herbs ====================

func (s *Service) CreateHerb(h *TTMHerb) error { return s.repo.CreateHerb(h) }
func (s *Service) ListHerbs(tenantID string) ([]*TTMHerb, error) {
	return s.repo.ListHerbs(tenantID)
}
func (s *Service) UpdateHerb(h *TTMHerb) error { return s.repo.UpdateHerb(h) }
func (s *Service) DeleteHerb(tenantID, id string) error {
	return s.repo.DeleteHerb(tenantID, id)
}
func (s *Service) ListLowStockHerbs(tenantID string) ([]*TTMHerb, error) {
	return s.repo.ListLowStockHerbs(tenantID)
}
func (s *Service) ListExpiringHerbs(tenantID string, withinDays int) ([]*TTMHerb, error) {
	if withinDays <= 0 {
		withinDays = 30
	}
	return s.repo.ListExpiringHerbs(tenantID, withinDays)
}
func (s *Service) AdjustHerbStock(tenantID, id string, delta int) error {
	return s.repo.AdjustHerbStock(tenantID, id, delta)
}

// ==================== Formulas ====================

func (s *Service) CreateFormula(f *TTMFormula) error { return s.repo.CreateFormula(f) }
func (s *Service) GetFormula(tenantID, id string) (*TTMFormula, error) {
	return s.repo.GetFormula(tenantID, id)
}
func (s *Service) ListFormulas(tenantID, formulaType string) ([]*TTMFormula, error) {
	return s.repo.ListFormulas(tenantID, formulaType)
}
func (s *Service) UpdateFormula(f *TTMFormula) error { return s.repo.UpdateFormula(f) }
func (s *Service) DeleteFormula(tenantID, id string) error {
	return s.repo.DeleteFormula(tenantID, id)
}

// ==================== Prescriptions ====================

func (s *Service) CreatePrescription(p *TTMPrescription) error {
	return s.repo.CreatePrescription(p)
}
func (s *Service) GetPrescription(tenantID, id string) (*TTMPrescription, error) {
	return s.repo.GetPrescription(tenantID, id)
}
func (s *Service) ListPrescriptions(tenantID, patientID string) ([]*TTMPrescription, error) {
	return s.repo.ListPrescriptions(tenantID, patientID)
}
func (s *Service) UpdatePrescriptionStatus(tenantID, id, status string) error {
	return s.repo.UpdatePrescriptionStatus(tenantID, id, status)
}

// ==================== Packages ====================

func (s *Service) CreatePackage(p *TTMPackage) error { return s.repo.CreatePackage(p) }
func (s *Service) GetPackage(tenantID, id string) (*TTMPackage, error) {
	return s.repo.GetPackage(tenantID, id)
}
func (s *Service) ListPackages(tenantID string) ([]*TTMPackage, error) {
	return s.repo.ListPackages(tenantID)
}
func (s *Service) UpdatePackage(p *TTMPackage) error { return s.repo.UpdatePackage(p) }
func (s *Service) DeletePackage(tenantID, id string) error {
	return s.repo.DeletePackage(tenantID, id)
}

// ---- Purchases ----

func (s *Service) CreatePurchase(p *TTMPackagePurchase) error {
	return s.repo.CreatePurchase(p)
}
func (s *Service) GetPurchase(tenantID, id string) (*TTMPackagePurchase, error) {
	return s.repo.GetPurchase(tenantID, id)
}
func (s *Service) ListPurchases(tenantID, patientID, status string) ([]*TTMPackagePurchase, error) {
	return s.repo.ListPurchases(tenantID, patientID, status)
}
func (s *Service) UsePackageSession(tenantID, purchaseID, packageItemID, therapistID, notes, createdBy string) (*TTMPackageUsageLog, error) {
	return s.repo.UsePackageSession(tenantID, purchaseID, packageItemID, therapistID, notes, createdBy)
}
func (s *Service) ListUsageLogs(tenantID, purchaseID string) ([]*TTMPackageUsageLog, error) {
	return s.repo.ListUsageLogs(tenantID, purchaseID)
}

// ==================== Appointments ====================

func (s *Service) CreateAppointment(a *TTMAppointment) error {
	return s.repo.CreateAppointment(a)
}
func (s *Service) GetAppointment(tenantID, id string) (*TTMAppointment, error) {
	return s.repo.GetAppointment(tenantID, id)
}
func (s *Service) ListAppointments(tenantID, date, appointmentType string) ([]*TTMAppointment, error) {
	return s.repo.ListAppointments(tenantID, date, appointmentType)
}
func (s *Service) UpdateAppointment(a *TTMAppointment) error {
	return s.repo.UpdateAppointment(a)
}
func (s *Service) UpdateAppointmentStatus(tenantID, id, status string) error {
	return s.repo.UpdateAppointmentStatus(tenantID, id, status)
}
func (s *Service) DeleteAppointment(tenantID, id string) error {
	return s.repo.DeleteAppointment(tenantID, id)
}

// ==================== Assessments ====================

func (s *Service) CreateAssessment(a *TTMAssessment) error {
	return s.repo.CreateAssessment(a)
}
func (s *Service) GetAssessment(tenantID, id string) (*TTMAssessment, error) {
	return s.repo.GetAssessment(tenantID, id)
}
func (s *Service) ListAssessments(tenantID, patientID, recordID, phase string) ([]*TTMAssessment, error) {
	return s.repo.ListAssessments(tenantID, patientID, recordID, phase)
}
func (s *Service) UpdateAssessment(a *TTMAssessment) error {
	return s.repo.UpdateAssessment(a)
}
func (s *Service) DeleteAssessment(tenantID, id string) error {
	return s.repo.DeleteAssessment(tenantID, id)
}
func (s *Service) CompareAssessments(tenantID, patientID, recordID string) (*AssessmentCompare, error) {
	return s.repo.CompareAssessments(tenantID, patientID, recordID)
}
