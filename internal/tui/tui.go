package tui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
)

const (
	defaultWidth  = 120
	defaultHeight = 36
	minWidth      = 60
	minHeight     = 16
)

type Key int

const (
	KeyNone Key = iota
	KeyView1
	KeyView2
	KeyView3
	KeyView4
	KeyView5
	KeyView6
	KeyNextView
	KeyPrevView
	KeyDown
	KeyUp
	KeyTop
	KeyBottom
	KeyInspect
	KeyBack
	KeyRefresh
	KeyQuit
)

type RunOptions struct {
	Source      SnapshotSource
	In          io.Reader
	Out         io.Writer
	InitialView ViewID
	Once        bool
	Width       int
	Height      int
	Version     string
}

type Model struct {
	Source          SnapshotSource
	Projection      Projection
	ActiveView      ViewID
	Selected        [viewCount]int
	Inspecting      bool
	InspectorScroll int
	RefreshCount    int
	LastRefreshErr  string
	QuitRequested   bool
	Version         string
}

func NewModel(snap snapshot.Snapshot, source SnapshotSource, version string) *Model {
	return &Model{
		Source:     source,
		Projection: Project(snap),
		ActiveView: ViewOverview,
		Version:    strings.TrimSpace(version),
	}
}

func (m *Model) CurrentRows() []Row {
	if m.ActiveView < 0 || m.ActiveView >= viewCount {
		return nil
	}
	return m.Projection.ViewRows[m.ActiveView]
}

func (m *Model) SelectedRow() (Row, bool) {
	rows := m.CurrentRows()
	if len(rows) == 0 {
		return Row{}, false
	}
	idx := m.Selected[m.ActiveView]
	if idx < 0 {
		idx = 0
	}
	if idx >= len(rows) {
		idx = len(rows) - 1
	}
	return rows[idx], true
}

func (m *Model) SetView(v ViewID) {
	if v < 0 || v >= viewCount {
		return
	}
	if m.ActiveView != v {
		m.ActiveView = v
		m.Inspecting = false
		m.InspectorScroll = 0
		m.clampSelection()
	}
}

func (m *Model) Refresh(ctx context.Context) error {
	if m.Source == nil {
		return nil
	}
	snap, err := m.Source.ReadSnapshot(ctx)
	m.RefreshCount++
	if err != nil {
		m.LastRefreshErr = fmt.Sprintf("Read-only refresh error: %v", err)
		if snap.SchemaVersion == "" {
			repo := m.Projection.Snapshot.Source.Repository
			snap = snapshot.DisconnectedSnapshot(repo, "Read-only refresh failed; source unavailable.")
		}
	} else {
		m.LastRefreshErr = ""
	}
	m.Projection = Project(snap)
	m.clampSelection()
	return err
}

func (m *Model) clampSelection() {
	for v := ViewID(0); v < viewCount; v++ {
		n := len(m.Projection.ViewRows[v])
		if n == 0 {
			m.Selected[v] = 0
			continue
		}
		if m.Selected[v] < 0 {
			m.Selected[v] = 0
		}
		if m.Selected[v] >= n {
			m.Selected[v] = n - 1
		}
	}
	if len(m.CurrentRows()) == 0 {
		m.Inspecting = false
		m.InspectorScroll = 0
	}
}

