package artdupl

import (
	"github.com/LarsArtmann/art-dupl/domain"
	errorfamily "github.com/larsartmann/go-error-family"
)

// SDK-specific sentinel errors for simple error comparison via errors.Is().
//
// ErrInvalidThreshold and ErrThresholdTooLarge are re-exported from domain
// so that errors.Is() works across config, SDK, and domain boundaries.
// All other sentinels are SDK-specific.
var (
	// ErrNilOptions is returned when options are nil.
	ErrNilOptions error = errorfamily.NewRejection("usage.nil_options", "options cannot be nil")

	// ErrInvalidThreshold is returned when threshold is invalid.
	// Re-exported from domain for cross-package errors.Is() compatibility.
	ErrInvalidThreshold = domain.ErrInvalidThreshold

	// ErrThresholdTooLarge is returned when threshold exceeds maximum.
	// Re-exported from domain for cross-package errors.Is() compatibility.
	ErrThresholdTooLarge = domain.ErrThresholdTooLarge

	// ErrNoDetectionMethods is returned when no detection methods are specified.
	ErrNoDetectionMethods error = errorfamily.NewRejection(
		"usage.detection_methods",
		"at least one detection method must be specified",
	)

	// ErrInvalidMaxFileSize is returned when max file size is invalid.
	ErrInvalidMaxFileSize error = errorfamily.NewRejection("usage.max_file_size", "max file size must be >= 0")

	// ErrInvalidMaxWorkers is returned when max workers is invalid.
	ErrInvalidMaxWorkers error = errorfamily.NewRejection("usage.max_workers", "max workers must be >= 1")

	// ErrInvalidTimeout is returned when timeout is invalid.
	ErrInvalidTimeout error = errorfamily.NewRejection("usage.timeout", "timeout must be >= 0")

	// ErrUnsupportedMethod is returned when detection method is not supported.
	// Aliased to domain.ErrInvalidDetectionMethod so errors.Is works across SDK/domain boundaries.
	ErrUnsupportedMethod = domain.ErrInvalidDetectionMethod

	// ErrNoFilesProvided is returned when no files are provided for analysis.
	ErrNoFilesProvided error = errorfamily.NewRejection("input.no_files", "no files provided for analysis")

	// ErrNotARegularFile is returned when an input path exists but is not a
	// regular file (a directory, fifo, socket, ...). The SDK analyzes explicit
	// file lists; it never crawls directories, so such an input is rejected
	// up front instead of silently parsing to zero files and reporting a
	// false clean repo (ErrNoDuplicatesFound).
	ErrNotARegularFile error = errorfamily.NewRejection("input.not_regular_file", "input is not a regular file")

	// ErrFileNotFound is returned when file does not exist.
	ErrFileNotFound error = errorfamily.NewRejection("input.file_not_found", "file not found")

	// ErrFileTooLarge is returned when file exceeds size limit.
	ErrFileTooLarge error = errorfamily.NewRejection("input.file_too_large", "file size exceeds maximum limit")

	// ErrFileIgnored is returned when a file matches an ignore pattern.
	ErrFileIgnored error = errorfamily.NewRejection("input.file_ignored", "file matched an ignore pattern")

	// ErrAnalysisTimeout is returned when analysis times out.
	ErrAnalysisTimeout error = errorfamily.NewTransient("analysis.timeout", "analysis timed out")

	// ErrNoDuplicatesFound is returned when no duplicates are detected.
	ErrNoDuplicatesFound error = errorfamily.NewRejection("analysis.no_duplicates", "no duplicates found")

	// ErrCloneLineEndBeforeStart is returned when end line is before start line.
	// Aliased to domain.ErrLineEndBeforeStart so errors.Is works across SDK/domain boundaries.
	ErrCloneLineEndBeforeStart = domain.ErrLineEndBeforeStart

	// ErrCloneZeroLength is returned when clone has zero length.
	ErrCloneZeroLength = domain.ErrZeroLengthClone
)
