Fixed on `fork`: `--json-out FILE` renders the JSON document from the same analysis as the primary format — the match stream is buffered once and replayed (`cmd/report_paths.go`), so crawl/detection never run twice.

- Sidecar equals what `--json` alone emits for the same matches/suppression/sort: same `clone_groups[].hash` set and order, the same `anchor_id` values the HTML report deep-links to, `files_analyzed` filled.
- Creates missing parent directories, like `--html-out`.
- Rejects with exit 2 the combinations that would silently drop the file (`--all`, `--dump-tokens`, `--list-patterns`, `--recommend-threshold`, `--diff-report`) and path collisions with `--html-out` / `art-dupl-report.html`.

Verified: one `--timing` block per run; sidecar hash set == plain `--json` on the same tree (`--type-aware --sort total-tokens` included); anchor cross-check against the HTML from the same run; without `--json-out` only the HTML file is written; `-a` content unchanged (same report set + hash sets; note `-a` was already not byte-deterministic on size ties). Tests: `cmd/json_out_test.go`.
