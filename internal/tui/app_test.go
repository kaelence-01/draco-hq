package tui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/kaelence-01/draco-hq/internal/config"
)

func testConfig() *config.Config {
	return &config.Config{
		AtlassianEmail: "tu@example.test", AtlassianToken: "x", BaseURL: "https://example.test",
		DefaultProject: "pagos",
		Projects:       map[string]*config.ProjectConfig{"pagos": {BackendRepo: "pagos-api"}},
		DefaultProfile: "equipo",
		Profiles: map[string]*config.Profile{"equipo": {
			Tracker: config.ProviderConfig{Provider: "jira"},
			Docs:    config.ProviderConfig{Provider: "confluence", Space: "DEV"},
		}},
	}
}

func newTestApp(t *testing.T, cfg *config.Config, err error, width, height int) *app {
	t.Helper()
	m := newApp(Deps{LoadConfig: func() (*config.Config, error) { return cfg, err }, Version: "v9.9.9"})
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func press(code rune, text string) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Text: text} }

var (
	keyQ     = press('q', "q")
	keyHelp  = press('?', "?")
	keyDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	keyUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEsc}
	keyCtrlC = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
)

// send runs msg through the app and then the messages its commands return,
// the way the Bubble Tea loop would; it reports whether the app quit.
func send(m *app, msg tea.Msg) (quit bool) {
	queue := []tea.Msg{msg}
	for steps := 0; len(queue) > 0 && steps < 500; steps++ {
		msg, queue = queue[0], queue[1:]
		if _, ok := msg.(tea.QuitMsg); ok {
			return true
		}
		_, cmd := m.Update(msg)
		queue = append(queue, run(cmd)...)
	}
	return false
}

// run returns what cmd answers, opening batches and sequences. A command that
// does not answer at once, like a cursor blink, is dropped.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeFor[tea.Cmd]() {
			var out []tea.Msg
			for i := range v.Len() {
				out = append(out, run(v.Index(i).Interface().(tea.Cmd))...)
			}
			return out
		}
		if msg == nil {
			return nil
		}
		return []tea.Msg{msg}
	case <-time.After(20 * time.Millisecond):
		return nil
	}
}

// typeText sends s one key at a time.
func typeText(m *app, s string) {
	for _, r := range s {
		send(m, press(r, string(r)))
	}
}

func view(m *app) string { return ansi.Strip(m.View().Content) }

// headerLine is the line of the frame with the path of open screens.
func headerLine(out string) string { return strings.SplitN(out, "\n", 2)[0] }

// squash joins the words of s with single spaces, for the columns of the full help.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }

func TestHomeShowsLogoMenuAndFrame(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	out := view(m)
	for _, want := range []string{
		"⣿⣦⣽", "d r a c o", "draco v9.9.9", "perfil: equipo (jira → confluence)", "proyecto: pagos",
		"▸ Generar documento de despliegue", "Proyectos", "Consolidado QA", "Backlog técnico",
		"Lee la tarea", "$ draco g -i OPS-7 -b a1b2c3d", "1-7 abrir directo", "? más",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en la pantalla:\n%s", want, out)
		}
	}
	if strings.Contains(out, "⚠") || strings.Contains(headerLine(out), "›") || strings.Contains(out, "q salir") {
		t.Errorf("con la config completa no hay avisos, la principal no lleva ruta y q salir está en la ayuda completa:\n%s", out)
	}
	if lines := strings.Split(out, "\n"); len(lines) != 30 {
		t.Errorf("la pantalla ocupa %d líneas, se esperaban 30", len(lines))
	}
}

