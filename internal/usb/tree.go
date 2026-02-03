package usb

import (
	"sort"
	"strings"
)

// TreeLine is a device line with its sort key (LocationID) for tree output.
type TreeLine struct {
	LocationID string
	Line      string
}

// BuildTree collects all devices (no filter), sorts by LocationID, and returns
// lines with tree indent. Indent is derived from LocationID: after 0xbb (bus),
// each digit in the remaining hex is a level (non-zero = "|__ ", zero = no branch).
func BuildTree(rawLog string) ([]string, error) {
	devices, err := ListDevices(rawLog, nil, false)
	if err != nil {
		return nil, err
	}
	var lines []TreeLine
	for _, d := range devices {
		loc := d.LocationID
		if len(loc) < 2 {
			continue
		}
		// Strip 0x prefix; first 2 chars = bus, rest = tree path
		hex := strings.TrimPrefix(loc, "0x")
		if len(hex) < 2 {
			continue
		}
		hex = hex[2:] // after bus (tree path)
		// Shell: leading zeros = spaces; first non-zero = "|__ "; all zeros = root " /:  "
		indent := ""
		for _, r := range hex {
			if r == '0' {
				indent += " "
			} else {
				indent += "|__ "
				break
			}
		}
		if !strings.Contains(indent, "|__ ") {
			indent = " /:  "
		}
		lines = append(lines, TreeLine{
			LocationID: loc,
			Line:       d.TreeLine(indent),
		})
	}
	sort.Slice(lines, func(i, j int) bool {
		return lines[i].LocationID < lines[j].LocationID
	})
	out := make([]string, len(lines))
	for i := range lines {
		out[i] = lines[i].Line
	}
	return out, nil
}
