package tui

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/rivo/uniseg"
)

func interactive(o RunOptions) bool {
	in, ok := o.In.(*os.File)
	out, outputFile := o.Out.(*os.File)
	return ok && outputFile && term.IsTerminal(in.Fd()) && term.IsTerminal(out.Fd())
}

func runScreen(ctx context.Context, m *Model, o RunOptions) error {
	s := &screen{Model: m, ctx: ctx, w: defaultWidth, h: defaultHeight}
	_, err := tea.NewProgram(s, tea.WithContext(ctx), tea.WithInput(o.In), tea.WithOutput(o.Out), tea.WithAltScreen()).Run()
	return err
}

type screen struct {
	*Model
	ctx       context.Context
	w, h      int
	query     string
	searching bool
	origin    int
}

func (s *screen) Init() tea.Cmd { return nil }

// Keep selection in projection coordinates. Search never replaces the underlying snapshot.
func (s *screen) matches() []int {
	var result []int
	q := strings.ToLower(s.query)
	for i, r := range s.CurrentRows() {
		if q == "" || strings.Contains(strings.ToLower(r.Title+" "+r.ID+" "+r.Status+" "+r.Meta), q) {
			result = append(result, i)
		}
	}
	return result
}

func (s *screen) move(k Key) {
	ids := s.matches()
	if len(ids) == 0 {
		return
	}
	pos := 0
	for i, id := range ids {
		if id == s.Selected[s.ActiveView] {
			pos = i
			break
		}
	}
	switch k {
	case KeyDown:
		pos++
	case KeyUp:
		pos--
	case KeyTop:
		pos = 0
	case KeyBottom:
		pos = len(ids) - 1
	}
	s.Selected[s.ActiveView] = ids[max(0, min(pos, len(ids)-1))]
}

func (s *screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch e := msg.(type) {
	case tea.WindowSizeMsg:
		s.w, s.h = e.Width, e.Height
	case tea.KeyMsg:
		if e.Type == tea.KeyCtrlC {
			return s, tea.Quit
		}
		if s.searching {
			switch e.Type {
			case tea.KeyEsc:
				s.Selected[s.ActiveView] = s.origin
				s.searching = false
				s.query = ""
				return s, nil
			case tea.KeyEnter:
				s.searching = false
				return s, nil
			case tea.KeyBackspace:
				s.query = dropLast(s.query)
			case tea.KeySpace:
				s.query += " "
			case tea.KeyRunes:
				s.query += sanitizeTerminalText(string(e.Runes))
			}
			s.query = ansi.Truncate(s.query, 96, "")
			s.move(KeyTop)
			return s, nil
		}
		var k Key
		switch e.String() {
		case "/":
			s.searching = true
			s.query = ""
			s.origin = s.Selected[s.ActiveView]
			s.Inspecting = false
			return s, nil
		case "esc", "backspace":
			if !s.Inspecting {
				s.query = ""
			}
			k = KeyBack
		case "left", "shift+tab":
			k = KeyPrevView
		case "right", "tab":
			k = KeyNextView
		case "up":
			k = KeyUp
		case "down":
			k = KeyDown
		case "home":
			k = KeyTop
		case "end":
			k = KeyBottom
		case "enter", " ":
			k = KeyInspect
		default:
			if e.Type == tea.KeyRunes && !e.Paste && !e.Alt && len(e.Runes) == 1 {
				k, _ = ParseKey([]byte(string(e.Runes)))
			}
		}
		if !s.Inspecting && (k == KeyDown || k == KeyUp || k == KeyTop || k == KeyBottom) {
			s.move(k)
			return s, nil
		}
		if k == KeyInspect && len(s.matches()) == 0 {
			return s, nil
		}
		before := s.ActiveView
		if s.HandleKey(s.ctx, k) {
			return s, tea.Quit
		}
		if before != s.ActiveView {
			s.query = ""
		}
		if k == KeyRefresh {
			s.Inspecting = false
			s.InspectorScroll = 0
			s.move(KeyNone)
		}
	}
	return s, nil
}

func dropLast(text string) string {
	g := uniseg.NewGraphemes(text)
	start := 0
	for g.Next() {
		start, _ = g.Positions()
	}
	return text[:start]
}

