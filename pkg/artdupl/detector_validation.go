package artdupl

import (
	"context"
	"os"
	"path/filepath"

	errors "github.com/LarsArtmann/art-dupl/errors"
)

// validateInputs checks that inputs are valid for analysis.
func (d *detector) validateInputs(ctx context.Context, files []string) error {
	if len(files) == 0 {
		return ErrNoFilesProvided
	}

	// Check for context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Reject non-regular files (directories, fifos, sockets) up front. A
	// directory would otherwise pass validateFile (os.Stat succeeds), reach
	// the parser, produce zero nodes, and turn an entirely-directory input
	// list into a false ErrNoDuplicatesFound — the consumer believes the
	// repo is clean. Nonexistent paths keep their skip-with-warning
	// semantics in validateFile; only existing-but-unparseable inputs fail
	// the run.
	for _, path := range files {
		//art-dupl:accept SDK file validation: skip stat-failing paths, regular-file check follows
		info, err := os.Stat(path)
		if err != nil {
			continue
		}

		if !info.Mode().IsRegular() {
			return errors.Detailf(
				ErrNotARegularFile,
				"%s is a directory; pass individual source files instead (the SDK analyzes explicit file lists, it does not crawl)",
				path,
			)
		}
	}

	return nil
}

// validateFile checks if a file should be processed.
// Returns nil if the file passes all checks, or an error explaining why it was skipped.
// The caller logs the error and skips the file — it is not a pipeline failure.
func (d *detector) validateFile(filename string) error {
	// Check if file exists
	info, err := os.Stat(filename)
	if err != nil {
		return errors.Detailf(ErrFileNotFound, "%s", filename)
	}

	// Check file size
	if d.opts.MaxFileSize > 0 && info.Size() > d.opts.MaxFileSize {
		return errors.Detailf(ErrFileTooLarge, "%s (size=%d, max=%d)", filename, info.Size(), d.opts.MaxFileSize)
	}

	// Check if file matches an ignore pattern
	for _, pattern := range d.opts.IgnoreFiles {
		if matched, _ := filepath.Match(pattern, filepath.Base(filename)); matched {
			return errors.Detailf(ErrFileIgnored, "%s (matched pattern=%q)", filename, pattern)
		}
	}

	return nil
}
