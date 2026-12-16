package schemahelper

import (
	"testing"

	"github.com/hashicorp/hcl-lang/schema"
	"github.com/hashicorp/hcl/v2"
)

func TestDependentBodySchema_resolvesPlaceholder(t *testing.T) {
	full := &schema.BodySchema{Attributes: map[string]*schema.AttributeSchema{"bucket": {IsOptional: true}}}
	key := schema.NewSchemaKey(schema.DependencyKeys{Labels: []schema.LabelDependent{{Index: 0, Value: "aws_s3_bucket"}}})
	bs := &schema.BlockSchema{
		Labels:        []*schema.LabelSchema{{Name: "type", IsDepKey: true}, {Name: "name"}},
		DependentBody: map[schema.SchemaKey]*schema.BodySchema{key: {Load: func() *schema.BodySchema { return full }}},
	}
	got, _, result := NewBlockSchema(bs).DependentBodySchema(&hcl.Block{Type: "resource", Labels: []string{"aws_s3_bucket", "x"}})
	if result != LookupSuccessful || got != full {
		t.Fatalf("got %#v (result %v), want the loaded body", got, result)
	}
}
