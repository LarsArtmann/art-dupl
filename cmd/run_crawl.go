package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/gogenfilter/v3"
)

// Directory exclusion constants.
const (
	// VendorDirPrefix is the vendor directory prefix for exclusion.
	// These constants are slash-based: shouldSkipPath normalizes Windows
	// backslashes via filepath.ToSlash before matching.
	VendorDirPrefix = "vendor/"
	// VendorDirInPath is the vendor directory marker when it appears in a path.
	VendorDirInPath = "/" + VendorDirPrefix
	// DSStoreFile is the macOS Finder metadata file that should always be excluded.
	DSStoreFile = ".DS_Store"
	// GitDirPrefix is the Git directory prefix for exclusion.
	GitDirPrefix = ".git/"
	// GitDirInPath is the Git directory marker when it appears in a path.
	GitDirInPath = "/" + GitDirPrefix
	// NodeModulesDirPrefix is the node_modules directory prefix for exclusion.
	NodeModulesDirPrefix = "node_modules/"
	// NodeModulesDirInPath is the node_modules directory marker when it appears in a path.
	NodeModulesDirInPath = "/" + NodeModulesDirPrefix
)

// exampleDirNames are directory names excluded by default because they contain
// throwaway demo/example code that inflates false-positive counts. Override
// with --include-examples.
var exampleDirNames = map[string]bool{ // static exclusion set
	"examples": true,
	"demo":     true,
	"demos":    true,
}

// feedFromStdin reads newline-delimited file paths from rc, applies filters,
// and sends matching paths on the returned channel. When ctx is cancelled, the
// reader is closed to unblock the inherently blocking bufio.Scanner.Scan call.
// The channel is closed when scanning completes (EOF or cancellation).
// A non-nil gitignore matcher drops the paths its rules ignore, exactly as the
// directory walk does; the caller builds it from the positional paths.
func feedFromStdin(
	ctx context.Context,
	rc io.ReadCloser,
	filter *gogenfilter.Filter,
	filterStats *FilterStats,
	includes generatorIncludes,
	only config.FileType,
	gitignore *GitignoreMatcher,
	stderr io.Writer,
) chan string {
	fchan := make(chan string)

	go func() {
		defer close(fchan)

		crawlStart := time.Now()
		defer func() {
			job.RecordStage(ctx, job.StageCrawl, time.Since(crawlStart))
		}()

		done := make(chan struct{})

		go func() {
			select {
			case <-ctx.Done():
				_ = rc.Close()
			case <-done:
			}
		}()

		sc := bufio.NewScanner(rc)
		contentLines := 0
		for sc.Scan() {
			f := sc.Text()
			if strings.TrimSpace(f) == "" {
				continue
			}

			contentLines++
			path := filepath.ToSlash(strings.TrimPrefix(f, "./"))

			if gitignore.IsIgnored(path) {
				continue
			}

			filterStats.recordPatternCandidate(path)

			if !shouldIncludeFile(filter, path, filterStats, includes) {
				continue
			}

			if !only.Matches(path) {
				continue
			}

			select {
			case fchan <- path:
			case <-ctx.Done():
				return
			}
		}

		close(done)

		if contentLines == 0 && ctx.Err() == nil {
			fmt.Fprintf(stderr, "warning: --files read no paths from stdin; pipe a newline-delimited file list or pass paths as arguments\n")
		}

		if err := sc.Err(); err != nil && ctx.Err() == nil {
			fmt.Fprintf(stderr, "reading stdin: %v\n", err)
		}

		filterStats.WarnUnmatchedExcludePatterns(stderr)
		filterStats.WarnUnmatchedIncludePatterns(stderr)
	}()

	return fchan
}

// crawlSinglePathWithOpts handles crawling of a single path using CrawlOptions.
func filesFeedWithOptions(
	ctx context.Context,
	paths []string,
	fromStdin bool,
	filter *gogenfilter.Filter,
	filterStats *FilterStats,
	includes generatorIncludes,
	includeVendor, includeNodeModules, includeExamples bool,
	only config.FileType,
	gitignore *GitignoreMatcher,
	stderr io.Writer,
) chan string {
	if fromStdin {
		return feedFromStdin(ctx, os.Stdin, filter, filterStats, includes, only, gitignore, stderr)
	}

	fileCheck := func(name string) bool {
		if !isSourceFile(name) {
			return false
		}

		return only.Matches(name)
	}

	return crawlPathsWithFileCheck(
		ctx,
		paths, filter, filterStats, includes,
		includeVendor, includeNodeModules, includeExamples, fileCheck,
		gitignore,
		stderr,
	)
}

// crawlPaths walks paths and returns a channel of Go files.
func crawlPaths(
	ctx context.Context,
	paths []string,
	filter *gogenfilter.Filter,
	filterStats *FilterStats,
	includes generatorIncludes,
	includeVendor, includeNodeModules, includeExamples bool,
	gitignore *GitignoreMatcher,
	stderr io.Writer,
) chan string {
	return crawlPathsWithFileCheck(
		ctx,
		paths, filter, filterStats, includes,
		includeVendor, includeNodeModules, includeExamples, isSourceFile,
		gitignore,
		stderr,
	)
}

