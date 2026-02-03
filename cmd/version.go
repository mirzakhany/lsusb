package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "lsusb for Mac OS (Go)"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version",
	Long:  "Show version of the program.",
	RunE:  runVersion,
}

func runVersion(cmd *cobra.Command, args []string) error {
	fmt.Println(version)
	return nil
}
