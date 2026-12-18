package main

import (
	"flag"
	"reflect"
	"testing"
)

func TestDesktopResume(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		airGap bool
		want   []string
	}{
		{nil, false, []string{"--workspace-resume"}},
		{[]string{"--repo", "my project", "--read-only"}, false, []string{"--workspace-resume", "--read-only=true", "--repo=my project"}},
		{[]string{"--fixture"}, true, nil},
		{[]string{"--port=3001"}, false, nil},
		{[]string{"--unknown=value"}, false, nil},
		{[]string{"--", "extra"}, false, nil},
	} {
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.String("repo", "", "")
		fs.String("unknown", "", "")
		fs.Bool("read-only", false, "")
		fs.Bool("fixture", false, "")
		fs.Int("port", 0, "")
		if err := fs.Parse(tc.args); err != nil {
			t.Fatal(err)
		}
		if got := desktopResume(fs, tc.airGap); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("got %v, want %v", got, tc.want)
		}
	}
}
