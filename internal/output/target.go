package output

import (
	"fmt"
	"io"
	"strings"
)

// Target writes the diagnostic line naming the environment a command ran against, plus the
// unencrypted-address warning, to w. name is empty for an ad-hoc environment. It prints nothing
// in JSON mode, where data output stays unchanged.
func Target(w io.Writer, f Format, name, address, sourceLabel string) {
	if f == FormatJSON {
		return
	}
	if name == "" {
		name = "ad-hoc"
	}
	_, _ = fmt.Fprintf(w, "Target: %s (%s) via %s\n", name, address, sourceLabel)
	if warn, ok := InsecureAddressWarning(address); ok {
		Warnings(w, f, []Warning{warn})
	}
}

// InsecureAddressWarning returns the unencrypted-address warning when address uses http://.
func InsecureAddressWarning(address string) (Warning, bool) {
	if !strings.HasPrefix(strings.ToLower(address), "http://") {
		return Warning{}, false
	}
	return Warning{
		Code:    WarnInsecureAddress,
		Message: address + " is not encrypted; credentials sent to it travel in plain text",
	}, true
}
