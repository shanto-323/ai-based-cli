package cmd

import (
	"fmt"
	"new/config"
	"os"

	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cfgCmd := &cobra.Command{
		Use: "cfg",
		Run: func(cmd *cobra.Command, args []string) {
			value, err := cmd.Flags().GetString("key")
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
				return
			}

			if err := config.SetApiKey("primary.api-key", value); err != nil {
				fmt.Println(err)
				os.Exit(1)
				return
			}
		},
	}

	cfgCmd.Flags().StringP("key", "k", "", "override api key")
	return cfgCmd
}
