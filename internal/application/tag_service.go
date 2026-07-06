package application

import (
	"context"

	"telos/internal/domain"
)

// TagService — конфиг меток и привязка их к тратам (M:N, § expense_tags).
type TagService struct {
	tags        domain.TagRepository
	expenseTags domain.ExpenseTagRepository
}

func NewTagService(
	tags domain.TagRepository,
	expenseTags domain.ExpenseTagRepository,
) *TagService {
	return &TagService{tags: tags, expenseTags: expenseTags}
}

// CreateTag валидирует и создаёт метку.
func (s *TagService) CreateTag(ctx context.Context, t domain.Tag) (domain.Tag, error) {
	if err := t.Validate(); err != nil {
		return domain.Tag{}, err
	}
	return s.tags.Create(ctx, t)
}

// AttachTag валидирует и навешивает метку на трату.
func (s *TagService) AttachTag(ctx context.Context, t domain.ExpenseTag) (domain.ExpenseTag, error) {
	if err := t.Validate(); err != nil {
		return domain.ExpenseTag{}, err
	}
	return s.expenseTags.Attach(ctx, t)
}
