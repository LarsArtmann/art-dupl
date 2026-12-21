package cmd

import (
	"strings"
	"testing"

	"github.com/LarsArtmann/art-dupl/config"
)

// TestTypeLoadWorkersFlag_DefaultsToOneAndIsListed pins the flag's default and
// that it shows in the help.
func TestTypeLoadWorkersFlag_DefaultsToOneAndIsListed(t *testing.T) {
	root := NewRootCommand()
	AddFlags(root)
	root.InitDefaultHelpFlag()

	flag := root.LocalFlags().Lookup("type-load-workers")
	if flag == nil {
		t.Fatal("the --type-load-workers flag is not registered")
	}

	if flag.Hidden {
		t.Error("the --type-load-workers flag is hidden; it must show in the help")
	}

	if flag.DefValue != "1" {
		t.Errorf("default = %q, want \"1\" (one module at a time)", flag.DefValue)
	}

	if value, _ := root.LocalFlags().GetInt("type-load-workers"); value != 1 {
		t.Errorf("value = %d, want 1", value)
	}
}

// TestDefaultConfig_TypeLoadWorkersIsOne pins the configuration default.
func TestDefaultConfig_TypeLoadWorkersIsOne(t *testing.T) {
	if got := config.DefaultConfig().TypeLoadWorkers; got != 1 {
		t.Errorf("DefaultConfig().TypeLoadWorkers = %d, want 1", got)
	}
}

// TestTypeLoadWorkers_NegativeValueIsAValidationError pins that a negative
// worker count is a configuration error, which the CLI reports with exit code
// 2, and that the message names the flag.
func TestTypeLoadWorkers_NegativeValueIsAValidationError(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TypeLoadWorkers = -1

	err := cfg.Validate()
	if err == nil {
		t.Fatal("a negative --type-load-workers passed validation")
	}

	if got := ExitCodeForError(err); got != 2 {
		t.Errorf("exit code = %d, want 2 for a configuration error", got)
	}

	if !strings.Contains(err.Error(), "type-load-workers") {
		t.Errorf("error %q does not name the flag", err)
	}

	cfg.TypeLoadWorkers = 0
	if err := cfg.Validate(); err != nil {
		t.Errorf("0 is accepted and means one module at a time, got %v", err)
	}
}
