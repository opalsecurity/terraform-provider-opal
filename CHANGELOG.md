# Changelog

## v3.11.19
 - Adds `message_channel_ids` on `opal_resource` (and the `opal_resource` data source) so Terraform can manage a resource's audit message channels via `GET`/`PUT /resources/{id}/message-channels` (COR-5621, #197). Unlike `opal_group`, it is Optional+Computed with no `default: []`: omitting it leaves the remote channels unchanged and adopts out-of-band UI edits on refresh without a diff; set `[]` to clear. `opal_resource_message_channel_list` is unchanged.
 - `message_channel_ids` cannot be set together with `configuration_template_id` (the template owns the channels). Attaching a template replaces the resource's channels with the template's, and state reflects them after apply.
 - **Requires** an Opal API where `PUT /resources/{id}/message-channels` with `[]` returns `200` (older APIs clear the channels but return `500`). Create and Update always `PUT` the current set, so on an older API creating any resource, or updating one that has no channels, fails with a 500.
 - **Upgrade note:** same as `break_glass_user_ids` in v3.11.16 — after a normal refresh, omitting the attr is a no-op PUT of the remote channels. Applying with `-refresh=false` right after upgrading can send `[]` and clear UI-managed channels.

## v3.11.18
 - Adds `opal_llm_integration` (org-level `ANTHROPIC_API`, `BEDROCK`, or `LLM_GATEWAY` credentials, at most one per `type`) and `opal_llm_settings` (which provider AI Features use), plus matching data sources, backed by `/llm-integrations` and `/llm-settings`. `api_key` and gateway header values are Sensitive and never read back, so a rotated key only shows as an in-place update; removing `gateway.headers` from config clears them on the gateway; changing `type` replaces the integration. `opal_llm_settings` exposes the API's `provider` as `llm_provider` (`provider` is reserved in Terraform). `bedrock_region` is Optional-only: omitting it (or `null`) clears the region, `""` is rejected at plan, and setting it with any provider other than `BEDROCK` fails at apply. Destroying `opal_llm_settings` resets the provider to `ANTHROPIC`; it has no import (singleton, no id). (PROD-1704)
 - Regenerates from the prod OpenAPI, which adds Computed attributes for actions a service user takes on a person's behalf: `acting_user_id`, `acting_user_email`, and `acting_user_name` on `opal_events` events, and `decided_via_user_id` on request reviewers in `opal_requests`. Read-only, so existing configs see no diff.
 - **Requires** an Opal API that serves `/llm-integrations` and `/llm-settings` (current SaaS; on-prem hosts must be past that release). Creating an `ANTHROPIC_API` integration live-verifies the key, and `LLM_GATEWAY` requires the AI gateway feature to be enabled for the org.

## v3.11.17
 - Adds `opal_request_template` resource and `opal_request_template` / `opal_request_template_list` data sources for managing custom access request templates (SHORT_TEXT, MULTI_CHOICE, CALLOUT). Callout `name` is Optional+Computed (API generates `callout-N` when omitted). (PROD-775)

## v3.11.16
 - Adds `break_glass_user_ids` on `opal_group` (and the group data source) so Terraform can manage group break-glass users via `GET`/`PUT /groups/{id}/break-glass-users`. One Terraform attribute is written by PUT and refreshed by GET (no nested wrap, no `default: []`), so omitting the field does not clear remote users and out-of-band UI changes show up in the next plan.
 - **Requires** an Opal API that serves those break-glass endpoints (present on current SaaS; on-prem / airgapped hosts must be past that cut before upgrading the provider).
 - The API token used by Terraform needs `READ_SETTINGS` on the group for plan/refresh and `EDIT_SETTINGS` to apply break-glass changes. Without `READ_SETTINGS`, the break-glass sub-read returns 404 (same anti-enumeration pattern as other settings GETs); unlike message channels / on-call, that 404 is not treated as "group gone" — Read fails with an error and keeps the group in state.
 - **Upgrade note:** Create/Update always `PUT`s break-glass (same Speakeasy pattern as message channels). After a normal refresh that is fine when the attr is omitted — Read fills state from GET, so the PUT is a no-op with the remote IDs. The footgun is upgrading and then applying with `-refresh=false` while config still omits `break_glass_user_ids`: the v0 upgrader nil-fills the attr, `ToSharedBreakGlassUserIDList` emits `[]`, and the PUT can clear UI-managed break-glass users. Prefer a normal refresh after upgrade, or set the attr explicitly (including `[]` if you intend to clear).


