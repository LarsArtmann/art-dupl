# docs/status/archived/ — Archive Regimes and Gates

Point-in-time snapshots (status reports, plans) whose items are fully resolved
or explicitly routed. Archived ≠ deleted: every file here is a historical
record; nothing in it is re-litigated.

**Last counted: 2026-12-18 (plan A14b, nineteen reports and one index narrative archived) — 568 snapshots:
306 regime A, 23 regime A-lite, 239 regime B.** Counts are computed, never asserted:

```bash
cd docs/status/archived
SNAP=$(ls *.md | grep -v '^README.md$' | grep -v '^MANIFEST-' )
STRUCK=$(grep -l '~~' $SNAP | sort); BANNER=$(grep -l 'Resolution (2026-10-05)' $SNAP | sort)
# A = |STRUCK|, A-lite = |BANNER \ STRUCK|, B = |snapshots| − A − A-lite
```

`README.md` (this file) and `MANIFEST-*.md` are excluded from the snapshot
count by design — a manifest lives inside the dir it documents.

## The two regimes

### Regime A — inline-annotated (the standard since 2026-09-28)

Every numbered item in the file carries an inline verdict:

```markdown
12. ~~Fix warmup store pollution~~ done at `91419533`
```

Variants: `done at <hash/date — evidence>`, `Won't implement — <reason>`,
`parked — <where>`. Open items are left bare — absence of a marker IS the
"open" signal. Files qualify for archiving only when EVERY item is resolved
or routed; the annotation happens BEFORE the `git mv`.

**Citation sweep before every move (2026-11-15):** bulk `git mv` batches broke two
path citations in the 2026-11-15 wave (a report referenced a moved planning
doc by its old path). Before moving any file, `grep -rn "<old-rel-path>"`
over the repo (excluding `docs/status/archived/` itself and `.git/`) and fix
each hit to the new path IN THE SAME commit as the move; stale citations
inside archived files are exempt (historical record, not a live pointer).

### Regime A-lite — dated banner, grouped verdict (2026-10-05 pass)

Files archived by the 2026-10-05 pass whose per-item strike specs failed the
annotator's key grammar (agent-derived keys vs the files' bare `1.`/`2.`
numbering; the atomicity guard correctly refused them all). They carry a dated
`> **Resolution (2026-10-05):** ...` banner stating the grouped verdict
("N items verified resolved, M open — routed ...") instead of per-item
strikes. **Honesty statement:** the per-item evidence exists in the pass
record (`docs/status/2026-10-05_pass-verdicts/`), not on the lines
themselves — a reader must trust the banner's count. Converting A-lite to
full A is mechanical re-keying (`--emit-keys`), not re-verification; that
follow-up is tracked in the docs-health report's P0 list.

### Regime B — legacy (pre-2026-09-28)

Files archived before the strikethrough regime existed. Their items carry NO
verdicts; a reader cannot tell from the file whether it shipped. The pass
that consolidated them (commit `32f12cad`) deliberately did NOT retrofit
annotations — striking items without per-item verification would fabricate
evidence, which is worse than silence.

### Sibling archive dirs

The same lifecycle applies outside `docs/status/`: `docs/reviews/archived/`
(9 self-reviews, fully resolved) and `docs/feedback/done/` (21 implemented
feedback files; moved there only when the feedback shipped). These dirs have
no README of their own — this section is their convention record.

### Non-md artifacts (decided 2026-10-06, third-pass deferral closed)

- **Renders with an `.md` sibling** (`.html`/`.svg`/`.d2`/`.mmd` generated
  from it): companion artifacts, not claims — never banner them; they move
  beside their `.md` when it archives.
- **Solo HTML reports** (9 in `docs/status/`, June–Aug 2026; no `.md`
  exists — the HTML IS the record): same ANNOTATE-then-move protocol as
  `.md`; they archive only when their items are verified resolved. Not
  blanket-movable without that verification.
- **`docs/research/*.html` deep-dives + architecture diagrams**: living
  documents under the AGENTS HTML-report tracking policy (dated ledger
  sections, never rewrite) — docs-health leaves them alone.

## Retrofit policy (the g1 decision, current state)

