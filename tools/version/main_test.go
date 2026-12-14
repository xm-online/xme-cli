package main

import "testing"

func TestFormat(t *testing.T) {
	cases := []struct {
		name     string
		describe string // git describe --long --dirty output; "" means no tag
		hash     string
		dirty    bool // used only when describe is ""
		want     string
	}{
		{"on tag", "v1.0.0-0-gabc1234", "abc1234", false, "1.0.0"},
		{"on tag dirty", "v1.0.0-0-gabc1234-dirty", "abc1234", false, "1.0.0+dirty"},
		{"after tag", "v1.0.0-3-gabc1234", "abc1234", false, "1.0.1-dev.3+abc1234"},
		{"after tag dirty", "v1.0.0-3-gabc1234-dirty", "abc1234", false, "1.0.1-dev.3+abc1234.dirty"},
		{"on pre-release tag", "v1.1.0-rc.1-0-gabc1234", "abc1234", false, "1.1.0-rc.1"},
		{"after pre-release tag", "v1.1.0-rc.1-3-gabc1234", "abc1234", false, "1.1.0-rc.1.dev.3+abc1234"},
		{"hyphenated pre-release", "v2.0.0-beta-x.2-5-gdef5678", "def5678", false, "2.0.0-beta-x.2.dev.5+def5678"},
		{"no tag", "", "abc1234", false, "0.0.0-dev+abc1234"},
		{"no tag dirty", "", "abc1234", true, "0.0.0-dev+abc1234.dirty"},
		{"patch rollover", "v1.2.9-1-gabc1234", "abc1234", false, "1.2.10-dev.1+abc1234"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := format(tc.describe, tc.hash, tc.dirty)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("format(%q) = %q, want %q", tc.describe, got, tc.want)
			}
		})
	}
}

func TestFormatInvalid(t *testing.T) {
	for _, d := range []string{"v1.2-0-gabc1234", "vfoo-0-gabc1234", "v1.2.3.4-0-gabc1234", "v01.2.3-0-gabc1234", "garbage"} {
		t.Run(d, func(t *testing.T) {
			if got, err := format(d, "abc1234", false); err == nil {
				t.Errorf("format(%q) = %q, want error", d, got)
			}
		})
	}
}
