// Package provider self-registers art-dupl as a BuildFlow tool provider via
// the go-finding toolsdk (github.com/larsartmann/go-finding/toolsdk).
//
// The registration is a package-level var so it runs at init time: BuildFlow
// blank-imports this package (tools/providers/sdk_imports.go pattern) and
// discovers the spec via toolsdk.All() — zero BuildFlow-side glue. This
// mirrors the go-structure-linter pkg/provider integration (B1).
//
// Detect runs the public SDK (pkg/artdupl) in semantic mode at the default
// threshold and converts groups to go-finding Findings through the
// printer/finding adapter, so GroupID, severity ladder, positions, snippets,
// and Related links come from the same adapter code the CLI's finding output
// uses. The SDK pipeline does not run actionability or generics analysis
// (CLI-only), so Classification is zero-valued: after stripEmptyMetadata the
// classification metadata keys (art-dupl/clone-type, -category, -priority,
// -actionability, -generics-*) are absent from these findings; severity
// gating in BuildFlow works off the threshold ladder regardless.
//
// File discovery mirrors the CLI's default exclusions: only .go/.templ files,
// no dot-directories, vendor/, node_modules/, examples/, demo/, demos/, and
// generated files (gogenfilter, all categories), plus .gitignore-ignored
// files via the same matcher the CLI uses (internal/gitignore).
package provider

import (
	"context"
	"errors"
	"io"
	"os"
	"runtime/debug"

	"github.com/LarsArtmann/art-dupl/domain"
	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/accept"
	"github.com/LarsArtmann/art-dupl/internal/gitignore"
	"github.com/LarsArtmann/art-dupl/pkg/artdupl"
	"github.com/LarsArtmann/art-dupl/printer/finding"
	errorfamily "github.com/larsartmann/go-error-family"
	gofinding "github.com/larsartmann/go-finding"
	toolsdk "github.com/larsartmann/go-finding/toolsdk"
)

// modulePath is this repository's Go module path, used to resolve the
// provider version from build info when compiled as a dependency (the
// BuildFlow consumption mode).
const modulePath = "github.com/LarsArtmann/art-dupl"

// versionFallback matches the SDK's dev-version convention.
const versionFallback = "dev"

// semanticMode labels the SDK's default detection mode in finding metadata.
const semanticMode = "semantic"

// maxAdvisorySeverity is the highest severity the SDK interchange emits.
// The finding interchange feeds pipeline gates that key on error-or-above
// (BuildFlow's default findings gate); a detector-only tool with no Repairer
// must never produce gate-failing findings, or repos with large clone groups
// would fail every run with no automated fix path. The SARIF ladder's
// escalation survives in a tag; the CLI's own output paths are untouched.
const maxAdvisorySeverity = gofinding.SeverityWarning

// originalSeverityTagPrefix marks downgraded findings with the pre-cap
// severity. Hyphenated on purpose: a colonated tag fails report validation,
// which breaks consumers' `--format finding` output (found via PapDashboard
// 2026-09-22 in branching-flow, the same pattern mirrored here).
const originalSeverityTagPrefix = "original-severity-"

// providerOptionThreshold is the declared knob name for the minimum clone
// size. Consumers set it via toolsdk.WithOptions; the SDK kind-checks it
// and the SDK Options validation (1-1000) rejects out-of-range values with
// the domain sentinels.
const providerOptionThreshold = "threshold"

// providerOptionEmitSuppressedAccepted is the declared knob that opts into
// surfacing reviewed duplicates: when true, clone groups covered by an
// in-source art-dupl:accept directive are emitted with a go-finding
// in-source Suppression annotation instead of plain findings, so consumers
// can distinguish reviewed duplication (go-finding drops suppressed findings
// from SARIF by default). Default false keeps the provider's output
// byte-identical to the pre-flag behavior.
const providerOptionEmitSuppressedAccepted = "emit-suppressed-accepted"

