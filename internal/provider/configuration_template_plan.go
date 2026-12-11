package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ resource.ResourceWithModifyPlan = &GroupResource{}
	_ resource.ResourceWithModifyPlan = &ResourceResource{}
)

// message_channel_ids and on_call_schedule_ids live in schemas shared with
// other entities, so they cannot be added to the conflict list in
// configuration_template_validate.go without leaking the conflict. Visibility and visibility_group_ids are
// enforced there instead.
var groupConfigurationTemplateLinkedOnlyUpdates = []string{
	"message_channel_ids",
	"on_call_schedule_ids",
}

// Set attributes that a template takes over on attach and that Read refreshes
// from the API. Only opal_resource's message_channel_ids qualifies: the group
// attribute is never read back, so an unknown plan would stay unknown.
var resourceConfigurationTemplateGovernedSets = []string{"message_channel_ids"}

func (r *GroupResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	validateConfigurationTemplatePlan(
		ctx,
		req,
		resp,
		groupConfigurationTemplateLinkedOnlyUpdates,
		nil,
	)
}

func (r *ResourceResource) ModifyPlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
) {
	validateConfigurationTemplatePlan(
		ctx,
		req,
		resp,
		nil,
		resourceConfigurationTemplateGovernedSets,
	)
}

func validateConfigurationTemplatePlan(
	ctx context.Context,
	req resource.ModifyPlanRequest,
	resp *resource.ModifyPlanResponse,
	linkedOnlyUpdates []string,
	governedSets []string,
) {
	// A null plan represents destruction.
	if req.Plan.Raw.IsNull() {
		return
	}

	config, err := terraformObjectValues(req.Config.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Unable to inspect configuration", err.Error())
		return
	}
	plan, err := terraformObjectValues(req.Plan.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Unable to inspect planned state", err.Error())
		return
	}

	// Unlink: configuration_template_id is Optional (not Computed), so omitting it (or
	// setting null) would otherwise keep the prior ID in the plan. The validators
	// guarantee the user supplied their own configuration in that case, so a
	// linked entity with no template in HCL is an unlink request.
	if !req.State.Raw.IsNull() && attributeOmitted(config, "configuration_template_id") {
		if state, err := terraformObjectValues(
			req.State.Raw,
		); err == nil &&
			stateHasLinkedTemplate(state) {
			resp.Diagnostics.Append(
				resp.Plan.SetAttribute(
					ctx,
					path.Root("configuration_template_id"),
					types.StringNull(),
				)...,
			)
			return
		}
	}

	// Template may be unknown at first plan when created in the same apply
	// (configuration_template_id = opal_configuration_template.x.id). Detect from
	// config so Default [] cannot win before the template ID is known.
	if !configurationTemplateConfigured(config, plan) {
		return
	}

	// Create or first attach: mark omitted visibility unknown so GetVisibility
	// can populate state (EPRD-3919). Speakeasy refreshPlan leaves unknowns alone.
	if req.State.Raw.IsNull() {
		markTemplateGovernedVisibilityUnknown(ctx, config, resp)
		return
	}

	state, err := terraformObjectValues(req.State.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Unable to inspect prior state", err.Error())
		return
	}

	if stateHasLinkedTemplate(state) {
		validateConfiguredChanges(config, state, linkedOnlyUpdates, resp)
		// Already linked: keep prior visibility in the plan (UseStateForUnknown
		// semantics). Always-unknown here causes a perpetual no-op update.
		preserveTemplateGovernedVisibility(ctx, config, state, resp)
		return
	}

	// First attach: SuppressDiff planned the pre-attach value, which refreshPlan
	// would write back over the template's value read after the link.
	markTemplateGovernedVisibilityUnknown(ctx, config, resp)
	for _, attribute := range governedSets {
		if attributeOmitted(config, attribute) {
			resp.Diagnostics.Append(
				resp.Plan.SetAttribute(
					ctx,
					path.Root(attribute),
					types.SetUnknown(types.StringType),
				)...,
			)
		}
	}
}

// configurationTemplateConfigured reports whether HCL/plan attaches a template.
// Config may hold an unknown reference when the template is created in-plan.
func configurationTemplateConfigured(config, plan map[string]tftypes.Value) bool {
	if configured, ok := config["configuration_template_id"]; ok && !configured.IsNull() {
		if !configured.IsKnown() {
			return true
		}
		var id string
		if err := configured.As(&id); err == nil && id != "" {
			return true
		}
	}

	if planVal, ok := plan["configuration_template_id"]; ok && planVal.IsKnown() &&
		!planVal.IsNull() {
		var id string
		if err := planVal.As(&id); err == nil && id != "" {
			return true
		}
	}
	return false
}

