package domain

import (
	"testing"
	"time"
)

func TestAddISOPeriod(t *testing.T) {
	base := time.Date(2026, 6, 24, 15, 30, 0, 0, time.UTC) // время суток должно отбрасываться

	cases := []struct {
		iso  string
		want time.Time
	}{
		{"P1M", time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC)},
		{"P1Y", time.Date(2027, 6, 24, 0, 0, 0, 0, time.UTC)},
		{"P14D", time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)},
		{"P2W", time.Date(2026, 7, 8, 0, 0, 0, 0, time.UTC)},
		{"P1Y2M10D", time.Date(2027, 9, 3, 0, 0, 0, 0, time.UTC)},
		{"p1m", time.Date(2026, 7, 24, 0, 0, 0, 0, time.UTC)}, // регистр не важен
	}
	for _, c := range cases {
		got, err := AddISOPeriod(base, c.iso)
		if err != nil {
			t.Errorf("AddISOPeriod(%q): неожиданная ошибка %v", c.iso, err)
			continue
		}
		if !got.Equal(c.want) {
			t.Errorf("AddISOPeriod(%q) = %s, want %s", c.iso, got, c.want)
		}
	}
}

func TestAddISOPeriod_MonthOverflow(t *testing.T) {
	// 31 января + P1M: time.AddDate нормализует в начало марта — поведение документируем тестом.
	got, err := AddISOPeriod(time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC), "P1M")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("31 янв + P1M = %s, want %s", got, want)
	}
}

func TestAddISOPeriod_Invalid(t *testing.T) {
	for _, iso := range []string{"", "P", "1M", "PM", "P1", "P1X", "P-1M", "P1M3"} {
		if _, err := AddISOPeriod(time.Now(), iso); err == nil {
			t.Errorf("AddISOPeriod(%q): ожидали ошибку", iso)
		}
	}
}
