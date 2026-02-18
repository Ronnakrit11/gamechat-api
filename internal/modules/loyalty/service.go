package loyalty

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Tiers
func (s *Service) CreateTier(t *Tier) error                       { return s.repo.CreateTier(t) }
func (s *Service) GetTier(tenantID, id string) (*Tier, error)     { return s.repo.GetTier(tenantID, id) }
func (s *Service) UpdateTier(t *Tier) error                       { return s.repo.UpdateTier(t) }
func (s *Service) DeleteTier(tenantID, id string) error           { return s.repo.DeleteTier(tenantID, id) }
func (s *Service) ListTiers(tenantID string) ([]*Tier, error)     { return s.repo.ListTiers(tenantID) }

// Points
func (s *Service) EarnPoints(tenantID, customerID string, points int, refType, refID, description, createdBy string) (*PointTransaction, error) {
	return s.repo.EarnPoints(tenantID, customerID, points, refType, refID, description, createdBy)
}
func (s *Service) RedeemPoints(tenantID, customerID string, points int, description, createdBy string) (*PointTransaction, error) {
	return s.repo.RedeemPoints(tenantID, customerID, points, description, createdBy)
}
func (s *Service) AdjustPoints(tenantID, customerID string, points int, description, createdBy string) (*PointTransaction, error) {
	return s.repo.AdjustPoints(tenantID, customerID, points, description, createdBy)
}
func (s *Service) ListTransactions(tenantID, customerID, txType string) ([]*PointTransaction, error) {
	return s.repo.ListTransactions(tenantID, customerID, txType)
}
