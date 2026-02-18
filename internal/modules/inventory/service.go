package inventory

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Categories
func (s *Service) CreateCategory(cat *Category) error    { cat.IsActive = true; return s.repo.CreateCategory(cat) }
func (s *Service) GetCategory(tenantID, id string) (*Category, error) { return s.repo.GetCategory(tenantID, id) }
func (s *Service) UpdateCategory(cat *Category) error    { return s.repo.UpdateCategory(cat) }
func (s *Service) DeleteCategory(tenantID, id string) error { return s.repo.DeleteCategory(tenantID, id) }
func (s *Service) ListCategories(tenantID string) ([]*Category, error) { return s.repo.ListCategories(tenantID) }

// Items
func (s *Service) CreateItem(item *Item) error {
	if item.Unit == "" {
		item.Unit = "ชิ้น"
	}
	item.IsActive = true
	return s.repo.CreateItem(item)
}
func (s *Service) GetItem(tenantID, id string) (*Item, error)    { return s.repo.GetItem(tenantID, id) }
func (s *Service) UpdateItem(item *Item) error                   { return s.repo.UpdateItem(item) }
func (s *Service) DeleteItem(tenantID, id string) error          { return s.repo.DeleteItem(tenantID, id) }
func (s *Service) ListItems(tenantID, categoryID, search string, lowStockOnly bool) ([]*Item, error) {
	return s.repo.ListItems(tenantID, categoryID, search, lowStockOnly)
}
func (s *Service) GetDashboard(tenantID string) (*DashboardStats, error) {
	return s.repo.GetDashboard(tenantID)
}
