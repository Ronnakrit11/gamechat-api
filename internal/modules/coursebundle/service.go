package coursebundle

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Bundles
func (s *Service) CreateBundle(b *CourseBundle) error                    { return s.repo.CreateBundle(b) }
func (s *Service) GetBundle(tenantID, id string) (*CourseBundle, error)  { return s.repo.GetBundle(tenantID, id) }
func (s *Service) ListBundles(tenantID string) ([]*CourseBundle, error)  { return s.repo.ListBundles(tenantID) }
func (s *Service) UpdateBundle(b *CourseBundle) error                    { return s.repo.UpdateBundle(b) }
func (s *Service) DeleteBundle(tenantID, id string) error               { return s.repo.DeleteBundle(tenantID, id) }

// Purchases
func (s *Service) CreatePurchase(p *CoursePurchase) error { return s.repo.CreatePurchase(p) }
func (s *Service) GetPurchase(tenantID, id string) (*CoursePurchase, error) {
	return s.repo.GetPurchase(tenantID, id)
}
func (s *Service) ListPurchases(tenantID, patientID, status string) ([]*CoursePurchase, error) {
	return s.repo.ListPurchases(tenantID, patientID, status)
}

// Use Course
func (s *Service) UseCourse(tenantID, purchaseID, bundleItemID, doctorID, notes, createdBy string) (*CourseUsageLog, error) {
	return s.repo.UseCourse(tenantID, purchaseID, bundleItemID, doctorID, notes, createdBy)
}

// Usage Logs
func (s *Service) ListUsageLogs(tenantID, purchaseID, doctorID string) ([]*CourseUsageLog, error) {
	return s.repo.ListUsageLogs(tenantID, purchaseID, doctorID)
}

// Doctor Fee Summary
func (s *Service) GetDoctorFeeSummary(tenantID, doctorID, dateFrom, dateTo string) ([]*DoctorFeeSummary, error) {
	return s.repo.GetDoctorFeeSummary(tenantID, doctorID, dateFrom, dateTo)
}

func (s *Service) PayDoctorFees(tenantID, doctorID, dateFrom, dateTo, paidBy string) (float64, error) {
	return s.repo.PayDoctorFees(tenantID, doctorID, dateFrom, dateTo, paidBy)
}

func (s *Service) ListDoctorFeeDetails(tenantID, doctorID, dateFrom, dateTo string) ([]*DoctorFeeDetail, error) {
	return s.repo.ListDoctorFeeDetails(tenantID, doctorID, dateFrom, dateTo)
}

func (s *Service) SetBundleActive(tenantID, id string, active bool) error {
	return s.repo.SetBundleActive(tenantID, id, active)
}
