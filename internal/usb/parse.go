package usb

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// block separators: shell inserts # before each line ending with ":"
const blockSep = "#"

var (
	reNameLine       = regexp.MustCompile(`(?m)^([^:\n]+):\s*$`)
	reProductID      = regexp.MustCompile(`Product ID:\s*0x([0-9a-fA-F]+)`)
	reUSBProductID   = regexp.MustCompile(`USB Product ID:\s*0x([0-9a-fA-F]+)`)
	reVendorID       = regexp.MustCompile(`Vendor ID:\s*0x([0-9a-fA-F]+)\s*(?:\(([^)]*)\))?`)
	reUSBVendorID    = regexp.MustCompile(`USB Vendor ID:\s*0x([0-9a-fA-F]+)`)
	reSpeed          = regexp.MustCompile(`Speed:\s*(.+)`)
	reLinkSpeed      = regexp.MustCompile(`Link Speed:\s*(.+)`)
	reManufacturer   = regexp.MustCompile(`Manufacturer:\s*(.+)`)
	reLocationID     = regexp.MustCompile(`Location ID:\s*0x([0-9a-fA-F]+)(?:\s*/\s*(\d+))?`)
	reBusNumber      = regexp.MustCompile(`Bus Number:\s*0x([0-9a-fA-F]+)`)
	reControllerDrv  = regexp.MustCompile(`(?:Controller)?\s*Driver:\s*(\w+)`)
	reSerialNumber   = regexp.MustCompile(`Serial Number:\s*(.+)`)
)

// ParseFilter is used to filter devices by bus:dev or vid:pid.
type ParseFilter struct {
	BusDev string // e.g. "001" or "001:002"
	VIDPID string // e.g. "0a5c:4500"
}

// ParseDevice parses a single device block (raw text) into a Device.
// Returns nil if the block should be skipped (no match or parse failure).
func ParseDevice(block string, filter *ParseFilter) *Device {
	block = strings.TrimSpace(block)
	if block == "" {
		return nil
	}

	d := &Device{}

	// Name: last line that ends with ":" in the block (device title)
	lines := strings.Split(block, "\n")
	var nameLine string
	for _, line := range lines {
		if strings.HasSuffix(strings.TrimSpace(line), ":") {
			nameLine = strings.TrimSpace(line)
		}
	}
	if nameLine != "" {
		d.Name = strings.TrimSuffix(nameLine, ":")
		d.Name = strings.TrimSpace(d.Name)
	}

	// PID
	if m := reUSBProductID.FindStringSubmatch(block); len(m) > 1 {
		d.PID = strings.ToLower(strings.TrimSpace(m[1]))
	} else if m := reProductID.FindStringSubmatch(block); len(m) > 1 {
		d.PID = strings.ToLower(strings.TrimSpace(m[1]))
	}

	// VID and manufacturer from Vendor ID line
	if m := reVendorID.FindStringSubmatch(block); len(m) >= 2 {
		d.VID = strings.ToLower(strings.TrimSpace(m[1]))
		if len(m) > 2 && strings.TrimSpace(m[2]) != "" {
			d.Manufacturer = strings.TrimSpace(m[2])
		}
	}
	if d.VID == "" {
		if m := reUSBVendorID.FindStringSubmatch(block); len(m) > 1 {
			d.VID = strings.ToLower(strings.TrimSpace(m[1]))
		}
	}
	if d.Manufacturer == "" {
		if m := reManufacturer.FindStringSubmatch(block); len(m) > 1 {
			d.Manufacturer = strings.TrimSpace(m[1])
		}
	}

	// Speed
	if m := reLinkSpeed.FindStringSubmatch(block); len(m) > 1 {
		d.Speed = strings.TrimSpace(m[1])
	} else if m := reSpeed.FindStringSubmatch(block); len(m) > 1 {
		d.Speed = strings.TrimSpace(m[1])
		// normalize "Up to 12 Mb/sec" -> "12 Mb/sec" style
		d.Speed = strings.TrimPrefix(d.Speed, "Up to ")
	}

	// Serial
	if m := reSerialNumber.FindStringSubmatch(block); len(m) > 1 {
		d.Serial = strings.TrimSpace(m[1])
	}

	// Location ID -> bus, device, locationID
	if m := reLocationID.FindStringSubmatch(block); len(m) >= 2 {
		locHex := strings.TrimSpace(m[1])
		d.LocationID = "0x" + locHex
		if len(locHex) >= 2 {
			busHex := locHex[:2]
			if n, err := strconv.ParseInt(busHex, 16, 64); err == nil {
				d.BusNum = fmt.Sprintf("%03d", n)
			}
		}
		if len(m) > 2 && m[2] != "" {
			if n, err := strconv.Atoi(strings.TrimSpace(m[2])); err == nil {
				d.DeviceNum = fmt.Sprintf("%03d", n)
			}
		}
	}

	// Root hub: no Product ID in block but has "Bus Number" and name
	if d.PID == "" && d.Name != "" {
		if m := reBusNumber.FindStringSubmatch(block); len(m) > 1 {
			busHex := strings.TrimSpace(m[1])
			if n, err := strconv.ParseInt(busHex, 16, 64); err == nil {
				d.BusNum = fmt.Sprintf("%03d", n)
			}
			d.LocationID = "0x" + busHex + "000000"
			d.DeviceNum = "001"
			d.VID = "05ac"
			d.Manufacturer = "(Apple Inc.)"
			if m := reControllerDrv.FindStringSubmatch(block); len(m) > 1 {
				driver := strings.TrimSpace(m[1])
				switch driver {
				case "OHCI":
					d.PID = "8005"
					d.Name = "OHCI Root Hub Simulation"
					d.Speed = "12M"
				case "EHCI":
					d.PID = "8006"
					d.Name = "EHCI Root Hub Simulation"
					d.Speed = "480M"
				case "XHCI":
					d.PID = "8007"
					d.Name = "XHCI Root Hub USB 2.0 Simulation"
					d.Speed = "5000M"
				default:
					// take last 4 hex chars if present
					if len(driver) >= 4 {
						d.PID = strings.ToLower(driver[len(driver)-4:])
					}
				}
			}
		}
	}

	// Tahoe format: Location ID without "/ N" - device number may be missing; use 001 for root/hub
	if d.DeviceNum == "" && d.LocationID != "" {
		d.DeviceNum = "001"
	}

	// Manufacturer: store trimmed (parens applied at display time via ListLine)
	d.Manufacturer = strings.Trim(strings.TrimSpace(d.Manufacturer), "()")

	// Apply filters (skip if filter set and no match)
	if filter != nil {
		if filter.VIDPID != "" {
			vidPid := strings.ToLower(filter.VIDPID)
			parts := strings.SplitN(vidPid, ":", 2)
			if len(parts) != 2 {
				return nil // invalid -d
			}
			argVID := strings.TrimPrefix(parts[0], "0x")
			argPID := strings.TrimPrefix(parts[1], "0x")
			if argVID != "" && d.VID != argVID {
				return nil
			}
			if argPID != "" && d.PID != argPID {
				return nil
			}
		}
		if filter.BusDev != "" {
			busDev := strings.TrimSpace(filter.BusDev)
			if strings.Contains(busDev, ":") {
				parts := strings.SplitN(busDev, ":", 2)
				if len(parts[0]) > 0 {
					b := strings.TrimSpace(parts[0])
					if n, err := strconv.Atoi(b); err == nil {
						b = fmt.Sprintf("%03d", n)
					}
					if d.BusNum != b {
						return nil
					}
				}
				if len(parts[1]) > 0 {
					dev := strings.TrimSpace(parts[1])
					if n, err := strconv.Atoi(dev); err == nil {
						dev = fmt.Sprintf("%03d", n)
					}
					if d.DeviceNum != dev {
						return nil
					}
				}
			} else {
				dev := busDev
				if n, err := strconv.Atoi(dev); err == nil {
					dev = fmt.Sprintf("%03d", n)
				}
				if d.DeviceNum != dev {
					return nil
				}
			}
		}
	}

	return d
}

