package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "params.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Load реального params.yaml проекта должен совпадать с Default() — файл и манифест §12 синхронны.
func TestLoad_ProjectFile(t *testing.T) {
	p, err := Load(filepath.Join("..", "..", "..", "params.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if p != Default() {
		t.Errorf("params.yaml разошёлся с Default():\n got %+v\nwant %+v", p, Default())
	}
}

func TestLoad_OverridesAndComments(t *testing.T) {
	path := writeTemp(t, `
# комментарий
period_days: 7   # хвостовой комментарий
quantile: 0.9
`)
	p, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.PeriodDays != 7 || p.Quantile != 0.9 {
		t.Errorf("переопределение не применилось: %+v", p)
	}
	if p.CoverSprints != Default().CoverSprints {
		t.Errorf("незаданный ключ должен взяться из Default(): %+v", p)
	}
}

func TestLoad_Errors(t *testing.T) {
	cases := map[string]string{
		"неизвестный ключ":     "unknown_param: 5",
		"нецелое":              "period_days: abc",
		"неположительное":      "fill_sprints: 0",
		"квантиль вне (0,1]":   "quantile: 1.5",
		"неизвестный горизонт": "horizon: next_income",
	}
	for name, content := range cases {
		if _, err := Load(writeTemp(t, content)); err == nil {
			t.Errorf("%s: ожидали ошибку", name)
		}
	}
}

func TestLoad_MissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "нет.yaml")); err == nil {
		t.Error("ожидали ошибку для отсутствующего файла")
	}
}