// Provider is the registered toolsdk spec. The var initializer performs the
// registration; keeping it as a package-level var (per the toolsdk contract)
// makes the blank import in BuildFlow the entire wiring step.
//
// toolsdk self-registration by design (see package doc).
var Provider = toolsdk.Register(toolsdk.Spec{
	Name: finding.ToolName,
	Description: "Code duplication detection: suffix-tree + AST-hash clones " +
		"(Type 1 exact, Type 2 renamed, Type 3 near-miss) across Go and templ files. " +
		"Semantic mode; the minimum clone size is tunable per run via the \"threshold\" " +
		"option (default 5 statements). " +
		"Crawl includes *_test.go files (the CLI default-ignores them), so group counts " +
		"are intentionally higher than a default CLI run on the same tree",
	// Trigger.Requires is deliberately empty: the SDK Detect path is pure
	// syntax parsing (the go/types load is CLI-only) and works on any
	// directory tree, including non-module layouts, so requiring a go.mod or
	// go.work would needlessly exclude valid workspaces (M59 §f#24).
	Trigger: toolsdk.OnFiles("go", "**/*.go", "**/*.templ"),
	Inputs:  []string{"**/*.go", "**/*.templ"},
	Options: []toolsdk.Option{
		{
			Name:        providerOptionThreshold,
			Kind:        toolsdk.OptionKindInt,
			Default:     artdupl.DefaultThreshold,
			Description: "Minimum duplicated statements for a clone group to be reported (1-1000)",
		},
		{
			Name: providerOptionEmitSuppressedAccepted,
			Kind: toolsdk.OptionKindBool,
			// Default false is load-bearing: no source scanning happens and
			// the output stays byte-identical to the pre-flag behavior.
			Default: false,
			Description: "Annotate clone groups covered by " + accept.MarkerText + " directives " +
				"with in-source suppressions instead of plain findings (reviewed duplication)",
		},
	},
	Detect: cloneDetector{},
	// Self-documenting no-op: the detector is pure-Go (suffix tree over
	// parsed ASTs, no external binary, no network), so there is nothing to
	// probe. Declared explicitly so consumers do not mistake the absent
	// check for an unverified one.
	HealthCheck: func(context.Context) error { return nil },
})

// cloneDetector implements the go-finding Detector contract on top of the
// art-dupl SDK.
type cloneDetector struct{}

// Name implements gofinding.Detector.
func (cloneDetector) Name() string { return finding.ToolName }

// Detect implements gofinding.Detector: analyze the working directory from
// the context (default ".") and return one finding per clone occurrence.
func (cloneDetector) Detect(ctx context.Context) ([]gofinding.Finding, error) {
	findings, _, err := cloneDetector{}.detectWithCoverage(ctx)

	return findings, err
}

// DetectV2 implements gofinding.DetectorV2 (go-finding core v1.15.0+): the
// identical run to Detect plus coverage evidence. FilesScanned is the crawl's
// file count, so a host can distinguish "clean repo, every file seen" from
// "coverage not measured" — both look like zero findings, but only the first
// is a measured zero. SkippedModules stays empty by policy: the crawl
// deliberately descends into nested go.mod trees (cross-module clones are
// real findings; see the provider posture note in TODO_LIST T20).
// gofinding.RunDetect picks this up via its DetectorV2 type assertion, so
// hosts upgrade to coverage evidence without any wire change.
func (cloneDetector) DetectV2(ctx context.Context) (gofinding.DetectResult, error) {
	findings, scanned, err := cloneDetector{}.detectWithCoverage(ctx)
	if err != nil {
		return gofinding.DetectResult{}, err
	}

	return gofinding.DetectResult{Findings: findings, FilesScanned: scanned}, nil
}

// providerRunOptions holds the options this provider reads from the run context.
type providerRunOptions struct {
	threshold      int
	emitSuppressed bool
}

