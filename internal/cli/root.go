package cli

import (
	"fmt"
	"strings"

	"github.com/tianchangNorth/curlmgr/internal/core"

	"github.com/spf13/cobra"
)

func Execute() int {
	svc, err := core.NewService()
	if err != nil {
		PrintErrWithHint(err, "检查 HOME 目录权限后重试")
		return ExitBusiness
	}

	root := &cobra.Command{
		Use:           "cm",
		Short:         "curlmgr command line tool",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(newInstallCmd(svc))
	root.AddCommand(newListCmd(svc))
	root.AddCommand(newInfoCmd(svc))
	root.AddCommand(newUpdateCmd(svc))
	root.AddCommand(newUninstallCmd(svc))

	if err := root.Execute(); err != nil {
		msg := strings.ToLower(err.Error())
		if strings.Contains(msg, "accepts") || strings.Contains(msg, "requires") || strings.Contains(msg, "unknown flag") {
			PrintErrWithHint(err, "使用 cm <command> --help 查看正确参数")
			return ExitUsage
		}
		PrintErrWithHint(err, "根据报错修正输入后重试")
		return ExitBusiness
	}
	return ExitOK
}

func printTableHeader(headers ...string) {
	fmt.Println(strings.Join(headers, "\t"))
}
