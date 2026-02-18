package spabooking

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

func (s *Service) CreateWithQueueNumber(b *SpaBooking) error {
	// Check therapist availability
	if b.TherapistID != "" {
		avail, err := s.repo.CheckTherapistAvailability(b.TherapistID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability
	if b.RoomID != "" {
		avail, err := s.repo.CheckRoomAvailability(b.RoomID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	return s.repo.CreateWithQueueNumber(b)
}

func (s *Service) Create(b *SpaBooking) error {
	// Check therapist availability
	if b.TherapistID != "" {
		avail, err := s.repo.CheckTherapistAvailability(b.TherapistID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability
	if b.RoomID != "" {
		avail, err := s.repo.CheckRoomAvailability(b.RoomID, b.StartTime, b.EndTime, "")
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	return s.repo.Create(b)
}

func (s *Service) GetByID(tenantID, id string) (*SpaBooking, error) {
	return s.repo.GetByID(tenantID, id)
}

func (s *Service) ListByDate(tenantID, date string) ([]*SpaBooking, error) {
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	return s.repo.ListByDate(tenantID, date)
}

func (s *Service) ListByConversation(tenantID, conversationID string) ([]*SpaBooking, error) {
	return s.repo.ListByConversation(tenantID, conversationID)
}

func (s *Service) UpdateStatus(tenantID, id, status string) error {
	return s.repo.UpdateStatus(tenantID, id, status)
}

func (s *Service) Update(b *SpaBooking) error {
	// Check therapist availability (exclude current booking)
	if b.TherapistID != "" {
		avail, err := s.repo.CheckTherapistAvailability(b.TherapistID, b.StartTime, b.EndTime, b.ID)
		if err != nil {
			return fmt.Errorf("failed to check therapist availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("therapist is not available at this time")
		}
	}

	// Check room availability (exclude current booking)
	if b.RoomID != "" {
		avail, err := s.repo.CheckRoomAvailability(b.RoomID, b.StartTime, b.EndTime, b.ID)
		if err != nil {
			return fmt.Errorf("failed to check room availability: %w", err)
		}
		if !avail {
			return fmt.Errorf("room is not available at this time")
		}
	}

	return s.repo.Update(b)
}

func (s *Service) Delete(tenantID, id string) error {
	return s.repo.Delete(tenantID, id)
}

func (s *Service) GetNextQueueNumber(tenantID, date string) (int, error) {
	return s.repo.GetNextQueueNumber(tenantID, date)
}

func (s *Service) GetTodayStats(tenantID string) (int, int, int, error) {
	return s.repo.GetTodayStats(tenantID)
}

func (s *Service) GetDashboardStats(tenantID string) (*DashboardStats, error) {
	return s.repo.GetDashboardStats(tenantID)
}

func (s *Service) GetPopularServices(tenantID string) ([]PopularService, error) {
	return s.repo.GetPopularServices(tenantID)
}

func (s *Service) GetTopTherapists(tenantID string) ([]TopTherapist, error) {
	return s.repo.GetTopTherapists(tenantID)
}
