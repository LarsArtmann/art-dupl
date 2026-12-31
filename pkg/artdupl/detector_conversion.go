package artdupl

import (
	"runtime/debug"
	"time"

	"github.com/LarsArtmann/art-dupl/pkg/position"
	"github.com/LarsArtmann/art-dupl/syntax"
)

// convertToCloneGroup converts internal format to SDK CloneGroup format.
func (d *detector) convertToCloneGroup(
	hash string,
	frags [][]*syntax.Node,
	method DetectionMethod,
) *CloneGroup {
	// First pass: convert fragments and filter out invalid/nil clones
	validClones := make([]*Clone, 0, len(frags))
	totalSize := 0
	maxLines := 0

	for _, frag := range frags {
		//art-dupl:accept nil-guard continue idiom, shared with the accept-directive and type-cache walkers (2026-12-31 self-scan)
		clone := d.convertFragmentToClone(frag)
		if clone == nil {
			continue
		}

		err := clone.IsValid()
		if err != nil {
			d.logger.Warn("Skipping invalid clone", "err", err)

			continue
		}

		validClones = append(validClones, clone)
		totalSize += clone.Size

		lines := clone.LineEnd - clone.LineStart + 1
		if lines > maxLines {
			maxLines = lines
		}
	}

	// Skip groups with no valid clones
	if len(validClones) == 0 {
		return nil
	}

	// Limit clones per group if specified
	if d.opts.MaxClonesPerGroup > 0 && len(validClones) > d.opts.MaxClonesPerGroup {
		validClones = validClones[:d.opts.MaxClonesPerGroup]
	}

	return &CloneGroup{
		Hash:      hash,
		Clones:    validClones,
		Size:      totalSize,
		LineCount: maxLines,
		Method:    method,
	}
}

// convertFragmentToClone converts a syntax fragment to SDK Clone format.
// Returns nil for empty fragments (not valid clones).
func (d *detector) convertFragmentToClone(frag []*syntax.Node) *Clone {
	if len(frag) == 0 {
		return nil
	}

	firstNode := frag[0] //nolint:gosec // guarded by the len == 0 return above; false positive in gosec v2.30.0 (securego/gosec#1877)
	lastNode := frag[len(frag)-1]

	startPos := int(firstNode.Pos)
	endPos := int(lastNode.End)

	clone := &Clone{
		Filename: firstNode.Filename,
		// Historical no-reader fallback: lines degrade to the byte offsets.
		LineStart: startPos,
		LineEnd:   endPos,
		StartPos:  startPos,
		EndPos:    endPos,
		Size:      len(frag),
	}

	if d.opts.FileReader != nil {
		content, err := d.opts.FileReader(firstNode.Filename)
		if err == nil && len(content) > 0 {
			clone.LineStart, clone.LineEnd = position.ByteRangeToLines(content, startPos, endPos)
			clone.ColumnStart = position.OffsetToColumn(content, startPos)
			clone.ColumnEnd = position.OffsetToColumn(content, endPos)
		}
	}

	if d.opts.IncludeFragments {
		clone.Fragment = d.extractFragmentContent(frag)
	}

	return clone
}

// extractFragmentContent extracts the actual source code for a fragment.
func (d *detector) extractFragmentContent(frag []*syntax.Node) string {
	if len(frag) == 0 {
		return ""
	}

	first := frag[0] //nolint:gosec // guarded by the len == 0 return above; false positive in gosec v2.30.0 (securego/gosec#1877)

	content, err := d.opts.FileReader(first.Filename)
	if err != nil {
		d.logger.Warn("Failed to read file", "file", first.Filename, "err", err)

		return ""
	}

	start, end := first.Pos, frag[len(frag)-1].End

	if start < 0 || int(end) > len(content) || start >= end {
		return ""
	}

	return string(content[start:end])
}

// finalizeResult builds the Result, reports completion progress, and applies
// the no-duplicates contract shared by every detection path.
func (d *detector) finalizeResult(
	cloneGroups []*CloneGroup,
	fileCount, linesAnalyzed int,
	startTime time.Time,
) (*Result, error) {
	result := d.buildResult(cloneGroups, fileCount, linesAnalyzed, startTime)

	d.reportProgress(100, "Analysis complete", "")

	if len(result.CloneGroups) == 0 {
		return nil, ErrNoDuplicatesFound
	}

	return result, nil
}

// buildResult creates final Result structure.
func (d *detector) buildResult(cloneGroups []*CloneGroup, fileCount, linesAnalyzed int, startTime time.Time) *Result {
	analysisTime := time.Since(startTime)

	// Filter out nil clone groups
	validGroups := make([]*CloneGroup, 0, len(cloneGroups))
	for _, group := range cloneGroups {
		if group != nil {
			validGroups = append(validGroups, group)
		}
	}

	// Calculate summary statistics
	totalClones := 0
	for _, group := range validGroups {
		totalClones += len(group.Clones)
	}

	return &Result{
		CloneGroups: validGroups,
		Summary: &Summary{
			TotalFiles:    fileCount,
			TotalClones:   totalClones,
			TotalGroups:   len(validGroups),
			AnalysisTime:  analysisTime,
			MethodsUsed:   d.opts.DetectionMethods,
			LinesAnalyzed: linesAnalyzed,
		},
		Metadata: &Metadata{
			Version:    sdkVersion(),
			Timestamp:  time.Now(),
			ConfigHash: d.configDebugString(d.opts),
			Toolchain:  goVersion(),
		},
	}
}

func sdkVersion() string {
	return buildInfoValue("dev", func(info *debug.BuildInfo) string {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version
		}

		return "dev"
	})
}

func goVersion() string {
	return buildInfoValue("go", func(info *debug.BuildInfo) string {
		return info.GoVersion
	})
}

// buildInfoValue returns fallback when debug.ReadBuildInfo fails, otherwise
// returns fn(info). Centralizes the "read build info or fall back" idiom.
func buildInfoValue(fallback string, fn func(*debug.BuildInfo) string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return fallback
	}

	return fn(info)
}