Retrofitting regime B is **not scheduled**. It would cost roughly 2–3 focused
docs-health sessions (≈30 files per session at the verified per-item protocol:
read item → grep/CHANGELOG-verify → strike with evidence → check-rows gate).
The verdict on whether that calendar is ever spent rests with Lars (open
question g1 in `docs/status/2026-09-28_21-54_docs-health-full-audit-pass.md`).
Until an explicit go, the honest reading instruction for regime B files is:
**treat every unmarked item as status-unknown, not as open** — route anything
that matters into TODO_LIST instead of trusting the file.

## Gates (run over every batch after annotating)

```bash
# Presence: every file in the touched set carries at least one strikethrough
grep -rLn '~~' docs/status/archived/   # must print NOTHING for regime-A scope

# Uniformity: no PARTIAL table rows (mixed struck/unstruck) — the planted-miss class
python3 ~/.config/crush/skills/docs-health/assets/check-rows.py <file...>
```

Batch annotation tooling: `scripts/annotate-status-items.py` (atomic per file;
spec grammar documented in its header; duplicate spec keys are a hard error).
ALWAYS dry-run a new file shape on a /tmp copy first, generate keys with
`--emit-keys <file> <lineno...>` (never from memory), and `--verify` before
every real run — it prints `lineNo: matched line` per key and writes nothing.
Fixture tests: `scripts/check-annotator.sh` (22 assertions).

Batch driver (banner/FIX/AUDIT modes + annotator fallback):
`scripts/docs-health-driver.py`; its 2026-10-05 verdict corpus (~2,500
per-item verdicts with evidence) is committed at
`docs/status/2026-10-05_pass-verdicts/`.

## Relationship to `docs/archive/` (top-level)

Two directories, two jobs — do NOT merge them:

<!-- check-rows:ledger -->

| Directory                              | Holds                                                                                                                                    | Example                                                      |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| `docs/archive/`                        | Superseded **design documents and proposals** (not dated status)                                                                         | `MIGRATION_TO_NIX_FLAKES_PROPOSAL.md`, `BDD_TESTS_REVIEW.md` |
| `docs/status/archived/`                | Dated **point-in-time snapshots** (reports, plans, audits)                                                                               | `2026-08-16_13-13_wave-report.md`                            |
| `docs/status/archived/legacy-undated/` | **Undated legacy reports** (2026-10-17 and 2026-11-24), moved 2026-12-18 for clutter relief; not item-reviewed, not counted as snapshots | `COMPREHENSIVE_TASK_PLAN.md`                                 |

The naming is an unfortunate near-collision (`archive` vs `archived`) kept
because both directories are established and linked from other files; the
distinction above is what matters, not the rename.

## Row-gate state (2026-12-21, plan A21b)

`docs-gates rows --strict` flags a table with no struck or routed row, and
`docs-gates rows --bare` a data row outside a ledger-marked table. Both were
run over every markdown file here on 2026-12-21 (601 files). A table that is a
record rather than a work list (a timing table, a list of changed files, a
work table whose open items were routed through the report's numbered items)
carries `<!-- check-rows:ledger -->` above its header.

<!-- check-rows:ledger -->

| Group                                        | Files | Strict findings before → after | Bare rows before → after | Decision (2026-12-21)                                             |
| -------------------------------------------- | ----- | ------------------------------ | ------------------------ | ----------------------------------------------------------------- |
| The waves archived 2026-11-15 and 2026-12-18 | 7     | 14 → 0                         | 125 → 0                  | Leveled: 14 record tables marked as ledgers                       |
| The index files (manifests and this README)  | 5     | 6 → 0                          | 288 → 0                  | Leveled: 6 list tables marked as ledgers                          |
| `legacy-undated/`                            | 10    | 40                             | 280                      | Out of scope: archived as clutter relief, not item-reviewed       |
| Reports archived before 2026-11              | 302   | 1,613, plus 121 incomplete     | 11,422                   | Never in the row's scope; an owner decision whether to level them |

The owner was not present when the two decisions were made; revisit them on
the owner's word. The open question is the `TODO_LIST.md` row "Level the row
gates over the reports archived before 2026-11".
