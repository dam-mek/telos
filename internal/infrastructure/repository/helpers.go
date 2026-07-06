package repository

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/pgmoney"
)

// Хелперы конверсии sqlcgen-типов ↔ domain-типов. Держат репозитории тонкими и единообразными.

func money(m domain.Money) pgmoney.Money   { return pgmoney.Money(int64(m)) }
func unmoney(m pgmoney.Money) domain.Money { return domain.Money(int64(m)) }

// date: пустая time.Time (zero) → NULL/невалидная дата.
func date(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: !t.IsZero()} }
func undate(d pgtype.Date) time.Time {
	if !d.Valid {
		return time.Time{}
	}
	return d.Time
}

func datePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}
func undatePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

// text: пустая строка → NULL (в БД description nullable).
func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
func untext(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func textPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
func untextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

// notFound маппит pgx.ErrNoRows на доменное «нет снапшота/записи» (§4.5); прочие ошибки — как есть.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNoSnapshot
	}
	return err
}
