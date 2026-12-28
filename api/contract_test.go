package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	for _, path := range []string{"/health/live", "/health/ready"} {
		assertHealthyHead(t, server, path)
	}
}

func TestContractHealthResponses(t *testing.T) {
	contract := loadContract(t)
	for _, path := range []string{"/health/live", "/health/ready"} {
		assertHealthOperations(t, contract, path)
	}

	for _, unavailable := range []bool{false, true} {
		t.Run("unavailable="+strconv.FormatBool(unavailable), func(t *testing.T) {
			server := newHealthServer(t, unavailable)
			for _, path := range []string{"/health/live", "/health/ready"} {
				status := http.StatusOK
				if unavailable && path == "/health/ready" {
					status = http.StatusServiceUnavailable
				}
				assertContractResponse(t, contract, server, http.MethodGet, path, status)
				assertContractResponse(t, contract, server, http.MethodPost, path, http.StatusMethodNotAllowed)
				if status == http.StatusServiceUnavailable {
					assertHead(t, server, path, status)
				}
			}
		})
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
	if contract.OpenAPI != "3.0.3" || contract.Paths.Len() != 8 {
		t.Fatal("expected health and single-account OpenAPI contract")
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

	assertResponseSchema(t, item.Get, "200", "Health")
	assertResponseSchema(t, item.Get, "405", "APIError")
	if path == "/health/ready" {
		assertResponseSchema(t, item.Get, "503", "APIError")
	}
}

func newHealthyServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newHealthServer(t, false)
}

func newHealthServer(t *testing.T, unavailable bool) *httptest.Server {
	t.Helper()

	check := func(context.Context) error {
		if unavailable {
			return errors.New("database unavailable")
		}
		return nil
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	server := httptest.NewServer(httpapi.NewHandler(check, time.Second, logger))
	t.Cleanup(server.Close)

	return server
}

func assertHealthyHead(t *testing.T, server *httptest.Server, path string) {
	t.Helper()
	assertHead(t, server, path, http.StatusOK)
}

func assertHead(t *testing.T, server *httptest.Server, path string, status int) {
	t.Helper()

	response, err := server.Client().Head(server.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil ||
		len(body) != 0 ||
		response.StatusCode != status ||
		response.Header.Get("Content-Type") != "application/json" ||
		response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("HEAD %s violated health contract", path)
	}
}

func assertResponseSchema(t *testing.T, operation *openapi3.Operation, status, name string) *openapi3.Schema {
	t.Helper()

	response := operation.Responses.Value(status)
	if response == nil || response.Value == nil {
		t.Fatalf("missing response %s", status)
	}
	media := response.Value.Content.Get("application/json")
	if media == nil || media.Schema == nil || media.Schema.Ref != "#/components/schemas/"+name {
		t.Fatalf("response %s must use the %s JSON schema", status, name)
	}
	if media.Schema.Value == nil {
		t.Fatalf("response %s has an unresolved JSON schema", status)
	}
	return media.Schema.Value
}

func assertContractResponse(t *testing.T, contract *openapi3.T, server *httptest.Server, method, path string, status int) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), method, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != status || response.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s: status=%d, content type=%q", method, path, response.StatusCode, response.Header.Get("Content-Type"))
	}
	if status == http.StatusMethodNotAllowed && response.Header.Get("Allow") != "GET, HEAD" {
		t.Fatal("method error omitted allowed methods")
	}

	var body any
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&body); err != nil {
		t.Fatalf("decode %s %s: %v", method, path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		t.Fatalf("%s %s has trailing response data", method, path)
	}
	name := "APIError"
	if status == http.StatusOK {
		name = "Health"
	}
	// 405 is declared on GET because the rejected method has no operation.
	schema := assertResponseSchema(t, contract.Paths.Value(path).Get, strconv.Itoa(status), name)
	if err := schema.VisitJSON(body); err != nil {
		t.Fatalf("%s %s response violates OpenAPI: %v", method, path, err)
	}
}
