package tui

import (
	"context"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// screen is one page of the visual mode; the app draws the frame around it.
type screen interface {
	title() string
	update(msg tea.Msg) (screen, tea.Cmd)
	view(width, height int) string
	keys() []key.Binding
}

// Optional parts of a screen; see docs/arquitectura/tui.md §5.
type (
	// keyCapturer takes a key away from the global ones (?, esc) while the
	// screen needs it, for example while the user types. ctrl+c is never
	// captured.
	keyCapturer interface{ captures(k tea.KeyPressMsg) bool }
	// initer starts the screen when it is shown: opened, or back on top.
	initer interface{ init() tea.Cmd }
	// closer releases what the screen started (a step's context) when it is
	// closed.
	closer interface{ close() }
	// moreKeyer lists the keys that only the full help shows; the footer
	// shows the ones in keys().
	moreKeyer interface{ moreKeys() []key.Binding }
	// paster takes pasted text into the field being typed, if any; a screen
	// without it gets the paste in update (a Huh form).
	paster interface{ paste(text string) tea.Cmd }
)

type openMsg struct{ s screen }
type backMsg struct{}
type backToMsg struct{ s screen }
type homeMsg struct{}

type expireResult int

// Success messages expire. Warnings remain until the next result.
type resultMsg struct {
	text string
	warn bool
}

// report asks the frame to show what an action did.
func report(text string, warn bool) tea.Cmd {
	return func() tea.Msg { return resultMsg{text, warn} }
}

// open stacks s over the current screen.
func open(s screen) tea.Cmd { return func() tea.Msg { return openMsg{s} } }

// back closes the current screen.
func back() tea.Msg { return backMsg{} }

// backTo closes the screens above s.
func backTo(s screen) tea.Cmd { return func() tea.Msg { return backToMsg{s} } }

// toHome closes every screen down to the home one.
func toHome() tea.Msg { return homeMsg{} }

var (
	quitKey = key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "salir"))
	// exitKey quits too, from any screen that does not take q for itself.
	exitKey = key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "salir"))
	helpKey = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "más"))
	backKey = key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "volver"))
	lessKey = key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "menos"))
)

// app is the root model: a stack of screens inside a common frame.
type app struct {
	st            *state
	stack         []screen
	width, height int
	help          help.Model
	palette       *palette
	noticeID      int
}

func newApp(d Deps) *app {
	st := loadState(d)
	return &app{st: st, stack: []screen{newHome(st)}, help: help.New()}
}

type newVersionMsg struct{ version string }

// Init starts the logo clock and the optional background version check.
func (m *app) Init() tea.Cmd {
	m.st.startedAt = m.st.now()
	return tea.Batch(m.checkUpdate(), m.st.nextFrame())
}

func (m *app) checkUpdate() tea.Cmd {
	check := m.st.deps.CheckUpdate
	if check == nil {
		return nil
	}
	return func() tea.Msg { return newVersionMsg{check(context.Background())} }
}

