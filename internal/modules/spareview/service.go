package spareview

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(r *SpaReview) error                          { return s.repo.Create(r) }
func (s *Service) List(tid string) ([]*SpaReview, error)              { return s.repo.List(tid) }
func (s *Service) GetAverageRating(tid string) (float64, int, error)  { return s.repo.GetAverageRating(tid) }
func (s *Service) GetTherapistRating(tid string) (float64, int, error) { return s.repo.GetTherapistRating(tid) }
