# Error reference

Every error art-dupl reports carries a stable code (`prefix.name`) and a family.
The code identifies the condition; the family decides the process exit code and what a caller should do next.
This page is generated: run `go test ./cmd/ -run TestErrorReferenceGolden -update-error-reference` after a template or a code changes, and commit the result.

## Families and exit codes

- **Rejection** (exit 2 for the prefixes `usage.` and `config.`, else 1): the input, a flag or a file was refused; nothing ran.
- **Conflict** (exit 1): the run completed and found what it was looking for, for example new clones in `check` mode.
- **Transient** (exit 1, 130 when the context was canceled or its deadline passed): the run was interrupted or timed out; running again is safe.
- **Corruption** (exit 1): a stored file could not be read back; the cache or baseline needs a fresh start.
- **Infrastructure** (exit 1): the environment refused an operation: a path, a permission, disk space, a toolchain.
- **Orchestration** (exit 3): an internal pipeline step failed; this is a defect to report.
- Exit 130: the run was canceled (Ctrl+C) or exceeded its deadline.

## `analysis.`

### `analysis.canceled` (Transient)

- **What:** The run was canceled before it finished.
- **Why:** art-dupl stops at Ctrl+C or when the time limit of the run passes.
- **Fix:** Run the command again; a canceled run wrote no report.
- **Way out:** A smaller tree or a higher threshold finishes sooner; --help lists both flags.

### `analysis.collect` (Orchestration)

- **What:** The run could not turn the detected clones into the groups of the diff report.
- **Why:** Grouping reads your source files again, and that step failed for one group.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run without --diff-report to get the plain clone report instead of the baseline comparison.

### `analysis.failed` (Orchestration)

- **What:** The analysis stopped before it produced a report.
- **Why:** A step of the analysis pipeline failed while setting up or running the scan.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run on a smaller tree or with --detection-methods hash, which skips the full pipeline.

### `analysis.filter` (Orchestration)

- **What:** The run could not build the filter that excludes generated code.
- **Why:** Setting up the include and exclude rules failed inside the program before any file was scanned.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run without --include-pattern and --exclude-pattern so the plain filter path is used.

### `analysis.hash` (Orchestration)

- **What:** The hash-based run stopped while it collected your files to scan.
- **Why:** Collecting the file list failed before any file was hashed.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run on a smaller tree or narrow the paths so the collection finishes.

### `analysis.health_score` (Rejection)

- **What:** A health score outside the grades A to F was rejected.
- **Why:** The health score is an A to F grade, and the value in your JSON document is none of them.
- **Fix:** Replace the invalid health score in the JSON document with one of A, B, C, D or F, then run the command again.
- **Way out:** Run `art-dupl --help` to list the flags that control the JSON output.

### `analysis.tree_build` (Orchestration)

- **What:** The run could not build the search tree over your code.
- **Why:** Parsing the files and building the suffix tree failed before any clone was detected.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run with --detection-methods hash to scan without the suffix tree, or on a smaller tree.

## `baseline.`

### `baseline.marshal` (Orchestration)

- **What:** The baseline file could not be written because its JSON document failed to serialize.
- **Why:** Recording a baseline builds the document of all accepted clone groups in memory before any file is written.
- **Fix:** Check that the disk holding the baseline path has free space, then run `art-dupl baseline` again.
- **Way out:** Run without --baseline-path to write the baseline to the default file .art-dupl-baseline.json.

### `baseline.parse` (Corruption)

- **What:** The baseline file is damaged and its contents cannot be read.
- **Why:** The comparison needs a valid JSON baseline so every recorded clone group can be loaded.
- **Fix:** Re-record the file with `art-dupl baseline` to replace the damaged baseline with a fresh one.
- **Way out:** Run `art-dupl --help` to list the commands that create and compare baselines.

### `baseline.read` (Infrastructure)

- **What:** The baseline file could not be read from disk.
- **Why:** The comparison needs the recorded clone groups from the baseline file.
- **Fix:** Check that the file named with --baseline-path exists and is readable, then run the command again.
- **Way out:** Run without --baseline-path to read the default file .art-dupl-baseline.json.

