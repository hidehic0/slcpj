package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "slcpj",
	Short: "Serverless Competitive Programming Judge",
	Long:  "Serverless Competitive Programming Judge",
}

func Execute() error {
	return rootCmd.Execute()
}
