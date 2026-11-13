// Package market chứa contract của market service. Sinh code: go generate ./...
package market

//go:generate oapi-codegen -config oapigen/client/cfg.yaml -o oapigen/client/client.gen.go openapi.yaml
//go:generate oapi-codegen -config oapigen/server/cfg.yaml -o oapigen/server/server.gen.go openapi.yaml
