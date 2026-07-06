package application

import (
	"context"
	"fmt"
	"time"

	"telos/internal/domain"
)

// DashboardService — сценарий ежедневного дашборда: панели C (итог) и A (бюджеты).
// Тонкий: грузит вход через порт и отдаёт его чистому калькулятору домена.
type DashboardService struct {
	repo domain.AdequacyRepository
}

func NewDashboardService(repo domain.AdequacyRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

// Dashboard возвращает панели C и A на дату asOf.
func (s *DashboardService) Dashboard(ctx context.Context, accountID int, asOf time.Time) (domain.PanelC, domain.PanelA, error) {
	in, err := s.repo.LoadAdequacyInput(ctx, accountID, asOf)
	if err != nil {
		return domain.PanelC{}, domain.PanelA{}, fmt.Errorf("load adequacy input: %w", err)
	}
	c, a := domain.ComputeDashboard(in)
	return c, a, nil
}
