package spabilling

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(b *SpaBilling) error {
	// Calculate totals
	b.VatAmount = b.Subtotal * b.VatRate / 100
	b.Total = b.Subtotal - b.DiscountAmount + b.VatAmount
	if b.Status == "" {
		b.Status = "unpaid"
	}
	if b.PaymentMethod == "" {
		b.PaymentMethod = "cash"
	}
	return s.repo.Create(b)
}

func (s *Service) AddItem(item *BillingItem) error {
	item.Total = item.Quantity * item.UnitPrice
	return s.repo.AddItem(item)
}

func (s *Service) GetByID(tid, id string) (*SpaBilling, error) { return s.repo.GetByID(tid, id) }
func (s *Service) List(tid string) ([]*SpaBilling, error)       { return s.repo.List(tid) }

func (s *Service) Pay(tenantID, id, paymentMethod string) error {
	return s.repo.UpdateStatus(tenantID, id, "paid", paymentMethod)
}
