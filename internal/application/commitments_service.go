package application

import (
	"context"
	"fmt"
	"time"

	"telos/internal/domain"
)

// CommitmentsService — сценарий панели B: цели, подписки, долги, дебиторка, ожидаемые доходы.
type CommitmentsService struct {
	repo domain.CommitmentRepository
}

func NewCommitmentsService(repo domain.CommitmentRepository) *CommitmentsService {
	return &CommitmentsService{repo: repo}
}

// PanelB возвращает панель B на дату asOf.
func (s *CommitmentsService) PanelB(ctx context.Context, accountID int, asOf time.Time) (domain.PanelB, error) {
	in, err := s.repo.LoadPanelBInput(ctx, accountID, asOf)
	if err != nil {
		return domain.PanelB{}, fmt.Errorf("load panel B input: %w", err)
	}
	return domain.ComputePanelB(in), nil
}