func TestPanelFollowsTheMenu(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	send(m, keyDown)
	send(m, keyDown)
	out := view(m)
	for _, want := range []string{"▸ Consolidado QA", "$ draco qa -s 12 -m Pagos"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en el panel:\n%s", want, out)
		}
	}
	for range 4 {
		send(m, keyUp)
	}
	out = view(m)
	if !strings.Contains(out, "▸ Configuración") || !strings.Contains(out, "$ draco init") || strings.Contains(out, "Todavía no está") {
		t.Errorf("Configuración tiene pantalla y muestra su comando:\n%s", out)
	}
	withFutureItem(m)
	send(m, keyDown)
	send(m, keyDown)
	out = view(m)
	for _, want := range []string{"▸ Función futura", "Todavía no está en el modo", "$ draco futura -x 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en el panel:\n%s", want, out)
		}
	}
}

// withFutureItem adds a function that has no screen yet.
func withFutureItem(m *app) {
	h := m.stack[0].(*home)
	h.items = append(h.items, menuItem{label: "Función futura", example: "draco futura -x 1", desc: "Llega después."})
}

func TestWithoutRoomForThePanelTheTextGoesUnderTheMenu(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 80, 30)
	withFutureItem(m)
	out := view(m)
	if strings.Contains(out, "╭") || !strings.Contains(out, "$ draco g -i OPS-7") || strings.Contains(out, "draco futura") || strings.Contains(out, "Desde la tarea") {
		t.Errorf("sin panel ni descripciones, bajo el menú va el texto y el comando de la opción elegida:\n%s", out)
	}
	send(m, keyUp)
	out = view(m)
	for _, want := range []string{"8 ▸ Función futura", "Llega después.", "Todavía no está en el modo visual.", "$ draco futura -x 1"} {
		if !strings.Contains(out, want) {
			t.Errorf("una función sin pantalla lo dice bajo el menú, con su comando: falta %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "draco g -i") {
		t.Errorf("solo se muestra la opción elegida:\n%s", out)
	}
}

func TestNewVersionNotice(t *testing.T) {
	for _, latest := range []string{"v9.9.10", ""} {
		m := newApp(Deps{
			LoadConfig:  func() (*config.Config, error) { return testConfig(), nil },
			Version:     "v9.9.9",
			CheckUpdate: func(context.Context) string { return latest },
		})
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
		if strings.Contains(view(m), "disponible") {
			t.Fatal("hasta que la consulta responde no hay aviso")
		}
		for _, msg := range run(m.Init()) {
			send(m, msg)
		}
		out := view(m)
		shown := strings.Contains(out, "draco v9.9.9 · v9.9.10 disponible") && strings.Contains(out, "Nueva versión v9.9.10 (tienes v9.9.9): sal con q y corre draco update")
		if latest != "" && !shown {
			t.Errorf("con versión nueva, la cabecera y la principal la muestran:\n%s", out)
		}
		if latest == "" && strings.Contains(out, "Nueva versión") {
			t.Errorf("sin versión nueva no hay aviso:\n%s", out)
		}
	}
	if newTestApp(t, testConfig(), nil, 80, 30).checkUpdate() != nil {
		t.Error("sin CheckUpdate no se consulta nada")
	}
}

func TestNarrowTerminalShowsPlainName(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, logoWidth+3, 24)
	out := view(m)
	if strings.Contains(out, "⣿") || !strings.Contains(out, "draco") {
		t.Errorf("en una terminal angosta va el nombre sin el dragón:\n%s", out)
	}
}

func TestNothingRenderedBeforeTheSize(t *testing.T) {
	m := newApp(Deps{LoadConfig: func() (*config.Config, error) { return testConfig(), nil }})
	if got := m.View().Content; got != "" {
		t.Errorf("sin tamaño no se dibuja nada, se obtuvo %q", got)
	}
	if !m.View().AltScreen {
		t.Error("la TUI usa la pantalla alternativa")
	}
}

func TestMenuMovesAndPointsToTheCommand(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	withFutureItem(m)
	send(m, keyUp)
	if out := view(m); !strings.Contains(out, "▸ Función futura") {
		t.Fatalf("subir desde el primero va al último:\n%s", out)
	}
	send(m, keyEnter)
	if out := view(m); !strings.Contains(out, "«Función futura» todavía no está en el modo visual: usa draco futura") {
		t.Errorf("una función sin pantalla indica su comando:\n%s", out)
	}
	send(m, keyDown)
	if out := view(m); strings.Contains(out, "todavía no está") {
		t.Errorf("moverse borra el aviso:\n%s", out)
	}
}

