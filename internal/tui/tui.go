// Package tui is draco's visual mode: screens over the same flows as the
// command mode, with no business logic of its own.
package tui

import (
	"context"
	"io"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/kaelence-01/draco-hq/internal/backlog"
	"github.com/kaelence-01/draco-hq/internal/cli"
	"github.com/kaelence-01/draco-hq/internal/config"
	"github.com/kaelence-01/draco-hq/internal/history"
	"github.com/kaelence-01/draco-hq/internal/profile"
)

// Deps are what the command mode passes in; its tests replace them.
type Deps struct {
	LoadConfig func() (*config.Config, error)
	Version    string
	// LoadFile and SaveConfig change the config: only the file, never the
	// environment, so a token from ATLASSIAN_TOKEN is not written to disk.
	LoadFile   func() (*config.Config, error)
	SaveConfig func(*config.Config) error
	// LoadGtt reads the config of gtt to import it (config.GttConfig); nil
	// never offers it.
	LoadGtt func() (*config.Config, string, error)
	// OpenProfile builds the adapters of a profile (profile.Open).
	OpenProfile func(*config.Config, profile.Options) (*profile.Bundle, error)
	// Scan analyzes one repo for technical debt (backlog.Scan).
	Scan func(context.Context, string, backlog.ScanOptions) (*backlog.Report, error)
	// Now supplies local time for seasonal artwork and the QA report.
	Now func() time.Time
	// CheckUpdate returns a newer published version, or "" (also when the
	// notice is off).
	CheckUpdate func(context.Context) string
	// Commands describe the commands of the command mode, for the command
	// bar; Help is the text of draco help <name>.
	Commands []cli.Command
	Help     func(name string) (string, error)
	// HistoryPath is where the published documents are recorded
	// (history.Path); nil keeps no history and hides it.
	HistoryPath func() (string, error)
	// OpenURL opens a document in the browser or, for Markdown, its program.
	OpenURL func(string) error
}

// Run shows the visual mode on a terminal until the user quits.
func Run(ctx context.Context, d Deps, in io.Reader, out io.Writer) error {
	_, err := tea.NewProgram(newApp(d), tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out)).Run()
	return err
}

// state is what every screen shares: the config and the active choices.
type state struct {
	deps Deps

	cfg             *config.Config // nil when it could not be read
	profile         string         // the active project's, or the default
	tracker, docs   string
	project         string // active project of this session, never saved
	notice          string // a problem with the config, shown on the home screen
	newVersion      string // a newer published version, once CheckUpdate answers
	result          string // what the last action did, above the footer
	resultWarn      bool   // result is a warning, not a success
	historyURL      string
	usedPalette     bool
	usedBar         bool
	mood            string
	frameGeneration int
	startedAt       time.Time
	banner          bool // the frame draws the logo, so the home leaves its own out

	recent    []history.Entry // the published documents, newest first
	recentErr string          // the history could not be read
}

func loadState(d Deps) *state {
	st := &state{deps: d}
	st.load()
	st.loadRecent()
	return st
}

// hasHistory reports whether this session keeps a history.
func (st *state) hasHistory() bool { return st.deps.HistoryPath != nil }

// loadRecent reads the history again.
func (st *state) loadRecent() {
	st.recent, st.recentErr = nil, ""
	if !st.hasHistory() {
		return
	}
	path, err := st.deps.HistoryPath()
	if err == nil {
		st.recent, err = history.Load(path)
	}
	if err != nil {
		st.recentErr = err.Error()
	}
}

// record adds a published document to the history. It runs in a step's
// goroutine, so it only reads deps; the screens read the file again.
func (st *state) record(e history.Entry) error {
	if !st.hasHistory() {
		return nil
	}
	path, err := st.deps.HistoryPath()
	if err != nil {
		return err
	}
	return history.Record(path, e)
}

// forget takes a deleted document out of the history; like record, it only
// reads deps.
func (st *state) forget(e history.Entry) error {
	if !st.hasHistory() {
		return nil
	}
	path, err := st.deps.HistoryPath()
	if err != nil {
		return err
	}
	return history.Remove(path, e)
}

func (st *state) now() time.Time {
	if st.deps.Now == nil {
		return time.Now()
	}
	return st.deps.Now()
}

// load reads the config again; the active project stays while it exists.
func (st *state) load() {
	active := st.project
	st.cfg, st.profile, st.tracker, st.docs, st.project, st.notice = nil, "", "", "", "", ""
	cfg, err := st.deps.LoadConfig()
	if err != nil {
		st.notice = "No se pudo leer la configuración: " + err.Error()
		return
	}
	st.cfg = cfg
	applyTheme(cfg.Theme)
	_, project, _ := cfg.GetProject("")
	if _, ok := cfg.Projects[active]; ok {
		project = active
	}
	st.useProject(project)
}

// useProject makes name the session's project, with its profile.
func (st *state) useProject(name string) {
	st.project, st.profile, st.tracker, st.docs, st.notice = name, "", "", "", ""
	p, profName, err := st.cfg.Profile(st.cfg.ProfileFor("", name))
	if err != nil {
		st.notice = err.Error()
		return
	}
	st.profile, st.tracker, st.docs = profName, p.Tracker.Provider, p.Docs.Provider
	if (st.tracker == "jira" || st.docs == "confluence") && !st.cfg.HasAtlassianCredentials() {
		st.notice = "Falta configurar la conexión con Atlassian: abre Configuración (o corre draco init)"
	}
}

// save changes the config file with change and reads the config again.
func (st *state) save(change func(*config.Config) error) error {
	cfg, err := st.deps.LoadFile()
	if err != nil {
		return err
	}
	if err := change(cfg); err != nil {
		return err
	}
	if err := st.deps.SaveConfig(cfg); err != nil {
		return err
	}
	st.load()
	return nil
}
