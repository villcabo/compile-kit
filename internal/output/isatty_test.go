package output

import (
	"os"
	"testing"
)

func TestIsCIEnvironment(t *testing.T) {
	t.Run("CI=true returns true", func(t *testing.T) {
		t.Setenv("CI", "true")
		if !IsCIEnvironment() {
			t.Error("expected IsCIEnvironment() = true when CI=true")
		}
	})

	t.Run("CI=false returns false", func(t *testing.T) {
		t.Setenv("CI", "false")
		if IsCIEnvironment() {
			t.Error("expected IsCIEnvironment() = false when CI=false")
		}
	})

	t.Run("CI unset returns false", func(t *testing.T) {
		os.Unsetenv("CI")
		if IsCIEnvironment() {
			t.Error("expected IsCIEnvironment() = false when CI is unset")
		}
	})
}

func TestShouldUseColor(t *testing.T) {
	tests := []struct {
		name        string
		noColorFlag bool
		ciEnv       string
		// Note: IsTerminal will be false in test environments
		wantColor bool
	}{
		{
			name:        "noColorFlag=true always returns false",
			noColorFlag: true,
			ciEnv:       "",
			wantColor:   false,
		},
		{
			name:        "CI=true always returns false",
			noColorFlag: false,
			ciEnv:       "true",
			wantColor:   false,
		},
		{
			name:        "CI env and noColor both true returns false",
			noColorFlag: true,
			ciEnv:       "true",
			wantColor:   false,
		},
		// Note: when noColorFlag=false, CI=false, IsTerminal()=false (test env) → false
		{
			name:        "no flags, no CI, non-TTY returns false",
			noColorFlag: false,
			ciEnv:       "",
			wantColor:   false, // test process stdout is not a TTY
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.ciEnv != "" {
				t.Setenv("CI", tt.ciEnv)
			} else {
				os.Unsetenv("CI")
			}
			got := ShouldUseColor(tt.noColorFlag)
			if got != tt.wantColor {
				t.Errorf("ShouldUseColor(%v) = %v, want %v", tt.noColorFlag, got, tt.wantColor)
			}
		})
	}
}
