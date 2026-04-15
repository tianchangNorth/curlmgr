package cli

import (
	"fmt"
	"strings"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newInfoCmd(svc core.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "info <name>",
		Short: "Show package details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			v, err := svc.Info(args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Name: %s\n", v.Name)
			fmt.Printf("Current Version: %s\n", v.CurrentVersion)
			fmt.Printf("Installed Versions: %s\n", strings.Join(v.InstalledVersions, ", "))
			fmt.Printf("Install Path: %s\n", v.InstallPath)
			fmt.Printf("Binary Path: %s\n", v.BinaryPath)
			fmt.Printf("Source: %s\n", v.Source)
			fmt.Printf("Installed At: %s\n", v.InstalledAt)
			if v.InstallKind != "" {
				fmt.Printf("Install Kind: %s\n", v.InstallKind)
				fmt.Printf("Managed: %t\n", v.Managed)
				fmt.Printf("Tracked Artifacts: %d\n", v.ArtifactsCount)
			}
			if v.ScriptSource != "" {
				fmt.Printf("Script Source: %s\n", v.ScriptSource)
			}
			return nil
		},
	}
}
