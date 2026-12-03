package objectplanmodifier_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/opalsecurity/terraform-provider-opal/v3/internal/planmodifiers/objectplanmodifier"
)

func ruleClausesAttrTypes() map[string]attr.Type {
	clauseObj := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"selectors": types.ListType{ElemType: types.ObjectType{
				AttrTypes: map[string]attr.Type{
					"connection_id": types.StringType,
					"key":           types.StringType,
					"value":         types.StringType,
				},
			}},
		},
	}
	conjunction := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"clauses": types.ListType{ElemType: clauseObj},
		},
	}
	return map[string]attr.Type{
		"when":   conjunction,
		"unless": conjunction,
	}
}

func emptyShellObject(t *testing.T) types.Object {
	t.Helper()
	attrTypes := ruleClausesAttrTypes()
	when, diags := types.ObjectValue(
		attrTypes["when"].(types.ObjectType).AttrTypes,
		map[string]attr.Value{
			"clauses": types.ListValueMust(
				attrTypes["when"].(types.ObjectType).AttrTypes["clauses"].(types.ListType).ElemType,
				[]attr.Value{},
			),
		},
	)
	if diags.HasError() {
		t.Fatalf("when: %v", diags)
	}
	obj, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
		"when":   when,
		"unless": types.ObjectNull(attrTypes["unless"].(types.ObjectType).AttrTypes),
	})
	if diags.HasError() {
		t.Fatalf("shell: %v", diags)
	}
	return obj
}

func taggedObject(t *testing.T) types.Object {
	t.Helper()
	attrTypes := ruleClausesAttrTypes()
	clauseType := attrTypes["when"].(types.ObjectType).AttrTypes["clauses"].(types.ListType).ElemType.(types.ObjectType)
	selectorType := clauseType.AttrTypes["selectors"].(types.ListType).ElemType.(types.ObjectType)
	selector, diags := types.ObjectValue(selectorType.AttrTypes, map[string]attr.Value{
		"connection_id": types.StringValue("00000000-0000-4000-8000-000000000001"),
		"key":           types.StringValue("access-rule"),
		"value":         types.StringValue("include"),
	})
	if diags.HasError() {
		t.Fatalf("selector: %v", diags)
	}
	clause, diags := types.ObjectValue(clauseType.AttrTypes, map[string]attr.Value{
		"selectors": types.ListValueMust(selectorType, []attr.Value{selector}),
	})
	if diags.HasError() {
		t.Fatalf("clause: %v", diags)
	}
	when, diags := types.ObjectValue(
		attrTypes["when"].(types.ObjectType).AttrTypes,
		map[string]attr.Value{
			"clauses": types.ListValueMust(clauseType, []attr.Value{clause}),
		},
	)
	if diags.HasError() {
		t.Fatalf("when: %v", diags)
	}
	obj, diags := types.ObjectValue(attrTypes, map[string]attr.Value{
		"when":   when,
		"unless": types.ObjectNull(attrTypes["unless"].(types.ObjectType).AttrTypes),
	})
	if diags.HasError() {
		t.Fatalf("tagged: %v", diags)
	}
	return obj
}

func accessRuleConfigSchema() schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"query": schema.StringAttribute{
				CustomType: jsontypes.NormalizedType{},
				Optional:   true,
			},
			"rule_clauses": schema.SingleNestedAttribute{
				Optional:   true,
				Attributes: map[string]schema.Attribute{},
			},
		},
	}
}

func configWithQuery(t *testing.T, query *string, ruleClausesNull bool) tfsdk.Config {
	t.Helper()
	rawAttrs := map[string]tftypes.Value{
		"query": tftypes.NewValue(tftypes.String, nil),
		"rule_clauses": tftypes.NewValue(tftypes.Object{
			AttributeTypes: map[string]tftypes.Type{},
		}, nil),
	}
	if query != nil {
		rawAttrs["query"] = tftypes.NewValue(tftypes.String, *query)
	}
	if !ruleClausesNull {
		rawAttrs["rule_clauses"] = tftypes.NewValue(tftypes.Object{
			AttributeTypes: map[string]tftypes.Type{},
		}, map[string]tftypes.Value{})
	}
	return tfsdk.Config{
		Schema: accessRuleConfigSchema(),
		Raw: tftypes.NewValue(
			tftypes.Object{
				AttributeTypes: map[string]tftypes.Type{
					"query": tftypes.String,
					"rule_clauses": tftypes.Object{
						AttributeTypes: map[string]tftypes.Type{},
					},
				},
			},
			rawAttrs,
		),
	}
}

func TestKeepEmptyAccessRuleClauses(t *testing.T) {
	t.Parallel()

	shell := emptyShellObject(t)
	tagged := taggedObject(t)
	query := `{"nodeFilters":{}}`
	nullObj := types.ObjectNull(ruleClausesAttrTypes())

	cases := []struct {
		name      string
		config    tfsdk.Config
		configVal types.Object
		stateVal  types.Object
		planVal   types.Object
		wantPlan  types.Object
		wantKept  bool
	}{
		{
			name:      "omit + query + empty shell keeps state",
			config:    configWithQuery(t, &query, true),
			configVal: nullObj,
			stateVal:  shell,
			planVal:   nullObj,
			wantPlan:  shell,
			wantKept:  true,
		},
		{
			name:      "omit + query + tagged state plans null (clear)",
			config:    configWithQuery(t, &query, true),
			configVal: nullObj,
			stateVal:  tagged,
			planVal:   tagged,
			wantPlan:  nullObj,
		},
		{
			name:      "explicit empty shell config unchanged",
			config:    configWithQuery(t, &query, false),
			configVal: shell,
			stateVal:  shell,
			planVal:   shell,
			wantPlan:  shell,
		},
		{
			name:      "omit without query plans null",
			config:    configWithQuery(t, nil, true),
			configVal: nullObj,
			stateVal:  shell,
			planVal:   shell,
			wantPlan:  nullObj,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.ObjectRequest{
				Config:      tc.config,
				ConfigValue: tc.configVal,
				StateValue:  tc.stateVal,
				PlanValue:   tc.planVal,
			}
			resp := &planmodifier.ObjectResponse{PlanValue: tc.planVal}
			objectplanmodifier.KeepEmptyAccessRuleClauses().
				PlanModifyObject(context.Background(), req, resp)
			if !resp.PlanValue.Equal(tc.wantPlan) {
				t.Fatalf("PlanValue=%v want %v", resp.PlanValue, tc.wantPlan)
			}
		})
	}
}
