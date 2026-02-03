package cmd

import (
	"fmt"

	"github.com/mirzakhany/lsusb/internal/usb"
	"github.com/spf13/cobra"
)

var treeCmd = &cobra.Command{
	Use:   "tree",
	Short: "Dump USB device hierarchy as a tree",
	Long:  "Dump the physical USB device hierarchy as a tree.",
	RunE:  runTree,
}

func runTree(cmd *cobra.Command, args []string) error {
	raw, err := usb.Verbose()
	if err != nil {
		return err
	}
	lines, err := usb.BuildTree(raw)
	if err != nil {
		return err
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	return nil
}
