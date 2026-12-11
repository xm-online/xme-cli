package config

import "testing"

func TestIdentityKey(t *testing.T) {
	const a, b = "https://a.example.com", "https://b.example.com"
	tests := []struct {
		name string
		x, y Identity
		same bool
	}{
		{"case-insensitive name", Identity{IdentitySaved, "Dev", a}, Identity{IdentitySaved, "dev", a}, true},
		{"different address", Identity{IdentitySaved, "dev", a}, Identity{IdentitySaved, "dev", b}, false},
		{"kind differs same address", Identity{IdentityAdHoc, "", a}, Identity{IdentitySaved, "dev", a}, false},
		{"ad-hoc vs saved with empty name", Identity{IdentityAdHoc, "", a}, Identity{IdentitySaved, "", a}, false},
		{"address is exact", Identity{IdentitySaved, "dev", a}, Identity{IdentitySaved, "dev", a + "/"}, false},
		{"different names", Identity{IdentitySaved, "dev", a}, Identity{IdentitySaved, "prod", a}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.x.Key() == tt.y.Key(); got != tt.same {
				t.Errorf("Key equality = %v, want %v (%q vs %q)", got, tt.same, tt.x.Key(), tt.y.Key())
			}
		})
	}
}
