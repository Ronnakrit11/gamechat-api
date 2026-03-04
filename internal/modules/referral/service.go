package referral

import (
	"fmt"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) generateNumber(tenantID string) (string, error) {
	now := time.Now()
	dateStr := now.Format("20060102")
	prefix := fmt.Sprintf("RF-%s-", dateStr)
	count, err := s.repo.CountByDate(tenantID, prefix)
	if err != nil {
		count = 0
	}
	return fmt.Sprintf("RF-%s-%03d", dateStr, count+1), nil
}

func (s *Service) Create(ref *Referral) error {
	num, err := s.generateNumber(ref.TenantID)
	if err != nil {
		return err
	}
	ref.ReferralNumber = num
	if ref.Status == "" {
		ref.Status = "draft"
	}
	return s.repo.Create(ref)
}

func (s *Service) GetByID(id string) (*Referral, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*Referral, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*Referral, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
