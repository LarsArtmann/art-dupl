package artdupl

import (
	"context"
	"path/filepath"
	"sort"
	"time"

	"github.com/LarsArtmann/art-dupl/detection"
	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/suffixtree"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
	errorfamily "github.com/larsartmann/go-error-family"
)

type pipelineResult struct {
	data      []*syntax.Node
	tree      *suffixtree.STree
	fileCount job.ParseStats
}

// buildAnalysisPipeline processes files and prepares data for analysis.
func (d *detector) buildAnalysisPipeline(
	ctx context.Context,
	files []string,
) (*pipelineResult, error) {
	// Load type-aware data if enabled (SDK has all files upfront, unlike CLI)
	typeData := d.loadTypeAwareDataIfEnabled(ctx, files)

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return d.buildPipelineWithTypeData(ctx, files, typeData)
}

// buildPipelineWithTypeData feeds the file channel, parses with the given type
// data, and builds the suffix tree. Shared by single-mode and combined-mode
// orchestration so the combined mode can reuse one go/packages load across
// both passes.
func (d *detector) buildPipelineWithTypeData(
	ctx context.Context,
	files []string,
	typeData golang.TypeAwareData,
) (*pipelineResult, error) {
	d.reportProgress(0, "Starting file processing", "")

	// Create file channel
	fileChan := make(chan string, 100)

	// Feed files to channel in a goroutine
	go d.feedFiles(ctx, files, fileChan)

	syntaxChan, fileCountChan := job.Parse(ctx, fileChan, d.cfg.toDetectionMode(), d.cfg.MaxChildrenSerial, typeData)
	tree, data, done := job.BuildTree(ctx, syntaxChan)

	select {
	case err := <-done:
		if err != nil {
			return nil, errors.Annotate(
				err,
				errorfamily.Orchestration,
				"analysis.tree_build",
				"suffix tree build failed",
			)
		}
	case <-ctx.Done():
		return nil, errors.Annotatef(
			ctx.Err(),
			errorfamily.Transient,
			"analysis.canceled",
			"pipeline canceled after processing %d files",
			len(files),
		)
	case <-time.After(d.opts.Timeout):
		return nil, errors.Detailf(
			ErrAnalysisTimeout,
			"analysis timed out after %v (processing %d files)",
			d.opts.Timeout,
			len(files),
		)
	}

	fileCount := <-fileCountChan

	if err := tree.Update(
		&syntax.Node{Type: -1},
	); err != nil {
		return nil, errors.Annotate(
			err,
			errorfamily.Orchestration,
			"analysis.tree_build",
			"suffix tree terminator update failed",
		)
	}

	d.reportProgress(60, "Building suffix tree", "")

	return &pipelineResult{
		data:      *data,
		tree:      tree,
		fileCount: fileCount,
	}, nil
}

// feedFiles validates each file and sends the accepted ones to fileChan. It
// stops at the first canceled context and closes the channel when done.
func (d *detector) feedFiles(ctx context.Context, files []string, fileChan chan<- string) {
	defer close(fileChan)

	for i, filename := range files {
		select {
		case <-ctx.Done():
			return
		default:
		}

		err := d.validateFile(filename)
		if err != nil {
			d.logger.Warn("Skipping file", "file", filename, "err", err)

			continue
		}

		select {
		case fileChan <- filename:
		case <-ctx.Done():
			return
		}

		progress := float64(i+1) / float64(len(files)) * 50
		d.reportProgress(progress, "Processing files", filename)
	}
}

// loadTypeAwareDataIfEnabled loads go/types information for all .go files when
// type-aware mode is active. Falls back to syntax-only on error.
func (d *detector) loadTypeAwareDataIfEnabled(ctx context.Context, files []string) golang.TypeAwareData {
	if !d.cfg.TypeAware && !d.cfg.SuggestGenerics {
		return golang.TypeAwareData{}
	}

	goFiles := make([]string, 0, len(files))

	for _, f := range files {
		if filepath.Ext(f) == ".go" {
			goFiles = append(goFiles, f)
		}
	}

	if len(goFiles) == 0 {
		return golang.TypeAwareData{}
	}

	typeData, err := golang.LoadTypeAwareDataWithOptions(ctx, goFiles, golang.TypeLoadOptions{
		EraseHash: d.cfg.SuggestGenerics,
		Workers:   d.cfg.TypeLoadWorkers,
	})
	if err != nil {
		if ctx.Err() == nil {
			d.logger.Warn("Type-aware mode failed, falling back to syntax-only", "err", err)
		}

		return golang.TypeAwareData{}
	}

	return typeData
}

