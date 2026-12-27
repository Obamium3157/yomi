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
	contract := loadContract(t)

	for _, path := range []string{"/health/live", "/health/ready"} {
		assertHealthOperations(t, contract, path)
	}

	server := newHealthyServer(t)
	for path := range contract.Paths.Map() {
		assertHealthyHead(t, server, path)
	}
}

func loadContract(t *testing.T) *openapi3.T {
	t.Helper()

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

	return contract
}

// assertHealthOperations checks that the contract declares GET and HEAD for path.
func assertHealthOperations(t *testing.T, contract *openapi3.T, path string) {
	t.Helper()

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

// newHealthyServer starts the API with a database check that always succeeds.
func newHealthyServer(t *testing.T) *httptest.Server {
	t.Helper()

	check := func(context.Context) error { return nil }
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	server := httptest.NewServer(httpapi.NewHandler(check, time.Second, logger))
	t.Cleanup(server.Close)

	return server
}

func assertHealthyHead(t *testing.T, server *httptest.Server, path string) {
	t.Helper()

	response, err := server.Client().Head(server.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil ||
		len(body) != 0 ||
		response.StatusCode != http.StatusOK ||
		response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("HEAD %s violated health contract", path)
	}
}