func (m *Model) HandleKey(ctx context.Context, k Key) bool {
	switch k {
	case KeyQuit:
		m.QuitRequested = true
		return true
	case KeyView1:
		m.SetView(ViewOverview)
	case KeyView2:
		m.SetView(ViewCapsules)
	case KeyView3:
		m.SetView(ViewAgents)
	case KeyView4:
		m.SetView(ViewBlockers)
	case KeyView5:
		m.SetView(ViewSpecs)
	case KeyView6:
		m.SetView(ViewProofs)
	case KeyNextView:
		m.SetView((m.ActiveView + 1) % viewCount)
	case KeyPrevView:
		m.SetView((m.ActiveView + viewCount - 1) % viewCount)
	case KeyDown:
		if m.Inspecting {
			if row, ok := m.SelectedRow(); ok && m.InspectorScroll+1 < len(row.AnchorLines) {
				m.InspectorScroll++
			}
		} else if rows := m.CurrentRows(); len(rows) > 0 && m.Selected[m.ActiveView]+1 < len(rows) {
			m.Selected[m.ActiveView]++
		}
	case KeyUp:
		if m.Inspecting {
			if m.InspectorScroll > 0 {
				m.InspectorScroll--
			}
		} else if m.Selected[m.ActiveView] > 0 {
			m.Selected[m.ActiveView]--
		}
	case KeyTop:
		if m.Inspecting {
			m.InspectorScroll = 0
		} else {
			m.Selected[m.ActiveView] = 0
		}
	case KeyBottom:
		if m.Inspecting {
			if row, ok := m.SelectedRow(); ok && len(row.AnchorLines) > 0 {
				m.InspectorScroll = len(row.AnchorLines) - 1
			}
		} else if rows := m.CurrentRows(); len(rows) > 0 {
			m.Selected[m.ActiveView] = len(rows) - 1
		}
	case KeyInspect:
		if len(m.CurrentRows()) > 0 {
			m.Inspecting = !m.Inspecting
			m.InspectorScroll = 0
		}
	case KeyBack:
		if m.Inspecting {
			m.Inspecting = false
			m.InspectorScroll = 0
		}
	case KeyRefresh:
		_ = m.Refresh(ctx)
	}
	return false
}

func ParseKey(buf []byte) (Key, int) {
	if len(buf) == 0 {
		return KeyNone, 0
	}
	switch buf[0] {
	case '1':
		return KeyView1, 1
	case '2':
		return KeyView2, 1
	case '3':
		return KeyView3, 1
	case '4':
		return KeyView4, 1
	case '5':
		return KeyView5, 1
	case '6':
		return KeyView6, 1
	case '\t', 'l':
		return KeyNextView, 1
	case 'h':
		return KeyPrevView, 1
	case 'j':
		return KeyDown, 1
	case 'k':
		return KeyUp, 1
	case 'g':
		return KeyTop, 1
	case 'G':
		return KeyBottom, 1
	case '\r', '\n', ' ':
		return KeyInspect, 1
	case 0x7f, '\b':
		return KeyBack, 1
	case 'r', 'R':
		return KeyRefresh, 1
	case 'q', 'Q', 0x03:
		return KeyQuit, 1
	case 0x1b:
		if len(buf) >= 3 && buf[1] == '[' {
			switch buf[2] {
			case 'A':
				return KeyUp, 3
			case 'B':
				return KeyDown, 3
			case 'C':
				return KeyNextView, 3
			case 'D':
				return KeyPrevView, 3
			case 'Z':
				return KeyPrevView, 3
			case 'H':
				return KeyTop, 3
			case 'F':
				return KeyBottom, 3
			}
			return KeyNone, 3
		}
		return KeyBack, 1
	default:
		return KeyNone, 1
	}
}

