package cli

import (
	"fmt"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newUpdateCmd(svc core.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "update <name>",
		Short: "Update a package",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, updated, err := svc.Update(args[0])
			if err != nil {
				return err
			}
			if !updated {
				fmt.Println("Already up to date")
				return nil
			}
			fmt.Printf("Updated %s@%s\n", res.Name, res.Version)
			fmt.Printf("Binary: %s\n", res.Binary)
			return nil
		},
	}
}
