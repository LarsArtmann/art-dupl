package cmd

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	errors "github.com/LarsArtmann/art-dupl/errors"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

// BuildConfigFromFlags extracts flag values and builds a merged configuration.
// This function handles the common config-building logic shared between run and stats commands.
func BuildConfigFromFlags(cmd *cobra.Command, args []string) (*config.Config, error) {
	err := validateMutualExclusion(cmd)
	if err != nil {
		return nil, err
	}

	warnStructural(cmd)
	warnTypeAwareIncremental(cmd)
	warnSemanticDeprecation(cmd)
	noteCombinedMode(cmd)

	appConfig, err := buildCLIConfig(cmd, args)
	if err != nil {
		return nil, err
	}

	fileConfig, err := config.LoadOptionalConfig(configFile(cmd))
	if err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Infrastructure,
			"config.read",
			"loading config from file %q",
			configFile(cmd),
		)
	}

	mergedConfig := config.MergeConfigs(fileConfig, appConfig)

	if cmd.Flags().Changed("structural") {
		mergedConfig.DetectionMode = config.DetectionModeStructural
	} else if cmd.Flags().Changed("exact") {
		mergedConfig.DetectionMode = config.DetectionModeExact
	} else if cmd.Flags().Changed("semantic") {
		mergedConfig.DetectionMode = config.DetectionModeSemantic
	}

	// The merge skips zero values as "unset", so a flag the user passed with a
	// zero value (for example --threshold 0) is applied again after it: the
	// value must reach validation and the run, not fall back to a default.
	applyChangedIntFlags(cmd, mergedConfig)

	err = config.ValidateConfig(mergedConfig)
	if err != nil {
		return nil, errors.Annotatef(
			err,
			errorfamily.Rejection,
			"usage.config",
			"configuration validation failed (paths: %v)",
			mergedConfig.Paths,
		)
	}

	return mergedConfig, nil
}

// buildCLIConfig constructs a Config from CLI flags.
// Only sets fields the user explicitly provided (via Changed() tracking),
// so zero values don't accidentally override file config.
func buildCLIConfig(cmd *cobra.Command, args []string) (*config.Config, error) {
	cfg := &config.Config{}

	applyChangedBoolFlags(cmd, cfg)
	applyChangedIntFlags(cmd, cfg)
	applyChangedStringFlags(cmd, cfg)
	applyChangedStringArrayFlags(cmd, cfg)

	var err error

	err = applyIncludeGeneratedFlag(cmd, cfg)
	if err != nil {
		return nil, err
	}

	if len(args) > 0 {
		cfg.Paths = args
	}

	verboseCount, _ := cmd.Flags().GetCount("verbose")
	if verboseCount > 0 {
		cfg.Verbose = true
	}

	err = applyDetectionMethods(cmd, cfg)
	if err != nil {
		return nil, err
	}

	err = applyTimeoutFlag(cmd, cfg)
	if err != nil {
		return nil, err
	}

	err = applyDiffModeFlag(cmd, cfg)
	if err != nil {
		return nil, err
	}

	if cmd.Flags().Changed("disable-pattern") {
		cfg.DisabledPatterns, _ = cmd.Flags().GetStringSlice("disable-pattern")
	}

	return cfg, nil
}

// applyChangedBoolFlags sets bool config fields only when the user explicitly
// provided the flag (via Changed()). This fixes the "false can't override true" bug.
func applyChangedBoolFlags(cmd *cobra.Command, cfg *config.Config) {
	mappings := map[string]*bool{
		"vendor":               &cfg.IncludeVendor,
		"include-node-modules": &cfg.IncludeNodeModules,
		"include-examples":     &cfg.IncludeExamples,
		"files":                &cfg.FilesFromStdin,
		"profile":              &cfg.Profile,
		"include-sqlc":         &cfg.IncludeSQLC,
		"include-templ":        &cfg.IncludeTempl,
		"include-protobuf":     &cfg.IncludeProtobuf,
		"include-mockgen":      &cfg.IncludeMockgen,
		"include-stringer":     &cfg.IncludeStringer,
		"include-generic":      &cfg.IncludeGeneric,
		"incremental":          &cfg.Incremental,
		"rich-text":            &cfg.RichText,
		"clear-cache":          &cfg.ClearCache,
		"suppress-test-low":    &cfg.SuppressTestLow,
		"ignore-tests":         &cfg.IgnoreTests,
		"quiet":                &cfg.Quiet,
		"type-aware":           &cfg.TypeAware,
		"no-actionability":     &cfg.NoActionability,
		"explain":              &cfg.Explain,
		"no-accept-directives": &cfg.NoAcceptDirectives,
		"include-ignored":      &cfg.IncludeIgnored,
		"show-suppressed":      &cfg.ShowSuppressed,
		"suggest-generics":     &cfg.SuggestGenerics,
	}

	for flagName, configPtr := range mappings {
		if cmd.Flags().Changed(flagName) {
			val, _ := cmd.Flags().GetBool(flagName)
			*configPtr = val
		}
	}

	// --include-tests overrides all test-specific filtering
	if cmd.Flags().Changed("include-tests") {
		val, _ := cmd.Flags().GetBool("include-tests")
		if val {
			cfg.IgnoreTests = false
			cfg.SuppressTestLow = false
			cfg.IncludeTests = true
		}
	}
}

