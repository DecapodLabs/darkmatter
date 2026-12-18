package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/DecapodLabs/darkmatter/internal/snapshot"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestWorkspaceKeysAndBounds(t *testing.T) {
	m := NewModel(snapshot.FixtureSnapshot(), FixtureSource{}, "test")
	s := &screen{Model: m, ctx: context.Background()}
	key := func(k tea.KeyType) { s.Update(tea.KeyMsg{Type: k}) }
	text := func(r string) { s.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(r)}) }
	text("2")
	if m.ActiveView != ViewCapsules {
		t.Fatal("tab")
	}
	m.Projection.ViewRows[ViewCapsules] = []Row{{Title: "Initial"}, {Title: "東京 🦀", AnchorTitle: "details", AnchorLines: []string{"proof\x1b[2J"}}}
	key(tea.KeyDown)
	text("/")
	text("東京")
	key(tea.KeyEnter)
	key(tea.KeyEnter)
	if !s.Inspecting || len(s.matches()) != 1 || s.Selected[ViewCapsules] != 1 {
		t.Fatal("search & inspect")
	}
	for _, size := range [][2]int{{136, 36}, {88, 16}, {44, 12}, {32, 9}, {12, 3}} {
		s.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		frame := s.View()
		if strings.Contains(frame, "\x1b[2J") || strings.Count(frame, "\n") >= size[1] {
			t.Fatalf("unsafe or too tall %q", frame)
		}
		for _, line := range strings.Split(frame, "\n") {
			if ansi.StringWidth(line) > size[0] {
				t.Errorf("row exceeds width %d: %q", size[0], line)
			}
		}
		if size[0] >= 32 && !strings.Contains(frame, "details") {
			t.Fatalf("lost detail %s", frame)
		}
	}
	key(tea.KeyEsc)
	key(tea.KeyEsc)
	if s.Inspecting || s.query != "" || s.Selected[ViewCapsules] != 1 {
		t.Fatal("lost selection")
	}
	text("/")
	text("missing")
	key(tea.KeyEnter)
	key(tea.KeyEnter)
	if s.Inspecting || len(s.matches()) != 0 {
		t.Fatal("empty results opened a record")
	}
	key(tea.KeyEsc)
	text("r")
	if s.RefreshCount != 1 || dropLast("a👩🏽‍💻") != "a" {
		t.Fatal("refresh or grapheme")
	}
}
