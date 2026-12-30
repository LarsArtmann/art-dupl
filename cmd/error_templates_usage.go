package cmd

import errorfamily "github.com/larsartmann/go-error-family"

// usageTemplates holds the user-facing message templates of the codes that
// reject a command line, a configuration value or a baseline file. Each entry
// is registered with go-error-family at program start (cmd/error_templates.go)
// and printed under the error by the CLI's error handler.
var usageTemplates = map[string]errorfamily.MessageTemplate{
	"baseline.marshal": {
		What:   "The baseline file could not be written because its JSON document failed to serialize.",
		Why:    "Recording a baseline builds the document of all accepted clone groups in memory before any file is written.",
		Fix:    "Check that the disk holding the baseline path has free space, then run `art-dupl baseline` again.",
		WayOut: "Run without --baseline-path to write the baseline to the default file .art-dupl-baseline.json.",
	},
	"baseline.parse": {
		What:   "The baseline file is damaged and its contents cannot be read.",
		Why:    "The comparison needs a valid JSON baseline so every recorded clone group can be loaded.",
		Fix:    "Re-record the file with `art-dupl baseline` to replace the damaged baseline with a fresh one.",
		WayOut: "Run `art-dupl --help` to list the commands that create and compare baselines.",
	},
	"baseline.read": {
		What:   "The baseline file could not be read from disk.",
		Why:    "The comparison needs the recorded clone groups from the baseline file.",
		Fix:    "Check that the file named with --baseline-path exists and is readable, then run the command again.",
		WayOut: "Run without --baseline-path to read the default file .art-dupl-baseline.json.",
	},
	"baseline.unsupported_version": {
		What:   "The baseline file uses a file format this version of the tool cannot read.",
		Why:    "A baseline of another format version cannot be trusted as the accepted set.",
		Fix:    "Re-record the baseline with `art-dupl baseline` using this version of the tool.",
		WayOut: "Run `art-dupl --help` to list the commands that work with baselines.",
	},
	"baseline.write": {
		What:   "The baseline file could not be written to disk.",
		Why:    "Saving goes through a temporary file in the same directory, so the directory must be writable.",
		Fix:    "Check that the directory of the --baseline-path value is writable, then run `art-dupl baseline` again.",
		WayOut: "Run without --baseline-path to write the baseline to the default file .art-dupl-baseline.json.",
	},
	"check.clones_found": {
		What:   "New clone groups were found that the baseline does not cover.",
		Why:    "The check gate fails when code carries duplication the recorded baseline has not accepted.",
		Fix:    "Remove the new clones, or, when they are intentional, add an `//art-dupl:accept` comment above each clone or re-record the baseline with `art-dupl baseline`.",
		WayOut: "Run `art-dupl check --help` to list the flags of the check command.",
	},
	"config.invalid_value": {
		What:   "A configuration value has the wrong type.",
		Why:    "The config file holds a value the option cannot read.",
		Fix:    "Correct the value of the option named in the message above to one of its valid values.",
		WayOut: "Run without a config file to use the built-in defaults.",
	},
	"config.not_found": {
		What:   "The config file named with --config does not exist.",
		Why:    "The run needs the file to read the settings stored in it.",
		Fix:    "Pass --config with the path of an existing configuration file.",
		WayOut: "Run without --config to use the built-in defaults.",
	},
	"config.parse": {
		What:   "The config file cannot be read because its syntax is invalid.",
		Why:    "JSON config files need valid JSON and .yaml config files need valid YAML.",
		Fix:    "Correct the syntax at the position named in the message above, then run the command again.",
		WayOut: "Run without --config to use the built-in defaults.",
	},
	"config.read": {
		What:   "The config file named with --config could not be read from disk.",
		Why:    "The run needs the file to apply the settings stored in it.",
		Fix:    "Check that the file is readable, then run the command again.",
		WayOut: "Run without --config to use the built-in defaults.",
	},
	"config.write": {
		What:   "The configuration could not be saved to disk.",
		Why:    "Saving needs a writable directory for the configuration file.",
		Fix:    "Check that the directory of the target file is writable, then save the configuration again.",
		WayOut: "Run `art-dupl --help` to list the commands and their options.",
	},
	"gitignore.parse": {
		What:   "A .gitignore file could not be read completely.",
		Why:    "The analysis honors ignore rules, so each .gitignore file in the analyzed tree must be readable to the end.",
		Fix:    "Check the .gitignore file named in the message above for damage, then run the command again.",
		WayOut: "Pass --include-ignored to analyze every file without reading .gitignore rules.",
	},
	"gitignore.read": {
		What:   "A .gitignore file could not be opened.",
		Why:    "The analysis honors ignore rules, so each .gitignore file in the analyzed tree must be readable.",
		Fix:    "Check the permissions of the .gitignore file named in the message above.",
		WayOut: "Pass --include-ignored to analyze every file without reading .gitignore rules.",
	},
	"json.encode": {
		What:   "The JSON report document could not be encoded for printing.",
		Why:    "The report data was collected, but turning it into the JSON document failed inside the program.",
		Fix:    "Run the command again; if the failure repeats, report it with the command line that triggered it.",
		WayOut: "Run without --json to print the plain text report instead.",
	},
	"json.marshal": {
		What:   "A JSON document the tool builds for its output could not be produced.",
		Why:    "Reports such as the version info or the diff report are serialized before they are written.",
		Fix:    "Run the command again; if the failure repeats, report it with the command line that triggered it.",
		WayOut: "Run `art-dupl --help` to list the commands and their output options.",
	},
	"json.nil_value": {
		What:   "The JSON document was not written because it has no content.",
		Why:    "Serialization starts only when the data to write exists.",
		Fix:    "Run the command again; if the failure repeats, report it with the command line that triggered it.",
		WayOut: "Run `art-dupl --help` to list the commands and their output options.",
	},
	"json.unsupported_type": {
		What:   "A value that the JSON writer cannot represent was found while producing output.",
		Why:    "JSON documents can hold only values of the types the writer supports.",
		Fix:    "Run the command again; if the failure repeats, report it with the command line that triggered it.",
		WayOut: "Run `art-dupl --help` to list the commands and their output options.",
	},
	"usage.baseline_identity": {
		What:   "The baseline cannot be verified as recorded by this analyzer.",
		Why:    "Clone-group hashes are comparable only within one analyzer identity, and --baseline-version-must-match asks for that guarantee.",
		Fix:    "Re-record the baseline with `art-dupl baseline`, or drop --baseline-version-must-match to compare without the check.",
		WayOut: "Run without --baseline-version-must-match to compare the baseline unverified.",
	},
	"usage.baseline_path": {
		What:   "The baseline file named with --baseline-path does not exist.",
		Why:    "The comparison needs a recorded baseline to tell new clones from accepted ones.",
		Fix:    "Run `art-dupl baseline` first to record the baseline file this command compares against.",
		WayOut: "Run without --baseline-path to read the default file .art-dupl-baseline.json.",
	},
	"usage.config": {
		What:   "One of the settings for this run is invalid.",
		Why:    "The values from the flags and the config file must pass the validation rules together.",
		Fix:    "Correct the option named in the message above, then run the command again.",
		WayOut: "Run without --config to use the built-in defaults.",
	},
	"usage.detection_method": {
		What:   "A detection method value is not recognized.",
		Why:    "Detection methods choose the algorithm, and only the supported names can be applied.",
		Fix:    "Set detectionMethods to art-dupl or hash in the config file, or pass --detection-methods with one of these values.",
		WayOut: "Run without --detection-methods to use the default art-dupl.",
	},
	"usage.detection_methods": {
		What:   "The --detection-methods value is not recognized or no method was given.",
		Why:    "Detection methods choose the algorithm, and only the supported names can be applied.",
		Fix:    "Pass --detection-methods with art-dupl or hash, comma-separated for several.",
		WayOut: "Run without --detection-methods to use the default art-dupl.",
	},
	"usage.detection_mode": {
		What:   "A detection mode value is not recognized.",
		Why:    "The detection mode decides how identifier names participate in matching, so it must name a supported mode.",
		Fix:    "Set detectionMode to semantic, exact or structural in the config file, or pass --semantic, --exact or --structural.",
		WayOut: "Run without these flags to use the default detection mode semantic.",
	},
	"usage.diff": {
		What:   "The --diff value is not recognized.",
		Why:    "Diff visualization supports only the modes the HTML report can render.",
		Fix:    "Pass --diff with side-by-side, inline or true.",
		WayOut: "Run without --diff to keep diff visualization off.",
	},
	"usage.diff_mode": {
		What:   "A diff mode value is not recognized.",
		Why:    "Diff visualization supports only the modes the HTML report can render.",
		Fix:    "Set diffMode to side-by-side or inline in the config file, or pass --diff side-by-side or --diff inline.",
		WayOut: "Run without --diff to keep diff visualization off.",
	},
	"usage.file_type": {
		What:   "A file type value is not recognized.",
		Why:    "The file type filter restricts the analysis to one supported file type.",
		Fix:    "Pass --only with go or templ, or set the file type to go or templ in the config file.",
		WayOut: "Run without --only to analyze both file types.",
	},
	"usage.include_generated": {
		What:   "An --include-generated value is not recognized.",
		Why:    "Generated code is included by category, and only the known categories can be matched.",
		Fix:    "Pass --include-generated with one or more of sqlc, templ, protobuf, mockgen, stringer, deepcopy, swagger-doc, generic or all.",
		WayOut: "Run without --include-generated to keep generated code filtered out.",
	},
	"usage.incremental": {
		What:   "The cache flags were given without incremental mode.",
		Why:    "The cache directory and the cache reset work only while incremental analysis is on.",
		Fix:    "Pass --incremental together with --cache-dir or --clear-cache.",
		WayOut: "Run without --cache-dir and --clear-cache to analyze without the cache.",
	},
	"usage.invalid_value": {
		What:   "An option received a value it cannot accept.",
		Why:    "Every option accepts only the values listed in its help text, and count options need zero or more.",
		Fix:    "Check the option named in the message above and pass one of its valid values.",
		WayOut: "Run `art-dupl --help` to list the flags and their accepted values.",
	},
	"usage.json_out": {
		What:   "The --json-out flag conflicts with another output destination.",
		Why:    "Two destinations that render or claim the same report would overwrite each other.",
		Fix:    "Drop one of the two flags, or give --json-out its own file name.",
		WayOut: "Run without --json-out to print the primary report to stdout only.",
	},
	"usage.max_children": {
		What:   "The maxChildrenSerial value is outside its supported range.",
		Why:    "The suffix tree needs enough children per node to stay exact without growing without bound.",
		Fix:    "Set maxChildrenSerial in the config file to a value between 1000 and 100000.",
		WayOut: "Remove the maxChildrenSerial entry from the config file to use the default 10000.",
	},
	"usage.mutual_exclusion": {
		What:   "Detection mode flags were combined that cannot be used together.",
		Why:    "The detection mode is a single choice, so --structural cannot be combined with --semantic or --exact.",
		Fix:    "Pass --structural on its own, without --semantic or --exact.",
		WayOut: "Run without these flags to use the default detection mode semantic.",
	},
	"usage.only": {
		What:   "The --only value is not recognized.",
		Why:    "The file type filter restricts the analysis to one supported file type.",
		Fix:    "Pass --only with go or templ.",
		WayOut: "Run without --only to analyze both file types.",
	},
	"usage.output_format": {
		What:   "The output format value is not recognized.",
		Why:    "The report writer supports only the formats it can render.",
		Fix:    "Pass --format with text, json or csv.",
		WayOut: "Run without --format to use the default text.",
	},
	"usage.paths": {
		What:   "One or more of the paths given for the analysis do not exist.",
		Why:    "A run scans every path it is given, so a name the operating system does not know is refused, not skipped.",
		Fix:    "Check the spelling of the names in the message, or pass only paths that exist, for example . for the current directory.",
		WayOut: "Run with no path arguments to analyze the current directory.",
	},
	"usage.sort": {
		What:   "The --sort value is not recognized.",
		Why:    "Clone groups can be ordered only by the supported criteria.",
		Fix:    "Pass --sort with size, occurrence, hash or total-tokens.",
		WayOut: "Run without --sort to use the default size.",
	},
	"usage.sort_criteria": {
		What:   "A sort criteria value is not recognized.",
		Why:    "Clone groups can be ordered only by the supported criteria.",
		Fix:    "Set sortBy in the config file to size, occurrence, hash or total-tokens, or pass --sort with one of these values.",
		WayOut: "Run without --sort to use the default size.",
	},
	"usage.suggest_generics": {
		What:   "The --suggest-generics flag has no effect with the selected detection mode.",
		Why:    "Generics candidates need semantic matching, while --structural and --exact ignore or preserve names as written.",
		Fix:    "Drop --suggest-generics, or replace --structural and --exact with the default --semantic.",
		WayOut: "Run without --suggest-generics to keep plain clone detection.",
	},
	"usage.test_threshold": {
		What:   "The --test-threshold value is negative.",
		Why:    "A token count limit cannot be below zero.",
		Fix:    "Pass --test-threshold with a value of 0 or more.",
		WayOut: "Run without --test-threshold to use the default 0, which requires 30 tokens or more in test files.",
	},
	"usage.threshold": {
		What:   "The threshold value is below the smallest supported value.",
		Why:    "A clone needs at least one duplicated statement, so the threshold must be 1 or higher.",
		Fix:    "Pass a value of 1 or higher, for example --threshold 5.",
		WayOut: "Run without --threshold to use the default 5.",
	},
	"usage.threshold_too_large": {
		What:   "The threshold value is above the largest supported value.",
		Why:    "Thresholds above 1000 statements hide real duplication instead of filtering noise.",
		Fix:    "Pass a value of 1000 or less with --threshold, or use --min-lines to filter by line count instead.",
		WayOut: "Run without --threshold to use the default 5.",
	},
	"usage.timeout": {
		What:   "The --timeout value is not a valid duration.",
		Why:    "The timeout limits the run and needs a number with a unit such as m for minutes or h for hours.",
		Fix:    "Pass --timeout with a duration such as 30m or 1h.",
		WayOut: "Run without --timeout to use the default 30m.",
	},
	"usage.type_aware": {
		What:   "The --type-aware flag has no effect with the selected detection mode.",
		Why:    "Type-aware hashing needs semantic matching, while --structural and --exact ignore or preserve names as written.",
		Fix:    "Drop --type-aware, or replace --structural and --exact with the default --semantic.",
		WayOut: "Run without --type-aware to keep plain clone detection.",
	},
}