// applyChangedIntFlags sets int config fields only when explicitly provided.
func applyChangedIntFlags(cmd *cobra.Command, cfg *config.Config) {
	if cmd.Flags().Changed("threshold") {
		val, _ := cmd.Flags().GetInt("threshold")
		cfg.Threshold = val
	}

	if cmd.Flags().Changed("workers") {
		val, _ := cmd.Flags().GetInt("workers")
		cfg.Workers = val
	}

	if cmd.Flags().Changed("search-workers") {
		val, _ := cmd.Flags().GetInt("search-workers")
		cfg.SearchWorkers = val
	}

	if cmd.Flags().Changed("type-load-workers") {
		val, _ := cmd.Flags().GetInt("type-load-workers")
		cfg.TypeLoadWorkers = val
	}

	if cmd.Flags().Changed("test-threshold") {
		val, _ := cmd.Flags().GetInt("test-threshold")
		cfg.TestThreshold = val
	}

	if cmd.Flags().Changed("min-lines") {
		val, _ := cmd.Flags().GetInt("min-lines")
		cfg.MinLines = val
	}

	if cmd.Flags().Changed("min-tokens") {
		val, _ := cmd.Flags().GetInt("min-tokens")
		cfg.MinTokens = val
	}

	if cmd.Flags().Changed("suggest-generics-min-lines") {
		val, _ := cmd.Flags().GetInt("suggest-generics-min-lines")
		cfg.SuggestGenericsMinLines = val
	}

	if cmd.Flags().Changed("max-cache-entries") {
		val, _ := cmd.Flags().GetInt("max-cache-entries")
		cfg.MaxCacheEntries = val
	}

	if cmd.Flags().Changed("memory-cache-entries") {
		val, _ := cmd.Flags().GetInt("memory-cache-entries")
		cfg.MemoryCacheEntries = val
	}
}

// applyChangedStringFlags sets string config fields only when explicitly provided.
func applyChangedStringFlags(cmd *cobra.Command, cfg *config.Config) {
	if cmd.Flags().Changed("only") {
		val, _ := cmd.Flags().GetString("only")
		cfg.Only = config.FileType(val)
	}

	if cmd.Flags().Changed("cache-dir") {
		val, _ := cmd.Flags().GetString("cache-dir")
		cfg.CacheDir = val
	}
}

// applyChangedStringArrayFlags sets string slice config fields only when explicitly provided.
func applyChangedStringArrayFlags(cmd *cobra.Command, cfg *config.Config) {
	if cmd.Flags().Changed("include-pattern") {
		val, _ := cmd.Flags().GetStringArray("include-pattern")
		cfg.IncludePatterns = val
	}

	if cmd.Flags().Changed("exclude-pattern") {
		val, _ := cmd.Flags().GetStringArray("exclude-pattern")
		cfg.ExcludePatterns = val
	}
}

// configFile returns the config file path from the --config flag.
func configFile(cmd *cobra.Command) string {
	val, _ := cmd.Flags().GetString("config")

	return val
}

