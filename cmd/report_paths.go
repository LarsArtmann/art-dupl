package cmd

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/LarsArtmann/art-dupl/config"
	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/job"
	"github.com/LarsArtmann/art-dupl/syntax"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

// matchesBufferHint sizes the initial buffer of a drained match stream. Real
// trees land in the low hundreds of clone groups, so 64 avoids a chain of
// small regrowths without reserving memory a clean codebase never uses.
const matchesBufferHint = 64

// jsonOutTarget reads the --json-out destination, or "" when the flag is unset.
func jsonOutTarget(cmd *cobra.Command) string {
	target, _ := cmd.Flags().GetString("json-out")

	return target
}

// validateJSONOutTarget rejects --json-out combinations that would silently
// drop the file the flag names: modes that never run the standard analysis
// (nothing would render the document), a --diff-report run (it renders its own
// comparison), and a destination shared with the HTML report (the second write
// would overwrite the first).
func validateJSONOutTarget(cmd *cobra.Command, format config.OutputFormat) error {
	target := jsonOutTarget(cmd)

	if target == "" {
		return nil
	}

	if err := rejectStdoutJSONOut(cmd); err != nil {
		return err
	}

	modes := []struct {
		flag    string
		instead string
	}{
		{flag: "all", instead: "writes every format into --output-dir"},
		{flag: "dump-tokens", instead: "dumps the serialized token stream instead of running detection"},
		{flag: "list-patterns", instead: "prints the actionability pattern labels instead of running detection"},
		{flag: "recommend-threshold", instead: "prints a threshold recommendation instead of running detection"},
	}

	for _, mode := range modes {
		enabled, _ := cmd.Flags().GetBool(mode.flag)
		//art-dupl:accept guard-continue idiom, twin in hash/file_detector.go (2026-12-17 self-scan)
		if !enabled {
			continue
		}

		return errorfamily.Newf(
			errorfamily.Rejection,
			"usage.json_out",
			"--json-out cannot be combined with --%s, which %s, so nothing would render the JSON document; drop one of the two flags",
			mode.flag,
			mode.instead,
		)
	}

	if baselinePath, _ := cmd.Flags().GetString("diff-report"); baselinePath != "" {
		return errorfamily.New(
			errorfamily.Rejection,
			"usage.json_out",
			"--json-out cannot be combined with --diff-report, which renders its own comparison report; drop one of the two flags",
		)
	}

	htmlOut, _ := cmd.Flags().GetString("html-out")
	if htmlOut != "" {
		err := rejectSameDestination(target, "--html-out", htmlOut, "give --json-out its own file")
		if err != nil {
			return err
		}
	}

	// With --html and no --html-out, a terminal stdout makes the report
	// auto-write to defaultHTMLReportPath; a sidecar on that same path would be
	// replaced by the report (or replace it).
	if format == config.OutputFormatHTML && htmlOut == "" {
		err := rejectSameDestination(
			target,
			"the HTML report a terminal stdout writes",
			defaultHTMLReportPath,
			"name a different file (e.g. --json-out triage.json)",
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// rejectStdoutJSONOut fails when --json-out names "-": stdout carries the
// primary report, and a sidecar written there would corrupt it. Every
// subcommand that honors --json-out calls this first.
func rejectStdoutJSONOut(cmd *cobra.Command) error {
	if jsonOutTarget(cmd) != "-" {
		return nil
	}

	return errorfamily.New(
		errorfamily.Rejection,
		"usage.json_out",
		"--json-out - is not supported: stdout carries the primary report, so a sidecar written there would corrupt it; "+
			"drop --json-out and use --json (or --format json), or name a file",
	)
}

// writeJSONOutFile creates the --json-out sidecar at target and the
// directories above it, hands the file to write, and always closes it. A
// close failure is folded into the write failure's message: a lost flush must
// not look like a written document.
func writeJSONOutFile(target string, write func(file *os.File) error) error {
	if err := ensureParentDir(target); err != nil {
		return err
	}

	// #nosec G304 -- the path is the user's own --json-out argument
	file, err := os.Create(target)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.json_out", "create --json-out file %s", target)
	}

	writeErr := write(file)

	if closeErr := file.Close(); closeErr != nil {
		return errors.Annotatef(
			writeErr,
			errorfamily.Infrastructure,
			"report.json_out",
			"write --json-out file %s (closing the file failed too: %v)",
			target,
			closeErr,
		)
	}

	return writeErr
}

// rejectSameDestination fails the run when the --json-out file and another
// report destination name the same file: whichever is written second would
// overwrite the first, and both look like success. other names the other
// destination for the message, remedy the way out.
func rejectSameDestination(target, other, otherPath, remedy string) error {
	if !sameReportPath(target, otherPath) {
		return nil
	}

	return errorfamily.Newf(
		errorfamily.Rejection,
		"usage.json_out",
		"--json-out %s and %s both point at the same file, so the second write would overwrite the first; %s",
		target,
		other,
		remedy,
	)
}

// sameReportPath reports whether two report destinations name the same file,
// comparing absolute paths so "./triage.json" and "triage.json" collide.
func sameReportPath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)

	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}

	return absA == absB
}

// drainMatches buffers the detector's match stream so a single analysis can
// feed a second render target (--json-out). The match channel is the only part
// of the pipeline that cannot be replayed; everything downstream of it can.
func drainMatches(ctx context.Context, matches <-chan syntax.Match) ([]syntax.Match, error) {
	buffered := make([]syntax.Match, 0, matchesBufferHint)

	for {
		select {
		case match, ok := <-matches:
			if !ok {
				// This drain is where a --json-out run waits for the search.
				job.MarkTime(ctx, job.MarkSearchDrained, time.Now())

				return buffered, nil
			}

			buffered = append(buffered, match)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// replayMatches re-feeds a buffered match set through the channel shape
// printDupls consumes, so every renderer sees the same analysis result.
func replayMatches(ctx context.Context, matches []syntax.Match) <-chan syntax.Match {
	out := make(chan syntax.Match)

	go func() {
		defer close(out)

		for _, match := range matches {
			select {
			case out <- match:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}

// writeJSONOut renders the document --json-out names from the run's single
// match set. It delegates to writeFormatFile, the same one-analysis renderer
// `--all` uses, so the sidecar matches what a `--json` run emits for the same
// matches, suppression, and sort order.
func writeJSONOut(
	ctx context.Context,
	cfg *config.Config,
	target string,
	matches []syntax.Match,
	tree string,
	parseStats job.ParseStats,
	sortBy string,
	suppression SuppressionConfig,
	stderr io.Writer,
) error {
	err := ensureParentDir(target)
	if err != nil {
		return err
	}

	err = writeFormatFile(
		ctx,
		cfg,
		matches,
		tree,
		parseStats,
		config.OutputFormatJSON,
		target,
		config.SortCriteria(sortBy),
		detectionMethodsToString(cfg.DetectionMethods),
		suppression,
		stderr,
	)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.json_out", "write --json-out file %s", target)
	}

	return nil
}

// ensureParentDir creates the directory chain a report file needs; a bare
// filename in the working directory needs nothing.
func ensureParentDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}

	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		return errors.Annotatef(err, errorfamily.Infrastructure, "report.output_dir", "create report directory %s", dir)
	}

	return nil
}
