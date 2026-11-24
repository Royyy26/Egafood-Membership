// Package api menyematkan kontrak API dan katalog izin (dokumen 19).
package api

import _ "embed"

//go:embed permissions.yaml
var PermissionsYAML []byte

//go:embed openapi.yaml
var OpenAPIYAML []byte
