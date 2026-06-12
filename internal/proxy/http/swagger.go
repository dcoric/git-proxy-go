// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 GitProxy Contributors

package proxyhttp

import (
	"bytes"
	_ "embed"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// openAPISpec is the hand-maintained OpenAPI document for the management API,
// served at /api/openapi.yaml and rendered by the Swagger UI at /swagger.
//
//go:embed openapi.yaml
var openAPISpec []byte

var swaggerStartup = time.Now()

// mountSwagger registers the OpenAPI spec endpoint and the Swagger UI page (both
// public, read-only docs). It mirrors the unicorn-history-server approach: a
// small static page loads swagger-ui-dist and points it at the served spec.
func mountSwagger(r chi.Router) {
	r.Get("/api/openapi.yaml", serveOpenAPISpec)
	r.Get("/swagger", serveSwaggerUI)
	r.Get("/swagger/", serveSwaggerUI)
}

func serveOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	http.ServeContent(w, r, "openapi.yaml", swaggerStartup, bytes.NewReader(openAPISpec))
}

func serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "swagger.html", swaggerStartup, bytes.NewReader([]byte(swaggerUIHTML)))
}

// swaggerUIHTML renders the spec with swagger-ui-dist loaded from the CDN
// (pinned), pointing at the served OpenAPI document.
const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>git-proxy API</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css" />
  </head>
  <body style="margin: 0">
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js" crossorigin></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-standalone-preset.js" crossorigin></script>
    <script>
      window.onload = () => {
        window.ui = SwaggerUIBundle({
          url: '/api/openapi.yaml',
          dom_id: '#swagger-ui',
          presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
          layout: 'StandaloneLayout',
        });
      };
    </script>
  </body>
</html>
`
