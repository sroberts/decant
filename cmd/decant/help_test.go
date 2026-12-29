package main

import (
	"strings"
	"testing"
)

func TestSubcommandHelpIsSuccess(t *testing.T) {
	verbs := []string{"convert", "probe", "meta", "profile"}
	helpFlags := []string{"-h", "--help"}

	for _, verb := range verbs {
		for _, hf := range helpFlags {
			t.Run(verb+"/"+hf, func(t *testing.T) {
				code, stdout, stderr := runCLI(verb, hf)
				if code != exitOK {
					t.Errorf("exit code = %d, want %d\nstderr:\n%s", code, exitOK, stderr)
				}
				if !strings.Contains(stdout, "Usage: decant "+verb) || stderr != "" {
					t.Errorf("want help on stdout only, got stdout=%q stderr=%q", stdout, stderr)
				}
			})
		}

		t.Run(verb+"/unknown-flag", func(t *testing.T) {
			code, stdout, stderr := runCLI(verb, "--nonexistent-flag")
			if code != exitUsage {
				t.Errorf("exit code = %d, want %d", code, exitUsage)
			}
			if stdout != "" || !strings.Contains(stderr, "nonexistent-flag") || !strings.Contains(stderr, "Usage:") {
				t.Errorf("want diagnostic and usage on stderr only, got stdout=%q stderr=%q", stdout, stderr)
			}
		})
	}
}

func TestHelpAfterInput(t *testing.T) {
	code, stdout, stderr := runCLI("convert", "book.pdf", "--help")
	if code != exitOK || !strings.Contains(stdout, "Usage: decant convert") || stderr != "" {
		t.Errorf("exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestHelpFlagAsValue(t *testing.T) {
	// "-h" is the title, not a help request. The input file is missing.
	code, stdout, stderr := runCLI("convert", "--title", "-h")
	if code != exitUsage || stdout != "" || !strings.Contains(stderr, "Usage: decant convert") {
		t.Errorf("exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}
