package api_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"yomi/internal/httpapi"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestContractHealthOperations(t *testing.T) {
	loader := openapi3.NewLoader()
	loader.Context = t.Context()
	contract, err := loader.LoadFromFile("openapi.yml")
	if err != nil {
		t.Fatalf("load OpenAPI contract: %v", err)
	}
	if err := contract.Validate(t.Context()); err != nil {
		t.Fatalf("validate OpenAPI contract: %v", err)
	}
	if contract.OpenAPI != "3.0.3" || contract.Paths.Len() != 2 {
		t.Fatal("expected infrastructure-only OpenAPI contract")
	}
	for _, path := range []string{"/health/live", "/health/ready"} {
		item := contract.Paths.Value(path)
		if item == nil {
			t.Fatalf("missing health path %s", path)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			operation := item.GetOperation(method)
			if operation == nil || operation.Responses.Value("200") == nil {
				t.Fatalf("missing healthy response for %s %s", method, path)
			}
			if path == "/health/ready" && operation.Responses.Value("503") == nil {
				t.Fatalf("missing unavailable response for %s %s", method, path)
			}
		}
	}
	server := httptest.NewServer(httpapi.NewHandler(func(context.Context) error { return nil }, time.Second, slog.New(slog.NewTextHandler(io.Discard, nil))))
	defer server.Close()
	for path := range contract.Paths.Map() {
		response, err := server.Client().Head(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || len(body) != 0 || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("HEAD %s violated health contract", path)
		}
	}
}
