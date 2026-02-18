package customer

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Segments
func (s *Service) CreateSegment(seg *Segment) error              { return s.repo.CreateSegment(seg) }
func (s *Service) GetSegment(tenantID, id string) (*Segment, error) { return s.repo.GetSegment(tenantID, id) }
func (s *Service) UpdateSegment(seg *Segment) error              { return s.repo.UpdateSegment(seg) }
func (s *Service) DeleteSegment(tenantID, id string) error       { return s.repo.DeleteSegment(tenantID, id) }
func (s *Service) ListSegments(tenantID string) ([]*Segment, error) { return s.repo.ListSegments(tenantID) }

// Customers
func (s *Service) Create(c *Customer) error {
	if c.Tags == nil {
		c.Tags = []string{}
	}
	return s.repo.Create(c)
}
func (s *Service) Get(tenantID, id string) (*Customer, error)    { return s.repo.Get(tenantID, id) }
func (s *Service) Update(c *Customer) error                      { return s.repo.Update(c) }
func (s *Service) Delete(tenantID, id string) error              { return s.repo.Delete(tenantID, id) }
func (s *Service) List(tenantID, segmentID, tier, search string) ([]*Customer, error) {
	return s.repo.List(tenantID, segmentID, tier, search)
}

// Activities
func (s *Service) CreateActivity(a *Activity) error { return s.repo.CreateActivity(a) }
func (s *Service) ListActivities(tenantID, customerID, actType string) ([]*Activity, error) {
	return s.repo.ListActivities(tenantID, customerID, actType)
}

// Dashboard
func (s *Service) GetDashboard(tenantID string) (*DashboardStats, error) {
	return s.repo.GetDashboard(tenantID)
}

// Tags
func (s *Service) AddTag(tenantID, customerID, tag string) error    { return s.repo.AddTag(tenantID, customerID, tag) }
func (s *Service) RemoveTag(tenantID, customerID, tag string) error { return s.repo.RemoveTag(tenantID, customerID, tag) }
