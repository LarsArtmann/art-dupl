package printer

import (
	"github.com/LarsArtmann/art-dupl/domain"
	duplerrors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/pkg/position"
	"github.com/LarsArtmann/art-dupl/printer/actionability"
	"github.com/LarsArtmann/art-dupl/syntax"
	"github.com/LarsArtmann/art-dupl/syntax/golang"
	errorfamily "github.com/larsartmann/go-error-family"
)

// ErrZeroLengthDuplicate indicates a duplicate group with no nodes was encountered.
var ErrZeroLengthDuplicate error = domain.ErrZeroLengthClone

type (
	CloneCategory       = domain.CloneCategory
	ClonePriority       = domain.ClonePriority
	CloneClassification = domain.CloneClassification
)

// ToCloneNodeSeqs converts raw syntax.Node sequences into domain.CloneNode
// sequences. This is the exported bridge that decouples the actionability
// evaluation layer from syntax.Node internals. External callers (e.g. cmd/)
// use this before calling EvaluateActionability.
func ToCloneNodeSeqs(dups [][]*syntax.Node) [][]*domain.CloneNode {
	return toCloneNodeSeqs(dups)
}

// toCloneNodeSeqs converts raw syntax.Node sequences into domain.CloneNode
// sequences. This is the bridge that decouples the actionability evaluation
// layer from syntax.Node internals.
func toCloneNodeSeqs(dups [][]*syntax.Node) [][]*domain.CloneNode {
	result := make([][]*domain.CloneNode, len(dups))
	for i, seq := range dups {
		result[i] = make([]*domain.CloneNode, len(seq))
		for j, n := range seq {
			result[i][j] = syntaxToCloneNode(n)
		}
	}

	return result
}

// syntaxToCloneNode recursively converts a syntax.Node subtree into an
// immutable domain.CloneNode, decoding the base AST type from the semantic
// encoding.
func syntaxToCloneNode(n *syntax.Node) *domain.CloneNode {
	cn := &domain.CloneNode{
		Name:                 n.Name,
		Filename:             n.Filename,
		VarType:              n.VarType,
		BaseType:             golang.DecodeBaseType(n.Type),
		EnclosingReturnArity: n.EnclosingReturnArity,
		InterfaceMethod:      n.InterfaceMethod,
		IsAlias:              n.IsAlias,
		GoSnippet:            n.GoSnippet,
	}
	if len(n.Children) > 0 {
		cn.Children = make([]*domain.CloneNode, len(n.Children))
		for i, c := range n.Children {
			cn.Children[i] = syntaxToCloneNode(c)
		}
	}

	return cn
}

// DefaultGenericsMinLines is the default minimum line count (across all clone
// instances) for a group to qualify as a generics-extraction candidate. Most
// noise is 1-2 statement clones; genuine generics candidates are multi-line
// algorithm blocks.
const DefaultGenericsMinLines = 4

// ProcessOption customizes how ProcessClones classifies clone groups.
type ProcessOption func(*processConfig)

type processConfig struct {
	// genericsMinLines is the minimum line count (across all instances) for a
	// generics-extraction candidate. Values <= 0 disable the line gate.
	genericsMinLines int

	// genericDecls is the run-wide generic-declaration index
	// (qualified name → type-param count) used by the reuse-existing-generic
	// verdict. nil/empty disables the reuse suggestion.
	genericDecls map[string]int

	// disabledPatterns are actionability patterns disabled via
	// --disable-pattern. Disabled patterns must not disqualify generics
	// candidacy nor be recorded as the group's pattern label — the flag is a
	// full opt-out, not just a suppression toggle.
	disabledPatterns map[actionability.PatternLabel]bool
}

// WithGenericsMinLines sets the minimum line count for generics-extraction
// candidates. The minimum is taken across all clone instances in the group,
// mirroring --min-lines suppression semantics. Pass 0 to disable the gate.
func WithGenericsMinLines(minLines int) ProcessOption {
	return func(conf *processConfig) {
		conf.genericsMinLines = minLines
	}
}

// WithGenericDecls provides the run-wide generic-declaration index (from
// golang.CollectGenericDecls over the suggest-generics type-aware data). When
// set, generics candidates whose divergences are all instantiations of one
// indexed generic get a reuse suggestion instead of an extraction suggestion.
func WithGenericDecls(decls map[string]int) ProcessOption {
	return func(conf *processConfig) {
		conf.genericDecls = decls
	}
}

// WithDisabledPatterns excludes the given actionability patterns from label
// evaluation inside ProcessClones, so disabled patterns neither mark the
// group non-actionable nor veto generics candidacy. Mirrors the semantics of
// cmd's --disable-pattern for every consumer of NodesToGroup/ProcessClones.
func WithDisabledPatterns(disabled map[actionability.PatternLabel]bool) ProcessOption {
	return func(conf *processConfig) {
		conf.disabledPatterns = disabled
	}
}

