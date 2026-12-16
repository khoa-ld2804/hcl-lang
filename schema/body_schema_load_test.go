package schema

import "testing"

func TestBodySchema_Resolve(t *testing.T) {
	full := &BodySchema{Attributes: map[string]*AttributeSchema{"bucket": {IsOptional: true}}}
	calls := 0
	stub := &BodySchema{Detail: "hashicorp/aws", Load: func() *BodySchema { calls++; return full }}

	if got := stub.Copy().Resolve(); got != full {
		t.Fatalf("copy of a placeholder resolved to %#v", got)
	}
	if got := full.Resolve(); got != full {
		t.Fatal("full body did not resolve to itself")
	}
	var none *BodySchema
	if none.Resolve() != nil {
		t.Fatal("nil body resolved to non-nil")
	}
	if calls != 1 {
		t.Fatalf("Load called %d times, want 1", calls)
	}
}
