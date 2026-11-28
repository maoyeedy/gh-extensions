package wheel

import (
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// systemLines reads Control Panel > Mouse > "lines to scroll" from
// HKCU\Control Panel\Desktop\WheelScrollLines ("-1" means one screen).
func systemLines() int {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer func() { _ = k.Close() }()
	s, _, err := k.GetStringValue("WheelScrollLines")
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}
