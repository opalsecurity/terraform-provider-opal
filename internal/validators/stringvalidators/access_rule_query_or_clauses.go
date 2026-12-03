package stringvalidators

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// AccessRuleQueryOrClauses returns AtLeastOneOf(query, rule_clauses).
// Hybrids (both set) are allowed — this is not ExactlyOneOf / xor.
//
// Wired from terraform_overlay.yaml via
// x-speakeasy-plan-validators: AccessRuleQueryOrClauses on UpdateAccessRuleInfo.query.
// Speakeasy regenerations keep the function name and re-import the call site;
// do not move this into a generated provider file.
func AccessRuleQueryOrClauses() validator.String {
	// Attached to `query`; path expression adds `rule_clauses`. The helper
	// includes the attribute it is attached to automatically.
	return stringvalidator.AtLeastOneOf(path.MatchRoot("rule_clauses"))
}
