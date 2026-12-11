package config

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// KeyState classifies the API key stored in a profile entry.
type KeyState string

// Key states.
const (
	KeyStored  KeyState = "stored"
	KeyInvalid KeyState = "invalid"
	KeyNone    KeyState = "none"
)

// A key's tail is shown only when the key is longer than tailMinRunes.
const (
	tailRunes    = 4
	tailMinRunes = 8
)

var errInvalidStoredKey = errors.New("an API key is one unbroken line of printable characters")

// StoredKey applies the stored-key rules: surrounding whitespace is trimmed, a blank key is
// none, any byte outside printable ASCII (0x21-0x7E) is invalid, anything else is stored.
func StoredKey(raw string) (string, KeyState) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return "", KeyNone
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x21 || key[i] > 0x7E {
			return "", KeyInvalid
		}
	}
	return key, KeyStored
}

// ValidateStoredKey reports why s cannot be stored as a key, or nil when it can.
func ValidateStoredKey(s string) error {
	if _, state := StoredKey(s); state != KeyStored {
		return errInvalidStoredKey
	}
	return nil
}

// Tail returns the last 4 characters of key when it is longer than 8 characters, else "".
func Tail(key string) string {
	if utf8.RuneCountInString(key) <= tailMinRunes {
		return ""
	}
	r := []rune(key)
	return string(r[len(r)-tailRunes:])
}