// crawlPathsAllFiles walks paths and returns a channel of all files (not just source files).
// This is used for hash-based detection which works on any file type.
// The includeNodeModules parameter controls whether to include node_modules directories
// (excluded by default to avoid processing large dependency directories).
// The only parameter filters to specific file extensions (".go" or ".templ").
func crawlPathsAllFiles(
	ctx context.Context,
	paths []string,
	filter *gogenfilter.Filter,
	filterStats *FilterStats,
	includes generatorIncludes,
	includeVendor, includeNodeModules, includeExamples bool,
	only config.FileType,
	gitignore *GitignoreMatcher,
	stderr io.Writer,
) chan string {
	var fileCheck fileCheckFunc
	if only != config.FileTypeAll {
		fileCheck = func(name string) bool {
			return only.Matches(name)
		}
	}

	return crawlPathsWithFileCheck(
		ctx,
		paths, filter, filterStats, includes,
		includeVendor, includeNodeModules, includeExamples, fileCheck,
		gitignore,
		stderr,
	)
}

// fileCheckFunc returns true if a file should be included based on its name.
// A nil function accepts all files.
type fileCheckFunc func(name string) bool

// CrawlOptions contains the common options for crawling operations.
type CrawlOptions struct {
	Ctx             context.Context
	Filter          *gogenfilter.Filter
	FilterStats     *FilterStats
	Includes        generatorIncludes
	IncludeVendor   bool
	IncludeNodeMods bool
	IncludeExamples bool
	FileCheck       fileCheckFunc
	Gitignore       *GitignoreMatcher
	FChan           chan string
	Stderr          io.Writer
}

func crawlPathsWithFileCheck(
	ctx context.Context,
	paths []string,
	f *gogenfilter.Filter,
	filterStats *FilterStats,
	includes generatorIncludes,
	includeVendor bool,
	includeNodeModules bool,
	includeExamples bool,
	fileCheck fileCheckFunc,
	gitignore *GitignoreMatcher,
	stderr io.Writer,
) chan string {
	fchan := make(chan string)

	go func() {
		crawlStart := time.Now()
		defer func() {
			job.RecordStage(ctx, job.StageCrawl, time.Since(crawlStart))
		}()

		for _, path := range paths {
			if ctx.Err() != nil {
				break
			}

			crawlSinglePathWithOpts(CrawlOptions{
				Ctx:             ctx,
				Filter:          f,
				FilterStats:     filterStats,
				Includes:        includes,
				IncludeVendor:   includeVendor,
				IncludeNodeMods: includeNodeModules,
				IncludeExamples: includeExamples,
				FileCheck:       fileCheck,
				Gitignore:       gitignore,
				FChan:           fchan,
				Stderr:          stderr,
			}, path)
		}

		close(fchan)

		filterStats.WarnUnmatchedExcludePatterns(stderr)
		filterStats.WarnUnmatchedIncludePatterns(stderr)
	}()

	return fchan
}

// crawlSinglePathWithOpts handles crawling of a single path using CrawlOptions.
func crawlSinglePathWithOpts(opts CrawlOptions, path string) {
	path = filepath.ToSlash(path)

	info, err := os.Lstat(path)
	if err != nil {
		unreadableEntriesFrom(opts.Ctx).add(path, err)
		fmt.Fprintf(opts.Stderr, "error: cannot stat %s: %v\n", path, err)

		return
	}

	if !info.IsDir() {
		if opts.Gitignore != nil && opts.Gitignore.IsIgnored(path) {
			return
		}

		if shouldIncludeFile(opts.Filter, path, opts.FilterStats, opts.Includes) &&
			passesFileCheck(info.Name(), opts.FileCheck) {
			opts.sendFile(path)
		}

		return
	}

	crawlDirectoryWithOpts(opts, path)
}

// sendFile pushes a file path onto the channel, respecting context cancellation.
func (opts CrawlOptions) sendFile(path string) {
	select {
	case opts.FChan <- path:
	case <-opts.Ctx.Done():
	}
}

// crawlDirectoryWithOpts walks a directory tree using CrawlOptions.
func crawlDirectoryWithOpts(opts CrawlOptions, path string) {
	err := filepath.Walk(path, func(p string, info os.FileInfo, walkErr error) error {
		if opts.Ctx.Err() != nil {
			return opts.Ctx.Err()
		}

		if walkErr == nil {
			return handleWalkEntry(opts, p, info)
		}

		// The walk hands every entry it could not read here (a directory it
		// could not open, a file that vanished between ReadDir and Lstat) and
		// keeps walking, so the siblings still reach the report. The crawl runs
		// in its own goroutine and cannot return the error, so it is recorded
		// for the tree build to fail the run with.
		entry := filepath.ToSlash(p)
		if matchesUserExcludePattern(entry, opts.FilterStats) {
			opts.FilterStats.recordPatternCandidate(entry)

			return nil
		}

		unreadableEntriesFrom(opts.Ctx).add(entry, walkErr)

		return nil
	})
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		fmt.Fprintf(opts.Stderr, "error: walking %s: %v\n", path, err)
	}
}