### `baseline.unsupported_version` (Rejection)

- **What:** The baseline file uses a file format this version of the tool cannot read.
- **Why:** A baseline of another format version cannot be trusted as the accepted set.
- **Fix:** Re-record the baseline with `art-dupl baseline` using this version of the tool.
- **Way out:** Run `art-dupl --help` to list the commands that work with baselines.

### `baseline.write` (Infrastructure)

- **What:** The baseline file could not be written to disk.
- **Why:** Saving goes through a temporary file in the same directory, so the directory must be writable.
- **Fix:** Check that the directory of the --baseline-path value is writable, then run `art-dupl baseline` again.
- **Way out:** Run without --baseline-path to write the baseline to the default file .art-dupl-baseline.json.

## `cache.`

### `cache.clear` (Infrastructure)

- **What:** art-dupl could not clear your AST cache directory for the --clear-cache run.
- **Why:** The cache folder is locked or not writable, so the old entries cannot be removed.
- **Fix:** Run the same command with --clear-cache once more, or point --cache-dir at a writable directory such as .cache/art-dupl.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.deserialize` (Corruption)

- **What:** A cache file could not be decoded.
- **Why:** The file was written by another version of art-dupl or is damaged.
- **Fix:** Run the same command with --clear-cache once, then run it again.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.metadata` (Infrastructure)

- **What:** Your AST cache could not save its metadata file.
- **Why:** art-dupl keeps cache statistics in a file inside the cache directory, and that directory is not writable.
- **Fix:** Point --cache-dir at a writable directory such as .cache/art-dupl, or clear the cache once with --clear-cache.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.mkdir` (Infrastructure)

- **What:** Your AST cache directory could not be created.
- **Why:** The cache path is read-only, blocked by an existing file, or lacks permissions.
- **Fix:** Point --cache-dir at a writable directory, such as the default .cache/art-dupl.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.remove` (Infrastructure)

- **What:** A stale entry in your AST cache could not be deleted.
- **Why:** The cache directory is not writable or the entry changed while art-dupl refreshed it.
- **Fix:** Run the same command with --clear-cache once to rebuild the cache, then run it again.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.serialize` (Orchestration)

- **What:** A parsed file could not be packed for your AST cache.
- **Why:** art-dupl could not encode one of your parsed files into the cache format on this machine.
- **Fix:** Run the same command with --clear-cache once, then run it again.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.type_cache` (Infrastructure)

- **What:** Your type cache could not store or read its entries.
- **Why:** The type cache directory is missing, not writable, or holds a damaged entry.
- **Fix:** Run the same command with --clear-cache once, or point --cache-dir at a writable directory such as .cache/art-dupl.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.version_mismatch` (Corruption)

- **What:** A file in your AST cache was written by another version of art-dupl.
- **Why:** The cache on disk uses a different format version than this art-dupl reads.
- **Fix:** Run the same command with --clear-cache once, then run it again.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

### `cache.write` (Infrastructure)

- **What:** A parsed file could not be saved to your AST cache.
- **Why:** The cache directory is out of space or not writable.
- **Fix:** Point --cache-dir at a writable directory with free space, such as .cache/art-dupl.
- **Way out:** A plain run without --incremental needs no cache and gives the same report.

## `check.`

### `check.clones_found` (Conflict)

- **What:** New clone groups were found that the baseline does not cover.
- **Why:** The check gate fails when code carries duplication the recorded baseline has not accepted.
- **Fix:** Remove the new clones, or, when they are intentional, add an `//art-dupl:accept` comment above each clone or re-record the baseline with `art-dupl baseline`.
- **Way out:** Run `art-dupl check --help` to list the flags of the check command.

## `clone.`

### `clone.actionability` (Rejection)

- **What:** Your actionability value for a clone was rejected as invalid.
- **Why:** The value must be one of the three actionability levels art-dupl defines for clones.
- **Fix:** Set the actionability to actionable, non-actionable or low-confidence.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.category` (Rejection)

- **What:** Your category value for a clone was rejected as invalid.
- **Why:** The category must be one of the labels art-dupl defines for kinds of clones.
- **Fix:** Set the category to a defined label such as function, method, test, struct or unknown.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.empty_filename` (Rejection)

