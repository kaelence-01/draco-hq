package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kaelence-01/draco-hq/internal/history"
)

var ctrlK = tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}

func TestPaletteAndFavorite(t *testing.T) {
	m, file := newProjectsApp(t)
	p := m.top().(*projects)
	send(m, press('f', "f"))
	if !file.cfg.Projects["pagos"].Favorite || p.cursor != 0 || p.selected().name != "pagos" {
		t.Fatal("favorite did not follow selection")
	}
	send(m, ctrlK)
	send(m, tea.PasteMsg{Content: "fctr"})
	if out := view(m); !strings.Contains(out, "▸ facturacion") {
		t.Fatal(out)
	}
	send(m, keyEsc)
	if m.top() != p || p.cursor != 0 || p.filter.text != "" {
		t.Fatal("lost original selection")
	}
	send(m, ctrlK)
	typeText(m, "fctr")
	send(m, keyEnter)
	if m.st.project != "facturacion" || len(m.stack) != 1 || file.cfg.DefaultProject != "pagos" {
		t.Fatal("project switch must only affect this session")
	}
	send(m, ctrlK)
	typeText(m, "resumen")
	send(m, keyEnter)
	if !strings.Contains(view(m), "Tu año en Draco") {
		t.Fatal(view(m))
	}
}

func TestExperiencePreferences(t *testing.T) {
	resetTheme(t)
	e := newSettingsApp(t, savedConfig())
	e.toThemes(t)
	for range 5 {
		send(e.m, keyDown)
	}
	typeText(e.m, "mft")
	send(e.m, keyEnter)
	cfg := e.file.cfg
	if cfg.Theme != "jade" || !cfg.ReduceMotion || !cfg.FocusMode || !cfg.HideTips {
		t.Fatalf("preferences were not saved")
	}
	send(e.m, keyEsc)
	if out := view(e.m); strings.Contains(out, "⣿") || strings.Contains(out, "Ctrl+K") || !strings.Contains(out, "Historial") {
		t.Fatal(out)
	}
}

func TestLastPublicationActivity(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 160, 40)
	monday := time.Date(2026, 12, 28, 0, 0, 0, 0, time.FixedZone("local", -5*3600))
	m.st.deps.Now = func() time.Time { return monday.Add(12 * time.Hour) }
	m.st.cfg.DisplayName = "Sol"
	m.st.recent = []history.Entry{{At: monday.UTC(), Updated: true}, {At: monday.Add(-time.Second)}, {At: monday.AddDate(-1, 0, 0)}}
	out := view(m)
	assertFits(t, strings.Split(out, "\n"), 160, 40)
	for _, want := range []string{"Buenas tardes, Sol", "ESTA SEMANA", "0 creados", "1 actualizado"} {
		if !strings.Contains(out, want) {
			t.Fatal(out)
		}
	}
	if out := ansi.Strip((&annual{m.st}).view(80, 24)); !strings.Contains(out, "1 creado   1 actualizado") {
		t.Fatal(out)
	}
}

func TestNotificationExpiry(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 80, 24)
	m.Update(resultMsg{"guardado", false})
	id := expireResult(m.noticeID)
	m.Update(resultMsg{"aviso", true})
	m.Update(id)
	if m.st.result != "aviso" {
		t.Error("old timer cleared a warning")
	}
	m.Update(resultMsg{"guardado", false})
	m.Update(expireResult(m.noticeID))
	if m.st.result != "" {
		t.Error("success did not expire")
	}
}

func TestPublishedShortcuts(t *testing.T) {
	e := newGenerateApp(t, nil)
	opened := ""
	e.m.st.deps.OpenURL = func(url string) error { opened = url; return nil }
	e.toPreview(t, "")
	for range 3 {
		send(e.m, keyEnter)
	}
	p := e.m.top().(*publish)
	if p.res == nil || !strings.Contains(view(e.m), "Tarea enlazada") {
		t.Fatal(view(e.m))
	}
	send(e.m, press('o', "o"))
	if opened == "" || opened != p.res.page.URL {
		t.Error("wrong document opened")
	}
	send(e.m, press('c', "c"))
	if !strings.Contains(view(e.m), "OSC 52") {
		t.Fatal(view(e.m))
	}
	p.publishing = true
	send(e.m, ctrlK)
	if e.m.palette != nil {
		t.Fatal("must not interrupt publication")
	}
}

func TestFileTabScrollIsIndependent(t *testing.T) {
	e := newGenerateApp(t, nil)
	e.toPreview(t, "")
	p := e.m.top().(*preview)
	p.filesView.SetContent(strings.Repeat("archivo\n", 100) + "último")
	send(e.m, tea.KeyPressMsg{Code: tea.KeyTab})
	if !strings.Contains(view(e.m), "0%") {
		t.Fatal(view(e.m))
	}
	send(e.m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if p.filesView.AtTop() || !p.vp.AtTop() {
		t.Fatal("wrong viewport scrolled")
	}
}