// matchesUserExcludePattern reports whether a walk entry matches one of the
// user's --exclude-pattern values. filepath.Walk reads a directory before it
// calls the walk callback, so a directory the user excluded is still opened;
// when it cannot be read, that must not surface as an unreadable-entry error:
// the user asked the crawl to leave it alone, and none of its files was ever
// part of the report. stats may be nil.
func matchesUserExcludePattern(path string, stats *FilterStats) bool {
	if stats == nil {
		return false
	}

	stats.mu.Lock()
	defer stats.mu.Unlock()

	for _, pattern := range stats.excludePatterns {
		if gogenfilter.MatchPattern(path, pattern) {
			return true
		}
	}

	return false
}

// handleWalkEntry processes a single entry during directory walk.
func handleWalkEntry(opts CrawlOptions, path string, info os.FileInfo) error {
	if opts.Ctx.Err() != nil {
		return opts.Ctx.Err()
	}

	// Filter patterns, gitignore rules, and printed output are all
	// slash-based; normalize once here so Windows backslash paths match.
	path = filepath.ToSlash(path)

	if info == nil {
		return nil
	}

	if info.IsDir() {
		if shouldPruneDir(path, opts.IncludeVendor, opts.IncludeNodeMods, opts.IncludeExamples) {
			return filepath.SkipDir
		}
	} else if shouldSkipPath(path, opts.IncludeVendor, opts.IncludeNodeMods, opts.IncludeExamples) {
		return nil
	}

	if info.Name() == DSStoreFile {
		return nil
	}

	if opts.Gitignore != nil {
		if info.IsDir() {
			// A match prunes the whole subtree — git semantics, where
			// nothing beneath an excluded directory can be re-included
			// (mirrors the provider crawl's dir-level pruning). Without
			// pruning, cold-cache crawls of repos with large ignored trees
			// (node_modules, build output) pay a stat per ignored entry and
			// the crawl stage dominates the run.
			if opts.Gitignore.IsIgnoredDir(path) {
				return filepath.SkipDir
			}
		} else if opts.Gitignore.IsIgnored(path) {
			return nil
		}
	}

	if !info.IsDir() && passesFileCheck(info.Name(), opts.FileCheck) {
		opts.FilterStats.recordPatternCandidate(path)

		if shouldIncludeFile(opts.Filter, path, opts.FilterStats, opts.Includes) {
			opts.sendFile(path)
		}
	}

	return nil
}

// passesFileCheck returns true if the file passes the optional file check.
func passesFileCheck(name string, fileCheck fileCheckFunc) bool {
	return fileCheck == nil || fileCheck(name)
}

// isSourceFile returns true if the filename has a supported source file extension.
func isSourceFile(name string) bool {
	return strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".templ")
}

// shouldSkipPath returns true if the path should be skipped due to being a vendor, git, or node_modules directory.
func shouldSkipPath(path string, includeVendor, includeNodeModules, includeExamples bool) bool {
	// Normalize separators so the slash-based prefix/contains checks below
	// match on Windows, where filepath.Walk yields backslash paths.
	path = filepath.ToSlash(path)

	if !includeVendor && (strings.HasPrefix(path, VendorDirPrefix) ||
		strings.Contains(path, VendorDirInPath)) {
		return true
	}

	// Skip .git directories
	if strings.HasPrefix(path, GitDirPrefix) ||
		strings.Contains(path, GitDirInPath) {
		return true
	}

	// Skip node_modules directories (configurable, excluded by default in hash detection)
	// This prevents processing large dependency directories in hash detection mode
	if !includeNodeModules && (strings.HasPrefix(path, NodeModulesDirPrefix) ||
		strings.Contains(path, NodeModulesDirInPath)) {
		return true
	}

	// Skip example/demo directories (configurable, excluded by default)
	if !includeExamples && pathContainsExampleDir(path) {
		return true
	}

	return false
}

// shouldPruneDir reports whether an entire directory subtree is excluded, so
// the walk can prune it instead of filtering every entry inside. Directory
// entries never carry a trailing slash, so the bare root-level forms
// ("vendor", "node_modules", ".git", "examples") and nested forms
// ("project/vendor") fail shouldSkipPath's separator checks even though every
// file beneath them is excluded; appending the slash yields the dir-level
// match. File selection is unchanged: shouldSkipPath keeps deciding files.
func shouldPruneDir(path string, includeVendor, includeNodeModules, includeExamples bool) bool {
	return shouldSkipPath(path+"/", includeVendor, includeNodeModules, includeExamples)
}

// pathContainsExampleDir reports whether any path component matches a known
// example/demo directory name. This excludes throwaway demo code by default.
func pathContainsExampleDir(path string) bool {
	// Slash-based: callers normalize paths via filepath.ToSlash first.
	const sep = "/"

	for dir := range exampleDirNames {
		if strings.HasPrefix(path, dir+sep) || strings.Contains(path, sep+dir+sep) {
			return true
		}
	}

	return false
}
