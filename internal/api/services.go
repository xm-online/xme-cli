package api

// Services maps each XME service the CLI calls (folder name under api/) to its path prefix on
// the environment address. tools/endpoints lists the endpoints of exactly these services in
// api/ENDPOINTS.md.
var Services = map[string]string{
	"uaa":    "/uaa",
	"config": "/config",
}