// markTemplateGovernedVisibilityUnknown sets omitted visibility fields to
// unknown when a configuration template is being linked. visibility_group_ids
// has Default [] which would otherwise plan as a known empty set and get
// written back over GetVisibility by refreshPlan.
func markTemplateGovernedVisibilityUnknown(
	ctx context.Context,
	config map[string]tftypes.Value,
	resp *resource.ModifyPlanResponse,
) {
	if attributeOmitted(config, "visibility") {
		resp.Diagnostics.Append(
			resp.Plan.SetAttribute(ctx, path.Root("visibility"), types.StringUnknown())...,
		)
	}
	if attributeOmitted(config, "visibility_group_ids") {
		resp.Diagnostics.Append(
			resp.Plan.SetAttribute(
				ctx,
				path.Root("visibility_group_ids"),
				types.SetUnknown(types.StringType),
			)...,
		)
	}
}

// preserveTemplateGovernedVisibility keeps prior visibility fields in the plan
// when the template already governs them. Refresh populates those attributes
// from GET /visibility, but they are omitted in HCL (see configuration_template_validate.go).
func preserveTemplateGovernedVisibility(
	ctx context.Context,
	config map[string]tftypes.Value,
	state map[string]tftypes.Value,
	resp *resource.ModifyPlanResponse,
) {
	if attributeOmitted(config, "visibility") {
		if stateValue, ok := knownStateValue(state, "visibility"); ok {
			var visibility string
			if err := stateValue.As(&visibility); err == nil {
				resp.Diagnostics.Append(
					resp.Plan.SetAttribute(
						ctx,
						path.Root("visibility"),
						types.StringValue(visibility),
					)...,
				)
			}
		}
	}

	if attributeOmitted(config, "visibility_group_ids") {
		if stateValue, ok := knownStateValue(state, "visibility_group_ids"); ok {
			ids, ok := stringIDsFromTerraformCollection(stateValue)
			if !ok {
				return
			}
			setValue, diags := types.SetValue(types.StringType, ids)
			resp.Diagnostics.Append(diags...)
			if diags.HasError() {
				return
			}
			resp.Diagnostics.Append(
				resp.Plan.SetAttribute(ctx, path.Root("visibility_group_ids"), setValue)...,
			)
		}
	}
}

func attributeOmitted(config map[string]tftypes.Value, name string) bool {
	configured, ok := config[name]
	return !ok || configured.IsNull()
}

func stateHasLinkedTemplate(state map[string]tftypes.Value) bool {
	value, ok := state["configuration_template_id"]
	if !ok || !value.IsKnown() || value.IsNull() {
		return false
	}
	var id string
	if err := value.As(&id); err != nil || id == "" {
		return false
	}
	return true
}

func knownStateValue(state map[string]tftypes.Value, name string) (tftypes.Value, bool) {
	value, ok := state[name]
	if !ok || !value.IsKnown() || value.IsNull() {
		return tftypes.Value{}, false
	}
	return value, true
}

func stringIDsFromTerraformCollection(value tftypes.Value) ([]attr.Value, bool) {
	var elems []tftypes.Value
	if err := value.As(&elems); err != nil {
		return nil, false
	}

	ids := make([]attr.Value, 0, len(elems))
	for _, elem := range elems {
		if !elem.IsKnown() || elem.IsNull() {
			return nil, false
		}
		var id string
		if err := elem.As(&id); err != nil {
			return nil, false
		}
		ids = append(ids, types.StringValue(id))
	}
	return ids, true
}

func validateConfiguredChanges(
	config map[string]tftypes.Value,
	state map[string]tftypes.Value,
	attributes []string,
	resp *resource.ModifyPlanResponse,
) {
	for _, attribute := range attributes {
		configValue, configured := config[attribute]
		if !configured || !configValue.IsKnown() || configValue.IsNull() {
			continue
		}

		stateValue, presentInState := state[attribute]
		if presentInState && stateValue.IsKnown() && configValue.Equal(stateValue) {
			continue
		}

		resp.Diagnostics.AddAttributeError(
			path.Root(attribute),
			"Cannot update an entity linked to a configuration template",
			fmt.Sprintf(
				"%q cannot be changed while configuration_template_id is set. "+
					"The public REST API only accepts the entity ID and configuration_template_id when attaching or changing a configuration template. "+
					"Unlink the template in the Opal UI before changing this attribute.",
				attribute,
			),
		)
	}
}

func terraformObjectValues(value tftypes.Value) (map[string]tftypes.Value, error) {
	values := make(map[string]tftypes.Value)
	if err := value.As(&values); err != nil {
		return nil, err
	}
	return values, nil
}
