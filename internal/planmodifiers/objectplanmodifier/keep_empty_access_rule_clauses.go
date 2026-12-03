package objectplanmodifier

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// KeepEmptyAccessRuleClauses is the rule_clauses plan modifier for access rules.
//
// rule_clauses is Optional+Computed so Terraform allows planning a value when
// config is null (required to keep the API empty GET shell). Behavior:
//
//   - Config set (including an explicit empty shell) → leave plan alone.
//   - Config omitted, state is the empty shell, query is set → keep state
//     (no perpetual drift for query-only rules).
//   - Config omitted otherwise (real tag selectors in state, or no query) →
//     plan null so PUT omits and clears that side (omit≡clear).
//
// Wired from terraform_overlay.yaml via allOf+$ref +
// x-speakeasy-plan-modifiers: KeepEmptyAccessRuleClauses on
// UpdateAccessRuleInfo.ruleClauses (plain $ref siblings are ignored). Do not
// hand-edit the generated call site.
func KeepEmptyAccessRuleClauses() planmodifier.Object {
	return keepEmptyAccessRuleClauses{}
}

type keepEmptyAccessRuleClauses struct{}

func (m keepEmptyAccessRuleClauses) Description(_ context.Context) string {
	return "When rule_clauses is omitted: keeps the empty GET shell if query is " +
		"set; otherwise plans null so real tag selectors clear on PUT."
}

func (m keepEmptyAccessRuleClauses) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (m keepEmptyAccessRuleClauses) PlanModifyObject(
	ctx context.Context,
	req planmodifier.ObjectRequest,
	resp *planmodifier.ObjectResponse,
) {
	if req.ConfigValue.IsUnknown() {
		return
	}
	// Explicit config (empty shell or real selectors) wins.
	if !req.ConfigValue.IsNull() {
		return
	}

	if !req.StateValue.IsNull() && !req.StateValue.IsUnknown() &&
		isEmptyRuleClausesShell(req.StateValue) && queryIsSet(ctx, req) {
		resp.PlanValue = req.StateValue
		return
	}

	// Omit≡clear: real tags (or empty shell without query) → null.
	attrTypes := req.PlanValue.AttributeTypes(ctx)
	if len(attrTypes) == 0 && !req.StateValue.IsNull() && !req.StateValue.IsUnknown() {
		attrTypes = req.StateValue.AttributeTypes(ctx)
	}
	resp.PlanValue = types.ObjectNull(attrTypes)
}

func queryIsSet(ctx context.Context, req planmodifier.ObjectRequest) bool {
	var query jsontypes.Normalized
	diags := req.Config.GetAttribute(ctx, path.Root("query"), &query)
	if diags.HasError() {
		return false
	}
	return !query.IsNull() && !query.IsUnknown() && query.ValueString() != ""
}

// isEmptyRuleClausesShell reports the API OQ-only GET shape: when.clauses is
// an empty list and unless is absent or itself empty.
func isEmptyRuleClausesShell(obj types.Object) bool {
	attrs := obj.Attributes()

	whenVal, ok := attrs["when"]
	if !ok || whenVal.IsNull() || whenVal.IsUnknown() {
		return false
	}
	whenObj, ok := whenVal.(types.Object)
	if !ok {
		return false
	}
	whenAttrs := whenObj.Attributes()
	clausesVal, ok := whenAttrs["clauses"]
	if !ok || clausesVal.IsNull() || clausesVal.IsUnknown() {
		return false
	}
	clauses, ok := clausesVal.(types.List)
	if !ok || len(clauses.Elements()) != 0 {
		return false
	}

	unlessVal, ok := attrs["unless"]
	if !ok || unlessVal.IsNull() {
		return true
	}
	if unlessVal.IsUnknown() {
		return false
	}
	unlessObj, ok := unlessVal.(types.Object)
	if !ok {
		return false
	}
	unlessAttrs := unlessObj.Attributes()
	unlessClausesVal, ok := unlessAttrs["clauses"]
	if !ok || unlessClausesVal.IsNull() {
		return true
	}
	if unlessClausesVal.IsUnknown() {
		return false
	}
	unlessClauses, ok := unlessClausesVal.(types.List)
	if !ok {
		return false
	}
	return len(unlessClauses.Elements()) == 0
}
