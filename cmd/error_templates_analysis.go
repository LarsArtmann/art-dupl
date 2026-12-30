package cmd

import errorfamily "github.com/larsartmann/go-error-family"

// analysisTemplates holds the user-facing message templates of the codes of
// the analysis run, the report output, the type loading and the parsing. Each
// entry is registered with go-error-family at program start
// (cmd/error_templates.go) and printed under the error by the CLI's error
// handler.
var analysisTemplates = map[string]errorfamily.MessageTemplate{
	"analysis.canceled": {
		What:   "The run was canceled before it finished.",
		Why:    "art-dupl stops at Ctrl+C or when the time limit of the run passes.",
		Fix:    "Run the command again; a canceled run wrote no report.",
		WayOut: "A smaller tree or a higher threshold finishes sooner; --help lists both flags.",
	},
	"analysis.collect": {
		What:   "The run could not turn the detected clones into the groups of the diff report.",
		Why:    "Grouping reads your source files again, and that step failed for one group.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run without --diff-report to get the plain clone report instead of the baseline comparison.",
	},
	"analysis.failed": {
		What:   "The analysis stopped before it produced a report.",
		Why:    "A step of the analysis pipeline failed while setting up or running the scan.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run on a smaller tree or with --detection-methods hash, which skips the full pipeline.",
	},
	"analysis.filter": {
		What:   "The run could not build the filter that excludes generated code.",
		Why:    "Setting up the include and exclude rules failed inside the program before any file was scanned.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run without --include-pattern and --exclude-pattern so the plain filter path is used.",
	},
	"analysis.hash": {
		What:   "The hash-based run stopped while it collected your files to scan.",
		Why:    "Collecting the file list failed before any file was hashed.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run on a smaller tree or narrow the paths so the collection finishes.",
	},
	"analysis.health_score": {
		What:   "A health score outside the grades A to F was rejected.",
		Why:    "The health score is an A to F grade, and the value in your JSON document is none of them.",
		Fix:    "Replace the invalid health score in the JSON document with one of A, B, C, D or F, then run the command again.",
		WayOut: "Run `art-dupl --help` to list the flags that control the JSON output.",
	},
	"analysis.tree_build": {
		What:   "The run could not build the search tree over your code.",
		Why:    "Parsing the files and building the suffix tree failed before any clone was detected.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run with --detection-methods hash to scan without the suffix tree, or on a smaller tree.",
	},
	"parse.file": {
		What:   "A file could not be parsed during the incremental run.",
		Why:    "The parse step of the incremental cache path failed for the file named in the error.",
		Fix:    "Run the command again; if it fails again, report the code at https://github.com/LarsArtmann/art-dupl/issues with the command and the output of `art-dupl version`.",
		WayOut: "Run without --incremental so every file is parsed the plain way.",
	},
	"parse.go": {
		What:   "A Go file in your tree is not valid Go and stopped the scan.",
		Why:    "The Go parser rejects the file, usually over a syntax error such as a missing brace or semicolon.",
		Fix:    "Open the file named in the error, fix the syntax problem the parser reports, and run the command again.",
		WayOut: "Exclude the file with --exclude-pattern, for example --exclude-pattern \"**/gen/*.go\", and scan the rest.",
	},
	"parse.incomplete_preloaded_ast": {
		What:   "The parser received an incomplete preloaded AST for the file named in the error.",
		Why:    "The preloaded result carries no parsed file or no file set, so there is nothing to transform.",
		Fix:    "Check how the AST was produced for that file, hand the parser a complete result, and run again.",
		WayOut: "Let art-dupl parse the file itself, which is how the art-dupl command always runs.",
	},
	"parse.preloaded_without_position": {
		What:   "The parser found no position for the package clause of the preloaded file named in the error.",
		Why:    "The file has no package clause position, which packageless sources such as empty files produce.",
		Fix:    "Open the file named in the error, give it a package clause, and run the command again.",
		WayOut: "Exclude the file with --exclude-pattern and scan the rest of the tree.",
	},
	"parse.snippet": {
		What:   "A Go snippet inside the templ file named in the error is not valid Go.",
		Why:    "The templ parser extracted the expression or declaration, but the Go parser rejected the snippet.",
		Fix:    "Open the templ file named in the error and fix the Go code of the snippet the parser reports.",
		WayOut: "Run with --only go to scan only the Go files of your tree.",
	},
	"parse.templ": {
		What:   "The templ file named in the error is not valid templ and stopped the scan.",
		Why:    "The templ parser rejects the content, usually over a broken tag or script construct.",
		Fix:    "Open the templ file named in the error and fix the problem the parser reports.",
		WayOut: "Run with --only go to scan just the Go files and skip the templ files.",
	},
	"parse.templ_read": {
		What:   "The templ file named in the error could not be read.",
		Why:    "The file is missing, or the operating system refused to read it.",
		Fix:    "Check that the path exists and that you may read the file, then run the command again.",
		WayOut: "Run with --only go to scan only Go files, or on a tree that leaves the unreadable file out.",
	},
	"report.baseline": {
		What:   "One clone group of the baseline comparison could not be printed.",
		Why:    "Writing the group failed, usually because the output stream closed or a source file went missing.",
		Fix:    "Check that the output is writable and the source files still exist, then run the check again.",
		WayOut: "Write the result to a file with --json-out instead of the terminal.",
	},
	"report.check": {
		What:   "The check command could not finish printing its comparison.",
		Why:    "Writing the header, the groups, the JSON or the footer of the check failed partway through.",
		Fix:    "Check that the output destination is writable, then run `art-dupl check` again.",
		WayOut: "Redirect the output into a file, or write the result with --json-out.",
	},
	"report.diff_write": {
		What:   "The diff report could not be written to your output.",
		Why:    "Writing to the output stream failed, typically because the pipe or terminal went away.",
		Fix:    "Check that the terminal or pipe receiving the report is still there, then run the comparison again.",
		WayOut: "Redirect the report into a file, for example art-dupl-diff.txt, instead of a pipe.",
	},
	"report.footer": {
		What:   "The closing summary of the report could not be printed.",
		Why:    "Writing the footer to the output stream failed after the clones were shown.",
		Fix:    "Check that the output destination is writable, then run the command again.",
		WayOut: "Print plain JSON with --json, or send the report into a file instead of a pipe.",
	},
	"report.header": {
		What:   "The report header could not be printed.",
		Why:    "Writing the header to the output stream failed before any clone was shown.",
		Fix:    "Check that the output destination is writable, then run the command again.",
		WayOut: "Print plain JSON with --json, or redirect the report into a file.",
	},
	"report.html": {
		What:   "The HTML report could not be written.",
		Why:    "Creating or writing the HTML file failed, usually over an unwritable path or a full disk.",
		Fix:    "Check that the directory of the HTML file is writable and the disk has space, then run again.",
		WayOut: "Run without --html to print the plain text report to the terminal instead.",
	},
	"report.json": {
		What:   "The JSON report could not be written.",
		Why:    "Building or writing the JSON document failed after the clones were collected.",
		Fix:    "Check that the output destination is writable, then run the command again.",
		WayOut: "Run without --json to print the plain text report instead.",
	},
	"report.json_out": {
		What:   "The --json-out file named in the error could not be created or written.",
		Why:    "The path does not exist, or the operating system refused to write the file there.",
		Fix:    "Check that the parent directory of the --json-out path exists and is writable, then run again.",
		WayOut: "Give --json-out a path in a writable directory, or drop it and print JSON with --json.",
	},
	"report.output_dir": {
		What:   "The report directory named in the error could not be created.",
		Why:    "The parent path is missing, or the operating system refused to create the directory.",
		Fix:    "Check the path of --output-dir and free disk space if the disk is full, then run the command again.",
		WayOut: "Run without --all so the report goes to the terminal, or point --html-out at a writable directory.",
	},
	"report.print": {
		What:   "The clone report could not be printed.",
		Why:    "Writing the formatted output to the output stream failed.",
		Fix:    "Check that the output destination is writable, then run the command again.",
		WayOut: "Print plain JSON with --json, or redirect the report into a file.",
	},
	"report.print_groups": {
		What:   "One of the clone groups could not be printed.",
		Why:    "Reading the group's source file or writing the group to the output failed partway through.",
		Fix:    "Check that the source files still exist and the output is writable, then run the command again.",
		WayOut: "Run on a smaller tree, or print plain JSON with --json.",
	},
	"report.read": {
		What:   "A source file named in the error could not be read while building the report.",
		Why:    "The file was removed or became unreadable after the scan found it.",
		Fix:    "Check that the file exists and is readable, then run the command again.",
		WayOut: "Run on a smaller tree, or exclude the file with --exclude-pattern.",
	},
	"report.recommend_threshold": {
		What:   "The threshold recommendation could not be printed.",
		Why:    "Writing the recommendation to the output stream failed.",
		Fix:    "Check that the output destination is writable, then run with --recommend-threshold again.",
		WayOut: "Redirect the recommendation into a file and read it there.",
	},
	"report.stats": {
		What:   "The statistics report could not be printed in full.",
		Why:    "Writing the statistics header or footer to the output stream failed.",
		Fix:    "Check that the output destination is writable, then run the stats command again.",
		WayOut: "Write the statistics document with --json-out instead of the terminal.",
	},
	"report.write": {
		What:   "A report file named in the error could not be written.",
		Why:    "The path is not writable, or the disk ran out of space while the report was written.",
		Fix:    "Free disk space or pick a writable path, then run the command again.",
		WayOut: "Run without --all so the report goes to the terminal, or point --output-dir elsewhere.",
	},
	"type_load.list": {
		What:   "The run could not list the Go packages of the files to type-check.",
		Why:    "go list failed, usually over a broken module setup or a missing Go toolchain.",
		Fix:    "Run go list ./... in the same directory, fix what it reports, then run the command again.",
		WayOut: "Run without --type-aware and without --suggest-generics so no packages are listed for types.",
	},
	"type_load.modules": {
		What:   "The run could not load the type information of your modules.",
		Why:    "The Go toolchain failed while loading the modules named in the error.",
		Fix:    "Run go build ./... in the module directory, fix what it reports, then run the command again.",
		WayOut: "Run without --type-aware and without --suggest-generics so type information is not loaded.",
	},
	"type_load.packages": {
		What:   "The run could not load the Go packages for type information.",
		Why:    "The go/packages loader failed, usually over GOFLAGS, a broken module graph, or a missing toolchain.",
		Fix:    "Check that go build ./... succeeds in the same directory, then run the command again.",
		WayOut: "Run without --type-aware and without --suggest-generics so no packages are loaded.",
	},
}
