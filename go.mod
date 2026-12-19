// art-dupl is a fast code duplication detector for Go projects.
//
// FEATURES:
// - Fast suffix tree algorithm for syntax-level clone detection
// - Multiple detection methods: syntax-level (art-dupl), hash-based
// - Multiple output formats: text, HTML, JSON, plumbing, SARIF
// - Comprehensive statistics: duplication ratio, health score, complexity metrics
// - Semantic matching (normalizes identifiers and operators)
//
// ARCHITECTURE:
// - domain/: Core domain types (ProcessedClone, enums, validation)
// - syntax/: Unified AST representation for language-agnostic processing
// - suffixtree/: Suffix tree data structure for efficient duplicate searching
// - detection/: Multi-method detection coordination (art-dupl, hash)
// - config/: Configuration management with typed enums
// - errors/: Rich error types with context and wrapping
// - printer/: Output formatting with multiple formats
//
// ERROR HANDLING:
// - Idiomatic Go: (T, error) returns with rich error context
// - Typed error sentinels for sentinel comparison via errors.Is()
// - Domain validation via ProcessedClone.Validate()
//
// PERFORMANCE:
// - O(n) suffix tree construction where n = sequence length
// - O(1) map-based transition lookup (optimized from O(n) linear search)
// - Memory-optimized node layout (40B per node, 37.5% reduction)
// - String interning for duplicate strings (InternFilename)
//
// USAGE:
//
//	// As CLI
//	$ art-dupl ./... --threshold 15 --json
//
//	// As SDK (Go API)
//	import "github.com/LarsArtmann/art-dupl/pkg/artdupl"
//
//	opts := &artdupl.Options{
//	    Threshold: 15,
//	    DetectionMethods: []artdupl.DetectionMethod{artdupl.MethodArtDupl},
//	}
//
//	detector, err := artdupl.NewDetector(opts)
//	if err != nil { ... }
//
//	ctx := context.Background()
//	result, err := detector.FindClones(ctx, []string{"./"})
//	if err != nil { ... }
//
//	fmt.Printf("Found %d clone groups\n", len(result.CloneGroups))
//
// GETTING STARTED:
// - See README.md for detailed documentation
// - See docs/ directory for architecture decisions
// - See HOW_TO_USE.md for CLI usage
//
// PACKAGE ORGANIZATION:
// - domain/: Core domain model (value objects, entities, enums)
// - syntax/: Unified AST representation and processing
// - suffixtree/: Suffix tree data structure and search
// - detection/: Multi-method detection coordination
// - config/: Configuration and validation
// - errors/: Error types and error handling utilities
// - printer/: Output formatting and statistics
// - cmd/: CLI application
// - pkg/artdupl/: SDK for programmatic use
//
// CONTRIBUTING:
// - See CONTRIBUTING.md for guidelines
// - Run tests with: go test ./...
// - Run benchmarks with: go test -bench ./...
//
// LICENSE: MIT
module github.com/LarsArtmann/art-dupl

go 1.27.1

ignore dist

require (
	charm.land/lipgloss/v2 v2.1.1
	charm.land/log/v2 v2.0.1
	github.com/LarsArtmann/gogenfilter/v3 v3.8.0
	github.com/a-h/templ v0.3.1118
	github.com/charmbracelet/fang v1.0.0
	github.com/charmbracelet/x/exp/golden v0.1.0
	github.com/charmbracelet/x/term v0.2.2
	github.com/dustin/go-humanize v1.1.0
	github.com/go-faster/yaml v0.4.6
	github.com/larsartmann/go-finding v1.16.0
	github.com/larsartmann/go-finding/toolsdk v1.16.0
	github.com/onsi/ginkgo/v2 v2.38.0
	github.com/onsi/gomega v1.46.0
	github.com/sergi/go-diff v1.4.5
	github.com/spf13/cobra v1.10.2
	github.com/spf13/pflag v1.1.0
	github.com/zeebo/xxh3 v1.2.1
	golang.org/x/sync v0.25.0
	golang.org/x/tools v0.54.0
)

require (
	charm.land/fang/v2 v2.1.0 // indirect
	charm.land/tone v0.2.0 // indirect
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/a-h/parse v0.0.42 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/aymanbagabas/go-udiff v0.4.2 // indirect
	github.com/bmatcuk/doublestar/v4 v4.10.4 // indirect
	github.com/cenkalti/backoff/v4 v4.3.0 // indirect
	github.com/charmbracelet/colorprofile v0.4.3 // indirect
	github.com/charmbracelet/ultraviolet v0.0.0-20261204153200-39a299002c94 // indirect
	github.com/charmbracelet/x/ansi v0.12.0 // indirect
	github.com/charmbracelet/x/exp/charmtone v0.1.1 // indirect
	github.com/charmbracelet/x/termios v0.1.1 // indirect
	github.com/charmbracelet/x/windows v0.2.2 // indirect
	github.com/cli/browser v1.3.0 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-faster/errors v0.8.0 // indirect
	github.com/go-faster/jx v1.2.0 // indirect
	github.com/go-logfmt/logfmt v0.6.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261211224611-a146631e369a // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/larsartmann/go-error-family v0.12.0 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/muesli/mango v0.2.0 // indirect
	github.com/muesli/mango-cobra v1.3.0 // indirect
	github.com/muesli/mango-pflag v0.2.0 // indirect
	github.com/muesli/roff v0.1.0 // indirect
	github.com/natefinch/atomic v1.0.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/xo/terminfo v1.3.1 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/exp v0.0.0-20261014143641-f0251eb4aa3e // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