// runOptionsFromContext reads the provider's declared options from ctx.
//
// Fleet-semantics option reads (toolsdk v1.16.0 typed accessors): unset
// yields the declared default, a present value of the wrong Go kind is a
// loud ErrOptionKindMismatch error — only reachable by callers that
// bypassed Spec.ValidateOptions (the D1 declaration-only contract is
// unchanged: validation never inspects consumer values).
func runOptionsFromContext(ctx context.Context) (providerRunOptions, error) {
	threshold, err := toolsdk.IntFromContext(ctx, providerOptionThreshold, artdupl.DefaultThreshold)
	if err != nil {
		return providerRunOptions{}, duplerrors.Annotatef(
			err,
			errorfamily.Rejection,
			"provider.threshold_option",
			"read %q option",
			providerOptionThreshold,
		)
	}

	emitSuppressed, err := toolsdk.BoolFromContext(ctx, providerOptionEmitSuppressedAccepted, false)
	if err != nil {
		return providerRunOptions{}, duplerrors.Annotatef(
			err,
			errorfamily.Rejection,
			"provider.option",
			"read %q option",
			providerOptionEmitSuppressedAccepted,
		)
	}

	return providerRunOptions{threshold: threshold, emitSuppressed: emitSuppressed}, nil
}

// detectWithCoverage is the shared run behind Detect and DetectV2: crawl the
// working directory, run the SDK, and return the findings plus the number of
// files the crawl actually selected.
func (cloneDetector) detectWithCoverage(ctx context.Context) ([]gofinding.Finding, int, error) {
	ctx = toolsdk.EnsureContext(ctx)

	dir := gofinding.WorkingDirFromContext(ctx)
	if dir == "" {
		dir = "."
	}

	files, err := collectSourceFiles(dir, gitignore.LoadTree(dir, io.Discard))
	if err != nil {
		return nil, 0, duplerrors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"provider.collect",
			"collect source files under %s",
			dir,
		)
	}

	if len(files) == 0 {
		return []gofinding.Finding{}, 0, nil
	}

	opts := providerOptions()

	runOpts, err := runOptionsFromContext(ctx)
	if err != nil {
		return nil, 0, err
	}

	opts.Threshold = runOpts.threshold

	var acceptedSet *accept.AcceptedSet
	if runOpts.emitSuppressed {
		acceptedSet = accept.NewAcceptedSet(os.ReadFile)
	}

	detector, err := artdupl.NewDetector(opts)
	if err != nil {
		return nil, 0, duplerrors.Annotate(
			err,
			errorfamily.Orchestration,
			"provider.detector",
			"create art-dupl detector",
		)
	}

	defer func() { _ = detector.Close() }()

	result, err := detector.FindClones(ctx, files)
	if err != nil {
		// A clone-free repo is a successful Detect run, not an error: the
		// SDK surfaces zero groups as a sentinel.
		if errors.Is(err, artdupl.ErrNoDuplicatesFound) {
			return []gofinding.Finding{}, len(files), nil
		}

		return nil, 0, duplerrors.Annotatef(
			err,
			errorfamily.Orchestration,
			"provider.detect",
			"detect clones in %s",
			dir,
		)
	}

	findings := findingsFromGroups(result.CloneGroups, acceptedSet)

	// Checkout-independent output (go-finding v1.16.0 Relativize): rewrite
	// absolute crawl paths to dir-relative slash paths and regenerate IDs
	// from the new positions. Kills host-path leakage in IDs (upstream
	// go-finding#47): the same clone fact yields the same finding on any
	// machine, so orchestrator baselines gate identically across lanes.
	return gofinding.Relativize(findings, dir), len(files), nil
}

// providerOptions configures the SDK for finding interchange: snippets are
// required (they become Finding.Snippet) and per-group occurrence caps are
// lifted (BuildFlow gates per finding, so truncation would hide instances).
// The threshold option (if the consumer set one) is applied by Detect before
// this is validated.
func providerOptions() *artdupl.Options {
	opts := artdupl.DefaultOptions()
	opts.IncludeFragments = true
	opts.MaxClonesPerGroup = 0

	return opts
}