func (m *Model) Render(width, height int) string {
	if width <= 0 {
		width = defaultWidth
	}
	if width < minWidth {
		width = minWidth
	}
	if height <= 0 {
		height = defaultHeight
	}
	if height < minHeight {
		height = minHeight
	}

	p := m.Projection
	src := p.Snapshot.Source
	sum := p.Snapshot.Summary
	rule := strings.Repeat("-", width)

	var out []string
	ver := m.Version
	if ver != "" {
		ver = " " + ver
	}
	header := fmt.Sprintf("DARKMATTER TERMINAL COCKPIT%s | [%s] | [READ-ONLY] | Refreshes: %d", ver, p.SourceBadge, m.RefreshCount)
	out = append(out, clipLine(header, width))

	provLine := fmt.Sprintf("Posture: %s | Freshness: %s | Repo: %s | Head: %s | WM: %s",
		valueOrNA(p.Posture),
		valueOrNA(src.Freshness),
		valueOrNA(src.Repository),
		shortToken(p.ObservedHead, 12),
		valueOrNA(src.Watermark),
	)
	out = append(out, clipLine(provLine, width))

	dimLine := fmt.Sprintf("Dims: activity=%s assurance=%s attention=%s freshness=%s | Gen: %s | Branch: %s",
		valueOrNA(p.Dimensions.Activity),
		valueOrNA(p.Dimensions.Assurance),
		valueOrNA(p.Dimensions.Attention),
		valueOrNA(p.Dimensions.Freshness),
		valueOrNA(p.Snapshot.GeneratedAt),
		clipPlain(valueOrNA(src.Branch), 34),
	)
	out = append(out, clipLine(dimLine, width))

	if m.LastRefreshErr != "" {
		out = append(out, clipLine("ALERT: "+m.LastRefreshErr, width))
	}
	maxNotes := 2
	if m.ActiveView == ViewOverview {
		maxNotes = 3
	}
	for i, note := range p.UncertaintyNotes {
		if i >= maxNotes {
			out = append(out, clipLine(fmt.Sprintf("NOTE: +%d more provenance/uncertainty disclosure(s) in Overview/Inspector", len(p.UncertaintyNotes)-maxNotes), width))
			break
		}
		out = append(out, clipLine("NOTE: "+note, width))
	}

	out = append(out, rule)
	out = append(out, clipLine(m.renderTabBar(width), width))
	out = append(out, rule)

	capsuleCount := 0
	if p.Snapshot.Capsules != nil {
		capsuleCount = len(p.Snapshot.Capsules.Items)
	}
	evSuffix := ""
	if sum.EventCountIsLowerBound {
		evSuffix = "+"
	}
	kpiLine := fmt.Sprintf(
		"Tasks:%d (open:%d prog:%d blk:%d done:%d [ver:%d claimed:%d]) | Leases:act=%d stale=%d | Agents:%d/%d | WS:%d/%d | Cap:%d | Prf:%d | Knw:%d | Att:%d(hum:%d) | Ev:%d%s",
		sum.TasksTotal, sum.TasksOpen, sum.TasksInProgress, sum.TasksBlocked, sum.TasksDone,
		sum.TasksVerifiedDone, sum.TasksClaimedDone,
		sum.TasksActiveLeased, sum.TasksStaleLeased,
		sum.ActiveAgents, len(p.Snapshot.Agents),
		sum.ActiveWorkspaces, len(p.Snapshot.Workspaces),
		capsuleCount, sum.ProofCount, sum.KnowledgeCount,
		len(p.Snapshot.Attention), p.RepositorySummary.HumanAttentionCount,
		sum.EventCount, evSuffix,
	)
	out = append(out, clipLine(kpiLine, width))
	out = append(out, rule)

	footerLines := 3
	bodyBudget := height - len(out) - footerLines
	if bodyBudget < 4 {
		bodyBudget = 4
	}

	rows := m.CurrentRows()
	viewTitle := Views()[m.ActiveView].Label
	if m.Inspecting {
		listBudget := bodyBudget / 2
		if listBudget < 3 {
			listBudget = 3
		}
		inspBudget := bodyBudget - listBudget
		out = append(out, m.renderRowList(viewTitle, rows, width, listBudget)...)
		out = append(out, m.renderInspector(width, inspBudget)...)
	} else {
		out = append(out, m.renderRowList(viewTitle, rows, width, bodyBudget)...)
	}

	out = append(out, rule)
	out = append(out, clipLine("Keys: [1-6/Tab/Shift-Tab] View | [j/k/Arrows] Select | [Enter] Inspect Anchor | [Esc] Close | [r] Refresh (RO) | [q] Quit", width))
	out = append(out, clipLine("Boundary: STRICTLY READ-ONLY · NO COMMANDS · NO CHAT · NO AGENT DISPATCH · NO APPROVALS · NO FILE MUTATIONS", width))

	return strings.Join(out, "\n") + "\n"
}

func (m *Model) renderTabBar(width int) string {
	views := Views()
	parts := make([]string, 0, len(views))
	compact := width < 140
	shortLabels := map[ViewID]string{
		ViewOverview: "Overview",
		ViewCapsules: "Capsules",
		ViewAgents:   "Agents&Custody",
		ViewBlockers: "Blockers&Attn",
		ViewSpecs:    "Specs&Obl",
		ViewProofs:   "Proofs",
	}
	for _, v := range views {
		count := len(m.Projection.ViewRows[v.ID])
		label := v.Label
		if compact {
			label = shortLabels[v.ID]
		}
		if v.ID == m.ActiveView {
			parts = append(parts, fmt.Sprintf("[*%s:%s(%d)*]", v.Key, label, count))
		} else {
			parts = append(parts, fmt.Sprintf("%s:%s(%d)", v.Key, label, count))
		}
	}
	return strings.Join(parts, " | ")
}

