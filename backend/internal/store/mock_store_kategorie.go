package store

import (
	"context"

	"schul-orga/backend/internal/domain"
)

// KategorieMock bündelt die Attrappen für Kategorien und die Stellen, die ihre Anträge von Anfang
// an brauchen (eingebettet im MockStore).
type KategorieMock struct {
	CreateCategoryFunc       func(context.Context, domain.Category) error
	GetCategoriesFunc        func(context.Context) ([]domain.Category, error)
	UpdateCategoryFunc       func(context.Context, domain.Category) error
	DeleteCategoryFunc       func(ctx context.Context, id int) error
	StellenFuerKategorieFunc func(ctx context.Context, kategorie string) ([]domain.Department, error)
}

func (m *KategorieMock) CreateCategory(ctx context.Context, category domain.Category) error {
	if m.CreateCategoryFunc != nil {
		return m.CreateCategoryFunc(ctx, category)
	}
	return nil
}

func (m *KategorieMock) GetCategories(ctx context.Context) ([]domain.Category, error) {
	if m.GetCategoriesFunc != nil {
		return m.GetCategoriesFunc(ctx)
	}
	return []domain.Category{}, nil
}

func (m *KategorieMock) UpdateCategory(ctx context.Context, c domain.Category) error {
	if m.UpdateCategoryFunc != nil {
		return m.UpdateCategoryFunc(ctx, c)
	}
	return nil
}

func (m *KategorieMock) DeleteCategory(ctx context.Context, id int) error {
	if m.DeleteCategoryFunc != nil {
		return m.DeleteCategoryFunc(ctx, id)
	}
	return nil
}

func (m *KategorieMock) StellenFuerKategorie(ctx context.Context, kategorie string) ([]domain.Department, error) {
	if m.StellenFuerKategorieFunc != nil {
		return m.StellenFuerKategorieFunc(ctx, kategorie)
	}
	return nil, nil
}