// findingsFromGroups converts SDK clone groups into go-finding findings via
// the shared printer/finding adapter, keeping IDs, GroupIDs, and positions
// identical to the CLI's finding output for the same group input. Severity
// is advisory-capped (see capAdvisorySeverities). Classification metadata
// keys are intentionally absent: the SDK pipeline never computes them (see
// the package doc). A non-nil acceptedSet (the emit-suppressed-accepted
// option) annotates groups covered by art-dupl:accept directives with
// in-source suppressions; the CLI-equivalent predicate semantics come from
// internal/accept, the same package cmd aliases.
func findingsFromGroups(groups []*artdupl.CloneGroup, acceptedSet *accept.AcceptedSet) []gofinding.Finding {
	opts := finding.Options{
		Version:         providerVersion(),
		Threshold:       artdupl.DefaultThreshold,
		DetectionMethod: semanticMode,
	}

	if acceptedSet != nil {
		opts.EmitSuppressedAccepted = true
		opts.Accepted = acceptedSet.IsAccepted
	}

	findings := make([]gofinding.Finding, 0, len(groups))
	for _, group := range groups {
		findings = append(findings, finding.ToFindings(toProcessedGroup(group), opts)...)
	}

	capAdvisorySeverities(findings)
	stripEmptyMetadata(findings)

	return findings
}

// capAdvisorySeverities downgrades error findings to warning, appending an
// original-severity tag. Mutates the slice in place. The shared adapter's
// ladder mirrors the SARIF printer's error escalation, but the interchange
// consumer gates on error-or-above over findings nothing can auto-fix
// (detector-only provider), so the SDK surface tops out at warning.
func capAdvisorySeverities(findings []gofinding.Finding) {
	for i := range findings {
		if findings[i].Severity != gofinding.SeverityError && findings[i].Severity != gofinding.SeverityCritical {
			continue
		}

		findings[i].Tags = append(
			findings[i].Tags,
			gofinding.Tag(originalSeverityTagPrefix+findings[i].Severity.String()),
		)
		findings[i].Severity = maxAdvisorySeverity
	}
}

// stripEmptyMetadata drops empty-valued metadata entries. The shared adapter
// emits classification keys unconditionally; the SDK pipeline (unlike the
// CLI) has no classification, so those keys would all be empty strings.
func stripEmptyMetadata(findings []gofinding.Finding) {
	for i := range findings {
		metadata := findings[i].Metadata

		for key, value := range metadata {
			if value == "" {
				delete(metadata, key)
			}
		}
	}
}

// toProcessedGroup maps an SDK CloneGroup onto the domain group shape the
// finding adapter consumes. Classification stays zero-valued: the SDK
// pipeline (unlike the CLI) does not run actionability analysis.
func toProcessedGroup(group *artdupl.CloneGroup) domain.ProcessedCloneGroup {
	clones := make([]domain.ProcessedClone, 0, len(group.Clones))
	for _, cl := range group.Clones {
		clones = append(clones, domain.ProcessedClone{
			CloneRef:    cl.CloneRef,
			StartPos:    int32(cl.StartPos),
			EndPos:      int32(cl.EndPos),
			ColumnStart: int32(cl.ColumnStart),
			ColumnEnd:   int32(cl.ColumnEnd),
			TokenCount:  cl.Size,
		})
	}

	return domain.NewProcessedCloneGroup(group.Hash, clones)
}

// providerVersion resolves the art-dupl version from build info. When
// compiled as a dependency (BuildFlow's consumption mode) the main-module
// version belongs to the consumer, so the dependency table is the source of
// truth there.
func providerVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return versionFallback
	}

	return providerVersionFrom(info)
}

// providerVersionFrom extracts the art-dupl version from a build-info record.
// Seam for tests: a release build of this module reports its own version; a
// dependency build (BuildFlow's consumption mode) reads the module from the
// dependency table; anything else falls back to the dev placeholder.
func providerVersionFrom(info *debug.BuildInfo) string {
	if info.Main.Path == modulePath && isReleaseVersion(info.Main.Version) {
		return info.Main.Version
	}

	for _, dep := range info.Deps {
		if dep.Path == modulePath && dep.Version != "" {
			return dep.Version
		}
	}

	return versionFallback
}

// isReleaseVersion filters the placeholder versions build info reports for
// local development builds.
func isReleaseVersion(version string) bool {
	return version != "" && version != "(devel)"
}
