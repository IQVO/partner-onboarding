package http_test

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v3"
)

// routesNotInTheContract are the probes, which the contract does not describe.
var routesNotInTheContract = []string{"GET /healthz", "GET /readyz"}

func openAPIOperations(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile("../../../../apis/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var out []string
	for path, methods := range doc.Paths {
		for method := range methods {
			out = append(out, strings.ToUpper(method)+" "+path)
		}
	}
	slices.Sort(out)
	return out
}

// The router and apis/openapi.yaml name the same operations, no more, no less.
func TestRoutesMatchTheOpenAPIContract(t *testing.T) {
	routes, ok := newAPI().handler.(chi.Routes)
	if !ok {
		t.Fatalf("the handler is %T", newAPI().handler)
	}
	var got []string
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if op := method + " " + route; !slices.Contains(routesNotInTheContract, op) {
			got = append(got, op)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if want := openAPIOperations(t); !slices.Equal(got, want) {
		t.Errorf("routes   %v\ncontract %v", got, want)
	}
}
