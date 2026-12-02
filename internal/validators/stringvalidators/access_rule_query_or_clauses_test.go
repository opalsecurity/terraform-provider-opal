package stringvalidators_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/opalsecurity/terraform-provider-opal/v3/internal/validators/stringvalidators"
)

func TestAccessRuleQueryOrClauses(t *testing.T) {
	t.Parallel()

	schemaObj := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"query":        schema.StringAttribute{Optional: true},
			"rule_clauses": schema.StringAttribute{Optional: true},
		},
	}
	objType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"query":        tftypes.String,
			"rule_clauses": tftypes.String,
		},
	}

	cases := []struct {
		name        string
		query       tftypes.Value
		ruleClauses tftypes.Value
		configValue types.String
		wantError   bool
	}{
		{
			name:        "query only",
			query:       tftypes.NewValue(tftypes.String, `{"nodeFilters":{}}`),
			ruleClauses: tftypes.NewValue(tftypes.String, nil),
			configValue: types.StringValue(`{"nodeFilters":{}}`),
		},
		{
			name:        "rule_clauses only",
			query:       tftypes.NewValue(tftypes.String, nil),
			ruleClauses: tftypes.NewValue(tftypes.String, "present"),
			configValue: types.StringNull(),
		},
		{
			name:        "neither",
			query:       tftypes.NewValue(tftypes.String, nil),
			ruleClauses: tftypes.NewValue(tftypes.String, nil),
			configValue: types.StringNull(),
			wantError:   true,
		},
		{
			name:        "both",
			query:       tftypes.NewValue(tftypes.String, `{"nodeFilters":{}}`),
			ruleClauses: tftypes.NewValue(tftypes.String, "present"),
			configValue: types.StringValue(`{"nodeFilters":{}}`),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := validator.StringRequest{
				Path:           path.Root("query"),
				PathExpression: path.MatchRoot("query"),
				Config: tfsdk.Config{
					Schema: schemaObj,
					Raw: tftypes.NewValue(objType, map[string]tftypes.Value{
						"query":        tc.query,
						"rule_clauses": tc.ruleClauses,
					}),
				},
				ConfigValue: tc.configValue,
			}
			resp := &validator.StringResponse{}
			stringvalidators.AccessRuleQueryOrClauses().ValidateString(context.Background(), req, resp)
			if got := resp.Diagnostics.HasError(); got != tc.wantError {
				t.Fatalf("HasError=%v want %v; diags=%v", got, tc.wantError, resp.Diagnostics)
			}
		})
	}
}
