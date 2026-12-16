## Symptom

Text, JSON and HTML footers carry the analyzer version only:

```console
Detected 2046 clone groups, 664 shown (363 non-actionable, 1019 filtered suppressed). [art-dupl v0.10.0-37-g996ea5d0-996ea5d]
```

`baseline.File` records `version`, `threshold`, `recordedAt`, `entries` and `analyzer` (`baseline/baseline.go:111-119`). Neither says which tree was scanned. Every status report that quotes a run pins the analyzed commit by hand — the 2026-12-16 k8s report retrieved `b63bb470` after a 2h54m run. A baseline recorded against tree X and checked against tree Y has `recordedAt` and nothing else to explain why everything reads as new.

## Root cause (source)

`printer/text.go:75` (d3c3178d):

```go
	return fmt.Sprintf(" [art-dupl %s]", p.versionFooter)
```

`cmd/baseline_identity.go:52` — `analyzerIdentity` describes the analyzer only. ADR-0029 scoped it that way on purpose (the binary must not gate compatibility); the scanned tree was not part of it.

## Design

- [ ] Auto-detect `git rev-parse --short HEAD` plus a dirty flag when the crawl root is inside a git work tree; empty and no error outside git or without `git`.
- [ ] Footer: `[art-dupl v0.10.0-37-g996ea5d0, tree b63bb470]`.
- [ ] `baseline.File`: optional `tree` field (`rev`, `dirty`), recorded and never compared — provenance like the analyzer version, not a gate.
- [ ] Goldens that pin the footer byte-for-byte run with the detection off.

## To verify

- [ ] In a git repo the footer names the rev; outside git the footer is byte-identical to today's.
- [ ] A baseline with the field loads in a binary that ignores it, and the reverse.

💘 Generated with Crush
