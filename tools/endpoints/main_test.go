package main

import (
	"fmt"
	"strings"
	"testing"
)

func specReader(specs map[string]string) func(string) ([]byte, error) {
	return func(service string) ([]byte, error) {
		s, ok := specs[service]
		if !ok {
			return nil, fmt.Errorf("no spec for %s", service)
		}
		return []byte(s), nil
	}
}

func TestRender(t *testing.T) {
	specs := map[string]string{
		"uaa": `
openapi: 3.0.3
paths:
  /api/profile-info:
    get:
      operationId: getActiveProfiles
      x-xme-commands: [info]
`,
		"config": `
openapi: 3.0.3
paths:
  /api/tenants:
    post:
      operationId: addTenant
      x-xme-commands: [tenant create]
    get:
      operationId: listTenants
      x-xme-commands: [tenant list, info]
  /api/profile-info:
    get:
      operationId: getActiveProfiles
      x-xme-commands: [info]
`,
	}
	got, err := render(map[string]string{"uaa": "/uaa", "config": "/config"}, specReader(specs))
	if err != nil {
		t.Fatal(err)
	}
	want := "| Service | Method | Path | Operation | Commands |\n" +
		"|---|---|---|---|---|\n" +
		"| config | GET | /config/api/profile-info | getActiveProfiles | info |\n" +
		"| config | GET | /config/api/tenants | listTenants | tenant list, info |\n" +
		"| config | POST | /config/api/tenants | addTenant | tenant create |\n" +
		"| uaa | GET | /uaa/api/profile-info | getActiveProfiles | info |\n"
	if !strings.Contains(got, want) {
		t.Errorf("render output:\n%s\nwant table:\n%s", got, want)
	}
}

func TestRenderMissingCommands(t *testing.T) {
	for name, cmds := range map[string]string{"missing": "", "empty": "      x-xme-commands: []\n"} {
		t.Run(name, func(t *testing.T) {
			spec := "openapi: 3.0.3\npaths:\n  /api/x:\n    get:\n      operationId: getX\n" + cmds
			_, err := render(map[string]string{"uaa": "/uaa"}, specReader(map[string]string{"uaa": spec}))
			if err == nil || !strings.Contains(err.Error(), "uaa GET /api/x") || !strings.Contains(err.Error(), "x-xme-commands") {
				t.Fatalf("err = %v, want naming uaa GET /api/x and x-xme-commands", err)
			}
		})
	}
}