// ProcessClones converts raw syntax.Node groups into ProcessedClone slices.
// This is the single point where [][]*syntax.Node is decoded into domain types,
// eliminating the need for each printer to understand AST internals.
func ProcessClones(fread ReadFile, dups [][]*syntax.Node, opts ...ProcessOption) ([]domain.ProcessedClone, error) {
	if len(dups) == 0 {
		return nil, nil
	}

	conf := processConfig{genericsMinLines: DefaultGenericsMinLines}
	for _, opt := range opts {
		opt(&conf)
	}

	clones := make([]domain.ProcessedClone, len(dups))

	for i, dup := range dups {
		cnt := len(dup)
		if cnt == 0 {
			return nil, duplerrors.Detailf(ErrZeroLengthDuplicate, "at index %d", i)
		}

		nstart := dup[0]
		nend := dup[cnt-1]

		fileInfo, err := ProcessNodeRange(fread, nstart, nend)
		if err != nil {
			return nil, duplerrors.Annotatef(
				err,
				errorfamily.Orchestration,
				"clone.process",
				"failed to process node range for file %s (index %d)",
				nstart.Filename,
				i,
			)
		}

		fragment := extractContent(fileInfo, nstart, nend)
		tokens := cnt
		lines := fileInfo.LineEnd - fileInfo.LineStart + 1

		clones[i] = domain.ProcessedClone{
			Filename:    fileInfo.Filename,
			LineStart:   fileInfo.LineStart,
			LineEnd:     fileInfo.LineEnd,
			Fragment:    string(fragment),
			StartPos:    nstart.Pos,
			EndPos:      nend.End,
			ColumnStart: int32(position.OffsetToColumn(fileInfo.Content, int(nstart.Pos))),
			ColumnEnd:   int32(position.OffsetToColumn(fileInfo.Content, int(nend.End))),
			TokenCount:  tokens,
			FileSize:    len(fileInfo.Content),
			Classification: actionability.ClassifyClone(domain.ClassificationInput{
				Filename:  fileInfo.Filename,
				NodeType:  golang.DecodeBaseType(nstart.Type),
				Tokens:    tokens,
				Lines:     lines,
				GoSnippet: nstart.GoSnippet,
			}),
		}
	}

	// Populate group-level Actionability and CloneType after all per-instance
	// classifications are computed. Both are group properties: every instance
	// in a clone group shares the same actionability verdict and clone type.
	// Disabled patterns (--disable-pattern) are honored here so the recorded
	// label, the suppression verdict, and the generics-candidacy gate all see
	// the same pattern set.
	label, verdict := actionability.EvaluateActionabilityWithLabelAndDisabled(
		toCloneNodeSeqs(dups), conf.disabledPatterns,
	)
	cloneType := classifyCloneType(dups)

	// Trivial-fragment shape label (issue #11): a single token on a single
	// line in every instance carries no extractable logic. Applied only when
	// the pattern table had no opinion (label == none) — a more specific
	// boilerplate match keeps its label — and never overrides
	// --disable-pattern trivial-fragment.
	if label == actionability.PatternNone &&
		actionability.EvaluateTrivialFragment(clones[0].TokenCount, cloneLineCounts(clones), conf.disabledPatterns) {
		label = actionability.PatternTrivialFragment
		verdict = domain.NonActionable
	}

	// Generics-extraction candidacy is precision-gated: a group qualifies only
	// when it is NOT recognized boilerplate (any matched actionability pattern
	// disqualifies — error-propagation, guard-clause, single-call-expression,
	// etc. have type differences but are idioms, not generics candidates) and
	// every instance reaches the minimum line count.
	var genericsCandidate bool

	var genericsHint string

	if label == actionability.PatternNone && passesGenericsLineGate(conf, clones) {
		genericsCandidate, genericsHint = ClassifyGenericsCandidate(toCloneNodeSeqs(dups))
		genericsHint = annotateAlreadyGeneric(conf, dups, genericsCandidate, genericsHint)
	}

	for i := range clones {
		clones[i].Classification.Actionability = verdict
		clones[i].Classification.CloneType = cloneType
		clones[i].Classification.Extractability = domain.AssessExtractability(
			clones[i].LineCount(), len(clones),
			clones[i].Classification.Category.IsCompleteUnit(),
		)
		clones[i].Classification = actionability.ApplyPatternLabel(
			clones[i].Classification, label,
		)

		if label != actionability.PatternNone {
			clones[i].Classification.NonActionablePattern = string(label)
		}

		clones[i].Classification.GenericsCandidate = genericsCandidate
		clones[i].Classification.GenericsHint = genericsHint

		if genericsCandidate && clones[i].Classification.Actionability == domain.Actionable {
			clones[i].Classification.Suggestion = genericsSuggestion(conf, toCloneNodeSeqs(dups))
		}
	}

	return clones, nil
}

