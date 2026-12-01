package api

import (
	"context"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// TestContractIsValid lints the contract, so an invalid spec fails CI.
func TestContractIsValid(t *testing.T) {
	doc := loadContract(t)
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("api/openapi.yaml is not a valid OpenAPI document: %v", err)
	}
}

// TestEveryOperationStatesItsAuth enforces the constitution rule that every
// endpoint states its auth requirement: each operation must have a
// `security` key, `[]` for anonymous.
func TestEveryOperationStatesItsAuth(t *testing.T) {
	doc := loadContract(t)
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if op.Security == nil {
				t.Errorf("%s %s (%s) has no `security`; add `security: []` for anonymous access or name a scheme",
					method, path, op.OperationID)
			}
		}
	}
}

func loadContract(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("load api/openapi.yaml: %v", err)
	}
	return doc
}
