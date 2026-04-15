package cli

import (
	"fmt"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newListCmd(svc core.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List installed packages",
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := svc.List()
			if err != nil {
				return err
			}
			printTableHeader("NAME", "VERSION", "SOURCE", "STATUS")
			for _, it := range items {
				fmt.Printf("%s\t%s\t%s\t%s\n", it.Name, it.Version, it.Source, it.Status)
			}
			return nil
		},
	}
}