func TestQuitKeys(t *testing.T) {
	for name, k := range map[string]tea.KeyPressMsg{"q": keyQ, "ctrl+c": keyCtrlC} {
		if !send(newTestApp(t, testConfig(), nil, 100, 30), k) {
			t.Errorf("%s sale desde la pantalla principal", name)
		}
	}
	if send(newTestApp(t, testConfig(), nil, 100, 30), keyEsc) {
		t.Error("esc en la pantalla principal no sale")
	}
}

func TestQuitFromAnyScreenUnlessItTakesQ(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	f := &fakeScreen{}
	send(m, openMsg{f})
	send(m, keyHelp)
	if full := squash(view(m)); !strings.Contains(full, "q salir") || !strings.Contains(full, "ctrl+c salir") {
		t.Errorf("la ayuda completa ofrece q y ctrl+c:\n%s", full)
	}

	f.capture = true
	if full := squash(view(m)); strings.Contains(full, "q salir") || !strings.Contains(full, "ctrl+c salir") {
		t.Errorf("si la pantalla se queda con q, la ayuda solo ofrece ctrl+c:\n%s", full)
	}
	if send(m, keyQ) || f.closed || len(f.got) != 1 {
		t.Errorf("q va a la pantalla que la captura, sin salir: %v", f.got)
	}

	f.capture = false
	if !send(m, keyQ) || !f.closed {
		t.Error("q sale desde cualquier pantalla y la cierra antes, como ctrl+c")
	}
}

func TestHelpToggle(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	short := view(m)
	send(m, keyHelp)
	if full := view(m); full == short || !strings.Contains(full, "subir") || !strings.Contains(squash(full), "q salir") || !strings.Contains(squash(full), "ctrl+c salir") {
		t.Errorf("? muestra la ayuda completa:\n%s", full)
	}
}

type fakeScreen struct {
	got     []tea.Msg
	capture bool
	closed  bool
}

func (f *fakeScreen) title() string                        { return "Pantalla de prueba" }
func (f *fakeScreen) update(msg tea.Msg) (screen, tea.Cmd) { f.got = append(f.got, msg); return f, nil }
func (f *fakeScreen) view(int, int) string                 { return "pantalla de prueba" }
func (f *fakeScreen) keys() []key.Binding                  { return nil }
func (f *fakeScreen) captures(tea.KeyPressMsg) bool        { return f.capture }
func (f *fakeScreen) close()                               { f.closed = true }

func TestStackOpensAndGoesBack(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	f := &fakeScreen{}
	send(m, openMsg{f})
	out := view(m)
	if !strings.Contains(out, "pantalla de prueba") || !strings.Contains(out, "esc volver") || !strings.Contains(out, "Inicio › Pantalla de prueba") {
		t.Fatalf("la pantalla abierta se dibuja dentro del marco, con su ruta y esc:\n%s", out)
	}
	send(m, press('x', "x"))
	if len(f.got) != 1 {
		t.Errorf("las teclas van a la pantalla de arriba: %v", f.got)
	}
	send(m, keyEsc)
	if out := view(m); !strings.Contains(out, "Generar documento") || strings.Contains(out, "esc volver") {
		t.Errorf("esc vuelve a la principal:\n%s", out)
	}
	if !f.closed {
		t.Error("al cerrar una pantalla se le avisa, para que cancele sus pasos")
	}
}

