package document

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

func (s *Service) generateDocumentNumber(tenantID string, docType DocumentType) (string, error) {
	now := time.Now()
	dateStr := now.Format("20060102")

	var prefix string
	switch docType {
	case DocumentTypeQuotation:
		prefix = "QT"
	case DocumentTypeInvoice:
		prefix = "INV"
	case DocumentTypeReceipt:
		prefix = "RC"
	default:
		prefix = "DOC"
	}

	datePrefix := fmt.Sprintf("%s-%s-", prefix, dateStr)
	count, err := s.repo.CountByTypeAndDate(tenantID, docType, datePrefix)
	if err != nil {
		count = 0
	}

	return fmt.Sprintf("%s%s-%03d", prefix, dateStr, count+1), nil
}

func (s *Service) Create(doc *Document) error {
	docNumber, err := s.generateDocumentNumber(doc.TenantID, doc.DocumentType)
	if err != nil {
		return err
	}
	doc.DocumentNumber = docNumber

	if doc.Status == "" {
		doc.Status = "draft"
	}

	return s.repo.Create(doc)
}

func (s *Service) GetByID(id string) (*Document, error) {
	return s.repo.GetByID(id)
}

func (s *Service) List(tenantID string) ([]*Document, error) {
	return s.repo.List(tenantID)
}

func (s *Service) UpdateStatus(id string, status string) error {
	return s.repo.UpdateStatus(id, status)
}

func (s *Service) Delete(id string) error {
	return s.repo.Delete(id)
}
