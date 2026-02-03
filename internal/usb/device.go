package usb

import (
	"fmt"
	"strings"
)

// Device represents a parsed USB device (or root hub).
type Device struct {
	BusNum      string // 3-digit decimal
	DeviceNum   string // 3-digit decimal
	VID         string // hex without 0x
	PID         string // hex without 0x
	Manufacturer string
	Name        string
	Speed       string
	Serial      string
	LocationID  string // for tree sorting
}

// ListLine returns the default list line: "Bus 001 Device 002: ID 1234:5678 Manufacturer Name"
func (d *Device) ListLine(manufacturerInParens bool) string {
	m := strings.TrimSpace(d.Manufacturer)
	m = strings.Trim(m, "()")
	if manufacturerInParens && m != "" {
		m = "(" + m + ")"
	}
	line := fmt.Sprintf("Bus %s Device %s: ID %s:%s %s %s",
		d.BusNum, d.DeviceNum, d.VID, d.PID, m, d.Name)
	if d.Serial != "" {
		line += " Serial: " + d.Serial
	}
	return line
}

// TreeLine returns a tree line with indent derived from LocationID depth.
func (d *Device) TreeLine(indent string) string {
	return fmt.Sprintf("%sBus %s.Dev %s: %s, %s", indent, d.BusNum, d.DeviceNum, d.Name, d.Speed)
}