// validateMutualExclusion checks that the detection-mode flags are not
// combined incompatibly. --semantic, --exact, and --structural select one mode.
// --type-aware is only effective with --semantic (default) and silently wasted
// with --structural or --exact, so those combinations are rejected up front.
func validateMutualExclusion(cmd *cobra.Command) error {
	semanticSet := cmd.Flags().Changed("semantic")
	structuralSet := cmd.Flags().Changed("structural")
	exactSet := cmd.Flags().Changed("exact")
	typeAwareSet := cmd.Flags().Changed("type-aware")

	if semanticSet && structuralSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.mutual_exclusion",
			"cannot use both --semantic and --structural flags; these are mutually exclusive",
		)
	}

	if exactSet && structuralSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.mutual_exclusion",
			"cannot use both --exact and --structural flags; these are mutually exclusive",
		)
	}

	if typeAwareSet && structuralSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.type_aware",
			"--type-aware is only effective with --semantic (default); --structural ignores all "+
				"identifiers so type information would be silently discarded",
		)
	}

	if typeAwareSet && exactSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.type_aware",
			"--type-aware is only effective with --semantic (default); --exact hashes identifiers "+
				"verbatim without canonicalization, so type information would be silently discarded",
		)
	}

	// --suggest-generics runs the same expensive go/types load as --type-aware,
	// but its candidacy engine needs clones that group structurally while
	// differing in local types. Structural mode ignores identifiers entirely
	// and exact mode hashes them verbatim: in both, the VarType population
	// that encodeTypeIfAware performs is unreachable, so the enhancer is a
	// silent no-op while still paying the 10-100x slower parse.
	suggestGenericsSet := cmd.Flags().Changed("suggest-generics")

	if suggestGenericsSet && structuralSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.suggest_generics",
			"--suggest-generics is only effective with --semantic (default); --structural ignores all "+
				"identifiers, so clones with different types cannot group and no generics candidates can form",
		)
	}

	if suggestGenericsSet && exactSet {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.suggest_generics",
			"--suggest-generics is only effective with --semantic (default); --exact hashes identifiers "+
				"verbatim, so clones that differ only in types never group and no generics candidates can form",
		)
	}

	return nil
}

// warnStructural prints a warning when structural flag is used.
func warnStructural(cmd *cobra.Command) {
	if cmd.Flags().Changed("structural") {
		fmt.Fprintf(
			cmd.ErrOrStderr(),
			"Note: --structural flag disables semantic detection. This may increase false positives from similar-looking but semantically different code.\n",
		)
	}
}

// warnTypeAwareIncremental is now a no-op — type-aware mode IS compatible with
// incremental mode since M07 (IncrementalParser threads typeInfos via SetTypeAwareData).
func warnTypeAwareIncremental(_ *cobra.Command) {}

// noteCombinedMode informs the user when both --type-aware and
// --suggest-generics are set: instead of one flag silently discarding the
// other, the combined mode runs a type-aware pass plus a type-erased
// generics pass over one shared type-check. See ADR-0026.
func noteCombinedMode(cmd *cobra.Command) {
	if cmd.Flags().Changed("type-aware") && cmd.Flags().Changed("suggest-generics") {
		fmt.Fprintf(
			cmd.ErrOrStderr(),
			"Note: combined mode active — running a type-aware pass plus a type-erased "+
				"generics pass over one shared type-check (same-type clones and generics "+
				"candidates are both reported). See ADR-0026.\n",
		)
	}
}

// warnSemanticDeprecation prints a gentle notice when --semantic is explicitly
// used. Semantic is the default mode, so the flag is redundant.
func warnSemanticDeprecation(cmd *cobra.Command) {
	if cmd.Flags().Changed("semantic") {
		fmt.Fprintf(
			cmd.ErrOrStderr(),
			"Note: --semantic is the default detection mode; this flag is redundant "+
				"and may be removed in a future version.\n",
		)
	}
}

// flagStringReader reads a string flag value only when the user explicitly set it.
func flagStringReader(cmd *cobra.Command, name string) (string, bool) {
	if !cmd.Flags().Changed(name) {
		return "", false
	}

	val, _ := cmd.Flags().GetString(name)

	return val, true
}

// applyDetectionMethods sets detection methods from the -m flag.
func applyDetectionMethods(cmd *cobra.Command, cfg *config.Config) error {
	val, ok := flagStringReader(cmd, "detection-methods")
	if !ok {
		return nil
	}

	return setDetectionMethods(cfg, val)
}

