package medcertificate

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
	prefix := fmt.Sprintf("MC-%s-", dateStr)
	count, err := s.repo.CountByDate(tenantID, prefix)
	if err != nil {
		count = 0
	}
	return fmt.Sprintf("MC-%s-%03d", dateStr, count+1), nil
}

func (s *Service) Create(mc *MedicalCertificate) error {
	num, err := s.generateNumber(mc.TenantID)
	if err != nil {
		return err
	}
	mc.CertificateNumber = num
	if mc.Status == "" {
		mc.Status = "draft"
	}
	return s.repo.Create(mc)
}

func (s *Service) GetByID(id string) (*MedicalCertificate, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*MedicalCertificate, error) {
	return s.repo.List(tenantID)
}

func (s *Service) ListByPatient(tenantID, patientID string) ([]*MedicalCertificate, error) {
	return s.repo.ListByPatient(tenantID, patientID)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
