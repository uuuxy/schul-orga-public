package store

import (
	"context"
	"database/sql"
	"time"

	"schul-orga/backend/internal/domain"
)

// StundenMock bündelt die Attrappen für Wünsche und Einsatzwünsche (über PlanungMock im MockStore).
type StundenMock struct {
	GetWishesFunc               func(ctx context.Context, schoolYear string) ([]domain.Wish, error)
	SaveWishFunc                func(ctx context.Context, wunsch domain.Wish) (domain.Wish, error)
	DeleteWishFunc              func(ctx context.Context, id, lehrkraft int, schoolYear string) error
	GetPlanungslehrkraefteFunc  func(ctx context.Context, schoolYear string) ([]domain.Planungslehrkraft, error)
	GetMeineEinsatzwuenscheFunc func(ctx context.Context, lehrkraft int, schoolYear string) (domain.Einsatzwuensche, error)
	SaveMeineStundenFunc        func(ctx context.Context, lehrkraft int, schoolYear string, st domain.LehrkraftStunden) error
	SaveMeinSonstigesFunc       func(ctx context.Context, lehrkraft int, schoolYear string, so domain.Sonstiges) error
	MarkiereAbgegebenFunc       func(ctx context.Context, lehrkraft int, schoolYear string) (time.Time, error)
}

func (m *StundenMock) GetWishes(ctx context.Context, schoolYear string) ([]domain.Wish, error) {
	if m.GetWishesFunc != nil {
		return m.GetWishesFunc(ctx, schoolYear)
	}
	return []domain.Wish{}, nil
}

func (m *StundenMock) SaveWish(ctx context.Context, wunsch domain.Wish) (domain.Wish, error) {
	if m.SaveWishFunc != nil {
		return m.SaveWishFunc(ctx, wunsch)
	}
	wunsch.ID = 1
	return wunsch, nil
}

func (m *StundenMock) DeleteWish(ctx context.Context, id, lehrkraft int, schoolYear string) error {
	if m.DeleteWishFunc != nil {
		return m.DeleteWishFunc(ctx, id, lehrkraft, schoolYear)
	}
	return sql.ErrNoRows
}

func (m *StundenMock) GetPlanungslehrkraefte(ctx context.Context, schoolYear string) ([]domain.Planungslehrkraft, error) {
	if m.GetPlanungslehrkraefteFunc != nil {
		return m.GetPlanungslehrkraefteFunc(ctx, schoolYear)
	}
	return []domain.Planungslehrkraft{}, nil
}

func (m *StundenMock) GetMeineEinsatzwuensche(ctx context.Context, lehrkraft int, schoolYear string) (domain.Einsatzwuensche, error) {
	if m.GetMeineEinsatzwuenscheFunc != nil {
		return m.GetMeineEinsatzwuenscheFunc(ctx, lehrkraft, schoolYear)
	}
	return domain.Einsatzwuensche{}, nil
}

func (m *StundenMock) SaveMeineStunden(ctx context.Context, lehrkraft int, schoolYear string, st domain.LehrkraftStunden) error {
	if m.SaveMeineStundenFunc != nil {
		return m.SaveMeineStundenFunc(ctx, lehrkraft, schoolYear, st)
	}
	return nil
}

func (m *StundenMock) SaveMeinSonstiges(ctx context.Context, lehrkraft int, schoolYear string, so domain.Sonstiges) error {
	if m.SaveMeinSonstigesFunc != nil {
		return m.SaveMeinSonstigesFunc(ctx, lehrkraft, schoolYear, so)
	}
	return nil
}

func (m *StundenMock) MarkiereAbgegeben(ctx context.Context, lehrkraft int, schoolYear string) (time.Time, error) {
	if m.MarkiereAbgegebenFunc != nil {
		return m.MarkiereAbgegebenFunc(ctx, lehrkraft, schoolYear)
	}
	return time.Date(2026, 11, 9, 14, 30, 0, 0, time.UTC), nil
}

func (m *StundenMock) LoescheAltePlanung(context.Context, string) (int64, error) { return 0, nil }
