package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// TagRepo реализует domain.TagRepository.
type TagRepo struct{ q *sqlcgen.Queries }

func (r *TagRepo) Create(ctx context.Context, t domain.Tag) (domain.Tag, error) {
	created, err := r.q.CreateTag(ctx, sqlcgen.CreateTagParams{
		Name:        t.Name,
		Description: text(t.Description),
	})
	if err != nil {
		return domain.Tag{}, err
	}
	return domain.Tag{ID: int(created.ID), Name: created.Name, Description: untext(created.Description)}, nil
}

func (r *TagRepo) List(ctx context.Context) ([]domain.Tag, error) {
	rows, err := r.q.ListTags(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Tag, 0, len(rows))
	for _, t := range rows {
		out = append(out, domain.Tag{ID: int(t.ID), Name: t.Name, Description: untext(t.Description)})
	}
	return out, nil
}

// ExpenseTagRepo реализует domain.ExpenseTagRepository (M:N трата↔метка).
type ExpenseTagRepo struct{ q *sqlcgen.Queries }

func (r *ExpenseTagRepo) Attach(ctx context.Context, t domain.ExpenseTag) (domain.ExpenseTag, error) {
	created, err := r.q.AttachExpenseTag(ctx, sqlcgen.AttachExpenseTagParams{
		ExpenseID: int32(t.ExpenseID),
		TagID:     int32(t.TagID),
	})
	if err != nil {
		return domain.ExpenseTag{}, err
	}
	return domain.ExpenseTag{ExpenseID: int(created.ExpenseID), TagID: int(created.TagID)}, nil
}