- **What:** Your clone was rejected because its file name is empty.
- **Why:** Every clone must name its file so the report can show the code fragment.
- **Fix:** Set a non-empty file name on the clone before validating or printing it.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.empty_group` (Rejection)

- **What:** Your clone group was rejected because it contains no clones.
- **Why:** A group reports duplicated code, so it must hold at least one clone.
- **Fix:** Add at least one clone to the group before validating or printing it.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.invalid` (Rejection)

- **What:** One clone in your clone group failed its own validation.
- **Why:** A field of that clone breaks the clone rules, for example an empty file name.
- **Fix:** Correct the numbered clone named in the message so it passes its validation.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.line_end_before_start` (Rejection)

- **What:** Your clone was rejected because its end line is before its start line.
- **Why:** The line range must run forward, otherwise no code fragment exists to show.
- **Fix:** Set the end line to the start line or a later line.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.negative_token_count` (Rejection)

- **What:** Your clone was rejected because its token count is negative.
- **Why:** A token count measures a quantity, so it cannot be below zero.
- **Fix:** Set the token count to zero or a positive number.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.priority` (Rejection)

- **What:** Your priority value for a clone was rejected as invalid.
- **Why:** The value must be one of the four priority levels art-dupl defines.
- **Fix:** Set the priority to critical, high, medium or low.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.process` (Orchestration)

- **What:** An internal check failed while preparing clone groups for display (code clone.process).
- **Why:** One of your detected clones could not be turned into the code fragment the report shows.
- **Fix:** Re-run the command; if it fails again, report code clone.process at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `clone.token_count_mismatch` (Rejection)

