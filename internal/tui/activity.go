package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (h *home) welcome(width int) string {
	st := h.st
	if st.focused() {
		return faintStyle.Render(tagline)
	}
	hour := st.now().Hour()
	greeting := "Buenas noches"
	if hour >= 5 && hour < 12 {
		greeting = "Buenos días"
	} else if hour >= 12 && hour < 19 {
		greeting = "Buenas tardes"
	}
	if st.cfg != nil && st.cfg.DisplayName != "" {
		greeting += ", " + oneLine(st.cfg.DisplayName)
	}
	hint := ""
	if st.cfg == nil || !st.cfg.HideTips {
		switch {
		case !st.usedPalette:
			hint = "Ctrl+K busca en Draco"
		case !st.usedBar && len(st.deps.Commands) > 0:
			hint = "/ abre los comandos"
		}
	}
	title := accentStyle.Bold(true).Render(greeting)
	if hint != "" && lipgloss.Width(title)+lipgloss.Width(hint)+5 <= width {
		title += faintStyle.Render("  ·  " + hint)
	}
	return lipgloss.NewStyle().MaxWidth(max(width-2, 1)).Render(title)
}

// Each local record describes one document at its last publication.
func (st *state) activity(start time.Time, monthly bool) ([]int, int, int) {
	bins := make([]int, 7)
	if monthly {
		bins = make([]int, 12)
	}
	created, updated := 0, 0
	for _, e := range st.recent {
		at := e.At.In(start.Location())
		if at.Before(start) {
			continue
		}
		if monthly {
			if at.Year() != start.Year() {
				continue
			}
			bins[int(at.Month())-1]++
		} else {
			if !at.Before(start.AddDate(0, 0, 7)) {
				continue
			}
			bins[(int(at.Weekday())+6)%7]++
		}
		if e.Updated {
			updated++
		} else {
			created++
		}
	}
	return bins, created, updated
}

func activityChart(bins []int) string {
	peak := 1
	for _, v := range bins {
		peak = max(peak, v)
	}
	var bars []string
	for _, v := range bins {
		if v == 0 {
			bars = append(bars, faintStyle.Render("·"))
			continue
		}
		bars = append(bars, accentStyle.Render(string([]rune("▁▂▃▄▅▆▇█")[(8*v-1)/peak])))
	}
	return strings.Join(bars, " ")
}

func (st *state) week(width int) string {
	now := st.now()
	start := time.Date(now.Year(), now.Month(), now.Day()-(int(now.Weekday())+6)%7, 0, 0, 0, 0, now.Location())
	bins, c, u := st.activity(start, false)
	return boxStyle.Width(width).Render(faintStyle.Render("ESTA SEMANA · HISTORIAL LOCAL") + "\n" + activityChart(bins) + "    " + plural(c, "creado", "creados") + "\n" + faintStyle.Render("L M X J V S D") + "    " + plural(u, "actualizado", "actualizados"))
}

type annual struct{ st *state }

func (a *annual) title() string                    { return "Resumen anual" }
func (a *annual) keys() []key.Binding              { return nil }
func (a *annual) update(tea.Msg) (screen, tea.Cmd) { return a, nil }
func (a *annual) view(w, h int) string {
	now := a.st.now()
	if a.st.recentErr != "" {
		return pad(warnStyle.Render(a.st.recentErr))
	}
	bins, c, u := a.st.activity(time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()), true)
	lines := []string{accentStyle.Bold(true).Render(fmt.Sprintf("Tu año en Draco  ·  %d", now.Year())), "", activityChart(bins), faintStyle.Render("E F M A M J J A S O N D"), "", plural(c, "creado", "creados") + "   " + plural(u, "actualizado", "actualizados"), "", faintStyle.Render("Última publicación por documento en tu historial local.")}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, boxStyle.Width(min(60, max(5, w-2))).Render(strings.Join(lines, "\n")))
}
