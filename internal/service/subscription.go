package service

import (
	"effective_mobile_test/internal/models"
	"effective_mobile_test/internal/repository/postgres"
	"github.com/google/uuid"
	"time"
)

type SubscriptionService struct {
	repo *postgres.SubscriptionRepo
}

func NewSubscriptionService(r *postgres.SubscriptionRepo) *SubscriptionService {
	return &SubscriptionService{repo: r}
}

func (s *SubscriptionService) Create(sub *models.Subscription) error {
	sub.ID = uuid.New()
	return s.repo.Create(sub)
}

func (s *SubscriptionService) CalculateTotal(userID uuid.UUID, serviceName, fromStr, toStr string) (int, error) {

	layout := "01-2006"

	from, err := time.Parse(layout, fromStr)
	if err != nil {
		return 0, err
	}

	to, err := time.Parse(layout, toStr)
	if err != nil {
		return 0, err
	}

	return s.repo.GetTotal(userID, serviceName, from, to)
}
func (s *SubscriptionService) GetByID(id uuid.UUID) (*models.Subscription, error) {
	return s.repo.GetByID(id)
}

func (s *SubscriptionService) List() ([]models.Subscription, error) {
	return s.repo.List()
}

func (s *SubscriptionService) Update(sub *models.Subscription) error {
	return s.repo.Update(sub)
}

func (s *SubscriptionService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}