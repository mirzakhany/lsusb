package cmd

import (
	"github.com/spf13/cobra"
)

var (
	parens    bool   // -p: manufacturer in parentheses
	busDev    string // -s [[bus]:][devnum]
	vendorPID string // -d [vendor]:[product]
)

var rootCmd = &cobra.Command{
	Use:   "lsusb [command]",
	Short: "List USB devices (macOS)",
	Long: `List USB devices. Uses system_profiler on macOS.
Supports filtering by bus/device (-s) or vendor:product (-d), tree view, and verbose output.`,
	RunE: runList,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// Cobra prints the error
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&parens, "parens", "p", false, "display manufacturer names in parentheses")
	rootCmd.Flags().StringVarP(&busDev, "device", "s", "", "[[bus]:][devnum] show only devices with specified bus and/or device numbers")
	rootCmd.Flags().StringVarP(&vendorPID, "vendor", "d", "", "[vendor]:[product] show only devices with specified vendor and product ID (hex)")
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(treeCmd)
	rootCmd.AddCommand(verboseCmd)
	rootCmd.AddCommand(versionCmd)
}
