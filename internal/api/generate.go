// Package api wraps the generated XME API clients with the auth transport and error mapping.
// Generated code lives in gen/<service>/ and is never edited by hand; run `go generate ./...`.
package api

//go:generate go run ../../tools/specconv -in ../../api/tenant/swagger.yaml -out ../../api/tenant/openapi.yaml
//go:generate go tool oapi-codegen -config gen/tenant/oapi-codegen.yaml -o gen/tenant/client.gen.go ../../api/tenant/openapi.yaml
