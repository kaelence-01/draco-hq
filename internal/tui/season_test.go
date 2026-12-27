package tui

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSeasonalLogo(t *testing.T) {
	local := time.FixedZone("Ecuador", -5*3600)
	for _, tc := range []struct {
		date, greeting, symbol string
	}{
		{"2026-11-30", "", ""},
		{"2026-12-01", "¡Felices fiestas!", "★"},
		{"2026-12-23", "¡Felices fiestas!", "★"},
		{"2026-12-24", "¡Feliz Navidad!", "▲▲▲"},
		{"2026-12-25", "¡Feliz Navidad!", "▲▲▲"},
		{"2026-12-26", "6 días para 2027", "─ ✦ ─"},
		{"2026-12-30", "2 días para 2027", "─ ✦ ─"},
		{"2026-12-31", "00:00:01 → 2027", "─ ✦ ─"},
		{"2027-01-01", "¡Feliz 2027!", "✦"},
		{"2027-01-02", "¡Bienvenido 2027!", "★"},
		{"2027-01-05", "¡Bienvenido 2027!", "★"},
		{"2027-01-06", "¡Felices Reyes!", "╘═══╛"},
		{"2027-01-07", "", ""},
		{"2027-12-26", "6 días para 2028", "─ ✦ ─"},
	} {
		t.Run(tc.date, func(t *testing.T) {
			now, err := time.ParseInLocation(time.DateTime, tc.date+" 23:59:59", local)
			if err != nil {
				t.Fatal(err)
			}
			st := &state{deps: Deps{Now: func() time.Time { return now.Add(500 * time.Millisecond) }}}
			mark := st.logo(80)
			if tc.greeting == "" && mark != logo(80) {
				t.Fatal("unexpected seasonal logo")
			}
			out := ansi.Strip(mark)
			if !strings.Contains(out, tc.greeting) || !strings.Contains(out, tc.symbol) ||
				lipgloss.Width(mark) != logoWidth || lipgloss.Height(mark) != len(logoLines) {
				t.Fatalf("unexpected logo:\n%s", out)
			}
			if ansi.Strip(st.compactLogo(20)) != "draco" {
				t.Fatal("compact logo overflow")
			}
		})
	}
}

func TestDecemberHome(t *testing.T) {
	original := theme
	defer applyTheme(original)
	for _, size := range [][2]int{{80, 24}, {100, 29}, {160, 40}} {
		m := newTestApp(t, testConfig(), nil, size[0], size[1])
		m.st.deps.Now = func() time.Time { return time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local) }
		for _, style := range themes {
			applyTheme(style.name)
			out := view(m)
			assertFits(t, strings.Split(out, "\n"), size[0], size[1])
			if strings.Count(out, "6 días para 2027") != 1 || !strings.Contains(out, "Historial") {
				t.Errorf("%s: unexpected home:\n%s", style.name, out)
			}
		}
	}
}

func TestNewYearRollover(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 80, 24)
	now := time.Date(2026, 12, 31, 0, 0, 0, 0, time.FixedZone("Ecuador", -5*3600))
	m.st.deps.Now = func() time.Time { return now }
	for _, tc := range []struct {
		elapsed time.Duration
		want    string
	}{
		{0, "24:00:00 → 2027"},
		{12*time.Hour + 34*time.Minute + 56*time.Second, "11:25:04 → 2027"},
		{24*time.Hour - time.Millisecond, "00:00:01 → 2027"},
		{24 * time.Hour, "¡Feliz 2027!"},
	} {
		now = time.Date(2026, 12, 31, 0, 0, 0, 0, now.Location()).Add(tc.elapsed)
		if _, cmd := m.Update(seasonTickMsg{}); cmd == nil {
			t.Fatal("season timer stopped")
		}
		out := view(m)
		if !strings.Contains(out, tc.want) {
			t.Fatalf("missing %q:\n%s", tc.want, out)
		}
		assertFits(t, strings.Split(out, "\n"), 80, 24)
	}
}

func TestSeasonAnimationFrames(t *testing.T) {
	for _, start := range []time.Time{
		time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	} {
		now := start
		st := &state{deps: Deps{Now: func() time.Time { return now }}}
		seen := map[string]bool{}
		for range 4 {
			mark := ansi.Strip(st.logo(80))
			if seen[mark] || lipgloss.Width(mark) != logoWidth || lipgloss.Height(mark) != len(logoLines) {
				t.Fatalf("unexpected frame at %v:\n%s", now, mark)
			}
			seen[mark] = true
			now = now.Add(frameInterval)
		}
	}
}
