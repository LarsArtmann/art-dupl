package cmd

import errorfamily "github.com/larsartmann/go-error-family"

// engineTemplates holds the user-facing message templates of the codes of
// the detection engine and its caches: clone values the pipeline rejected,
// cache files it could not read or write, and internal contracts that were
// broken. Each entry is registered with go-error-family at program start
// (cmd/error_templates.go) and printed under the error by the CLI's error
// handler.
var engineTemplates = map[string]errorfamily.MessageTemplate{
	"cache.clear": {
		What:   "art-dupl could not clear your AST cache directory for the --clear-cache run.",
		Why:    "The cache folder is locked or not writable, so the old entries cannot be removed.",
		Fix:    "Run the same command with --clear-cache once more, or point --cache-dir at a writable directory such as .cache/art-dupl.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.deserialize": {
		What:   "A cache file could not be decoded.",
		Why:    "The file was written by another version of art-dupl or is damaged.",
		Fix:    "Run the same command with --clear-cache once, then run it again.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.metadata": {
		What:   "Your AST cache could not save its metadata file.",
		Why:    "art-dupl keeps cache statistics in a file inside the cache directory, and that directory is not writable.",
		Fix:    "Point --cache-dir at a writable directory such as .cache/art-dupl, or clear the cache once with --clear-cache.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.mkdir": {
		What:   "Your AST cache directory could not be created.",
		Why:    "The cache path is read-only, blocked by an existing file, or lacks permissions.",
		Fix:    "Point --cache-dir at a writable directory, such as the default .cache/art-dupl.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.remove": {
		What:   "A stale entry in your AST cache could not be deleted.",
		Why:    "The cache directory is not writable or the entry changed while art-dupl refreshed it.",
		Fix:    "Run the same command with --clear-cache once to rebuild the cache, then run it again.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.serialize": {
		What:   "A parsed file could not be packed for your AST cache.",
		Why:    "art-dupl could not encode one of your parsed files into the cache format on this machine.",
		Fix:    "Run the same command with --clear-cache once, then run it again.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.type_cache": {
		What:   "Your type cache could not store or read its entries.",
		Why:    "The type cache directory is missing, not writable, or holds a damaged entry.",
		Fix:    "Run the same command with --clear-cache once, or point --cache-dir at a writable directory such as .cache/art-dupl.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.version_mismatch": {
		What:   "A file in your AST cache was written by another version of art-dupl.",
		Why:    "The cache on disk uses a different format version than this art-dupl reads.",
		Fix:    "Run the same command with --clear-cache once, then run it again.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"cache.write": {
		What:   "A parsed file could not be saved to your AST cache.",
		Why:    "The cache directory is out of space or not writable.",
		Fix:    "Point --cache-dir at a writable directory with free space, such as .cache/art-dupl.",
		WayOut: "A plain run without --incremental needs no cache and gives the same report.",
	},
	"clone.actionability": {
		What:   "Your actionability value for a clone was rejected as invalid.",
		Why:    "The value must be one of the three actionability levels art-dupl defines for clones.",
		Fix:    "Set the actionability to actionable, non-actionable or low-confidence.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.category": {
		What:   "Your category value for a clone was rejected as invalid.",
		Why:    "The category must be one of the labels art-dupl defines for kinds of clones.",
		Fix:    "Set the category to a defined label such as function, method, test, struct or unknown.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.empty_filename": {
		What:   "Your clone was rejected because its file name is empty.",
		Why:    "Every clone must name its file so the report can show the code fragment.",
		Fix:    "Set a non-empty file name on the clone before validating or printing it.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.empty_group": {
		What:   "Your clone group was rejected because it contains no clones.",
		Why:    "A group reports duplicated code, so it must hold at least one clone.",
		Fix:    "Add at least one clone to the group before validating or printing it.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.invalid": {
		What:   "One clone in your clone group failed its own validation.",
		Why:    "A field of that clone breaks the clone rules, for example an empty file name.",
		Fix:    "Correct the numbered clone named in the message so it passes its validation.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.line_end_before_start": {
		What:   "Your clone was rejected because its end line is before its start line.",
		Why:    "The line range must run forward, otherwise no code fragment exists to show.",
		Fix:    "Set the end line to the start line or a later line.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.negative_token_count": {
		What:   "Your clone was rejected because its token count is negative.",
		Why:    "A token count measures a quantity, so it cannot be below zero.",
		Fix:    "Set the token count to zero or a positive number.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.priority": {
		What:   "Your priority value for a clone was rejected as invalid.",
		Why:    "The value must be one of the four priority levels art-dupl defines.",
		Fix:    "Set the priority to critical, high, medium or low.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.process": {
		What:   "An internal check failed while preparing clone groups for display (code clone.process).",
		Why:    "One of your detected clones could not be turned into the code fragment the report shows.",
		Fix:    "Re-run the command; if it fails again, report code clone.process at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"clone.token_count_mismatch": {
		What:   "Your clone group was rejected because its token total does not match its clones.",
		Why:    "The group total must equal the sum of the token counts of the clones in it.",
		Fix:    "Recompute the group total from its clones, for example with NewProcessedCloneGroup.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.type": {
		What:   "Your type value for a clone was rejected as invalid.",
		Why:    "The type must be one of the three clone kinds art-dupl defines.",
		Fix:    "Set the type to type-1, type-2 or type-3.",
		WayOut: "As an SDK user, let artdupl.NewDetector with artdupl.DefaultOptions build valid clone values for you.",
	},
	"clone.zero_length": {
		What:   "An internal check failed because a clone spans nothing (code clone.zero_length).",
		Why:    "The start and end of one of your clones landed on the same spot, so there is no fragment to show.",
		Fix:    "Re-run the command; if it fails again, report code clone.zero_length at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.canonize": {
		What:   "An internal check failed in the suffix tree that finds your clones (code internal.canonize).",
		Why:    "The tree that finds your clones hit a state its algorithm does not allow; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.canonize at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.nil_node": {
		What:   "An internal check failed because the printer received an empty code entry (code internal.nil_node).",
		Why:    "A file reached your report without its parse result; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.nil_node at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.singleflight_type": {
		What:   "An internal check failed while loading a cached analysis result (code internal.singleflight_type).",
		Why:    "A load shared between your files returned its result in an unexpected form; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.singleflight_type at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.suffix_link": {
		What:   "An internal check failed while walking your suffix tree (code internal.suffix_link).",
		Why:    "A link between tree states went missing while your clones were being found; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.suffix_link at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.transition": {
		What:   "An internal check failed in the suffix tree search (code internal.transition).",
		Why:    "The search over your token stream hit a path the tree does not contain; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.transition at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run again without the optional flags; the report itself does not depend on them.",
	},
	"internal.type_cache_key": {
		What:   "An internal check failed because a type cache key was not hexadecimal (code internal.type_cache_key).",
		Why:    "Your run built one type cache key that is not hexadecimal text; this is a bug in art-dupl.",
		Fix:    "Re-run the command; if it fails again, report code internal.type_cache_key at https://github.com/LarsArtmann/art-dupl/issues with the command and `art-dupl version`.",
		WayOut: "Run the same command without --type-aware and without --suggest-generics; plain detection needs no type cache.",
	},
	"path.read": {
		What:   "One or more files or directories could not be read while the run collected its files.",
		Why:    "The operating system refused to read an entry of the tree: a missing permission, a broken link, or a file that vanished during the walk.",
		Fix:    "Make the path named in the message readable, for example with chmod u+r, or remove it, then run the command again.",
		WayOut: "Pass --exclude-pattern for the unreadable directory so the walk never opens it.",
	},
}
