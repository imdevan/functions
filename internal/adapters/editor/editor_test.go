package editor

import (
	"slices"
	"testing"
)

func TestCmd(t *testing.T) {
	tests := []struct {
		command string
		line    int
		want    []string
	}{
		{"nvim", 12, []string{"nvim", "+12", "/f.sh"}},
		{"nvim", 0, []string{"nvim", "/f.sh"}},
		{"code --wait", 3, []string{"code", "--wait", "-g", "/f.sh:3"}},
		{"hx", 3, []string{"hx", "/f.sh"}},
	}
	for _, tt := range tests {
		cmd, err := New(tt.command).Cmd("/f.sh", tt.line)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cmd.Args, tt.want) {
			t.Errorf("%q line %d: args %v, want %v", tt.command, tt.line, cmd.Args, tt.want)
		}
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if _, err := New("").Cmd("/f.sh", 1); err == nil {
		t.Error("expected an error with no editor")
	}
}
