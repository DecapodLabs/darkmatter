//go:build darwin || linux

package tui

import (
	"context"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
)

func TestRealTerminal(t *testing.T) {
	if os.Getenv("DARKMATTER_TEST_PTY") == "child" {
		before, err := term.GetState(os.Stdin.Fd())
		if err != nil {
			t.Fatal(err)
		}
		if err := Run(context.Background(), RunOptions{Source: FixtureSource{}, In: os.Stdin, Out: os.Stdout}); err != nil {
			t.Fatal(err)
		}
		if after, err := term.GetState(os.Stdin.Fd()); err != nil || !reflect.DeepEqual(before, after) {
			t.Fatalf("terminal settings changed after exit (%v)", err)
		}
		return
	}
	for name, key := range map[string]string{"quit": "q", "interrupt": "\x03"} {
		t.Run(name, func(t *testing.T) { driveTerminal(t, key) })
	}
}

func driveTerminal(t *testing.T, quit string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRealTerminal$")
	cmd.Env = append(os.Environ(), "DARKMATTER_TEST_PTY=child", "TERM=xterm-256color", "NO_COLOR=1", "COLORFGBG=15;0")
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 120, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	chunks := make(chan string, 32)
	go func() {
		defer close(chunks)
		buf := make([]byte, 8192)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				select {
				case chunks <- string(buf[:n]):
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	wait := func(pattern string) {
		t.Helper()
		var output strings.Builder
		for !strings.Contains(output.String(), pattern) {
			select {
			case s, ok := <-chunks:
				if !ok {
					t.Fatalf("terminal exited before %q: %q", pattern, output.String())
				}
				output.WriteString(s)
			case <-ctx.Done():
				t.Fatalf("timeout before %q: %q", pattern, output.String())
			}
		}
	}
	send := func(k string) {
		t.Helper()
		if _, err := io.WriteString(f, k); err != nil {
			t.Fatal(err)
		}
	}
	wait("OFFLINE FIXTURE")
	send("2")
	wait("Capsule Evidence Anchor")
	send("/")
	wait("enter apply")
	send("\r")
	wait("enter inspect")
	send("\r")
	wait("INSPECT")
	if err := pty.Setsize(f, &pty.Winsize{Cols: 50, Rows: 14}); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Signal(syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	wait("2/6")
	send(quit)
	wait("\x1b[?1049l")
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}
