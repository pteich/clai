package ai

import (
	"runtime"
	"testing"
)

func TestNewNormalizesOS(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"darwin", "macOS"},
		{"Darwin", "macOS"},
		{"windows", "Windows"},
		{"linux", "Linux"},
		{"freebsd", "FreeBSD"},
		{"", normalizeOS(runtime.GOOS)},
		{"openbsd", "openbsd"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			a := New("token", "", "model", "zsh", tt.input)
			if a.os != tt.want {
				t.Errorf("os = %q, want %q", a.os, tt.want)
			}
		})
	}
}

func TestNewDefaultsShellFromEnv(t *testing.T) {
	t.Setenv("SHELL", "/usr/local/bin/fish")
	a := New("token", "", "model", "", "")
	if a.shell != "fish" {
		t.Errorf("shell = %q, want %q", a.shell, "fish")
	}
}

func TestNewKeepsExplicitValues(t *testing.T) {
	t.Setenv("SHELL", "/bin/bash")
	a := New("token", "https://example.com/v1", "model", "powershell", "Windows")
	if a.shell != "powershell" {
		t.Errorf("shell = %q, want %q", a.shell, "powershell")
	}
	if a.os != "Windows" {
		t.Errorf("os = %q, want %q", a.os, "Windows")
	}
}
