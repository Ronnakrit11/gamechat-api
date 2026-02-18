package spamembership

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateMembership(m *Membership) error { return s.repo.CreateMembership(m) }
func (s *Service) ListMemberships(tid string) ([]*Membership, error) {
	return s.repo.ListMemberships(tid)
}
func (s *Service) GetMembership(tid, id string) (*Membership, error) {
	return s.repo.GetMembership(tid, id)
}
func (s *Service) UpdateMembership(m *Membership) error  { return s.repo.UpdateMembership(m) }
func (s *Service) DeleteMembership(tid, id string) error { return s.repo.DeleteMembership(tid, id) }

func (s *Service) CreatePackage(p *MemberPackage) error {
	if p.Status == "" {
		p.Status = "active"
	}
	return s.repo.CreatePackage(p)
}

func (s *Service) ListPackages(tid string) ([]*MemberPackage, error) { return s.repo.ListPackages(tid) }
func (s *Service) ListPackagesByConversation(tid, convID string) ([]*MemberPackage, error) {
	return s.repo.ListPackagesByConversation(tid, convID)
}
func (s *Service) GetPackage(tid, id string) (*MemberPackage, error) {
	return s.repo.GetPackage(tid, id)
}
func (s *Service) UsePackage(tid, pkgID string, credits float64, sessions int, bookingID, note string) error {
	return s.repo.UsePackage(tid, pkgID, credits, sessions, bookingID, note)
}
func (s *Service) ListUsage(pkgID string) ([]*PackageUsage, error) { return s.repo.ListUsage(pkgID) }
