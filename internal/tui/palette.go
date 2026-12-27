package tui

import (
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/kaelence-01/draco-hq/internal/config"
)

var paletteKey = key.NewBinding(key.WithKeys("ctrl+k"), key.WithHelp("ctrl+k", "buscar"))

func projectOrder(c *config.Config) []string {
	names := c.ProjectNames()
	slices.SortStableFunc(names, func(a, b string) int {
		if c.Projects[a].Favorite == c.Projects[b].Favorite {
			return 0
		}
		if c.Projects[a].Favorite {
			return -1
		}
		return 1
	})
	return names
}

// Keep the current screen alive while the palette owns keyboard input.
// Only explicitly choosing another workflow leaves the current one.
type palette struct {
	leaving bool
	query   filter
	cursor  int
	items   []choice
}
type choice struct {
	kind, label string
	run         func() tea.Cmd
}

func (m *app) newPalette() *palette {
	p := &palette{query: filter{typing: true}, leaving: len(m.stack) > 1}
	st := m.st
	add := func(kind, label string, run func() tea.Cmd) { p.items = append(p.items, choice{kind, label, run}) }
	for _, item := range m.stack[0].(*home).items {
		if item.open != nil {
			add("Acción", item.label, func() tea.Cmd { return tea.Sequence(toHome, open(item.open(st))) })
		}
	}
	add("Actividad", "Resumen anual", func() tea.Cmd { return tea.Sequence(toHome, open(&annual{st})) })
	if st.cfg != nil && st.deps.LoadFile != nil {
		add("Ajuste", "Tema y movimiento", func() tea.Cmd {
			s := newSettings(st)
			s.cursor, s.started = 4, true
			return tea.Sequence(toHome, open(s), open(newThemePicker(s)))
		})
		add("Ajuste", "Perfiles", func() tea.Cmd { return tea.Sequence(toHome, open(newProfiles(st))) })
		add("Ajuste", "Conexión con Atlassian", func() tea.Cmd { return tea.Sequence(toHome, openSettings(st, "init", nil)) })
	}
	if st.cfg != nil {
		for _, name := range projectOrder(st.cfg) {
			label := name
			if st.cfg.Projects[name].Favorite {
				label += " ★"
			}
			add("Proyecto", label, func() tea.Cmd {
				st.useProject(name)
				return toHome
			})
		}
	}
	for _, e := range st.recent {
		add("Documento", e.Issue+" · "+e.Title, func() tea.Cmd { return openDocument(st.deps.OpenURL, e.Issue, e.URL) })
	}
	return p
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func searchText(s string) string { return accents.Replace(strings.ToLower(s)) }

func (p *palette) matches() []choice {
	q := searchText(strings.TrimSpace(p.query.text))
	var exact, partial []choice
	for _, it := range p.items {
		text := searchText(it.label)
		if strings.Contains(text, q) {
			exact = append(exact, it)
			continue
		}
		rest := q
		for _, r := range text {
			rest = strings.TrimPrefix(rest, string(r))
			if rest == "" {
				partial = append(partial, it)
				break
			}
		}
	}
	return append(exact, partial...)
}

func (m *app) paletteInput(k tea.KeyPressMsg) tea.Cmd {
	p := m.palette
	switch {
	case key.Matches(k, backKey, paletteKey):
		m.palette = nil
	case k.Code == tea.KeyUp:
		p.cursor = max(0, p.cursor-1)
	case k.Code == tea.KeyDown:
		p.cursor = min(max(len(p.matches())-1, 0), p.cursor+1)
	case key.Matches(k, enterKey):
		if items := p.matches(); p.cursor < len(items) {
			m.palette = nil
			if items[p.cursor].kind != "Documento" {
				m.stack[0].(*home).bar = nil
			}
			return items[p.cursor].run()
		}
	default:
		p.query.typeKey(k)
		p.cursor = 0
	}
	return nil
}

func (p *palette) view(width, height int) string {
	w := max(1, min(72, width-6))
	fit := lipgloss.NewStyle().MaxWidth(w).MaxHeight(1)
	lines := []string{accentStyle.Bold(true).Render("Buscar en Draco"), fit.Render("› " + p.query.text + accentStyle.Render("█")), ""}
	items := p.matches()
	n := min(10, max(1, height-9))
	first := window(p.cursor, len(items), n)
	for i := first; i < min(len(items), first+n); i++ {
		it := items[i]
		label := "  " + it.label
		if i == p.cursor {
			label = accentStyle.Bold(true).Render("▸ " + it.label)
		}
		lines = append(lines, fit.Render(faintStyle.Render(padRight(it.kind, 11))+label))
	}
	if len(items) == 0 {
		lines = append(lines, faintStyle.Render("Sin resultados. Prueba con menos letras."))
	}
	hint := "enter abrir"
	if p.leaving {
		hint = "enter cambia de pantalla y cierra el flujo actual"
	}
	if len(items) > 0 && items[p.cursor].kind == "Documento" {
		hint = "enter abre el documento fuera de Draco"
	}
	lines = append(lines, "", faintStyle.Render(hint), edges(w, "↑↓ elegir   esc volver", faintStyle.Render(plural(len(items), "resultado", "resultados"))))
	box := boxStyle.Width(w + 4).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}