func TestScreenCapturesGlobalKeys(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	f := &fakeScreen{capture: true}
	send(m, openMsg{f})
	if out := view(m); strings.Contains(out, "esc volver") || strings.Contains(out, "? más") {
		t.Errorf("el pie no ofrece las teclas que la pantalla captura:\n%s", out)
	}
	send(m, keyHelp)
	send(m, keyEsc)
	if len(m.stack) != 2 || m.help.ShowAll || len(f.got) != 2 {
		t.Errorf("? y esc van a la pantalla que los captura: pila %d, ayuda %v, recibidas %v", len(m.stack), m.help.ShowAll, f.got)
	}
	if !send(m, keyCtrlC) {
		t.Error("ctrl+c sale aunque la pantalla capture las teclas")
	}
}

// moreScreen has keys that only the full help shows.
type moreScreen struct{ fakeScreen }

func (*moreScreen) keys() []key.Binding {
	return []key.Binding{key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "principal"))}
}

func (*moreScreen) moreKeys() []key.Binding {
	return []key.Binding{key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "secundaria"))}
}

func TestFrameUsesTheWholeTerminal(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {160, 40}} {
		m := newTestApp(t, testConfig(), nil, size[0], size[1])
		send(m, openMsg{&fakeScreen{}})
		send(m, openMsg{&fakeScreen{}})
		lines := strings.Split(view(m), "\n")
		if len(lines) != size[1] {
			t.Errorf("%dx%d: la pantalla ocupa %d líneas", size[0], size[1], len(lines))
		}
		rule, body := 1, 2
		if m.hasRoomForBanner() {
			rule, body = len(logoLines), len(logoLines)+1
			header := strings.Join(lines[:rule], "\n")
			if !strings.Contains(header, "draco v9.9.9") || !strings.Contains(header, "Inicio › Pantalla de prueba › Pantalla de prueba") {
				t.Errorf("%dx%d: con el logo, la versión y la ruta van a su lado:\n%s", size[0], size[1], header)
			}
		} else if !strings.Contains(lines[0], "draco v9.9.9 │ Inicio › Pantalla de prueba › Pantalla de prueba") {
			t.Errorf("%dx%d: la cabecera es una línea con la ruta:\n%s", size[0], size[1], lines[0])
		}
		if !strings.HasPrefix(lines[rule], "──") || !strings.Contains(lines[body], "pantalla de prueba") {
			t.Errorf("%dx%d: la raya cierra la cabecera y el cuerpo empieza bajo ella:\n%s\n%s", size[0], size[1], lines[rule], lines[body])
		}
		last := lines[len(lines)-1]
		if !strings.Contains(last, "esc volver") || !strings.Contains(last, "? más") || strings.Contains(last, "ctrl+c") {
			t.Errorf("%dx%d: el pie lleva esc y ? más, y ctrl+c solo está en la ayuda completa: %q", size[0], size[1], last)
		}
	}
}

func TestHeaderGivesWayFromTheRight(t *testing.T) {
	deep := func(m *app) {
		for _, title := range []string{"Generar documento", "Commits de OPS-7", "Preparar documento", "Vista previa", "Ubicación", "Publicar"} {
			send(m, openMsg{&titled{name: title}})
		}
	}
	const path = "Inicio › Generar documento › Commits de OPS-7 › Preparar documento › Vista previa › Ubicación › Publicar"
	cases := []struct {
		width         int
		want, notWant []string
	}{
		{200, []string{path, "perfil: equipo (jira → confluence)  proyecto: pagos"}, nil},
		{150, []string{path, "proyecto: pagos"}, []string{"perfil:"}},
		{110, []string{"… › Commits de OPS-7 › Preparar documento › Vista previa › Ubicación › Publicar"}, []string{"Inicio", "proyecto:"}},
		{30, []string{"… › Publicar"}, []string{"Inicio"}},
	}
	for _, c := range cases {
		m := newTestApp(t, testConfig(), nil, c.width, 24)
		deep(m)
		line := strings.Split(view(m), "\n")[0]
		for _, want := range c.want {
			if !strings.Contains(line, want) {
				t.Errorf("a %d columnas falta %q en la cabecera: %q", c.width, want, line)
			}
		}
		for _, not := range c.notWant {
			if strings.Contains(line, not) {
				t.Errorf("a %d columnas sobra %q en la cabecera: %q", c.width, not, line)
			}
		}
		if w := ansi.StringWidth(line); w > c.width {
			t.Errorf("a %d columnas la cabecera mide %d", c.width, w)
		}
	}
}