func (m *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width - 1) // the footer starts with a space
		return m, nil
	case seasonTickMsg:
		if msg.generation != m.st.frameGeneration {
			return m, nil
		}
		return m, m.st.nextFrame()
	case newVersionMsg:
		m.st.newVersion = msg.version
		return m, nil
	case resultMsg:
		m.st.result, m.st.resultWarn = msg.text, msg.warn
		m.noticeID++
		if !msg.warn {
			id := expireResult(m.noticeID)
			return m, tea.Tick(5*time.Second, func(time.Time) tea.Msg { return id })
		}
		return m, nil
	case expireResult:
		if int(msg) == m.noticeID {
			m.st.result = ""
		}
		return m, nil
	case tea.KeyPressMsg:
		if key.Matches(msg, quitKey) {
			return m, m.quit()
		}
		if m.palette != nil {
			return m, m.paletteInput(msg)
		}
		if key.Matches(msg, paletteKey) {
			switch s := m.top().(type) {
			case *publish:
				if s.publishing {
					return m, nil
				}
			case *removeDoc:
				if s.removing {
					return m, nil
				}
			}
			if _, ok := m.top().(*publish); ok {
				m.st.loadRecent()
			}
			m.st.usedPalette = true
			m.palette = m.newPalette()
			return m, nil
		}
		if !m.captured(msg) {
			switch {
			case key.Matches(msg, exitKey):
				return m, m.quit()
			case key.Matches(msg, helpKey):
				m.help.ShowAll = !m.help.ShowAll
				return m, nil
			case key.Matches(msg, backKey) && len(m.stack) > 1:
				return m, back
			}
		}
	case tea.PasteMsg:
		if m.palette != nil {
			m.palette.query.paste(msg.Content)
			m.palette.cursor = 0
			return m, nil
		}
		if p, ok := m.top().(paster); ok {
			return m, p.paste(msg.Content)
		}
	case openMsg:
		if p, ok := msg.s.(*publish); ok {
			p.openURL = m.st.deps.OpenURL
		}
		m.stack = append(m.stack, msg.s)
		if i, ok := msg.s.(initer); ok {
			return m, i.init()
		}
		return m, nil
	case backMsg:
		if len(m.stack) > 1 {
			m.pop()
			if i, ok := m.top().(initer); ok {
				return m, i.init()
			}
		}
		return m, nil
	case backToMsg:
		for len(m.stack) > 1 && m.top() != msg.s {
			m.pop()
		}
		if i, ok := m.top().(initer); ok {
			return m, i.init()
		}
		return m, nil
	case homeMsg:
		for len(m.stack) > 1 {
			m.pop()
		}
		if i, ok := m.top().(initer); ok {
			return m, i.init()
		}
		return m, nil
	}
	motion, focus := m.st.motion(), m.st.focused()
	top, cmd := m.top().update(msg)
	if motion != m.st.motion() || focus != m.st.focused() {
		m.st.frameGeneration++
		cmd = tea.Batch(cmd, m.st.nextFrame())
	}
	m.stack[len(m.stack)-1] = top
	return m, cmd
}

func (m *app) top() screen { return m.stack[len(m.stack)-1] }

// quit closes every screen, so the steps they launched are canceled.
func (m *app) quit() tea.Cmd {
	for len(m.stack) > 1 {
		m.pop()
	}
	return tea.Quit
}

// captured reports whether the screen on top takes k from the frame.
func (m *app) captured(k tea.KeyPressMsg) bool {
	c, ok := m.top().(keyCapturer)
	return ok && c.captures(k)
}

func (m *app) pop() {
	if c, ok := m.top().(closer); ok {
		c.close()
	}
	m.stack = m.stack[:len(m.stack)-1]
}

func (m *app) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "draco"
	return v
}