func (m *Model) renderRowList(viewTitle string, rows []Row, width, budget int) []string {
	lines := make([]string, 0, budget)
	sel := m.Selected[m.ActiveView]
	heading := fmt.Sprintf("%s (%d item(s))", viewTitle, len(rows))
	if len(rows) > 0 {
		heading = fmt.Sprintf("%s (%d/%d) — press Enter to inspect evidence anchor", viewTitle, sel+1, len(rows))
	}
	lines = append(lines, clipLine(heading, width))

	slotCount := budget - 1
	if slotCount <= 0 {
		return lines
	}
	if len(rows) == 0 {
		lines = append(lines, clipLine("  (no observed records in current read-only snapshot)", width))
		for len(lines) < budget {
			lines = append(lines, "")
		}
		return lines
	}

	start := 0
	if sel >= slotCount {
		start = sel - slotCount + 1
	}
	end := start + slotCount
	if end > len(rows) {
		end = len(rows)
	}

	for i := start; i < end; i++ {
		r := rows[i]
		marker := "  "
		if i == sel {
			marker = "> "
		}
		line := fmt.Sprintf("%s[%-16s] [%-22s] %s | %s",
			marker,
			clipPlain(r.Kind, 16),
			clipPlain(r.Status, 22),
			r.Title,
			r.Meta,
		)
		lines = append(lines, clipLine(line, width))
	}
	for len(lines) < budget {
		lines = append(lines, "")
	}
	return lines
}

func (m *Model) renderInspector(width, budget int) []string {
	lines := make([]string, 0, budget)
	rule := strings.Repeat("=", width)
	lines = append(lines, rule)

	row, ok := m.SelectedRow()
	if !ok {
		lines = append(lines, clipLine("EVIDENCE ANCHOR INSPECTOR (no selection)", width))
		for len(lines) < budget {
			lines = append(lines, "")
		}
		return lines
	}

	title := row.AnchorTitle
	if title == "" {
		title = "Evidence Anchor · " + row.ID
	}
	scrollNote := ""
	if len(row.AnchorLines) > budget-2 && budget > 2 {
		scrollNote = fmt.Sprintf(" [line %d/%d, j/k scroll, Esc close]", m.InspectorScroll+1, len(row.AnchorLines))
	} else {
		scrollNote = " [Esc/Enter close]"
	}
	lines = append(lines, clipLine("INSPECTOR: "+title+scrollNote, width))

	bodySlots := budget - len(lines)
	if bodySlots <= 0 {
		return lines
	}
	start := m.InspectorScroll
	if start < 0 {
		start = 0
	}
	if start >= len(row.AnchorLines) && len(row.AnchorLines) > 0 {
		start = len(row.AnchorLines) - 1
	}
	for i := start; i < len(row.AnchorLines) && len(lines) < budget; i++ {
		lines = append(lines, clipLine("  "+row.AnchorLines[i], width))
	}
	for len(lines) < budget {
		lines = append(lines, "")
	}
	return lines
}

