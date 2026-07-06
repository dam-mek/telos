package application

import (
	"context"

	"telos/internal/domain"
)

// CatalogService — чтение справочников для форм ввода: категории трат с подкатегориями, метки.
type CatalogService struct {
	categories domain.ExpenseCategoryRepository
	tags       domain.TagRepository
}

func NewCatalogService(categories domain.ExpenseCategoryRepository, tags domain.TagRepository) *CatalogService {
	return &CatalogService{categories: categories, tags: tags}
}

// ExpenseCategories возвращает категории трат с вложенными подкатегориями.
func (s *CatalogService) ExpenseCategories(ctx context.Context) ([]domain.ExpenseCategory, error) {
	return s.categories.List(ctx)
}

// Tags возвращает все метки.
func (s *CatalogService) Tags(ctx context.Context) ([]domain.Tag, error) {
	return s.tags.List(ctx)
}
