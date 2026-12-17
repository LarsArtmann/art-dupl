package domain

import "errors"

// Static errors for domain type validation.
var (
	ErrInvalidCloneCategory      = errors.New("invalid clone category")
	ErrInvalidClonePriority      = errors.New("invalid clone priority")
	ErrInvalidCloneActionability = errors.New("invalid clone actionability")
	ErrInvalidCloneType          = errors.New("invalid clone type")
	ErrInvalidHealthScore        = errors.New("invalid health score")
	ErrInvalidThreshold          = errors.New("threshold must be >= 1")
	ErrThresholdTooLarge         = errors.New("threshold too large (max 1000)")
	ErrEmptyFilename             = errors.New("filename cannot be empty")
	ErrLineEndBeforeStart        = errors.New("line end is before line start")
	ErrNegativeTokenCount        = errors.New("token count cannot be negative")
	ErrEmptyCloneGroup           = errors.New("clone group must have at least one clone")
	ErrTokenCountMismatch        = errors.New("group token count does not match sum of clones")
)

// Errors for preloaded (type-checked) ASTs handed to the parser.
var (
	// ErrIncompletePreloadedAST is returned when a preloaded AST carries no
	// parsed file or no file set.
	ErrIncompletePreloadedAST = errors.New("preloaded AST is incomplete: it carries no parsed file or no file set")
	// ErrPreloadedFileWithoutPosition is returned when a preloaded file has no
	// position for its package clause, so it cannot be transformed.
	ErrPreloadedFileWithoutPosition = errors.New("preloaded file has no position for its package clause")
)
