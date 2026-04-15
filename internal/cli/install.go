package cli

import (
	"fmt"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func newInstallCmd(svc core.Service) *cobra.Command {
	var checksum string
	var runScript bool
	var yes bool
	var allowDomains []string
	var scriptShell string
	cmd := &cobra.Command{
		Use:   "install <name|owner/repo|url>",
		Short: "Install a package",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			res, err := svc.Install(core.InstallRequest{
				Target:       args[0],
				Checksum:     checksum,
				RunScript:    runScript,
				Yes:          yes,
				AllowDomains: allowDomains,
				ScriptShell:  scriptShell,
			})
			if err != nil {
				return err
			}
			if !res.Installed {
				fmt.Printf("Already installed %s@%s\n", res.Name, res.Version)
				fmt.Printf("Binary: %s\n", res.Binary)
				fmt.Printf("Source: %s\n", res.Source)
				return nil
			}
			fmt.Printf("Installed %s@%s\n", res.Name, res.Version)
			fmt.Printf("Binary: %s\n", res.Binary)
			fmt.Printf("Source: %s\n", res.Source)
			return nil
		},
	}
	cmd.Flags().StringVar(&checksum, "checksum", "", "expected sha256 checksum")
	cmd.Flags().BoolVar(&runScript, "run-script", false, "execute downloaded script in managed mode (requires checksum and allow-domain)")
	cmd.Flags().BoolVar(&yes, "yes", false, "skip confirmation prompt")
	cmd.Flags().StringSliceVar(&allowDomains, "allow-domain", nil, "allow listed domain(s) for script URL")
	cmd.Flags().StringVar(&scriptShell, "script-shell", "bash", "shell to run script with")
	return cmd
}