func (m *app) render() string {
	if m.width == 0 {
		return ""
	}
	if m.palette != nil {
		return lipgloss.NewStyle().MaxWidth(m.width).MaxHeight(m.height).Render(m.palette.view(m.width, m.height))
	}
	m.st.banner = m.hasRoomForBanner() && !m.st.focused()
	m.st.mood = dragonMood(m.top())
	header, footer := m.header(), m.footer()
	h := max(m.height-lipgloss.Height(header)-lipgloss.Height(footer), 0)
	body := lipgloss.NewStyle().Width(m.width).Height(h).MaxHeight(h).Render(m.top().view(m.width, h))
	// A screen's keys can depend on what its view had room for.
	if again := m.footer(); lipgloss.Height(again) == lipgloss.Height(footer) {
		footer = again
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

const (
	minBody         = 20 // body lines every screen is designed for, at 80x24
	footerLines     = 2
	bannerInfoWidth = 34 // room beside the logo for the version, path and profile
)

// hasRoomForBanner reports whether the logo fits without taking lines the
// screens need: the body keeps its minBody lines even with the help closed.
func (m *app) hasRoomForBanner() bool {
	return m.height >= len(logoLines)+1+footerLines+minBody && m.width >= logoWidth+bannerInfoWidth
}

func (m *app) version() string {
	s := boldStyle.Render("draco") + " " + faintStyle.Render(m.st.deps.Version)
	if v := m.st.newVersion; v != "" {
		s += faintStyle.Render(" · ") + warnStyle.Render(v+" disponible")
	}
	return s
}

func (m *app) titles() []string {
	titles := make([]string, len(m.stack))
	for i, s := range m.stack {
		titles[i] = s.title()
	}
	return titles
}

func (m *app) profileText() string {
	if m.st.profile == "" {
		return ""
	}
	return "perfil: " + accentStyle.Render(m.st.profile) + faintStyle.Render(" ("+m.st.tracker+" → "+m.st.docs+")")
}

func (m *app) projectText() string {
	if m.st.project == "" {
		return ""
	}
	return "proyecto: " + accentStyle.Render(m.st.project)
}

// bannerHeader is the logo with the version, path, profile and project beside it.
func (m *app) bannerHeader() string {
	width := m.width - logoWidth - 4
	info := []string{m.version(), trail(m.titles(), width)}
	for _, s := range []string{m.profileText(), m.projectText()} {
		if s != "" {
			info = append(info, s)
		}
	}
	side := lipgloss.NewStyle().MaxWidth(width).Render(strings.Join(info, "\n"))
	block := lipgloss.JoinHorizontal(lipgloss.Center, m.st.logo(m.width), "   ", side)
	return lipgloss.NewStyle().PaddingLeft(1).MaxWidth(m.width).Render(block) + "\n" + m.rule()
}

// header is the logo with the screen's data beside it when there is room;
// otherwise one line: version and path on the left, profile and project on
// the right while they fit.
func (m *app) header() string {
	if m.st.banner {
		return m.bannerHeader()
	}
	left := m.version() + faintStyle.Render(" │ ")
	width := m.width - 2 // a space on each side
	left += trail(m.titles(), width-lipgloss.Width(left))

	prof, project := m.profileText(), m.projectText()
	rights := []string{strings.TrimSpace(prof + "  " + project), project}
	line := " " + edges(width, left, slices.DeleteFunc(rights, func(s string) bool { return s == "" })...) + " "
	return lipgloss.NewStyle().MaxWidth(m.width).Render(line) + "\n" + m.rule()
}

// footer shows the screen's main keys and ? for the rest; with the full help
// open it lists every key. What the last action did goes above it.
func (m *app) footer() string {
	top, full := m.top(), m.help.ShowAll
	bindings := slices.Clone(top.keys())
	if more, ok := top.(moreKeyer); ok && full {
		bindings = append(bindings, more.moreKeys()...)
	}
	if len(m.stack) > 1 && !m.captured(tea.KeyPressMsg{Code: tea.KeyEscape}) {
		bindings = append(bindings, backKey)
	}
	if !m.captured(tea.KeyPressMsg{Code: '?', Text: "?"}) {
		if full {
			bindings = append(bindings, lessKey)
		} else {
			bindings = append(bindings, helpKey)
		}
	}
	if full {
		if !m.captured(tea.KeyPressMsg{Code: 'q', Text: "q"}) {
			bindings = append(bindings, exitKey)
		}
		bindings = append(bindings, paletteKey, quitKey)
	}
	m.help.Styles = helpStyles
	out := m.rule() + "\n " + m.help.View(keyMap(bindings))
	if m.st.result != "" {
		mark := okStyle.Render("✓")
		if m.st.resultWarn {
			mark = warnStyle.Render("⚠")
		}
		out = lipgloss.NewStyle().Width(m.width).Padding(0, 1).Render(mark+" "+m.st.result) + "\n" + out
	}
	return out
}

func (m *app) rule() string { return ruleStyle.Render(strings.Repeat("─", m.width)) }

// keyMap adapts a screen's bindings to the help bubble.
type keyMap []key.Binding

func (k keyMap) ShortHelp() []key.Binding  { return k }
func (k keyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k} }
