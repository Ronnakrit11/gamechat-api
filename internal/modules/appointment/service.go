package appointment

type Service struct {
	repo      *Repository
	notifySvc *NotificationService
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func NewServiceWithNotify(repo *Repository, notifySvc *NotificationService) *Service {
	return &Service{repo: repo, notifySvc: notifySvc}
}

func (s *Service) SetNotificationService(ns *NotificationService) {
	s.notifySvc = ns
}

func (s *Service) Create(a *Appointment) error {
	if err := s.repo.Create(a); err != nil {
		return err
	}
	if s.notifySvc != nil {
		go s.notifySvc.CreateCalendarEvent(a.TenantID, a)
		go s.notifySvc.SendLineFlexConfirmation(a.TenantID, a)
	}
	return nil
}

// CreateConfirmed saves an appointment the customer has already confirmed (e.g. paid the deposit
// in chat), so it is added to the calendar but no confirm/reject message is sent back to them.
func (s *Service) CreateConfirmed(a *Appointment) error {
	if err := s.repo.Create(a); err != nil {
		return err
	}
	if s.notifySvc != nil {
		go s.notifySvc.CreateCalendarEvent(a.TenantID, a)
	}
	return nil
}

func (s *Service) GetByID(tenantID, id string) (*Appointment, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) ListByDate(tenantID, date string) ([]*Appointment, error) {
	return s.repo.ListByDate(tenantID, date)
}

func (s *Service) ListByDateAndClinic(tenantID, date, clinicID string) ([]*Appointment, error) {
	return s.repo.ListByDateAndClinic(tenantID, date, clinicID)
}

func (s *Service) ListByDateRange(tenantID, startDate, endDate string) ([]*Appointment, error) {
	return s.repo.ListByDateRange(tenantID, startDate, endDate)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*Appointment, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) UpdateStatus(tenantID, id, status string) error {
	return s.repo.UpdateStatus(tenantID, id, status)
}

func (s *Service) Update(a *Appointment) error {
	return s.repo.Update(a)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) GetNextQueueNumber(tenantID, date string) (int, error) {
	return s.repo.GetNextQueueNumber(tenantID, date)
}

func (s *Service) GetTodayStats(tenantID, clinicID string) (total int, completed int, waiting int, err error) {
	return s.repo.GetTodayStats(tenantID, clinicID)
}