// titled is a screen with a given title.
type titled struct {
	fakeScreen
	name string
}

func (s *titled) title() string { return s.name }

func TestFooterShowsMainKeysAndTheFullHelpAll(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	send(m, openMsg{&moreScreen{}})
	lines := strings.Split(view(m), "\n")
	short := lines[len(lines)-1]
	if !strings.Contains(short, "a principal") || !strings.Contains(short, "? más") || strings.Contains(short, "secundaria") || strings.Contains(short, "ctrl+c") {
		t.Errorf("el pie compacto lleva las teclas principales y ? más: %q", short)
	}
	send(m, keyHelp)
	full := view(m)
	for _, want := range []string{"a principal", "b secundaria", "esc volver", "? menos", "ctrl+c salir"} {
		if !strings.Contains(squash(full), want) {
			t.Errorf("la ayuda completa no pierde ninguna tecla: falta %q\n%s", want, full)
		}
	}
	if got := len(strings.Split(full, "\n")); got != 30 {
		t.Errorf("con la ayuda completa la pantalla sigue en 30 líneas: %d", got)
	}
	send(m, keyHelp)
	if out := view(m); strings.Contains(out, "secundaria") {
		t.Errorf("? otra vez vuelve al pie compacto:\n%s", out)
	}
}

func TestResultLineStaysAboveTheFooter(t *testing.T) {
	m := newTestApp(t, testConfig(), nil, 100, 30)
	if strings.Contains(view(m), "OPS-7 publicado") {
		t.Fatal("sin acción no hay línea de resultado")
	}
	send(m, resultMsg{text: "OPS-7 publicado en «Despliegues»"})
	send(m, openMsg{&fakeScreen{}})
	lines := strings.Split(view(m), "\n")
	n := len(lines)
	if !strings.Contains(lines[n-3], "✓ OPS-7 publicado en «Despliegues»") || !strings.HasPrefix(lines[n-2], "──") || len(lines) != 30 {
		t.Errorf("el resultado va sobre la raya del pie y la pantalla sigue en 30 líneas:\n%s", strings.Join(lines[n-4:], "\n"))
	}
	send(m, keyEsc)
	send(m, resultMsg{text: "sin enlace", warn: true})
	if out := view(m); !strings.Contains(out, "⚠ sin enlace") || strings.Contains(out, "✓ OPS-7") {
		t.Errorf("el resultado nuevo reemplaza al anterior y el aviso lleva ⚠:\n%s", out)
	}
}

func TestConfigProblemsAreShown(t *testing.T) {
	cases := []struct {
		name string
		cfg  *config.Config
		err  error
		want string
	}{
		{"sin config", &config.Config{}, nil, "abre Configuración (o corre draco init)"},
		{"config inválida", nil, errors.New("yaml: línea 3"), "No se pudo leer la configuración: yaml: línea 3"},
		{"varios perfiles", &config.Config{Profiles: map[string]*config.Profile{"a": {}, "b": {}}}, nil, "ninguno por defecto"},
	}
	for _, c := range cases {
		out := view(newTestApp(t, c.cfg, c.err, 120, 30))
		if !strings.Contains(out, "⚠") || !strings.Contains(out, c.want) {
			t.Errorf("%s: falta el aviso %q:\n%s", c.name, c.want, out)
		}
	}

	local := &config.Config{DefaultProfile: "local", Profiles: map[string]*config.Profile{"local": {
		Tracker: config.ProviderConfig{Provider: "jira"}, Docs: config.ProviderConfig{Provider: "markdown", Path: "docs"},
	}}}
	if out := view(newTestApp(t, local, nil, 120, 30)); !strings.Contains(out, "abre Configuración") {
		t.Errorf("Jira sin credenciales también pide draco init:\n%s", out)
	}
}
