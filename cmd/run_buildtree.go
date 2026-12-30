package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/LarsArtmann/art-dupl/config"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/pkg/logger"
	"github.com/LarsArtmann/art-dupl/suffixtree"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
	"github.com/LarsArtmann/gogenfilter/v3"
)

// treeBuildResult holds the result of a suffix tree build.
type treeBuildResult struct {
	tree         *suffixtree.STree
	data         []*syntax.Node
	parseStats   job.ParseStats
	genericDecls map[string]int
	err          error
}

// buildParams holds parameters for suffix tree building.
type buildParams struct {
	ctx          context.Context
	paths        []string
	cfg          *config.Config
	filterParam  *gogenfilter.Filter
	filterStats  *FilterStats
	outputFormat config.OutputFormat
	stderr       io.Writer
	unreadable   *unreadableEntries
}

// getFilesChan creates a channel of file paths based on the build parameters.
// The crawl it starts records every entry it cannot read into a fresh
// collector, which it stores on p and hands to the crawl through the context;
// the tree build reads it back with p.unreadable.Err once the crawl has
// finished. p must be an addressable value so the collector survives the
// call.
func (p *buildParams) getFilesChan() chan string {
	p.unreadable = newUnreadableEntries()

	var gitignore *GitignoreMatcher
	if !p.cfg.IncludeIgnored {
		gitignore = LoadGitignore(p.paths, p.stderr)
	}

	return filesFeedWithOptions(
		withUnreadableEntries(p.ctx, p.unreadable),
		p.paths,
		p.cfg.FilesFromStdin,
		p.filterParam,
		p.filterStats,
		newGeneratorIncludes(p.cfg),
		p.cfg.IncludeVendor,
		p.cfg.IncludeNodeModules,
		p.cfg.IncludeExamples,
		p.cfg.Only,
		gitignore,
		p.stderr,
	)
}

// printSearchStatus outputs the status message after tree building completes.
func printSearchStatus(w io.Writer, cfg *config.Config, outputFormat config.OutputFormat) {
	if cfg.Quiet {
		return
	}

	if cfg.Verbose {
		_, _ = fmt.Fprintln(w, "Searching for clones")
	} else if outputFormat == config.OutputFormatText {
		_, _ = fmt.Fprintln(w, " ✅")
	}
}

// printBuildingStatus outputs the status message before tree building starts.
func printBuildingStatus(
	w io.Writer,
	cfg *config.Config,
	outputFormat config.OutputFormat,
	verboseMsg string,
	textMsg string,
) {
	if cfg.Quiet {
		return
	}

	if cfg.Verbose {
		_, _ = fmt.Fprintln(w, verboseMsg)
	} else if outputFormat == config.OutputFormatText {
		_, _ = fmt.Fprintln(w, textMsg)
	}
}

// finalizeTreeBuild consumes the parsed node stream into a suffix tree, reads
// the parse statistics via readStats, applies the terminator node, prints the
// search status, and returns the assembled result. readStats is invoked only
// after BuildTree has drained schan, so the parser's stats channel is ready.
func finalizeTreeBuild(
	params buildParams,
	schan chan []*syntax.Node,
	readStats func() job.ParseStats,
) treeBuildResult {
	tree, data, done := job.BuildTree(params.ctx, schan)
	if err := <-done; err != nil {
		return treeBuildResult{tree: tree, data: *data}
	}

	parseStats := readStats()

	// The crawl finished while BuildTree drained the node stream, so every
	// entry it could not read is recorded by now; a report built from a tree
	// that misses files must not look like success.
	if err := params.unreadable.Err(); err != nil {
		return treeBuildResult{err: err}
	}

	if err := tree.Update(&syntax.Node{Type: -1}); err != nil {
		logger.Default.Error("suffix tree terminator update failed", "err", err)
	}

	printSearchStatus(params.stderr, params.cfg, params.outputFormat)

	return treeBuildResult{tree: tree, data: *data, parseStats: parseStats}
}

// buildSuffixTree builds a suffix tree from provided paths.
func buildSuffixTree(params buildParams) treeBuildResult {
	printBuildingStatus(
		params.stderr,
		params.cfg,
		params.outputFormat,
		"Building suffix tree",
		"    📖 Parsing files and building analysis tree...",
	)

	if params.cfg.Incremental {
		return buildSuffixTreeIncremental(params)
	}

	return buildSuffixTreeStandard(params)
}