- **What:** Your clone group was rejected because its token total does not match its clones.
- **Why:** The group total must equal the sum of the token counts of the clones in it.
- **Fix:** Recompute the group total from its clones, for example with NewProcessedCloneGroup.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.type` (Rejection)

- **What:** Your type value for a clone was rejected as invalid.
- **Why:** The type must be one of the three clone kinds art-dupl defines.
- **Fix:** Set the type to type-1, type-2 or type-3.
- **Way out:** As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.

### `clone.zero_length` (Orchestration)

- **What:** An internal check failed because a clone spans nothing (code clone.zero_length).
- **Why:** The start and end of one of your clones landed on the same spot, so there is no fragment to show.
- **Fix:** Re-run the command; if it fails again, report code clone.zero_length at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

## `config.`

### `config.invalid_value` (Rejection)

- **What:** A configuration value has the wrong type.
- **Why:** The config file holds a value the option cannot read.
- **Fix:** Correct the value of the option named in the message above to one of its valid values.
- **Way out:** Run without a config file to use the built-in defaults.

### `config.not_found` (Rejection)

- **What:** The config file named with --config does not exist.
- **Why:** The run needs the file to read the settings stored in it.
- **Fix:** Pass --config with the path of an existing configuration file.
- **Way out:** Run without --config to use the built-in defaults.

### `config.parse` (Rejection)

- **What:** The config file cannot be read because its syntax is invalid.
- **Why:** JSON config files need valid JSON and .yaml config files need valid YAML.
- **Fix:** Correct the syntax at the position named in the message above, then run the command again.
- **Way out:** Run without --config to use the built-in defaults.

### `config.read` (Infrastructure)

- **What:** The config file named with --config could not be read from disk.
- **Why:** The run needs the file to apply the settings stored in it.
- **Fix:** Check that the file is readable, then run the command again.
- **Way out:** Run without --config to use the built-in defaults.

### `config.write` (Infrastructure)

- **What:** The configuration could not be saved to disk.
- **Why:** Saving needs a writable directory for the configuration file.
- **Fix:** Check that the directory of the target file is writable, then save the configuration again.
- **Way out:** Run `art-dupl --help` to list the commands and their options.

## `gitignore.`

### `gitignore.parse` (Rejection)

- **What:** A .gitignore file could not be read completely.
- **Why:** The analysis honors ignore rules, so each .gitignore file in the analyzed tree must be readable to the end.
- **Fix:** Check the .gitignore file named in the message above for damage, then run the command again.
- **Way out:** Pass --include-ignored to analyze every file without reading .gitignore rules.

### `gitignore.read` (Infrastructure)

- **What:** A .gitignore file could not be opened.
- **Why:** The analysis honors ignore rules, so each .gitignore file in the analyzed tree must be readable.
- **Fix:** Check the permissions of the .gitignore file named in the message above.
- **Way out:** Pass --include-ignored to analyze every file without reading .gitignore rules.

## `internal.`

### `internal.canonize` (Orchestration)

- **What:** An internal check failed in the suffix tree that finds your clones (code internal.canonize).
- **Why:** The tree that finds your clones hit a state its algorithm does not allow; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.canonize at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `internal.nil_node` (Orchestration)

- **What:** An internal check failed because the printer received an empty code entry (code internal.nil_node).
- **Why:** A file reached your report without its parse result; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.nil_node at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `internal.singleflight_type` (Orchestration)

- **What:** An internal check failed while loading a cached analysis result (code internal.singleflight_type).
- **Why:** A load shared between your files returned its result in an unexpected form; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.singleflight_type at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `internal.suffix_link` (Orchestration)

- **What:** An internal check failed while walking your suffix tree (code internal.suffix_link).
- **Why:** A link between tree states went missing while your clones were being found; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.suffix_link at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `internal.transition` (Orchestration)

- **What:** An internal check failed in the suffix tree search (code internal.transition).
- **Why:** The search over your token stream hit a path the tree does not contain; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.transition at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run again without the optional flags; the report itself does not depend on them.

### `internal.type_cache_key` (Orchestration)

- **What:** An internal check failed because a type cache key was not hexadecimal (code internal.type_cache_key).
- **Why:** Your run built one type cache key that is not hexadecimal text; this is a bug in art-dupl.
- **Fix:** Re-run the command; if it fails again, report code internal.type_cache_key at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.
- **Way out:** Run the same command without --type-aware and without --suggest-generics; plain detection needs no type cache.

## `json.`

### `json.encode` (Orchestration)

- **What:** The JSON report document could not be encoded for printing.
- **Why:** The report data was collected, but turning it into the JSON document failed inside the program.
- **Fix:** Run the command again; if the failure repeats, report it with the command line that triggered it.
- **Way out:** Run without --json to print the plain text report instead.

### `json.marshal` (Orchestration)

- **What:** A JSON document the tool builds for its output could not be produced.
- **Why:** Reports such as the version info or the diff report are serialized before they are written.
- **Fix:** Run the command again; if the failure repeats, report it with the command line that triggered it.
- **Way out:** Run `art-dupl --help` to list the commands and their output options.

### `json.nil_value` (Rejection)

- **What:** The JSON document was not written because it has no content.
- **Why:** Serialization starts only when the data to write exists.
- **Fix:** Run the command again; if the failure repeats, report it with the command line that triggered it.
- **Way out:** Run `art-dupl --help` to list the commands and their output options.

### `json.unsupported_type` (Corruption)

- **What:** A value that the JSON writer cannot represent was found while producing output.
- **Why:** JSON documents can hold only values of the types the writer supports.
- **Fix:** Run the command again; if the failure repeats, report it with the command line that triggered it.
- **Way out:** Run `art-dupl --help` to list the commands and their output options.

## `parse.`

### `parse.file` (Orchestration)

- **What:** A file could not be parsed during the incremental run.
- **Why:** The parse step of the incremental cache path failed for the file named in the error.
- **Fix:** Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.
- **Way out:** Run without --incremental so every file is parsed the plain way.

### `parse.go` (Rejection)

- **What:** A Go file in your tree is not valid Go and stopped the scan.
- **Why:** The Go parser rejects the file, usually over a syntax error such as a missing brace or semicolon.
- **Fix:** Open the file named in the error, fix the syntax problem the parser reports, and run the command again.
- **Way out:** Exclude the file with --exclude-pattern, for example --exclude-pattern "**/gen/*.go", and scan the rest.

### `parse.incomplete_preloaded_ast` (Rejection)

- **What:** The parser received an incomplete preloaded AST for the file named in the error.
- **Why:** The preloaded result carries no parsed file or no file set, so there is nothing to transform.
- **Fix:** Check how the AST was produced for that file, hand the parser a complete result, and run again.
- **Way out:** Let art-dupl parse the file itself, which is how the art-dupl command always runs.

### `parse.preloaded_without_position` (Rejection)

- **What:** The parser found no position for the package clause of the preloaded file named in the error.
- **Why:** The file has no package clause position, which packageless sources such as empty files produce.
- **Fix:** Open the file named in the error, give it a package clause, and run the command again.
- **Way out:** Exclude the file with --exclude-pattern and scan the rest of the tree.

### `parse.snippet` (Rejection)

- **What:** A Go snippet inside the templ file named in the error is not valid Go.
- **Why:** The templ parser extracted the expression or declaration, but the Go parser rejected the snippet.
- **Fix:** Open the templ file named in the error and fix the Go code of the snippet the parser reports.
- **Way out:** Run with --only go to scan only the Go files of your tree.

### `parse.templ` (Rejection)

- **What:** The templ file named in the error is not valid templ and stopped the scan.
- **Why:** The templ parser rejects the content, usually over a broken tag or script construct.
- **Fix:** Open the templ file named in the error and fix the problem the parser reports.
- **Way out:** Run with --only go to scan just the Go files and skip the templ files.

### `parse.templ_read` (Infrastructure)

- **What:** The templ file named in the error could not be read.
- **Why:** The file is missing, or the operating system refused to read it.
- **Fix:** Check that the path exists and that you may read the file, then run the command again.
- **Way out:** Run with --only go to scan only Go files, or on a tree that leaves the unreadable file out.

## `path.`

### `path.read` (Infrastructure)

- **What:** One or more files or directories could not be read while the run collected its files.
- **Why:** The operating system refused to read an entry of the tree: a missing permission, a broken link, or a file that vanished during the walk.
- **Fix:** Make the path named in the message readable, for example with chmod u+r, or remove it, then run the command again.
- **Way out:** Pass --exclude-pattern for the unreadable directory so the walk never opens it.

## `report.`

### `report.baseline` (Infrastructure)

- **What:** One clone group of the baseline comparison could not be printed.
- **Why:** Writing the group failed, usually because the output stream closed or a source file went missing.
- **Fix:** Check that the output is writable and the source files still exist, then run the check again.
- **Way out:** Write the result to a file with --json-out instead of the terminal.

### `report.check` (Infrastructure)

- **What:** The check command could not finish printing its comparison.
- **Why:** Writing the header, the groups, the JSON or the footer of the check failed partway through.
- **Fix:** Check that the output destination is writable, then run `art-dupl check` again.
- **Way out:** Redirect the output into a file, or write the result with --json-out.

### `report.diff_write` (Infrastructure)

- **What:** The diff report could not be written to your output.
- **Why:** Writing to the output stream failed, typically because the pipe or terminal went away.
- **Fix:** Check that the terminal or pipe receiving the report is still there, then run the comparison again.
- **Way out:** Redirect the report into a file, for example art-dupl-diff.txt, instead of a pipe.

### `report.footer` (Infrastructure)

- **What:** The closing summary of the report could not be printed.
- **Why:** Writing the footer to the output stream failed after the clones were shown.
- **Fix:** Check that the output destination is writable, then run the command again.
- **Way out:** Print plain JSON with --json, or send the report into a file instead of a pipe.

### `report.header` (Infrastructure)

- **What:** The report header could not be printed.
- **Why:** Writing the header to the output stream failed before any clone was shown.
- **Fix:** Check that the output destination is writable, then run the command again.
- **Way out:** Print plain JSON with --json, or redirect the report into a file.

### `report.html` (Infrastructure)

- **What:** The HTML report could not be written.
- **Why:** Creating or writing the HTML file failed, usually over an unwritable path or a full disk.
- **Fix:** Check that the directory of the HTML file is writable and the disk has space, then run again.
- **Way out:** Run without --html to print the plain text report to the terminal instead.

### `report.json` (Infrastructure)

- **What:** The JSON report could not be written.
- **Why:** Building or writing the JSON document failed after the clones were collected.
- **Fix:** Check that the output destination is writable, then run the command again.
- **Way out:** Run without --json to print the plain text report instead.

### `report.json_out` (Infrastructure)

- **What:** The --json-out file named in the error could not be created or written.
- **Why:** The path does not exist, or the operating system refused to write the file there.
- **Fix:** Check that the parent directory of the --json-out path exists and is writable, then run again.
- **Way out:** Give --json-out a path in a writable directory, or drop it and print JSON with --json.

### `report.output_dir` (Infrastructure)

- **What:** The report directory named in the error could not be created.
- **Why:** The parent path is missing, or the operating system refused to create the directory.
- **Fix:** Check the path of --output-dir and free disk space if the disk is full, then run the command again.
- **Way out:** Run without --all so the report goes to the terminal, or point --html-out at a writable directory.

### `report.print` (Infrastructure)

- **What:** The clone report could not be printed.
- **Why:** Writing the formatted output to the output stream failed.
- **Fix:** Check that the output destination is writable, then run the command again.
- **Way out:** Print plain JSON with --json, or redirect the report into a file.

### `report.print_groups` (Infrastructure)

- **What:** One of the clone groups could not be printed.
- **Why:** Reading the group's source file or writing the group to the output failed partway through.
- **Fix:** Check that the source files still exist and the output is writable, then run the command again.
- **Way out:** Run on a smaller tree, or print plain JSON with --json.

### `report.read` (Infrastructure)

- **What:** A source file named in the error could not be read while building the report.
- **Why:** The file was removed or became unreadable after the scan found it.
- **Fix:** Check that the file exists and is readable, then run the command again.
- **Way out:** Run on a smaller tree, or exclude the file with --exclude-pattern.

### `report.recommend_threshold` (Infrastructure)

- **What:** The threshold recommendation could not be printed.
- **Why:** Writing the recommendation to the output stream failed.
- **Fix:** Check that the output destination is writable, then run with --recommend-threshold again.
- **Way out:** Redirect the recommendation into a file and read it there.

### `report.stats` (Infrastructure)

- **What:** The statistics report could not be printed in full.
- **Why:** Writing the statistics header or footer to the output stream failed.
- **Fix:** Check that the output destination is writable, then run the stats command again.
- **Way out:** Write the statistics document with --json-out instead of the terminal.

### `report.write` (Infrastructure)

- **What:** A report file named in the error could not be written.
- **Why:** The path is not writable, or the disk ran out of space while the report was written.
- **Fix:** Free disk space or pick a writable path, then run the command again.
- **Way out:** Run without --all so the report goes to the terminal, or point --output-dir elsewhere.

## `type_load.`

### `type_load.list` (Infrastructure)

- **What:** The run could not list the Go packages of the files to type-check.
- **Why:** go list failed, usually over a broken module setup or a missing Go toolchain.
- **Fix:** Run go list ./... in the same directory, fix what it reports, then run the command again.
- **Way out:** Run without --type-aware and without --suggest-generics so no packages are listed for types.

### `type_load.modules` (Infrastructure)

- **What:** The run could not load the type information of your modules.
- **Why:** The Go toolchain failed while loading the modules named in the error.
- **Fix:** Run go build ./... in the module directory, fix what it reports, then run the command again.
- **Way out:** Run without --type-aware and without --suggest-generics so type information is not loaded.

### `type_load.packages` (Infrastructure)

- **What:** The run could not load the Go packages for type information.
- **Why:** The go/packages loader failed, usually over GOFLAGS, a broken module graph, or a missing toolchain.
- **Fix:** Check that go build ./... succeeds in the same directory, then run the command again.
- **Way out:** Run without --type-aware and without --suggest-generics so no packages are loaded.

## `usage.`

### `usage.baseline_identity` (Rejection)

- **What:** The baseline cannot be verified as recorded by this analyzer.
- **Why:** Clone-group hashes are comparable only within one analyzer identity, and --baseline-version-must-match asks for that guarantee.
- **Fix:** Re-record the baseline with `art-dupl baseline`, or drop --baseline-version-must-match to compare without the check.
- **Way out:** Run without --baseline-version-must-match to compare the baseline unverified.

### `usage.baseline_path` (Rejection)

- **What:** The baseline file named with --baseline-path does not exist.
- **Why:** The comparison needs a recorded baseline to tell new clones from accepted ones.
- **Fix:** Run `art-dupl baseline` first to record the baseline file this command compares against.
- **Way out:** Run without --baseline-path to read the default file .art-dupl-baseline.json.

### `usage.config` (Rejection)

- **What:** One of the settings for this run is invalid.
- **Why:** The values from the flags and the config file must pass the validation rules together.
- **Fix:** Correct the option named in the message above, then run the command again.
- **Way out:** Run without --config to use the built-in defaults.

### `usage.detection_method` (Rejection)

- **What:** A detection method value is not recognized.
- **Why:** Detection methods choose the algorithm, and only the supported names can be applied.
- **Fix:** Set detectionMethods to art-dupl or hash in the config file, or pass --detection-methods with one of these values.
- **Way out:** Run without --detection-methods to use the default art-dupl.

### `usage.detection_methods` (Rejection)

- **What:** The --detection-methods value is not recognized or no method was given.
- **Why:** Detection methods choose the algorithm, and only the supported names can be applied.
- **Fix:** Pass --detection-methods with art-dupl or hash, comma-separated for several.
- **Way out:** Run without --detection-methods to use the default art-dupl.

### `usage.detection_mode` (Rejection)

- **What:** A detection mode value is not recognized.
- **Why:** The detection mode decides how identifier names participate in matching, so it must name a supported mode.
- **Fix:** Set detectionMode to semantic, exact or structural in the config file, or pass --semantic, --exact or --structural.
- **Way out:** Run without these flags to use the default detection mode semantic.

### `usage.diff` (Rejection)

- **What:** The --diff value is not recognized.
- **Why:** Diff visualization supports only the modes the HTML report can render.
- **Fix:** Pass --diff with side-by-side, inline or true.
- **Way out:** Run without --diff to keep diff visualization off.

### `usage.diff_mode` (Rejection)

- **What:** A diff mode value is not recognized.
- **Why:** Diff visualization supports only the modes the HTML report can render.
- **Fix:** Set diffMode to side-by-side or inline in the config file, or pass --diff side-by-side or --diff inline.
- **Way out:** Run without --diff to keep diff visualization off.

### `usage.file_type` (Rejection)

- **What:** A file type value is not recognized.
- **Why:** The file type filter restricts the analysis to one supported file type.
- **Fix:** Pass --only with go or templ, or set the file type to go or templ in the config file.
- **Way out:** Run without --only to analyze both file types.

### `usage.include_generated` (Rejection)

- **What:** An --include-generated value is not recognized.
- **Why:** Generated code is included by category, and only the known categories can be matched.
- **Fix:** Pass --include-generated with one or more of sqlc, templ, protobuf, mockgen, stringer, deepcopy, swagger-doc, generic or all.
- **Way out:** Run without --include-generated to keep generated code filtered out.

### `usage.incremental` (Rejection)

- **What:** The cache flags were given without incremental mode.
- **Why:** The cache directory and the cache reset work only while incremental analysis is on.
- **Fix:** Pass --incremental together with --cache-dir or --clear-cache.
- **Way out:** Run without --cache-dir and --clear-cache to analyze without the cache.

### `usage.invalid_value` (Rejection)

- **What:** An option received a value it cannot accept.
- **Why:** Every option accepts only the values listed in its help text, and count options need zero or more.
- **Fix:** Check the option named in the message above and pass one of its valid values.
- **Way out:** Run `art-dupl --help` to list the flags and their accepted values.

### `usage.json_out` (Rejection)

- **What:** The --json-out flag conflicts with another output destination.
- **Why:** Two destinations that render or claim the same report would overwrite each other.
- **Fix:** Drop one of the two flags, or give --json-out its own file name.
- **Way out:** Run without --json-out to print the primary report to stdout only.

### `usage.max_children` (Rejection)

- **What:** The maxChildrenSerial value is outside its supported range.
- **Why:** The suffix tree needs enough children per node to stay exact without growing without bound.
- **Fix:** Set maxChildrenSerial in the config file to a value between 1000 and 100000.
- **Way out:** Remove the maxChildrenSerial entry from the config file to use the default 10000.

### `usage.mutual_exclusion` (Rejection)

- **What:** Detection mode flags were combined that cannot be used together.
- **Why:** The detection mode is a single choice, so --structural cannot be combined with --semantic or --exact.
- **Fix:** Pass --structural on its own, without --semantic or --exact.
- **Way out:** Run without these flags to use the default detection mode semantic.

### `usage.only` (Rejection)

- **What:** The --only value is not recognized.
- **Why:** The file type filter restricts the analysis to one supported file type.
- **Fix:** Pass --only with go or templ.
- **Way out:** Run without --only to analyze both file types.

### `usage.output_format` (Rejection)

- **What:** The output format value is not recognized.
- **Why:** The report writer supports only the formats it can render.
- **Fix:** Pass --format with text, json or csv.
- **Way out:** Run without --format to use the default text.

### `usage.paths` (Rejection)

- **What:** One or more of the paths given for the analysis do not exist.
- **Why:** A run scans every path it is given, so a name the operating system does not know is refused, not skipped.
- **Fix:** Check the spelling of the names in the message, or pass only paths that exist, for example . for the current directory.
- **Way out:** Run with no path arguments to analyze the current directory.

### `usage.sort` (Rejection)

- **What:** The --sort value is not recognized.
- **Why:** Clone groups can be ordered only by the supported criteria.
- **Fix:** Pass --sort with size, occurrence, hash or total-tokens.
- **Way out:** Run without --sort to use the default size.

### `usage.sort_criteria` (Rejection)

- **What:** A sort criteria value is not recognized.
- **Why:** Clone groups can be ordered only by the supported criteria.
- **Fix:** Set sortBy in the config file to size, occurrence, hash or total-tokens, or pass --sort with one of these values.
- **Way out:** Run without --sort to use the default size.

### `usage.suggest_generics` (Rejection)

- **What:** The --suggest-generics flag has no effect with the selected detection mode.
- **Why:** Generics candidates need semantic matching, while --structural and --exact ignore or preserve names as written.
- **Fix:** Drop --suggest-generics, or replace --structural and --exact with the default --semantic.
- **Way out:** Run without --suggest-generics to keep plain clone detection.

### `usage.test_threshold` (Rejection)

- **What:** The --test-threshold value is negative.
- **Why:** A token count limit cannot be below zero.
- **Fix:** Pass --test-threshold with a value of 0 or more.
- **Way out:** Run without --test-threshold to use the default 0, which requires 30 tokens or more in test files.

### `usage.threshold` (Rejection)

- **What:** The threshold value is below the smallest supported value.
- **Why:** A clone needs at least one duplicated statement, so the threshold must be 1 or higher.
- **Fix:** Pass a value of 1 or higher, for example --threshold 5.
- **Way out:** Run without --threshold to use the default 5.

### `usage.threshold_too_large` (Rejection)

- **What:** The threshold value is above the largest supported value.
- **Why:** Thresholds above 1000 statements hide real duplication instead of filtering noise.
- **Fix:** Pass a value of 1000 or less with --threshold, or use --min-lines to filter by line count instead.
- **Way out:** Run without --threshold to use the default 5.

### `usage.timeout` (Rejection)

- **What:** The --timeout value is not a valid duration.
- **Why:** The timeout limits the run and needs a number with a unit such as m for minutes or h for hours.
- **Fix:** Pass --timeout with a duration such as 30m or 1h.
- **Way out:** Run without --timeout to use the default 30m.

### `usage.type_aware` (Rejection)

- **What:** The --type-aware flag has no effect with the selected detection mode.
- **Why:** Type-aware hashing needs semantic matching, while --structural and --exact ignore or preserve names as written.
- **Fix:** Drop --type-aware, or replace --structural and --exact with the default --semantic.
- **Way out:** Run without --type-aware to keep plain clone detection.
