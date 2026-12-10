package config

import (
	"net/url"
	"regexp"
	"strings"
)

var nameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

const addressForm = "an absolute http or https address such as https://host[:port][/path]"

// ValidateName checks a profile name: 1 to 64 ASCII letters, digits, dash or underscore.
func ValidateName(name string) error {
	if nameRe.MatchString(name) {
		return nil
	}
	return &Error{
		Kind:   KindUsage,
		Reason: ReasonInvalidName,
		Msg:    "invalid profile name " + quote(name) + ": use 1 to 64 characters from A-Za-z0-9, dash and underscore",
	}
}

// SameName reports whether two profile names are equal ignoring letter case.
func SameName(a, b string) bool { return strings.EqualFold(a, b) }

// NormalizeAddress validates and normalizes a gateway address. It lowercases scheme
// and host, drops the default port and trailing slash, keeps the path as typed, and
// reports whether the address is plain http.
func NormalizeAddress(raw string) (addr string, insecure bool, err error) {
	bad := func(why string) (string, bool, error) {
		return "", false, &Error{
			Kind:   KindUsage,
			Reason: ReasonInvalidAddress,
			Msg:    "invalid address " + quote(raw) + ": " + why + "; expected " + addressForm,
		}
	}
	s := strings.TrimSpace(raw)
	u, perr := url.Parse(s)
	if perr != nil {
		return bad("cannot be parsed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return bad("scheme must be http or https")
	}
	if u.User != nil {
		return bad("embedded credentials are not allowed")
	}
	if u.RawQuery != "" || u.ForceQuery || strings.Contains(s, "?") {
		return bad("a query is not allowed")
	}
	if u.Fragment != "" || strings.Contains(s, "#") {
		return bad("a fragment is not allowed")
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return bad("host is missing")
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	port := u.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	out := scheme + "://" + host
	if port != "" {
		out += ":" + port
	}
	out += strings.TrimRight(u.EscapedPath(), "/")
	return out, scheme == "http", nil
}

func quote(s string) string { return `"` + s + `"` }