// applyTimeoutFlag parses and applies the --timeout flag.
func applyTimeoutFlag(cmd *cobra.Command, cfg *config.Config) error {
	val, ok := flagStringReader(cmd, "timeout")
	if !ok || val == "" || val == "30m" {
		return nil
	}

	duration, err := time.ParseDuration(val)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Rejection,
			"usage.timeout",
			"invalid timeout format %q (use '30m', '1h', etc.)",
			val,
		)
	}

	cfg.Timeout = duration

	return nil
}

// applyDiffModeFlag parses and applies the --diff flag.
func applyDiffModeFlag(cmd *cobra.Command, cfg *config.Config) error {
	val, ok := flagStringReader(cmd, "diff")
	if !ok || val == "" {
		return nil
	}

	parsed, err := config.ParseDiffMode(val)
	if err != nil {
		return errors.Annotatef(
			err,
			errorfamily.Rejection,
			"usage.diff",
			"invalid --diff value %q",
			val,
		)
	}

	cfg.DiffMode = parsed

	return nil
}

const (
	generatedCategorySQLC     = "sqlc"
	generatedCategoryTempl    = "templ"
	generatedCategoryProtobuf = "protobuf"
	generatedCategoryMockgen  = "mockgen"
	generatedCategoryStringer = "stringer"
	generatedCategoryDeepcopy = "deepcopy"
	generatedCategorySwagger  = "swagger-doc"
	generatedCategoryGeneric  = "generic"
	generatedCategoryAll      = "all"
	flagIncludeGenerated      = "include-generated"
)

// generatedCategories returns the accepted values for --include-generated.
func generatedCategories() []string {
	return []string{
		generatedCategorySQLC,
		generatedCategoryTempl,
		generatedCategoryProtobuf,
		generatedCategoryMockgen,
		generatedCategoryStringer,
		generatedCategoryDeepcopy,
		generatedCategorySwagger,
		generatedCategoryGeneric,
		generatedCategoryAll,
	}
}

// applyIncludeGeneratedFlag parses the --include-generated categories and sets
// the matching per-generator config fields. It accepts repeated flags and
// comma-separated values.
func applyIncludeGeneratedFlag(cmd *cobra.Command, cfg *config.Config) error {
	if !cmd.Flags().Changed(flagIncludeGenerated) {
		return nil
	}

	values, _ := cmd.Flags().GetStringArray(flagIncludeGenerated)

	categories, err := parseIncludeGeneratedCategories(values)
	if err != nil {
		return errors.Annotate(
			err,
			errorfamily.Rejection,
			"usage.include_generated",
			"invalid --include-generated value",
		)
	}

	for _, c := range categories {
		switch c {
		case generatedCategorySQLC:
			cfg.IncludeSQLC = true
		case generatedCategoryTempl:
			cfg.IncludeTempl = true
		case generatedCategoryProtobuf:
			cfg.IncludeProtobuf = true
		case generatedCategoryMockgen:
			cfg.IncludeMockgen = true
		case generatedCategoryStringer:
			cfg.IncludeStringer = true
		case generatedCategoryDeepcopy:
			cfg.IncludeDeepcopy = true
		case generatedCategorySwagger:
			cfg.IncludeSwaggerDoc = true
		case generatedCategoryGeneric:
			cfg.IncludeGeneric = true
		case generatedCategoryAll:
			cfg.IncludeSQLC = true
			cfg.IncludeTempl = true
			cfg.IncludeProtobuf = true
			cfg.IncludeMockgen = true
			cfg.IncludeStringer = true
			cfg.IncludeDeepcopy = true
			cfg.IncludeSwaggerDoc = true
			cfg.IncludeGeneric = true
		}
	}

	return nil
}

// parseIncludeGeneratedCategories validates and normalizes raw --include-generated
// values. Each value may be a single category or a comma-separated list.
func parseIncludeGeneratedCategories(values []string) ([]string, error) {
	valid := generatedCategories()
	result := make([]string, 0, len(values)*2)

	for _, v := range values {
		for part := range strings.SplitSeq(v, ",") {
			c := strings.ToLower(strings.TrimSpace(part))
			if c == "" {
				continue
			}

			if !slices.Contains(valid, c) {
				return nil, errorfamily.Newf(
					errorfamily.Rejection,
					"usage.include_generated",
					"unknown --include-generated category %q (valid: %s)",
					c,
					strings.Join(valid, ", "),
				)
			}

			result = append(result, c)
		}
	}

	return result, nil
}
