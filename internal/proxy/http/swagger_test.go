// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 GitProxy Contributors

package proxyhttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestOpenAPISpecIsValid parses the embedded spec and checks its structure, so a
// malformed edit to openapi.yaml fails the build's tests rather than only
// breaking Swagger UI at runtime.
func TestOpenAPISpecIsValid(t *testing.T) {
	var doc map[string]any
	if err := yaml.Unmarshal(openAPISpec, &doc); err != nil {
		t.Fatalf("openapi.yaml does not parse: %v", err)
	}
	if v, _ := doc["openapi"].(string); !strings.HasPrefix(v, "3.") {
		t.Errorf("openapi version = %q, want 3.x", v)
	}
	paths, _ := doc["paths"].(map[string]any)
	if len(paths) == 0 {
		t.Fatal("spec has no paths")
	}
	for _, want := range []string{"/api/v1/push", "/api/v1/push/{id}/authorise", "/api/auth/login", "/api/v1/repo"} {
		if _, ok := paths[want]; !ok {
			t.Errorf("spec is missing path %q", want)
		}
	}
	comps, _ := doc["components"].(map[string]any)
	schemas, _ := comps["schemas"].(map[string]any)
	for _, want := range []string{"Push", "Repo", "User", "Step"} {
		if _, ok := schemas[want]; !ok {
			t.Errorf("spec is missing schema %q", want)
		}
	}
}

func TestSwaggerRoutes(t *testing.T) {
	router := NewRouter(Options{}) // no auth deps: only healthcheck + swagger mount

	t.Run("spec endpoint", func(t *testing.T) {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/openapi.yaml", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "yaml") {
			t.Errorf("Content-Type = %q, want yaml", ct)
		}
		if !strings.Contains(rec.Body.String(), "openapi: 3") {
			t.Error("spec body does not look like an OpenAPI document")
		}
	})

	t.Run("swagger ui", func(t *testing.T) {
		for _, path := range []string{"/swagger", "/swagger/"} {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s status = %d, want 200", path, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "swagger-ui") || !strings.Contains(body, "/api/openapi.yaml") {
				t.Errorf("%s did not render the Swagger UI pointing at the spec", path)
			}
		}
	})
}
