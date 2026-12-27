package tui

import (
	"context"
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/kaelence-01/draco-hq/internal/provider"
)

var (
	copyURLKey = key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "copiar URL"))
	openURLKey = key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "abrir"))
	publishKey = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "publicar"))
	homeKey    = key.NewBinding(key.WithKeys("enter", "esc"), key.WithHelp("enter", "volver al inicio"))
	againKey   = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "otro documento"))
)

func copyURL(url string) tea.Cmd {
	return tea.Batch(tea.SetClipboard(url), report("Solicitud de copia enviada a la terminal (OSC 52)", false))
}

type publishedMsg struct {
	owner *publish
	res   *docResult
	err   error
}

// publish confirms and publishes the document. Once publishing starts there
// is no going back: esc would leave a document without its link.
type publish struct {
	openURL    func(string) error
	startedAt  time.Time
	elapsed    time.Duration
	run        docRun
	draft      *docDraft
	sibling    *provider.DocRef // nil for an update
	publishing bool
	res        *docResult
	err        error
	spinner    spinner.Model
	ctx        context.Context
	cancel     context.CancelFunc
}

func newPublish(r docRun, d *docDraft, sibling *provider.DocRef) *publish {
	p := &publish{run: r, draft: d, sibling: sibling, spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot))}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	return p
}

func (p *publish) title() string { return "Publicar" }
func (p *publish) close()        { p.cancel() }

func (p *publish) keys() []key.Binding {
	switch {
	case p.res != nil:
		keys := []key.Binding{homeKey}
		if p.run.about().again != nil {
			keys = append(keys, againKey)
		}
		if p.res.page.URL != "" {
			if p.openURL != nil {
				keys = append(keys, openURLKey)
			}
			keys = append(keys, copyURLKey)
		}
		return keys
	case p.publishing:
		return nil
	}
	return []key.Binding{publishKey}
}

// captures keeps esc while publishing or after it, and q while publishing:
// quitting then could leave a document without its link.
func (p *publish) captures(k tea.KeyPressMsg) bool {
	return (p.publishing || p.res != nil) && key.Matches(k, backKey) || p.publishing && key.Matches(k, exitKey)
}

func (p *publish) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case publishedMsg:
		if msg.owner != p || p.ctx.Err() != nil {
			return p, nil
		}
		p.elapsed = time.Since(p.startedAt)
		p.publishing, p.res, p.err = false, msg.res, msg.err
		if p.res != nil {
			text, warn := p.summary()
			return p, report(text, warn)
		}
	case spinner.TickMsg:
		if !p.publishing {
			return p, nil
		}
		var cmd tea.Cmd
		p.spinner, cmd = p.spinner.Update(msg)
		return p, cmd
	case tea.KeyPressMsg:
		switch {
		case p.res != nil && p.res.page.URL != "" && key.Matches(msg, openURLKey):
			return p, openDocument(p.openURL, p.run.about().noun, p.res.page.URL)
		case p.res != nil && p.res.page.URL != "" && key.Matches(msg, copyURLKey):
			return p, copyURL(p.res.page.URL)
		case p.res != nil && key.Matches(msg, againKey) && p.run.about().again != nil:
			return p, tea.Sequence(toHome, open(p.run.about().again()))
		case p.res != nil && key.Matches(msg, homeKey):
			return p, toHome
		case p.res == nil && !p.publishing && key.Matches(msg, publishKey):
			p.startedAt = time.Now()
			p.publishing, p.err = true, nil
			r, ctx, sibling := p.run, p.ctx, p.sibling
			return p, tea.Batch(p.spinner.Tick, func() tea.Msg {
				res, err := r.publish(ctx, sibling)
				return publishedMsg{owner: p, res: res, err: err}
			})
		}
	}
	return p, nil
}

func (p *publish) view(width, height int) string {
	a := p.run.about()
	field := func(label, v string) string { return faintStyle.Render(label+"  ") + v }
	var action string
	if p.sibling != nil {
		action = "Crear junto a «" + p.sibling.Title + "»"
	} else {
		action = "Actualizar «" + p.draft.replaces.Title + "»"
	}
	lines := []string{field("Título ", p.draft.title), field("Destino", a.dest+" · "+action)}
	if a.issue != "" {
		lines = append(lines, field("Enlace ", "desde "+a.issue+" en "+a.tracker))
	}
	lines = append(lines, "")
	switch {
	case p.publishing:
		lines = append(lines, p.spinner.View()+" Publicando… (no se puede volver hasta que termine)")
	case p.err != nil:
		lines = append(lines, errStyle.Render("✗ "+p.err.Error()), faintStyle.Render("enter lo intenta de nuevo · esc vuelve"))
	case p.res != nil:
		lines = append(lines, p.result()...)
		if a.again != nil {
			lines = append(lines, "", faintStyle.Render("n genera otro documento · enter vuelve al inicio"))
		}
	default:
		lines = append(lines, warnStyle.Render("¿Publicar? enter confirma · esc vuelve sin publicar"))
	}
	lines = append(lines, "", faintStyle.Render("Lo mismo en modo comando:"), "$ "+a.command)
	if width < panelMinWidth {
		return pad(lipgloss.NewStyle().Width(width - 2).Render(lipgloss.JoinVertical(lipgloss.Left, lines...)))
	}
	top := titleLine(boldStyle.Render("Publicar"), a.steps, 4, width-2)
	box := boxStyle.Width(min(width-2, 96)).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
	return lipgloss.NewStyle().Padding(0, 1).Render(lipgloss.JoinVertical(lipgloss.Left, top, "", box))
}

// summary is the line the frame keeps after publishing; it warns when the
// document could not be linked from the task.
func (p *publish) summary() (text string, warn bool) {
	a := p.run.about()
	subject, verb, where := a.issue, "publicado", ""
	if subject == "" {
		subject = a.noun
	}
	if p.res.updated {
		verb = "actualizado"
	}
	switch {
	case p.sibling != nil:
		where = p.sibling.Title
	case p.draft.replaces != nil:
		where = p.draft.replaces.Title
	}
	text = subject + " " + verb + " en «" + where + "»"
	if p.res.linkErr != nil {
		return text + "; sin enlace desde " + a.issue, true
	}
	if p.res.historyErr != nil {
		return text + " · sin registro en el historial", true
	}
	return text, false
}

func (p *publish) result() []string {
	a := p.run.about()
	done := a.noun + " creado"
	if p.res.updated {
		done = a.noun + " actualizado"
	}
	out := []string{okStyle.Bold(true).Render("✓ "+done) + faintStyle.Render(fmt.Sprintf("  ·  %.1f s", p.elapsed.Seconds())), "  " + accentStyle.Render(p.res.page.URL)}
	if a.issue != "" && p.res.linkErr == nil {
		out = append(out, okStyle.Render("✓ ")+"Tarea enlazada")
	}
	if p.res.recorded && p.res.historyErr == nil {
		out = append(out, okStyle.Render("✓ ")+"Historial actualizado")
	}
	if p.res.linkErr != nil {
		out = append(out, "",
			warnStyle.Render("⚠ No se pudo enlazar el documento desde "+a.issue+": "+p.res.linkErr.Error()),
			warnStyle.Render("  Agrégalo a mano en la tarea; si no, el consolidado QA la marcará sin documentación."))
	}
	if p.res.historyErr != nil {
		out = append(out, "", warnStyle.Render("⚠ No se guardó en el historial: "+p.res.historyErr.Error()))
	}
	return out
}
