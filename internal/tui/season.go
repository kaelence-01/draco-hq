package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// The ornament occupies the three rows above the name. The greeting fits
// beside the dragon's neck, keeping the banner and menu the same size.
type celebration struct {
	ornament [3]string
	greeting string
}

func celebrationOn(day time.Time) celebration {
	switch day.Month() {
	case time.December:
		if day.Day() <= 25 {
			greeting := "¡Felices fiestas!"
			if day.Day() >= 24 {
				greeting = "¡Feliz Navidad!"
			}
			return celebration{
				ornament: [3]string{
					warnStyle.Bold(true).Render("★"),
					okStyle.Render("▲"),
					okStyle.Render("▲▲▲"),
				},
				greeting: greeting,
			}
		}
		greeting := fmt.Sprintf("%d días para %d", 32-day.Day(), day.Year()+1)
		if day.Day() == 31 {
			midnight := time.Date(day.Year()+1, time.January, 1, 0, 0, 0, 0, day.Location())
			seconds := midnight.Unix() - day.Unix()
			greeting = fmt.Sprintf("%02d:%02d:%02d → %d", seconds/3600, seconds/60%60, seconds%60, midnight.Year())
		}
		return celebration{ornament: fireworks(day), greeting: greeting}
	case time.January:
		switch {
		case day.Day() == 1:
			return celebration{
				ornament: confetti(day),
				greeting: fmt.Sprintf("¡Feliz %d!", day.Year()),
			}
		case day.Day() <= 5:
			return celebration{
				ornament: [3]string{
					warnStyle.Render("✦"),
					accentStyle.Render("·  ★  ·"),
					warnStyle.Render("✧   ✧"),
				},
				greeting: fmt.Sprintf("¡Bienvenido %d!", day.Year()),
			}
		case day.Day() == 6:
			gold := warnStyle.Bold(true)
			return celebration{
				ornament: [3]string{
					gold.Render("✦  ★  ✦"),
					gold.Render(`\_/ \_/`),
					gold.Render("╘═══╛"),
				},
				greeting: "¡Felices Reyes!",
			}
		}
	}
	return celebration{}
}

const frameInterval = time.Second / 4

// Derive frames from the clock so delayed redraws never accumulate drift.
func frameAt(now time.Time) int {
	return now.Nanosecond() / int(frameInterval)
}

func fireworks(now time.Time) [3]string {
	switch frameAt(now) {
	case 0:
		return [3]string{"", "", accentStyle.Render("↑")}
	case 1:
		return [3]string{"", warnStyle.Bold(true).Render("✦"), ""}
	case 2:
		return [3]string{
			accentStyle.Render(`\ | /`),
			warnStyle.Bold(true).Render("─ ✦ ─"),
			accentStyle.Render(`/ | \`),
		}
	default:
		return [3]string{faintStyle.Render("·     ·"), accentStyle.Render("·       ·"), faintStyle.Render("·     ·")}
	}
}

func confetti(now time.Time) [3]string {
	pieces := [4]string{
		warnStyle.Render("✦    · "),
		okStyle.Render("  /   +"),
		accentStyle.Render("·   ✧  "),
		warnStyle.Render(" +   / "),
	}
	var rows [3]string
	for i := range rows {
		rows[i] = pieces[(i+len(pieces)-frameAt(now))%len(pieces)]
	}
	return rows
}

type seasonTickMsg struct{ generation int }

// Static artwork only needs a redraw at local midnight.
func (st *state) nextFrame() tea.Cmd {
	generation := st.frameGeneration
	tick := func(time.Time) tea.Msg { return seasonTickMsg{generation} }
	now := st.now()
	elapsed := now.Sub(st.startedAt)
	if st.motion() && elapsed < 500*time.Millisecond {
		return tea.Tick(100*time.Millisecond, tick)
	}
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	if st.motion() && ((now.Month() == time.December && now.Day() >= 26) ||
		(now.Month() == time.January && now.Day() == 1)) {
		next = now.Truncate(frameInterval).Add(frameInterval)
	}
	if !st.focused() && !st.motion() && now.Month() == time.December && now.Day() == 31 {
		next = now.Truncate(time.Second).Add(time.Second)
	}
	// Recheck preferences and wake up for the next blink outside the holidays.
	if st.motion() {
		cycle := now.Truncate(8 * time.Second)
		blink := cycle.Add(8 * time.Second)
		if now.Sub(cycle) < frameInterval {
			blink = cycle.Add(frameInterval)
		}
		if blink.Before(next) {
			next = blink
		}
	}
	return tea.Tick(next.Sub(now), tick)
}

func (st *state) compactLogo(width int) string {
	name := logoStyle.Render("draco")
	c := st.celebration()
	if c.greeting != "" && lipgloss.Width(name)+3+lipgloss.Width(c.greeting) <= width-2 {
		return name + warnStyle.Render(" ✦ "+c.greeting)
	}
	return name
}

func (st *state) logo(width int) string {
	if width < logoWidth+4 {
		return st.compactLogo(width)
	}
	c := st.celebration()
	if c.greeting == "" && st.mood == "" && st.startedAt.IsZero() {
		return logo(width)
	}
	lines := make([]string, len(logoLines))
	for i, line := range logoLines {
		lines[i] = st.dragonLine(i, line)
	}
	if c.greeting == "" {
		return strings.Join(lines, "\n")
	}
	lines[0] += faintStyle.Render("     ·     *")
	lines[1] += accentStyle.Render("     ✧")
	for i, art := range c.ornament {
		// Center above the 'a' in d r a c o.
		lines[i] = padRight(lines[i], logoWidth-5-lipgloss.Width(art)/2) + art
	}
	last := len(lines) - 1
	lines[last] = padRight(lines[last], logoWidth-lipgloss.Width(c.greeting)) + warnStyle.Bold(true).Render(c.greeting)
	return strings.Join(lines, "\n")
}
