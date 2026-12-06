// Package apidoc встраивает описание API (OpenAPI 3).
package apidoc

import _ "embed"

// OpenAPI — содержимое openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
