package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestValidatePaths(t *testing.T) {
	t.Parallel()

	existingFile := filepath.Join(t.TempDir(), "present.go")

	if err := os.WriteFile(existingFile, nil, 0o600); err != nil {
		t.Fatalf("create fixture: %v", err)
	}

	tests := []struct {
		name           string
		paths          []string
		filesFromStdin bool
		wantErr        bool
	}{
		{
			name:    "no paths and no stdin flag is valid",
			paths:   nil,
			wantErr: false,
		},
		{
			name:    "existing path passes",
			paths:   []string{existingFile},
			wantErr: false,
		},
		{
			name:           "stdin flag with no positional paths is valid",
			paths:          nil,
			filesFromStdin: true,
			wantErr:        false,
		},
		{
			name: "stdin flag with positional paths is valid: paths are the gitignore discovery root",
			paths: []string{
				existingFile,
			},
			filesFromStdin: true,
			wantErr:        false,
		},
		{
			name:    "all nonexistent paths fail",
			paths:   []string{filepath.Join(t.TempDir(), "missing.go")},
			wantErr: true,
		},
		{
			name:    "one missing path among existing paths fails too",
			paths:   []string{existingFile, filepath.Join(t.TempDir(), "missing.go")},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validatePaths(tt.paths, tt.filesFromStdin)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("validatePaths(%v, %v) = nil, want error", tt.paths, tt.filesFromStdin)
				}

				if errorfamily.Code(err) != "usage.paths" {
					t.Errorf("validatePaths(%v) code = %q, want usage.paths", tt.paths, errorfamily.Code(err))
				}

				for _, path := range tt.paths {
					if path == existingFile {
						continue
					}

					if !strings.Contains(err.Error(), path) {
						t.Errorf("validatePaths(%v) error %q does not name the missing path %q", tt.paths, err, path)
					}
				}

				return
			}

			if err != nil {
				t.Fatalf("validatePaths(%v, %v) = %v, want nil", tt.paths, tt.filesFromStdin, err)
			}
		})
	}
}
