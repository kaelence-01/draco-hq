package tui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (st *state) focused() bool { return st.cfg != nil && st.cfg.FocusMode }
func (st *state) motion() bool  { return !st.focused() && (st.cfg == nil || !st.cfg.ReduceMotion) }
func (st *state) celebration() celebration {
	if st.focused() {
		return celebration{}
	}
	now := st.now()
	if !st.motion() {
		now = now.Truncate(time.Second).Add(2 * frameInterval)
	}
	return celebrationOn(now)
}

func dragonMood(s screen) string {
	var busy, failed bool
	switch v := s.(type) {
	case *progress:
		busy, failed = v.step != stepChoose && v.step != stepDone, v.err != nil
	case *qaProgress:
		busy, failed = v.step != qaDone, v.err != nil
	case *preview:
		busy, failed = v.loading, v.err != nil
	case *locations:
		busy, failed = v.loc == nil, v.err != nil
	case *scanning:
		busy = len(v.results) < len(v.run.targets)
	case *publish:
		busy, failed = v.publishing, v.err != nil
		if v.res != nil && !failed {
			return "success"
		}
	case *removeDoc:
		busy, failed = v.removing, v.err != nil
	}
	if failed {
		return "error"
	}
	if busy {
		return "busy"
	}
	return ""
}

func (st *state) dragonLine(i int, line string) string {
	style := logoStyle
	now := st.now()
	if st.motion() && !st.startedAt.IsZero() {
		if now.Sub(st.startedAt) < time.Duration(i)*90*time.Millisecond {
			style = faintStyle
		}
		if i == 3 && now.Sub(now.Truncate(8*time.Second)) < frameInterval {
			line = strings.Replace(line, "⣽", "⠤", 1)
		}
	}
	switch st.mood {
	case "busy":
		if i == 4 {
			fire := "✦"
			if st.motion() {
				fire = []string{"·", "✧", "✦", "*"}[frameAt(now)]
			}
			return style.Render(strings.TrimSuffix(line, "   │")) + " " + warnStyle.Render(fire) + " " + style.Render("│")
		}
	case "success":
		if i == 2 {
			return style.Render(line) + warnStyle.Render(" ✦")
		}
		style = warnStyle.Bold(true)
	case "error":
		style = errStyle.Bold(true)
	}
	return style.Render(line)
}

type dragonShow struct {
	st    *state
	frame int
}
type dragonFrame struct{ owner *dragonShow }

func (d *dragonShow) title() string       { return "Draco" }
func (d *dragonShow) keys() []key.Binding { return nil }
func (d *dragonShow) init() tea.Cmd {
	if !d.st.motion() || d.frame >= 18 {
		return nil
	}
	return tea.Tick(110*time.Millisecond, func(time.Time) tea.Msg { return dragonFrame{d} })
}
func (d *dragonShow) update(msg tea.Msg) (screen, tea.Cmd) {
	if f, ok := msg.(dragonFrame); ok && f.owner == d {
		d.frame++
		return d, d.init()
	}
	return d, nil
}
func (d *dragonShow) view(w, h int) string {
	flame := []string{"·", "· ✧", "✧ ✦ ·", "✦ · ✧ ✦", "· ✧   ·", "   ·"}
	art := strings.Join(logoLines[:2], "\n") + "\n"
	for _, line := range logoLines[2:5] {
		art += strings.Split(line, "│")[0] + "\n"
	}
	art += logoLines[5]
	lines := strings.Split(art, "\n")
	for i := range lines {
		lines[i] = logoStyle.Render(lines[i])
	}
	lines[4] += warnStyle.Render(flame[d.frame%len(flame)])
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n")+"\n\n"+accentStyle.Render("¡Que tus despliegues salgan a la primera!"))
}