// annotateAlreadyGeneric appends the over-engineering note (plan T6) when
// the clones instantiate shared generics but are not pure reuse candidates;
// pure reuse groups keep their clean hint (they get the stronger "Reuse
// existing generic" suggestion instead).
func annotateAlreadyGeneric(
	conf processConfig, dups [][]*syntax.Node, candidate bool, hint string,
) string {
	if !candidate || conf.genericDecls == nil {
		return hint
	}

	seqs := toCloneNodeSeqs(dups)

	if !usesIndexedGenericInstantiation(seqs, conf.genericDecls) {
		return hint
	}

	if _, _, reuses := ClassifyReuseExistingGeneric(seqs, conf.genericDecls); reuses {
		return hint
	}

	return hint + alreadyGenericNote
}

// genericsSuggestion decides between the two candidate suggestions: when the
// group's divergences are all instantiations of one indexed generic, reuse it
// (zero new abstraction); otherwise extraction is the right advice. The reuse
// hint replaces the divergence summary so users see the actionable form.
func genericsSuggestion(conf processConfig, seqs [][]*domain.CloneNode) string {
	if declKey, count, ok := ClassifyReuseExistingGeneric(seqs, conf.genericDecls); ok {
		return "Reuse existing generic " + golang.FormatGenericParams(shortDeclName(declKey), count)
	}

	return "Extract to generic function"
}

// shortDeclName strips the package-path from a qualified declaration key for
// suggestion text ("github.com/x/pkg.Box" → "pkg.Box" keeps enough context to
// find the declaration without the full import path noise).
func shortDeclName(declKey string) string {
	return shortenTypeString(declKey)
}

// cloneLineCounts collects the per-instance line counts of a group.
func cloneLineCounts(clones []domain.ProcessedClone) []int {
	counts := make([]int, len(clones))
	for i := range clones {
		counts[i] = clones[i].LineCount()
	}

	return counts
}

// passesGenericsLineGate reports whether every clone instance in the group
// reaches the configured minimum line count. Mirrors --min-lines suppression
// semantics: the weakest instance decides. Values <= 0 disable the gate.
func passesGenericsLineGate(conf processConfig, clones []domain.ProcessedClone) bool {
	if conf.genericsMinLines <= 0 {
		return true
	}

	for i := range clones {
		if clones[i].LineCount() < conf.genericsMinLines {
			return false
		}
	}

	return true
}

// classifyCloneType determines the Bellon clone type (1/2/3) for a group of
// fragments by comparing the identifier Name fields across corresponding nodes.
//
// The suffix tree matches on Node.Type only; Name is never part of the matching
// criterion. Therefore any Name divergence across fragments signals a renamed
// (parameterized) clone:
//
//   - Type 1 (exact): every node position has identical Name across ALL fragments.
//   - Type 2 (parameterized): structure matches (guaranteed by the suffix tree)
//     but at least one identifier name differs between fragments.
//   - Type 3 (near-miss): fragments differ in length. The suffix tree normally
//     guarantees equal-length fragments, so this is a defensive fallback.
//
// In exact mode (verbatim name hashing) matched nodes always share identical
// Names, so clones are Type 1. In semantic mode (alpha-normalization, the
// default), renamed identifiers match structurally while their original Names
// diverge, producing Type 2 classifications. Structural mode ignores names
// entirely, also yielding Type 2 when names happen to differ.
func classifyCloneType(dups [][]*syntax.Node) domain.CloneType {
	if len(dups) < 2 {
		return domain.CloneType1
	}

	// Walk node.Children directly to collect Names in pre-order. We deliberately
	// avoid syntax.Serialize here because it destructively mutates n.Type for
	// statement nodes via fingerprintSubtree — calling it during classification
	// corrupts the tree for downstream consumers.
	nameSeqs := make([][]string, len(dups))
	for i, dup := range dups {
		nameSeqs[i] = collectNamesPreOrder(dup)
	}

	first := nameSeqs[0]

	for _, other := range nameSeqs[1:] {
		if len(other) != len(first) {
			return domain.CloneType3
		}

		for i := range first {
			if first[i] != other[i] {
				return domain.CloneType2
			}
		}
	}

	return domain.CloneType1
}

// collectNamesPreOrder traverses the given nodes and all their descendants in
// pre-order, collecting the Name field of each node. Unlike syntax.Serialize,
// this does NOT mutate any node fields.
func collectNamesPreOrder(nodes []*syntax.Node) []string {
	var names []string

	var walk func(n *syntax.Node)

	walk = func(n *syntax.Node) {
		names = append(names, n.Name)
		for _, child := range n.Children {
			walk(child)
		}
	}

	for _, node := range nodes {
		walk(node)
	}

	return names
}

// NodesToGroup converts raw syntax.Node groups into a ProcessedCloneGroup.
// Options are forwarded to ProcessClones (e.g. WithGenericsMinLines).
func NodesToGroup(
	fread ReadFile,
	hash string,
	dups [][]*syntax.Node,
	opts ...ProcessOption,
) (domain.ProcessedCloneGroup, error) {
	clones, err := ProcessClones(fread, dups, opts...)
	if err != nil {
		return domain.ProcessedCloneGroup{}, duplerrors.Annotatef(
			err, errorfamily.Orchestration, "clone.process", "process clones for hash %s", hash,
		)
	}

	return domain.NewProcessedCloneGroup(hash, clones), nil
}