func Run(ctx context.Context, opts RunOptions) error {
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	source := opts.Source
	if source == nil {
		source = FixtureSource{}
	}

	snap, err := source.ReadSnapshot(ctx)
	var refreshErr string
	if err != nil {
		refreshErr = fmt.Sprintf("Initial read-only observation error: %v", err)
		if snap.SchemaVersion == "" {
			snap = snapshot.DisconnectedSnapshot("unconnected", "Unable to read local Decapod store.")
		}
	}

	model := NewModel(snap, source, opts.Version)
	model.LastRefreshErr = refreshErr
	model.SetView(opts.InitialView)

	w, h := resolveDimensions(opts.In, opts.Width, opts.Height)

	if opts.Once {
		_, writeErr := io.WriteString(opts.Out, model.Render(w, h))
		return writeErr
	}

	if opts.In == nil {
		opts.In = os.Stdin
	}

	ttyFile, isTTY := asTTYFile(opts.In)
	if isTTY {
		restore, rawErr := enterCbreakMode(ttyFile)
		if rawErr == nil {
			defer restore()
		}
	}

	renderFrame := func() error {
		cw, ch := resolveDimensions(opts.In, opts.Width, opts.Height)
		frame := model.Render(cw, ch)
		if isTTY {
			frame = "\x1b[2J\x1b[H" + frame
		}
		_, wErr := io.WriteString(opts.Out, frame)
		return wErr
	}

	if err := renderFrame(); err != nil {
		return err
	}

	buf := make([]byte, 32)
	for {
		if ctx.Err() != nil {
			return nil
		}
		n, rErr := opts.In.Read(buf)
		if n > 0 {
			data := buf[:n]
			for len(data) > 0 {
				key, consumed := ParseKey(data)
				if consumed <= 0 {
					consumed = 1
				}
				data = data[consumed:]
				if key == KeyNone {
					continue
				}
				if model.HandleKey(ctx, key) {
					return nil
				}
				if err := renderFrame(); err != nil {
					return err
				}
			}
		}
		if rErr != nil {
			if rErr == io.EOF {
				return nil
			}
			return rErr
		}
	}
}

func asTTYFile(r io.Reader) (*os.File, bool) {
	f, ok := r.(*os.File)
	if !ok {
		return nil, false
	}
	info, err := f.Stat()
	if err != nil {
		return nil, false
	}
	return f, (info.Mode() & os.ModeCharDevice) != 0
}

func enterCbreakMode(f *os.File) (func(), error) {
	saveCmd := exec.Command("stty", "-g")
	saveCmd.Stdin = f
	savedBytes, err := saveCmd.Output()
	if err != nil {
		return func() {}, err
	}
	saved := strings.TrimSpace(string(savedBytes))
	if saved == "" {
		return func() {}, fmt.Errorf("empty stty state")
	}
	rawCmd := exec.Command("stty", "-icanon", "-echo", "min", "1", "time", "0")
	rawCmd.Stdin = f
	if err := rawCmd.Run(); err != nil {
		return func() {}, err
	}
	return func() {
		restoreCmd := exec.Command("stty", saved)
		restoreCmd.Stdin = f
		_ = restoreCmd.Run()
	}, nil
}

func resolveDimensions(in io.Reader, explicitW, explicitH int) (int, int) {
	w, h := explicitW, explicitH
	if w <= 0 {
		if envW, err := strconv.Atoi(strings.TrimSpace(os.Getenv("COLUMNS"))); err == nil && envW > 0 {
			w = envW
		}
	}
	if h <= 0 {
		if envH, err := strconv.Atoi(strings.TrimSpace(os.Getenv("LINES"))); err == nil && envH > 0 {
			h = envH
		}
	}
	if (w <= 0 || h <= 0) && in != nil {
		if f, ok := asTTYFile(in); ok {
			cmd := exec.Command("stty", "size")
			cmd.Stdin = f
			if out, err := cmd.Output(); err == nil {
				fields := bytes.Fields(out)
				if len(fields) == 2 {
					if rows, err := strconv.Atoi(string(fields[0])); err == nil && rows > 0 && h <= 0 {
						h = rows
					}
					if cols, err := strconv.Atoi(string(fields[1])); err == nil && cols > 0 && w <= 0 {
						w = cols
					}
				}
			}
		}
	}
	if w <= 0 {
		w = defaultWidth
	}
	if h <= 0 {
		h = defaultHeight
	}
	return w, h
}

func sanitizeTerminalText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\r' || r == '\n' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func clipLine(s string, width int) string {
	s = sanitizeTerminalText(s)
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	if width <= 3 {
		return string([]rune(s)[:width])
	}
	runes := []rune(s)
	return string(runes[:width-3]) + "..."
}

func clipPlain(s string, max int) string {
	s = sanitizeTerminalText(s)
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + "~"
}
