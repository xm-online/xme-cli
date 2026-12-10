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
	addr, insecure, why := normalizeAddress(raw)
	if why != "" {
		return "", false, &Error{
			Kind:   KindUsage,
			Reason: ReasonInvalidAddress,
			Msg:    "invalid address " + quote(RedactAddress(raw)) + ": " + why + "; expected " + addressForm,
		}
	}
	return addr, insecure, nil
}

// normalizeAddress returns the normalized address, or a non-empty reason it is invalid.
func normalizeAddress(raw string) (addr string, insecure bool, why string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false, "address is empty"
	}
	u, perr := url.Parse(s)
	if perr != nil {
		return "", false, "cannot be parsed"
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", false, "scheme must be http or https"
	}
	if u.User != nil {
		return "", false, "embedded credentials are not allowed"
	}
	if u.RawQuery != "" || u.ForceQuery || strings.Contains(s, "?") {
		return "", false, "a query is not allowed"
	}
	if u.Fragment != "" || strings.Contains(s, "#") {
		return "", false, "a fragment is not allowed"
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return "", false, "host is missing"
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
	return out, scheme == "http", ""
}

// RedactAddress hides credentials embedded in an address (user:secret@) so it can be
// printed in messages. The rest of the address is kept as typed.
func RedactAddress(raw string) string {
	prefix, rest := "", raw
	if i := strings.Index(raw, "://"); i >= 0 {
		prefix, rest = raw[:i+3], raw[i+3:]
	}
	end := len(rest)
	if j := strings.IndexAny(rest, "/?#"); j >= 0 {
		end = j
	}
	at := strings.LastIndex(rest[:end], "@")
	if at < 0 {
		return raw
	}
	return prefix + "***@" + rest[at+1:]
}

func quote(s string) string { return `"` + s + `"` }
