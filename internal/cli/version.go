package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	"github.com/aze3ma/canon/internal/ui"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	// Version is the current version, can be overridden by ldflags
	Version = "0.1.0"
	// Commit is the git commit hash, injected by ldflags
	Commit = "none"
	// Date is the build date, injected by ldflags
	Date = "unknown"

	versionJSON bool
)

func init() {
	rootCmd.AddCommand(versionCmd)
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "Output as JSON")
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long:  `Display the current version of Canon.`,
	RunE:  runVersion,
}

func runVersion(cmd *cobra.Command, args []string) error {
	if versionJSON {
		return outputVersionJSON()
	}
	return outputVersionHuman()
}

func outputVersionHuman() error {
	// Create styled version banner
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(ui.ColorHeader).
		Render("CANON")

	version := lipgloss.NewStyle().
		Foreground(ui.ColorInfo).
		Render(fmt.Sprintf("version %s", Version))

	banner := ui.InfoBox.Render(
		lipgloss.JoinVertical(lipgloss.Center,
			title,
			"",
			version,
		),
	)

	fmt.Println(banner)
	return nil
}

func outputVersionJSON() error {
	output := map[string]any{
		"version":    Version,
		"commit":     Commit,
		"date":       Date,
		"go_version": runtime.Version(),
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}