## v3.11.15
 - Actually ships the `opal_access_rule` Opal Query write path. v3.11.14 advertised `query` + the SDK expand hook, but the tag was cut from the Speakeasy regen commit (#240) a couple of minutes before the hook (#241) landed, so Terraform sent `query` as a JSON **string** and the API returned `400 Invalid request body`. Creating query-based rules via curl/API worked; Terraform did not.
 - Moves `jsontypes.Normalized` and the `query`/`rule_clauses` AtLeastOneOf check into `terraform_overlay.yaml` (`x-speakeasy-terraform-custom-type`, `x-speakeasy-plan-validators: AccessRuleQueryOrClauses`). `query` stays optional-only (omit≡clear).
 - Aligns TF with the REST GET shape for OQ-only rules: keeps the API's empty `ruleClauses` shell (`when.clauses = []`) instead of stripping it to null (no Speakeasy refresh nil-guard — API always returns the shell). `rule_clauses` is Optional+Computed with owned `KeepEmptyAccessRuleClauses` (via `x-speakeasy-plan-modifiers`): omit with `query` set keeps the empty GET shell (no perpetual drift); omit otherwise plans null so real tag selectors still clear. TF requires Computed to plan a value when config is null.
 - Nested `rule_clauses.when` / `when.clauses` stay present-when-parent-is (NotNull validators under Optional+Computed, matching OpenAPI `required: [when]` / `[clauses]`). Configs with only `unless` and no `when` fail at plan.
 - Unblocks nightly Generate conflicts on `accessrule_resource.go` / the access-rule example that had been red since the OQ overlay landed.

## v3.11.14
 - Adds the `query` argument on `opal_access_rule` (and related OpenAPI regen / EPRD-5842 list DS fix). **Known issue:** the SDK hook that expands the Terraform `jsonencode` string into the API object was not in this tag — use v3.11.15+. **Upgrade note:** existing access rules with a UI-authored query will show `query -> null` on first plan after upgrading; applying that plan clears the stored query — set `query` in Terraform (or re-save in the UI afterward) if you need to keep it.
 - Regenerates the provider SDK from prod OpenAPI (`app.opal.dev`), picking up Azure DevOps remote-info types, custom attributes, IP ACL / IdP user-attribute mappings, and related surface that had landed in the API since the previous regen. This regen also restores `configuration_template_id` on shared `types.Group` / `types.Resource`, fixing `opal_group_list` / `opal_resources_list` Value Conversion Error when results include that field (EPRD-5842). Overlay keeps write-path optional flags on Create*Info only; Acc + unit guards cover the list DS path.
 - Updates `opal_group` / `opal_resource` v0 state upgraders for `custom_attributes` (and `pushed_to_app_ids` on groups) so state from older provider versions upgrades cleanly against the regenerated schemas.

## v3.11.12
 - `opal_group` / `opal_resource` can link, repoint, and unlink `configuration_template_id` through the configuration-template sub-resource. Omitting the attribute (or setting it to `null`) unlinks. **Known issue:** `opal_group_list` / `opal_resources_list` fail with a Value Conversion Error when results include `configuration_template_id` (`types.Group` / `types.Resource` lack the field while the list schemas expose it). Fixed in v3.11.14.

## v3.11.9
 - Fixes `data.opal_app` failing with HTTP 400 when reading non-CUSTOM apps (e.g. Okta directory) after v3.11.6. Visibility attributes are restored from `GET /apps/{id}`; the managed `opal_app` resource still uses the visibility sub-endpoint for CUSTOM / CUSTOM_CONNECTOR only.

## v3.11.7
 - Regenerates the provider SDK from the current OpenAPI (Speakeasy Generate 3.11.7).

## v3.11.6
 - Adds a managed `opal_app` resource for Push-only / Custom Connector apps, with visibility routed through `GET`/`PUT /apps/{app_id}/visibility` so Terraform can detect drift on `visibility`, `visibility_group_ids`, and `import_visibility`. Custom Connector `signing_secret` is marked Sensitive.

## v3.11.4
 - Regenerates the provider SDK from prod OpenAPI (configuration-template sub-resource endpoints and accumulated spec drift).
 - Updates `opal_group` / `opal_resource` v0 state upgraders for `requires_forfeit_reason`, and rejects combining that attribute with `configuration_template_id` in config validation.

## v3.10.0
 - Adds support for managing OpalScripts:
   - `opal_script` resource to create, update, and delete a script
   - `opal_script_from_name` data source to look one up by name
   - Reviewer stages can reference scripts directly via `opal_script_ids`
 - Requires the `public-api-opalscripts` organization flag; the API returns 403 while it is off.
 - Note: intermediate 3.8.x / 3.9.x numbers were skipped when unblocking the release job after `gen.lock` still pinned an already-tagged version.

## v3.7.5
 - Fixes `max_duration = -1` on `request_configurations` showing as permanent drift

## v3.7.4
 - Adds `escalation` to `reviewer_stages` on `opal_resource`, `opal_group`, and `opal_configuration_template` (and related data sources), so Terraform can manage reviewer-stage escalation: a `delay_minutes` timeout plus the owners and service users the request escalates to. `owner_ids` and `user_ids` are sets, so the order they are written in does not produce a diff.
 - Regenerates the provider SDK from the current OpenAPI, picking up additions accumulated since v3.7.2: Wrike group and user-type remote info, Vercel project and role remote info, Unity Catalog and ClickHouse and Axiom resource types, and `reviewer_assignment_policy` on access review campaigns.
 - Bumps `gen.yaml` to 3.7.4. It still pinned 3.7.2 after v3.7.3 shipped, which made the release job try to re-tag an existing version.

## v3.7.3
 - Adds redaction to Cloudflare Access headers `Cf-Access-Client-Id` and `Cf-Access-Client-Secret`

## v3.7.2
 - Adds `reason_optional` to `request_configurations` on `opal_group`, `opal_resource`, and `opal_configuration_template` (and related data sources), matching the public API so Terraform can manage whether a request reason is required
 - Regenerates the provider SDK from the current OpenAPI (includes other API additions such as Ramp remote-info types)

## v3.6.0
 - Adds support for managing Paladin, Opal's AI access-request reviewer:
   - `opal_paladin` resource and `opal_paladin` / `opal_paladin_from_name` data sources to create, read, update, and delete a Paladin agent (its owner, monitor mode, instructions, and enabled connectors) and look one up by id or name
   - `opal_paladin_context_source` resource to attach a specific Slack channel or Notion/Confluence document as a context source the agent may read
   - `opal_paladin_context_sources` data source to list a Paladin's context sources
 - Brings the provider up to date with the current API, adding new app, resource, and group types, additional remote-info types, and `match_remote_name` / `match_remote_description` on `opal_group` and `opal_resource`.
 - Fixes the v0 state upgraders for `opal_group` and `opal_resource` to emit those new top-level attributes, so state written by older provider versions upgrades cleanly.

## v3.5.3
 - Fixes the v2→v3 state upgraders for `opal_group` and `opal_resource` so that state written by provider 2.x upgrades directly to the current release in one hop, instead of failing with `Unable to Upgrade Resource State ... error decoding object`. The upgraders now emit every current top-level schema attribute (previously drifted, missing `extensions_duration_in_minutes`, `last_successful_sync`, `ancestor_resource_ids`, and `descendant_resource_ids`). No intermediate version step is required.

## v3.5.2
 - Adds `attribute_selectors` field to `opal_access_rule` rule clauses
 - Adds support for GitHub Enterprise Org level teams: `org_name` can now be specified on `github_team` remote info to target teams in an enterprise-managed GitHub organization
 - Adds support for GitHub Enterprise Org level resources: `org_name` can now be specified on `github_repo` and `github_org_role` resource remote info to target resources in an enterprise-managed GitHub organization

## v3.5.1
 - Adds support for setting `parent_resource_id` fields for `opal_resources`
 - Adds GRAFANA_TEAM, CLICKHOUSE_ROLE, TWINGATE_GROUP, TWINGATE_GROUP_SYNCED types to `opal_groups`
 - Adds "GRAFANA_FOLDER", "GRAFANA_DASHBOARD", "GRAFANA_BASIC_ROLE", "GRAFANA_ROLE", "CLICKHOUSE_DATABASE", "CLICKHOUSE_TABLE", "TWINGATE_RESOURCE" types to `opal_resources`

## v3.5.0
 - Fixes bug preventing oncall schedules from being created as `opal_groups`

## v3.4.4
 - Add AppType: NETSUITE and ResourceType: NETSUITE_ROLE

## v3.4.3
 - Fixes nil pointer dereference error when using opal_group resource


## v3.4.1
  - Adds `duration_minutes` and `access_level_remote_id` to `opal_group_containing_group`
  - Adds AppTypes:
      - ANTHROPIC
      - COUPA
      - CURSOR
      - DATABRICKS
      - DATASTAX_ASTRA
      - ILEVEL
      - INCIDENTIO
      - OPENAI_PLATFORM
      - SNOWFLAKE

## v3.3.3
  - Bring Terraform provider up to date with new API resource and group types.
  - Adds option to instantly perform actions after a UAR is closed on UAR creation.
  - Adds support for Tailscale Groups.
  - Adds support for AWS SSO Groups.
  - Adds support for Databricks Account Groups.
  - Adds support for Custom Connector Groups.
  - Adds support for Databricks Account Service principals.
  - Adds support for AWS RDS clusters.
  - Adds support for Snowflake Databases.
  - Adds support for Snowflake Schemas.
  - Adds support for Snowflake Tables.
  - Adds support for iLevel Advanced Roles.
  - Adds support for Tailscale SSH Tags.
  - Adds support for Workday Roles.

- Fixes bug where `last_successful_sync`, `max_duration`, `extension_duration_in_minutes`, and `recommended_duration` fields were causing state drift.

## v3.3.2
- Adds support for Oracle Fusion
- Adds fields in several data sources

## v3.3.1
- Fixes bug where oncall schedules and message channels were not being populated correctly on import
- Adds deprecation warning for setting request extensions on top-line groups or resources (this should be specified in `request_configurations`)

## v3.3.0
### New Features
- **Add support for Delegations**: New `opal_delegation` resource and `opal_delegations` data source for managing delegation configurations
  - `opal_delegation`: Create, read, and delete individual delegations
  - `opal_delegations`: List all delegations with filtering capabilities

### Breaking Changes
- **Deprecate IDP Group Mappings**: The `opal_idp_group_mappings` resource and data source are now deprecated
  - Use the new `opal_group_catalog_mapping` resource instead
  - The old resources will be removed in a future major version

### New Resources
- `opal_group_catalog_mapping`: Manage individual IDP group mappings
  - Supports create, read, update, and delete operations
  - Replaces the bulk `opal_idp_group_mappings` resource with singular resource management

### New Data Sources
- `opal_delegations`: List all delegations in your Opal organization
- `opal_group_catalog_mapping`: Read individual group catalog mappings

## v.3.2.2
- Fixes a bug scoped role permissions with no target_ids were causing state drift.

## v.3.2.1
- Adds support for Datastax Astra Roles

## v3.2.0
- Fixes a bug where on_call_schedule_ids were not being set correctly.
- Adds support for request_extension.
- Adds support for IDP Group Mappings.

### Breaking Changes in v3.2.0:
  - All references to `oncall_schedule` have been replaced with `on_call_schedule` for consistency across the provider.
  - This affects the following resources:
    - `opal_configuration_template`: `member_oncall_schedule_ids` => `member_on_call_schedule_ids`
    - Note: The `opal_group` *resource* is unaffected by this change as it already uses `on_call_schedule_ids`.
  - This affects the following data sources:
    - `opal_group`: `oncall_schedules` => `on_call_schedules`
    - `opal_configuration_template`: `member_oncall_schedule_ids` => `member_on_call_schedule_ids`


## v.3.1.3
- Fixed a bug where opal_scoped_role_permission_list could show state drift when no changes were made.

## v.3.1.0
- Bumping minor version due to improvements in release cycle
- Improvements to documentation

## v.3.0.19
- Add support for Scoped Admin Roles

## v.3.0.17
- Add support for AWS Organizational Units
- Add support for hierarchical data to resources
- Add default values for require_admin_approval and require_manager_approval

## v.3.0.16
- Add support for Access Rules

## v.3.0.15
- Add support for group <> containing group pairs
- Add support for Snowflake Roles to Group creation

## v.3.0.14
- Add support for bundles

## v3.0.12
- Add default values for condition and require_mfa_to_approve fields
- Remove diff suppression on condition field.

## v3.0.11
- Allow sending custom HTTP headers on requests to the Opal backend

## v3.0.10
- Suppress "known after apply" output for risk_sensitivity fields

## v3.0.9
- Add risk sensitivity and overrides
- Add default empty arrays for a few fields (visibility_group_ids, message_channel_ids, member_oncall_schedule_ids, on_call_schedule_ids)

## v3.0.8
- Fix state upgrader when going from v2.x to latest version.

## v3.0.7
- Fix bugs in request configuration validation causing spurious changes. Request configurations should be passed in ascending order of priority.
- Suppress "known after apply" output for optional fields on resources (description, admin_owner_id, ticket_propogation, and require_mfa_to_connect)

## v3.0.4
- Suppress "known after apply" output for optional fields on groups (visibility_group_ids, description, admin_owner_id, group_leader_user_ids, and oncall_schedules)

## v3.0.3
- Fix various bugs in request configuration validation leading to spurious changes and errors

## v3.0.2
- No longer need to explicitly pass the auth token to the Opal provider. The provider will look for the OPAL_AUTH_TOKEN envar and use it if set.
- 404s on refreshing state for Terrafpr, resources will result in the resource being recreated on a subsequent apply rather than erroring.

## v3.0.0

*Compared to 2.0.2*

`opal_group`
- message_channel_ids now required (can provide empty list [])
- on_call_schedule_ids now required (can provide empty list [])
- visibility now required
- audit_message_channel => message_channel_ids (List of string ids)
- on_call_schedule => on_call_schedule_ids (List of string ids)
- visibility_group => visibility_group_ids (List of string ids)
- manage_resources => removed in favor of optional declaration of group <> resource relationship
- resource => moved to separate resource `opal_group_resource_list`
- request_configuration => request_configurations. List of configurations with at minimum a default configuration. Optionally specify extra configurations to apply to targeted groups

`opal_owner`
- user (Block list) => user_ids (List of strings)
- user_ids required instead of optional

`opal_resource`
- admin_owner_id now optional
- visibility now required
- visibility_group => visibility_group_ids (List of string ids)
- request_configurations now required
- request_configuration => request_configurations. List of configurations with at minimum a default configuration. Optionally specify extra configurations to apply to targeted groups

#### New capabilities
`opal_resources_users`
- Grant access to a Resource for a specific User

`opal_group_tag`
- Associate a Group and a Tag

`opal_resource_tag`
- Associate a Resource and a Tag

`opal_tag`
- Create an Opal tag to use with other Opal objects

`opal_tag_user`
- Associate a User and a Tag

## v1.0.4

NEW FEATURES:

- adds support for AWS IAM Identity Center

CHANGES:

- require Go 1.20, up from 1.18

## v1.0.3

NEW FEATURES:

- adds creation support for Gitlab and Teleport

## v1.0.2

BUG FIXES:

- adds a boolean flag to turn management of group <-> resource relationships off by default to avoid accidental access changes

NEW FEATURES:

- adds opal_owner data source

## v1.0.1

BUG FIXES:

- prevents resource / groups created without description to have an immediate diff from default description generation

## v1.0.0

BREAKING CHANGES:

- the `require_manager_approval` attribute was removed in favor of `reviewer_stage`
- the `reviewer` attribute was removed in favor of `reviewer_stage`

NEW FEATURES:

- adds support for multi-stage approvals
- adds support for `on_call_schedules` in group resources. Example:

```terraform
resource "opal_on_call_schedule" "security_oncall_rotation" {
  third_party_provider = "PAGER_DUTY"
  remote_id = "PNXHVAA"
}

# Example group usage
resource "opal_group" "security" {
  // ...

  on_call_schedule {
    id = opal_on_call_schedule.security_oncall_rotation.id
  }
```

## v0.0.4

- Fixes a bug for owner user parsing

## v0.0.3

- Adds data sources for opal apps and users
- Adds a more structured `remote_info` attribute to the resource and group resources in favor of `metadata` and `remote_id`
- Adds support for `require_mfa_to_connect`

## v0.0.2

- Initial release with support for managing owners, groups, and resources as terraform resources.
- v0.0.1 was a pre-release build and should not be used.