// ListDevices runs system_profiler, parses all devices and buses, and returns
// devices that pass the filter. For tree mode, filter is ignored and all devices returned.
func ListDevices(rawLog string, filter *ParseFilter, manufacturerInParens bool) ([]*Device, error) {
	blocks := getDeviceBlocks(rawLog)
	busBlocks := getBusBlocks(rawLog)
	var out []*Device
	seen := make(map[string]bool)
	add := func(d *Device) {
		if d == nil {
			return
		}
		key := d.BusNum + ":" + d.DeviceNum
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, d)
	}
	for _, block := range blocks {
		d := ParseDevice(block, filter)
		add(d)
	}
	for _, block := range busBlocks {
		d := ParseDevice(block, filter)
		add(d)
	}
	return out, nil
}

// getDeviceBlocks splits raw system_profiler output into blocks that contain
// device info (each block is text for one device). We insert # before lines ending with ":" then split.
func getDeviceBlocks(raw string) []string {
	return splitByHeaderLine(raw)
}

func getBusBlocks(raw string) []string {
	// Blocks that contain "Bus:" - root hubs
	all := splitByHeaderLine(raw)
	var buses []string
	for _, b := range all {
		if strings.Contains(b, "Bus:") {
			buses = append(buses, b)
		}
	}
	return buses
}

// splitByHeaderLine splits raw log into blocks. Each block starts at a line ending with ":"
// and runs until the next such line (same as shell: insert # before /:$/ then split by #).
func splitByHeaderLine(raw string) []string {
	var blocks []string
	var current strings.Builder
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && strings.HasSuffix(trimmed, ":") {
			if current.Len() > 0 {
				blocks = append(blocks, strings.TrimSpace(current.String()))
			}
			current.Reset()
		}
		current.WriteString(line)
		if i < len(lines)-1 {
			current.WriteString("\n")
		}
	}
	if current.Len() > 0 {
		blocks = append(blocks, strings.TrimSpace(current.String()))
	}
	return blocks
}
