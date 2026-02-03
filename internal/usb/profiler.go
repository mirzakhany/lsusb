package usb

import (
	"bytes"
	"fmt"
	"os/exec"
)

// Verbose runs system_profiler with the USB data type and returns raw output.
func Verbose() (string, error) {
	dt := DataType()
	cmd := exec.Command("system_profiler", dt)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("system_profiler %s: %w", dt, err)
	}
	return out.String(), nil
}
