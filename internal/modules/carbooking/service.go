package carbooking

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Bookings
func (s *Service) CreateBooking(b *CarBooking) error                             { return s.repo.CreateBooking(b) }
func (s *Service) ListBookings(tenantID, status string) ([]*CarBooking, error)   { return s.repo.ListBookings(tenantID, status) }
func (s *Service) GetBooking(tenantID, id string) (*CarBooking, error)           { return s.repo.GetBooking(tenantID, id) }
func (s *Service) UpdateBookingStatus(tenantID, id, status string) error         { return s.repo.UpdateBookingStatus(tenantID, id, status) }

// Service Jobs
func (s *Service) CreateJob(j *ServiceJob) error                                           { return s.repo.CreateJob(j) }
func (s *Service) ListJobs(tenantID, status, jobType string) ([]*ServiceJob, error)        { return s.repo.ListJobs(tenantID, status, jobType) }
func (s *Service) GetJob(tenantID, id string) (*ServiceJob, error)                         { return s.repo.GetJob(tenantID, id) }
func (s *Service) UpdateJobStatus(tenantID, id, status, note, createdBy string) error      { return s.repo.UpdateJobStatus(tenantID, id, status, note, createdBy) }
func (s *Service) AddJobItem(tenantID string, item *ServiceJobItem) error                  { return s.repo.AddJobItem(tenantID, item) }
func (s *Service) DeleteJobItem(tenantID, jobID, itemID string) error                      { return s.repo.DeleteJobItem(tenantID, jobID, itemID) }

// Dashboard
func (s *Service) GetDashboard(tenantID string) (*CarDashboard, error) { return s.repo.GetDashboard(tenantID) }
