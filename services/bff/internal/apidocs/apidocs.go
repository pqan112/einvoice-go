// Package apidocs embeds the OpenAPI spec of this service.
package apidocs

import _ "embed"

// Spec is the hand-written openapi.yaml, compiled into the binary.
//
//go:embed openapi.yaml
var Spec []byte
