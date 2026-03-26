package cli

import (
	"fmt"

	"curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newInstallCmd(svc core.Service) *cobra.Command {
	var checksum string
	cmd := &cobra.Command{
		Use:   "install <name|owner/repo|url>",
		Short: "Install a package",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := svc.Install(core.InstallRequest{Target: args[0], Checksum: checksum})
			if err != nil {
				return err
			}
			fmt.Printf("Installed %s@%s\n", res.Name, res.Version)
			fmt.Printf("Binary: %s\n", res.Binary)
			fmt.Printf("Source: %s\n", res.Source)
			return nil
		},
	}
	cmd.Flags().StringVar(&checksum, "checksum", "", "expected sha256 checksum")
	return cmd
}
