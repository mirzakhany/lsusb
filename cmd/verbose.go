package cmd

import (
	"fmt"

	"github.com/mirzakhany/lsusb/internal/usb"
	"github.com/spf13/cobra"
)

var verboseCmd = &cobra.Command{
	Use:   "verbose",
	Short: "Show raw system_profiler USB output",
	Long:  "Show the full output of system_profiler SPUSBDataType (or SPUSBHostDataType on newer macOS).",
	RunE:  runVerbose,
}

func runVerbose(cmd *cobra.Command, args []string) error {
	raw, err := usb.Verbose()
	if err != nil {
		return err
	}
	fmt.Print(raw)
	return nil
}
