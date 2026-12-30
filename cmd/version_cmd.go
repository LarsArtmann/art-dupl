package cmd

import (
	"fmt"
	"os"
	"runtime"

	errors "github.com/LarsArtmann/art-dupl/errors"
	"github.com/LarsArtmann/art-dupl/internal/jsonutil"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/spf13/cobra"
)

// VersionInfo provides structured version information for CI tooling.
type VersionInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	GoVersion string `json:"goVersion"`
	Compiler  string `json:"compiler"`
	Platform  string `json:"platform"`
	Arch      string `json:"arch"`
}

// NewVersionCommand creates the version subcommand.
func NewVersionCommand() *cobra.Command {
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			short, _ := cmd.Flags().GetBool("short")
			if short {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), GetVersion())

				return nil
			}

			jsonFormat, _ := cmd.Flags().GetBool("json")
			if jsonFormat {
				info := VersionInfo{
					Version:   GetVersion(),
					Commit:    GetCommit(),
					Date:      GetBuildDate(),
					GoVersion: runtime.Version(),
					Compiler:  runtime.Compiler,
					Platform:  runtime.GOOS,
					Arch:      runtime.GOARCH,
				}

				data, err := jsonutil.MarshalIndent(info, "", "  ")
				if err != nil {
					return errors.Annotate(err, errorfamily.Orchestration, "json.marshal", "marshal version info")
				}

				_, _ = fmt.Fprintln(cmd.OutOrStdout(), string(data))

				return nil
			}

			PrintVersion(cmd.OutOrStdout())
			warnIfMultipleArtDuplInPath(cmd.ErrOrStderr(), os.Getenv("PATH"))

			return nil
		},
	}

	versionCmd.Flags().Bool("json", false, "output version information as JSON")
	versionCmd.Flags().BoolP("short", "s", false, "print only the version string")

	return versionCmd
}
