package cli

import (
	"fmt"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newUninstallCmd(svc core.Service) *cobra.Command {
	var purge bool
	cmd := &cobra.Command{
		Use:   "uninstall <name>",
		Short: "Uninstall a package",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := svc.Uninstall(args[0], purge); err != nil {
				return err
			}
			fmt.Printf("Uninstalled %s\n", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&purge, "purge", false, "remove package cache and manifest")
	return cmd
}
