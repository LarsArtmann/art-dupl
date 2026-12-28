package domain

import errorfamily "github.com/larsartmann/go-error-family"

// Static errors for domain type validation.
var (
	ErrInvalidCloneCategory      error = errorfamily.NewRejection("clone.category", "invalid clone category")
	ErrInvalidClonePriority      error = errorfamily.NewRejection("clone.priority", "invalid clone priority")
	ErrInvalidCloneActionability error = errorfamily.NewRejection("clone.actionability", "invalid clone actionability")
	ErrInvalidCloneType          error = errorfamily.NewRejection("clone.type", "invalid clone type")
	ErrInvalidHealthScore        error = errorfamily.NewRejection("analysis.health_score", "invalid health score")
	ErrInvalidThreshold          error = errorfamily.NewRejection("usage.threshold", "threshold must be >= 1")
	ErrThresholdTooLarge         error = errorfamily.NewRejection(
		"usage.threshold_too_large",
		"threshold too large (max 1000)",
	)
	ErrEmptyFilename      error = errorfamily.NewRejection("clone.empty_filename", "filename cannot be empty")
	ErrLineEndBeforeStart error = errorfamily.NewRejection(
		"clone.line_end_before_start",
		"line end is before line start",
	)
	ErrNegativeTokenCount error = errorfamily.NewRejection(
		"clone.negative_token_count",
		"token count cannot be negative",
	)
	ErrEmptyCloneGroup error = errorfamily.NewRejection(
		"clone.empty_group",
		"clone group must have at least one clone",
	)
	ErrTokenCountMismatch error = errorfamily.NewRejection(
		"clone.token_count_mismatch",
		"group token count does not match sum of clones",
	)
)

// Errors for preloaded (type-checked) ASTs handed to the parser.
var (
	// ErrIncompletePreloadedAST is returned when a preloaded AST carries no
	// parsed file or no file set.
	ErrIncompletePreloadedAST error = errorfamily.NewRejection(
		"parse.incomplete_preloaded_ast",
		"preloaded AST is incomplete: it carries no parsed file or no file set",
	)
	// ErrPreloadedFileWithoutPosition is returned when a preloaded file has no
	// position for its package clause, so it cannot be transformed.
	ErrPreloadedFileWithoutPosition error = errorfamily.NewRejection(
		"parse.preloaded_without_position",
		"preloaded file has no position for its package clause",
	)
)

// ErrZeroLengthClone is returned when a clone has zero length, i.e. its start
// position is not before its end position.
var ErrZeroLengthClone error = errorfamily.NewOrchestration(
	"clone.zero_length",
	"clone has zero length (start is not before end)",
)
