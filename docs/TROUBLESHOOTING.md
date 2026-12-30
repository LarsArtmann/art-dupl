# Troubleshooting Guide

## Reading an error message

Every error the CLI prints carries a stable code in square brackets, `[family:code]`, followed by a `Fix:` and a `Way out:` line. Real example:

```text
ERROR
Configuration validation failed (paths: [.]): [rejection:usage.threshold] threshold must be >= 1: 0 (use --threshold/-t with a value of 1 or higher; default is 5).

Fix: Pass a value of 1 or higher, for example --threshold 5.

Way out: Run without --threshold to use the default 5.
```

The six families and their exit codes:

- **rejection** — a flag, a path or a file was refused; nothing ran. Exit 2 when the code starts with `usage.` or `config.`, otherwise exit 1.
- **conflict** — the run finished and found what it looked for, e.g. `check` with new clones. Exit 1.
- **transient** — canceled or timed out; run again. Exit 130 when the context ended.
- **corruption** — a cache or baseline file could not be read back; delete it and run again. Exit 1.
- **infrastructure** — the environment refused: a path, a permission, disk, a missing tool. Exit 1.
- **orchestration** — an internal pipeline failure. Exit 3.

All codes are listed in [ERROR_REFERENCE.md](ERROR_REFERENCE.md). When reporting a problem, quote the code, not the message text.

#### Issue: exit code 3 with an `[orchestration:...]` code

**Solution:** This is an internal pipeline failure. Report it with the full code and the output of `art-dupl version`.

#### Issue: exit code 2 with a `[rejection:config...]` code

**Solution:** The config file was refused. Check its syntax (`jq . dupl.json`) and see the `Fix:` line of the error for the exact problem.

## Common Issues

### Installation

#### Issue: `go install` fails with "module not found"

**Solution:**

```bash
# Ensure Go 1.26+ is installed
go version

# Use the correct module path
go install github.com/LarsArtmann/art-dupl/cmd/art-dupl@latest
```

#### Issue: Binary not found in PATH

**Solution:**

```bash
# Add Go bin to PATH
export PATH=$PATH:$(go env GOPATH)/bin

# Or use full path
~/go/bin/art-dupl --help
```

### Runtime Issues

#### Issue: "no Go files found"

**Cause:** art-dupl only processes `.go` and `.templ` files by default.

**Solution:**

```bash
# Check file extensions
ls -la *.go

# Include vendor if needed
art-dupl --vendor ./...
```

#### Issue: High memory usage on large codebases

**Solution:**

```bash
# Use threshold to filter small clones
art-dupl -t 100 ./...

# Process specific directories
art-dupl ./pkg ./cmd
```

#### Issue: "too many open files"

**Solution:**

```bash
# Increase file descriptor limit
ulimit -n 4096

# Or use --files flag with find
find . -name '*.go' | art-dupl --files
```

### Configuration

#### Issue: Config file not loading

**Solution:**

```bash
# Check config file syntax
art-dupl --config dupl.json ./...

# Validate JSON
jq . dupl.json
```

#### Issue: SQLC files not being filtered

**Solution:**

```bash
# Enable filtering
art-dupl --filter-generated ./...

# Or explicitly exclude
art-dupl --exclude-pattern "*_gen.go" ./...
```

### Performance

#### Issue: Slow analysis

**Solutions:**

1. Use hash detection (faster): `art-dupl -m hash ./...`
2. Increase threshold: `art-dupl -t 50 ./...`
3. Exclude vendor: `art-dupl --vendor=false ./...`
4. Use incremental mode: `art-dupl --incremental --since HEAD~1 ./...`

#### Issue: Out of memory

**Solutions:**

1. Reduce concurrency: `GOMAXPROCS=2 art-dupl ./...`
2. Process smaller batches
3. Use --threshold flag with higher value

## Getting Help

1. Check version: `art-dupl version`
2. Run with verbose: `art-dupl -vv ./...`
3. Check docs: [HOW_TO_USE.md](../HOW_TO_USE.md)
4. Report issues: GitHub Issues