// buildSuffixTreeIncremental builds a suffix tree using incremental parsing with cache.
func buildSuffixTreeIncremental(params buildParams) treeBuildResult {
	if params.cfg.Verbose {
		_, _ = fmt.Fprintf(
			params.stderr,
			"🔍 Incremental mode enabled, cache dir: %s\n",
			params.cfg.CacheDir,
		)
	}

	incParser := job.NewIncrementalParser(
		params.cfg.CacheDir,
		params.cfg.ClearCache,
		detectionMode(params.cfg),
		params.cfg.MaxChildrenSerial,
		params.cfg.MaxCacheEntries,
		params.cfg.MemoryCacheEntries,
	)

	filesChan := params.getFilesChan()
	filesChan = progressFilesChan(params.ctx, filesChan, params.cfg, params.outputFormat, params.stderr)

	// Load type-aware data if enabled (supports --type-aware + --incremental)
	var typeInfos golang.TypeAwareData

	if params.cfg.TypeAware || params.cfg.SuggestGenerics {
		typeInfos, filesChan = loadTypeAwareData(params.ctx, filesChan, params.stderr, typeLoadOptions{
			eraseHash: params.cfg.SuggestGenerics,
			verbose:   params.cfg.Verbose,
			workers:   params.cfg.TypeLoadWorkers,
		})

		if err := params.ctx.Err(); err != nil {
			return treeBuildResult{err: err}
		}

		incParser.SetTypeAwareData(typeInfos)
	}

	return withGenericDecls(
		buildSuffixTreeIncrementalPass(params, incParser, filesChan, true),
		golang.CollectGenericDecls(typeInfos),
	)
}

// withGenericDecls attaches a generic-declaration index to a tree build
// result. The index is computed once at type-data load time (empty when the
// run did not load type-aware data) and consumed by the print phase's
// reuse-existing-generic verdict.
func withGenericDecls(result treeBuildResult, decls map[string]int) treeBuildResult {
	result.genericDecls = decls

	return result
}

// buildSuffixTreeIncrementalPass parses filesChan through the given incremental
// parser and finalizes the tree build. Shared by single-mode and combined-mode
// orchestration; printCacheStats controls the per-pass cache report so the
// combined mode reports once (cumulatively, after the last pass).
func buildSuffixTreeIncrementalPass(
	params buildParams,
	incParser *job.IncrementalParser,
	filesChan chan string,
	printCacheStatsReport bool,
) treeBuildResult {
	var (
		schan        chan []*syntax.Node
		incStatsChan chan job.IncrementalStats
	)

	if params.cfg.Workers != 1 {
		schan, incStatsChan = incParser.ParseIncrementalParallel(params.ctx, filesChan, params.cfg.Workers)
	} else {
		schan, incStatsChan = incParser.ParseIncremental(params.ctx, filesChan)
	}

	return finalizeTreeBuild(params, schan, func() job.ParseStats {
		incStats := <-incStatsChan

		cacheStats := incParser.GetCacheStats()

		if printCacheStatsReport {
			printCacheStats(params.stderr, params.cfg, cacheStats)
		}

		return job.ParseStats{
			FilesCount: incStats.FilesCount,
			LinesCount: incStats.LinesCount,
			Cache: &job.RunCacheStats{
				Hits:       incStats.CacheHits,
				Misses:     incStats.CacheMisses,
				MemoryHits: cacheStats.MemHits,
				Entries:    cacheStats.Size,
			},
		}
	})
}

// buildSuffixTreeStandard builds a suffix tree using standard parsing without cache.
func buildSuffixTreeStandard(params buildParams) treeBuildResult {
	filesChan := params.getFilesChan()
	filesChan = progressFilesChan(params.ctx, filesChan, params.cfg, params.outputFormat, params.stderr)

	var typeInfos golang.TypeAwareData
	if params.cfg.TypeAware || params.cfg.SuggestGenerics {
		typeInfos, filesChan = loadTypeAwareData(params.ctx, filesChan, params.stderr, typeLoadOptions{
			eraseHash: params.cfg.SuggestGenerics,
			verbose:   params.cfg.Verbose,
			workers:   params.cfg.TypeLoadWorkers,
		})

		if err := params.ctx.Err(); err != nil {
			return treeBuildResult{err: err}
		}
	}

	return withGenericDecls(
		buildSuffixTreeStandardPass(params, filesChan, typeInfos),
		golang.CollectGenericDecls(typeInfos),
	)
}

// buildSuffixTreeStandardPass parses filesChan into a suffix tree with the
// given type-aware data. Shared by single-mode and combined-mode orchestration.
func buildSuffixTreeStandardPass(
	params buildParams,
	filesChan chan string,
	typeInfos golang.TypeAwareData,
) treeBuildResult {
	var (
		schan     chan []*syntax.Node
		statsChan chan job.ParseStats
	)

	if params.cfg.Workers != 1 {
		schan, statsChan = job.ParseParallel(
			params.ctx,
			filesChan,
			params.cfg.Workers,
			detectionMode(params.cfg),
			params.cfg.MaxChildrenSerial,
			typeInfos,
		)
	} else {
		schan, statsChan = job.Parse(
			params.ctx,
			filesChan,
			detectionMode(params.cfg),
			params.cfg.MaxChildrenSerial,
			typeInfos,
		)
	}

	return finalizeTreeBuild(params, schan, func() job.ParseStats {
		return <-statsChan
	})
}
