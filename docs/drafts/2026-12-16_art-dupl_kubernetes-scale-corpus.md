## Why

The actionability table, the suppression accounting and `--timing` had never run above consumer-repo scale. The first k8s run (`kubernetes/kubernetes@b63bb470`, 13,982 non-vendor `.go` files / 4,226,640 lines, 9,668 analyzed) surfaced in one evening: three `--timing` gaps (#17), the sequential module loop (#16), and 67 generated files that pass the marker filter (LarsArtmann/gogenfilter#104). None of that shows on a small tree.

## What the run gives

```console
Detected 2046 clone groups, 664 shown (363 non-actionable, 1019 filtered suppressed).
```

- 231 shown groups carry `generics:` hints; the `already instantiates shared generics — further extraction may be over-engineering` veto fires on the DRA `experimental`/`incubating`/`stable` families.
- Top of `--sort total-tokens`: versioned-API copies (`v1`/`v1beta1`/`v1beta2`), `pkg/apis/core/types.go` ↔ `staging/src/k8s.io/api/core/v1/types.go`, kubeadm defaults per apiVersion, `test/e2e_node` ↔ `test/e2e_node_windows` criproxy (676-line twins).

## Design

Not a CI gate — too slow for that (2h54m, 41 module type loads).

- [ ] `scripts/corpus-scale.sh kubernetes <sha>`: shallow clone into `~/.cache/`, pin the sha in the output, refuse a moved sha without an explicit override.
- [ ] `docs/benchmarks/kubernetes-<date>.md`: stage table, host specs, sha, flags — on demand, not per release.
- [ ] Precision regression set: sample the 363 non-actionable and 1,019 suppressed groups, record verdicts the way `docs/SELF_CLEAN_LEDGER.md` does.
- [ ] Threshold for the timing baseline: default `-t 5`; `-t 2` only once the run gets cheaper (#16).

## To verify

- [ ] Same sha and flags twice: identical `Detected … shown` line, identical group hashes in `--json`.

💘 Generated with Crush