var (
	fire  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF885D")).Bold(true)
	dim   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9AAAC4"))
	mint  = lipgloss.NewStyle().Foreground(lipgloss.Color("#55DAC6")).Bold(true)
	focus = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFF4E8")).Background(lipgloss.Color("#423046")).Bold(true)
)

func fit(text string, w int) string {
	return ansi.Truncate(sanitizeTerminalText(text), max(0, w), "…")
}

func (s *screen) View() string {
	w, h := s.w, s.h
	if w < 1 || h < 1 {
		return ""
	}
	if w < 32 || h < 9 {
		return ansi.Truncate("Darkmatter · enlarge window · q quit", w, "")
	}
	p := s.Projection
	src := p.Snapshot.Source
	header := fire.Render(" ◉ DARKMATTER ") + fit(src.Repository, w-15)
	meta := mint.Render(" "+fit(p.SourceBadge, w-2)) + "  " + dim.Render(fit(p.ObservedHead, w)+"  ·  READ ONLY")
	tabs := ""
	for i, name := range []string{"Overview", "Capsules", "Agents", "Blockers", "Specs", "Proofs", "Briefing"} {
		label := fmt.Sprintf(" %d %s ", i+1, name)
		if ViewID(i) == s.ActiveView {
			tabs += focus.Render("›" + label)
		} else {
			tabs += dim.Render(label)
		}
	}
	if lipgloss.Width(tabs) > w {
		tabs = fire.Render(fmt.Sprintf(" ‹ %d/%d  %s ›", s.ActiveView+1, len(Views()), Views()[s.ActiveView].Label))
	}
	ids := s.matches()
	current := s.Selected[s.ActiveView]
	index := -1
	for i, id := range ids {
		if id == current {
			index = i
			break
		}
	}
	wide := w >= 88
	left := w
	if wide {
		left = w * 45 / 100
	}
	right := w
	if wide {
		right = w - left - 3
	}
	budget := h - 7
	start := max(0, min(index-budget/2, len(ids)-budget))
	rows := s.CurrentRows()
	list := []string{}
	for _, id := range ids[start:min(len(ids), start+budget)] {
		r := rows[id]
		title := r.Title
		if title == "" {
			title = r.ID
		}
		label := fit(title, left-3)
		if id == current {
			list = append(list, focus.Width(left).Render(" ▸ "+label))
		} else {
			list = append(list, "   "+label)
		}
	}
	if len(ids) == 0 {
		list = append(list, dim.Render(" No matching records"))
	}
	detail := []string{}
	if row, ok := s.SelectedRow(); ok && index >= 0 {
		detail = append(detail, fire.Render(" "+fit(row.AnchorTitle, right-1)), mint.Render(" "+fit(row.Status+"  "+row.Meta, right-1)))
		for _, line := range row.AnchorLines[min(s.InspectorScroll, len(row.AnchorLines)):] {
			detail = append(detail, " "+fit(line, right-1))
			if len(detail) >= budget {
				break
			}
		}
	}
	bar := strings.Repeat("─", w)
	status := fmt.Sprintf(" %d/%d  ·  refresh %d", index+1, len(ids), s.RefreshCount)
	if s.Inspecting {
		status += "  ·  INSPECT"
	}
	if s.query != "" || s.searching {
		status = " /" + s.query + fmt.Sprintf("   %d matches", len(ids))
	}
	if s.LastRefreshErr != "" && !s.searching {
		status = " " + fit(s.LastRefreshErr, w-1)
	}
	lines := []string{header, meta, tabs, dim.Render(bar)}
	for i := 0; i < budget; i++ {
		a, b := "", ""
		if i < len(list) {
			a = list[i]
		}
		if i < len(detail) {
			b = detail[i]
		}
		if wide {
			a += strings.Repeat(" ", max(0, left-lipgloss.Width(a))) + dim.Render(" │ ") + b
		} else if s.Inspecting {
			a = b
		}
		lines = append(lines, a)
	}
	help := " ↑↓ move   ←→ views   / search   enter inspect   esc back   r refresh   q quit"
	if w < lipgloss.Width(help) {
		help = " ↑↓  tab  /  enter  esc  r  q"
	}
	if s.searching {
		help = " enter apply   esc cancel"
	}
	lines = append(lines, dim.Render(bar), mint.Render(status), dim.Render(help))
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, w, "")
	}
	return strings.Join(lines, "\n")
}
