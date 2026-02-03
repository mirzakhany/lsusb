package cmd

import (
	"fmt"
	"os"

	"github.com/mirzakhany/lsusb/internal/usb"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List USB devices (default)",
	Long: `List USB devices. When run as default (no subcommand), same as 'lsusb list'.
  -s  [[bus]:][devnum]  show only devices with specified bus and/or device numbers (decimal)
  -d  [vendor]:[product] show only devices with specified vendor and product ID (hex)`,
	RunE: runList,
}

func init() {
	listCmd.Flags().StringVarP(&busDev, "device", "s", "", "[[bus]:][devnum] filter by bus and/or device")
	listCmd.Flags().StringVarP(&vendorPID, "vendor", "d", "", "[vendor]:[product] filter by vendor:product ID")
}

func runList(c *cobra.Command, args []string) error {
	raw, err := usb.Verbose()
	if err != nil {
		return err
	}
	s, _ := c.Flags().GetString("device")
	d, _ := c.Flags().GetString("vendor")
	filter := &usb.ParseFilter{
		BusDev: s,
		VIDPID: d,
	}
	devices, err := usb.ListDevices(raw, filter, false)
	if err != nil {
		return err
	}
	for _, d := range devices {
		fmt.Println(d.ListLine(parens))
	}
	if len(devices) == 0 {
		os.Exit(1)
	}
	return nil
}
