// Package config — загрузка параметров методологии из params.yaml (манифест §12).
// Параметры НЕ хранятся в БД: их можно менять без миграций. Файл плоский (ключ: значение),
// поэтому разбирается без внешней YAML-библиотеки.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Params — параметры методологии (L, p*, ν*, …).
type Params struct {
	PeriodDays         int     // L — длина спринта в днях
	Quantile           float64 // p* — квантиль нормы R_c = Q_c(p*)
	NecessityThreshold int     // ν* — necessity ≥ ν* → необходимое
	Horizon            string  // sprint_end: H(t) = ends(P(t)) − t0
	CoverSprints       int     // размер подушки = cover_sprints · Q_нужн
	FillSprints        int     // мягкий горизонт наполнения подушки, в спринтах
	DeltaSubDays       int     // δ — напоминание о подписке/долге
	ThetaGoalDays      int     // θ — напоминание о взносе в цель
}

// Default — значения из манифеста §12; используются и как база, поверх которой ложится файл.
func Default() Params {
	return Params{
		PeriodDays:         14,
		Quantile:           0.75,
		NecessityThreshold: 50,
		Horizon:            "sprint_end",
		CoverSprints:       6,
		FillSprints:        12,
		DeltaSubDays:       3,
		ThetaGoalDays:      3,
	}
}

// Load читает params.yaml. Неизвестные ключи — ошибка (опечатка в параметре методологии
// не должна молча приводить к дефолту); отсутствующие ключи берутся из Default().
func Load(path string) (Params, error) {
	f, err := os.Open(path)
	if err != nil {
		return Params{}, fmt.Errorf("открыть %s: %w", path, err)
	}
	defer f.Close()

	p := Default()
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		key, val, ok := parseLine(sc.Text())
		if !ok {
			continue
		}
		if err := p.set(key, val); err != nil {
			return Params{}, fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	if err := sc.Err(); err != nil {
		return Params{}, fmt.Errorf("читать %s: %w", path, err)
	}
	return p, nil
}

// parseLine выделяет пару «ключ: значение», отбрасывая комментарии и пустые строки.
func parseLine(s string) (key, val string, ok bool) {
	if i := strings.Index(s, "#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", false
	}
	k, v, found := strings.Cut(s, ":")
	if !found {
		return "", "", false
	}
	return strings.TrimSpace(k), strings.TrimSpace(v), true
}

func (p *Params) set(key, val string) error {
	switch key {
	case "period_days":
		return setInt(&p.PeriodDays, key, val)
	case "quantile":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil || f <= 0 || f > 1 {
			return fmt.Errorf("%s: ожидали число в (0, 1], получили %q", key, val)
		}
		p.Quantile = f
		return nil
	case "necessity_threshold":
		return setInt(&p.NecessityThreshold, key, val)
	case "horizon":
		if val != "sprint_end" {
			return fmt.Errorf("%s: поддерживается только sprint_end, получили %q", key, val)
		}
		p.Horizon = val
		return nil
	case "cover_sprints":
		return setInt(&p.CoverSprints, key, val)
	case "fill_sprints":
		return setInt(&p.FillSprints, key, val)
	case "delta_sub_days":
		return setInt(&p.DeltaSubDays, key, val)
	case "theta_goal_days":
		return setInt(&p.ThetaGoalDays, key, val)
	default:
		return fmt.Errorf("неизвестный параметр %q", key)
	}
}

func setInt(dst *int, key, val string) error {
	n, err := strconv.Atoi(val)
	if err != nil || n <= 0 {
		return fmt.Errorf("%s: ожидали положительное целое, получили %q", key, val)
	}
	*dst = n
	return nil
}
