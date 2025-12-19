package cmd

import (
	"fmt"
	"new/api/llm"
	"new/config"
	"os"
	"slices"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func isPunctuation(s string) bool {
	punctuation := []string{".", ",", "!", "?", ":", ";"}
	return slices.Contains(punctuation, s)
}

func newChatCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "llm",
		Short: "Interact with Large Language Models from the CLI",
		Run: func(cmd *cobra.Command, args []string) {
			val, err := cmd.Flags().GetString("chat")
			if err != nil {
				fmt.Println("Error:", err)
				os.Exit(1)
			}

			cfg, err := config.LoadConfig()
			if err != nil {
				fmt.Println("Error:", err)
				os.Exit(1)
			}

			if cfg.Primary.ApiKey == "" {
				fmt.Println("setup api key")
				os.Exit(1)
			}

			resp, err := llm.Response(*cfg, val)
			if err != nil {
				fmt.Println("Error:", err)
				os.Exit(1)
			}

			for _, msg := range resp {
				fmt.Print(color.GreenString(string(msg)))
				time.Sleep(60 * time.Millisecond)
				if isPunctuation(string(msg)) {
					time.Sleep(500 * time.Millisecond)
				}
			}
			os.Exit(0)
		},
	}

	cmd.Flags().StringP("chat", "c", "", "llm chat msg")
	return cmd
}
