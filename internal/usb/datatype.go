package usb

import (
	"os/exec"
	"strconv"
	"strings"
)

// DataType returns the system_profiler data type for USB on this macOS version.
// Pre-Tahoe (macOS < 16): SPUSBDataType
// Tahoe and later: SPUSBHostDataType
func DataType() string {
	out, err := exec.Command("sw_vers", "-productVersion").Output()
	if err != nil {
		return "SPUSBDataType"
	}
	ver := strings.TrimSpace(string(out))
	parts := strings.SplitN(ver, ".", 2)
	if len(parts) == 0 {
		return "SPUSBDataType"
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 16 {
		return "SPUSBDataType"
	}
	return "SPUSBHostDataType"
}