// processCloneGroups iterates over clone groups and processes each one.
// The processFn is called for each valid group. Groups are sorted by hash
// before processing to ensure deterministic output regardless of map iteration order.
func (d *detector) processCloneGroups(
	groups map[string][][]*syntax.Node,
	processFn func(*CloneGroup),
) {
	groups = syntax.DeduplicateMemberSets(d.opts.FileReader, groups)

	hashes := make([]string, 0, len(groups))
	for hash := range groups {
		hashes = append(hashes, hash)
	}

	sort.Strings(hashes)

	for _, hash := range hashes {
		frags := groups[hash]

		uniq := syntax.Unique(frags)
		if len(uniq) > 1 {
			group := d.convertToCloneGroup(hash, uniq, d.opts.DetectionMethods[0])
			processFn(group)
		}
	}
}

// createMultiDetector creates a MultiDetector with the detector's configuration.
func (d *detector) createMultiDetector(
	data []*syntax.Node,
	tree *suffixtree.STree,
) *detection.MultiDetector {
	return detection.NewMultiDetector(detection.Config{
		Methods:       d.cfg.DetectionMethods,
		Verbose:       d.opts.Verbose,
		SearchWorkers: d.cfg.SearchWorkers,
	}, data, tree)
}

// runDetection executes the configured detection methods using MultiDetector.
func (d *detector) runDetection(
	ctx context.Context,
	result *pipelineResult,
) ([]*CloneGroup, error) {
	d.reportProgress(70, "Starting duplicate detection", "")

	groups, err := d.detectGroups(ctx, result)
	if err != nil {
		return nil, err
	}

	var allGroups []*CloneGroup

	d.processCloneGroups(groups, func(group *CloneGroup) {
		allGroups = append(allGroups, group)
	})

	d.reportProgress(90, "Processing results", "")

	return allGroups, nil
}

// detectGroups runs the detector over one pipeline and collects matches into
// a hash-keyed group map. Shared by single-mode and combined-mode detection.
func (d *detector) detectGroups(
	ctx context.Context,
	result *pipelineResult,
) (map[string][][]*syntax.Node, error) {
	md := d.createMultiDetector(result.data, result.tree)
	matchesChan := md.FindDuplOver(ctx, d.cfg.Threshold)

	return collectMatchesIntoGroups(ctx, matchesChan)
}

// streamDetectionResults streams detection results to the provided channel.
func (d *detector) streamDetectionResults(
	ctx context.Context,
	result *pipelineResult,
	resultChan chan<- *CloneGroup,
) error {
	groups, err := d.detectGroups(ctx, result)
	if err != nil {
		return err
	}

	d.streamCloneGroups(ctx, groups, resultChan)

	return nil
}

// streamCloneGroups converts a hash-keyed group map into CloneGroups on the
// channel in deterministic (hash-sorted) order.
func (d *detector) streamCloneGroups(
	ctx context.Context,
	groups map[string][][]*syntax.Node,
	resultChan chan<- *CloneGroup,
) {
	d.processCloneGroups(groups, func(group *CloneGroup) {
		select {
		case resultChan <- group:
		case <-ctx.Done():
		}
	})
}

// collectMatchesIntoGroups collects matches from a channel and groups them by hash.
// The fragments of a group are then ordered by file and position, as the CLI
// orders them, so both surfaces show a group's clones in the same order.
func collectMatchesIntoGroups(
	ctx context.Context,
	matchesChan <-chan syntax.Match,
) (map[string][][]*syntax.Node, error) {
	groups := make(map[string][][]*syntax.Node)

	for match := range matchesChan {
		// Check for cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		for _, frag := range match.Frags {
			if len(frag) > 0 {
				groups[match.Hash] = append(groups[match.Hash], frag)
			}
		}
	}

	for _, frags := range groups {
		syntax.SortGroupFragments(frags)
	}

	return groups, nil
}
