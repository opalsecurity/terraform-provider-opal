package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/opalsecurity/terraform-provider-opal/v3/internal/sdk"
	"github.com/opalsecurity/terraform-provider-opal/v3/internal/sdk/models/operations"
	"github.com/opalsecurity/terraform-provider-opal/v3/internal/sdk/models/shared"
	"github.com/pkg/errors"
)

var knownOpalAppID = os.Getenv("OPAL_TEST_KNOWN_OPAL_APP_ID")
var knownOpalAppAdminOwnerID = os.Getenv("OPAL_TEST_KNOWN_OPAL_APP_ADMIN_OWNER_ID")
var knownOpalGroupID = os.Getenv("OPAL_TEST_KNOWN_OPAL_GROUP_ID")
var knownOpalGithubTeamSlug = os.Getenv("OPAL_TEST_KNOWN_GITHUB_APP_TEAM_SLUG")
var knownGithubAppID = os.Getenv("OPAL_TEST_KNOWN_GITHUB_APP_ID")
var knownGithubTeamGroupID = os.Getenv("OPAL_TEST_KNOWN_GITHUB_TEAM_GROUP_ID")
var knownOnCallScheduleID = os.Getenv("OPAL_TEST_KNOWN_ON_CALL_SCHEDULE_ID")

func generateBaseNameAndResourceName() (string, string) {
	baseName := "tf_acc_group_test_" + acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum)
	resourceName := "opal_group." + baseName
	return baseName, resourceName
}

func generateSimpleOpalGroupConfig(baseName string, resourceName string) OpalGroupConfig {
	return OpalGroupConfig{
		ResourceName:       resourceName,
		Name:               baseName,
		Description:        "Test description",
		AppID:              knownOpalAppID,
		GroupType:          "OPAL_GROUP",
		AdminOwnerID:       knownOpalAppAdminOwnerID,
		Visibility:         "GLOBAL",
		VisibilityGroupIDs: []string{},
		MessageChannelIDs:  []string{},
		OnCallScheduleIDs:  []string{},
		RequestConfigurations: []RequestConfigurationConfig{
			{
				IsRequestable: true,
				ReviewerStages: []ReviewerStageConfig{
					{
						OwnerIDs:               []string{knownOpalAppAdminOwnerID},
						Operator:               "AND",
						RequireManagerApproval: false,
					},
				},
				AutoApproval: false,
				Priority:     0,
			},
		},
	}
}

func TestAccGroup_Import(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: GenerateGroupResource(&config),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "visibility", "GLOBAL"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
		},
	})
}

func TestAccGroup_CRUD(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)

	configString := GenerateGroupResource(&config)
	OLD_DESCRIPTION := config.Description
	NEW_DESCRIPTION := "New description"
	config.Description = NEW_DESCRIPTION
	updatedConfigString := GenerateGroupResource(&config)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: configString,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "description", OLD_DESCRIPTION),
					resource.TestCheckResourceAttr(resourceName, "group_type", "OPAL_GROUP"),
					resource.TestCheckResourceAttr(
						resourceName,
						"admin_owner_id",
						knownOpalAppAdminOwnerID,
					),
					resource.TestCheckResourceAttr(resourceName, "visibility", "GLOBAL"),
					resource.TestCheckResourceAttr(resourceName, "on_call_schedule_ids.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "message_channel_ids.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "request_configurations.#", "1"),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.allow_requests",
						"true",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.auto_approval",
						"false",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.max_duration",
						"120",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.priority",
						"0",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.recommended_duration",
						"120",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.require_mfa_to_request",
						"false",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.require_support_ticket",
						"false",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reason_optional",
						"false",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reviewer_stages.#",
						"1",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reviewer_stages.0.operator",
						"AND",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reviewer_stages.0.owner_ids.#",
						"1",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reviewer_stages.0.owner_ids.0",
						knownOpalAppAdminOwnerID,
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"request_configurations.0.reviewer_stages.0.require_manager_approval",
						"false",
					),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
			{
				Config: updatedConfigString,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "description", NEW_DESCRIPTION),
					resource.TestCheckResourceAttr(resourceName, "group_type", "OPAL_GROUP"),
					resource.TestCheckResourceAttr(
						resourceName,
						"admin_owner_id",
						knownOpalAppAdminOwnerID,
					),
					resource.TestCheckResourceAttr(resourceName, "visibility", "GLOBAL"),
					resource.TestCheckResourceAttr(resourceName, "on_call_schedule_ids.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "message_channel_ids.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "request_configurations.#", "1"),
				),
			},
		},
	})
}

func TestAccGroup_Visibility(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)

	configString := GenerateGroupResource(&config)
	config.Visibility = "INVALID_VISIBILITY"
	invalidVisibilityTypeConfigString := GenerateGroupResource(&config)
	config.VisibilityGroupIDs = []string{knownOpalGroupID}
	config.Visibility = "LIMITED"
	teamVisibilityConfigString := GenerateGroupResource(&config)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: configString,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "visibility", "GLOBAL"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
			{
				Config:      invalidVisibilityTypeConfigString,
				PlanOnly:    true,
				ExpectError: GenerateErrorMessageRegexp("Invalid Attribute Value Match"),
			},
			{
				Config: teamVisibilityConfigString,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "visibility", "LIMITED"),
					resource.TestCheckResourceAttr(resourceName, "visibility_group_ids.#", "1"),
					resource.TestCheckResourceAttr(
						resourceName,
						"visibility_group_ids.0",
						knownOpalGroupID,
					),
				),
			},
		},
	})
}

func TestAccGroup_OnCallSchedules(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)

	config.OnCallScheduleIDs = []string{knownOnCallScheduleID}
	configString := GenerateGroupResource(&config)
	dataConfig := fmt.Sprintf(`
		data "opal_group" "%s" {
			id = opal_group.%s.id
		}
	`, baseName, baseName)
	fullConfig := configString + dataConfig
	dataResourceName := "data.opal_group." + baseName

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: fullConfig,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(
						dataResourceName,
						"on_call_schedules.on_call_schedules.#",
						"1",
					),
					resource.TestCheckResourceAttr(
						dataResourceName,
						"on_call_schedules.on_call_schedules.0.id",
						knownOnCallScheduleID,
					),
				),
			},
		},
	})
}

func TestAccGroup_RequestConfigurations(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)

	configString := GenerateGroupResource(&config)
	config.RequestConfigurations = []RequestConfigurationConfig{
		{
			IsRequestable: true,
			ReviewerStages: []ReviewerStageConfig{
				{
					OwnerIDs:               []string{knownOpalAppAdminOwnerID},
					Operator:               "AND",
					RequireManagerApproval: false,
				},
			},
			AutoApproval: false,
			Priority:     0,
		},
		{
			IsRequestable: true,
			ReviewerStages: []ReviewerStageConfig{
				{
					OwnerIDs:               []string{knownOpalAppAdminOwnerID},
					Operator:               "AND",
					RequireManagerApproval: false,
				},
			},
			AutoApproval: false,
			Priority:     1,
			Condition: &ConditionConfig{
				GroupIDs: []string{knownOpalGroupID},
			},
		},
	}
	sequentialPriorityConfigString := GenerateGroupResource(&config)

	config.RequestConfigurations = []RequestConfigurationConfig{
		{
			IsRequestable: true,
			ReviewerStages: []ReviewerStageConfig{
				{
					OwnerIDs:               []string{knownOpalAppAdminOwnerID},
					Operator:               "AND",
					RequireManagerApproval: false,
				},
			},
			AutoApproval: false,
			Priority:     0,
			Condition: &ConditionConfig{
				GroupIDs: []string{knownOpalGroupID},
			},
		},
	}
	invalidDefaultConditionConfigString := GenerateGroupResource(&config)

	config.RequestConfigurations = []RequestConfigurationConfig{
		{
			IsRequestable: true,
			ReviewerStages: []ReviewerStageConfig{
				{
					OwnerIDs:               []string{knownOpalAppAdminOwnerID},
					Operator:               "AND",
					RequireManagerApproval: false,
				},
			},
			AutoApproval: false,
			Priority:     0,
		},
		{
			IsRequestable: true,
			ReviewerStages: []ReviewerStageConfig{
				{
					OwnerIDs:               []string{knownOpalAppAdminOwnerID},
					Operator:               "AND",
					RequireManagerApproval: false,
				},
			},
			AutoApproval: false,
			Priority:     2,
		},
		{
			IsRequestable: true,
			AutoApproval:  true,
			Priority:      3,
		},
	}
	invalidSequentialPriorityConfigString := GenerateGroupResource(&config)

	emptyRequestConfigurationsConfig := []RequestConfigurationConfig{}
	config.RequestConfigurations = emptyRequestConfigurationsConfig
	emptyRequestConfigurationsConfigString := GenerateGroupResource(&config)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckGroupDestroy,
		Steps: []resource.TestStep{
			{
				Config: configString,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", config.Name),
					resource.TestCheckResourceAttr(resourceName, "app_id", config.AppID),
					resource.TestCheckResourceAttr(resourceName, "visibility", "GLOBAL"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
			{
				Config:      invalidDefaultConditionConfigString,
				PlanOnly:    true,
				ExpectError: GenerateErrorMessageRegexp("Invalid Attribute Type"),
			},
			{
				Config:      invalidSequentialPriorityConfigString,
				PlanOnly:    true,
				ExpectError: GenerateErrorMessageRegexp("Invalid Attribute Type"),
			},
			{
				Config:      emptyRequestConfigurationsConfigString,
				PlanOnly:    true,
				ExpectError: GenerateErrorMessageRegexp("Invalid Attribute Value"),
			},
			{
				Config: sequentialPriorityConfigString,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "request_configurations.#", "2"),
				),
			},
		},
	})
}

// TestAccGroup_RemoteInfo imports a known GitHub-team group and verifies
// remote_info round-trips on Read. Create/Destroy are intentionally skipped:
// GIT_HUB_TEAM Create with remote_info adopts the existing singleton for that
// team slug, so a random-name Create races with itself across CI runs.
func TestAccGroup_RemoteInfo(t *testing.T) {
	t.Parallel()
	if knownGithubTeamGroupID == "" {
		t.Fatal(
			"OPAL_TEST_KNOWN_GITHUB_TEAM_GROUP_ID must be set for acceptance tests. You should get this value from the Opal group backed by OPAL_TEST_KNOWN_GITHUB_APP_TEAM_SLUG.",
		)
	}

	resourceName := "opal_group.tf_acc_github_team"
	config := generateSimpleOpalGroupConfig("tf_acc_github_team", "tf_acc_github_team")
	config.GroupType = "GIT_HUB_TEAM"
	config.AppID = knownGithubAppID
	config.Additional = fmt.Sprintf(`
	remote_info = {
		github_team = {
			team_slug = "%s"
		}
	}`, knownOpalGithubTeamSlug)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config:            GenerateGroupResource(&config),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateId:     knownGithubTeamGroupID,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
		},
	})
}

func testAccCheckGroupDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "opal_group" {
			continue
		}

		security := shared.Security{
			BearerAuth: opalToken,
		}
		opts := []sdk.SDKOption{
			sdk.WithServerURL(opalBaseURL),
			sdk.WithSecurity(security),
			sdk.WithClient(http.DefaultClient),
		}
		client := sdk.New(opts...)
		group, err := client.Groups.GetGroup(
			context.Background(),
			operations.GetGroupRequest{
				ID: rs.Primary.ID,
			},
		)
		if err != nil {
			return errors.Wrapf(
				err,
				"unexpected error while checking status of Terraform resource %v.",
				rs.Primary.ID,
			)
		}

		if group.StatusCode != 404 {
			return fmt.Errorf(
				"Expected 404 after destorying the group but got %d",
				group.StatusCode,
			)
		}
	}

	return nil
}

// TestAccGroup_MaxDurationIndefinite guards PLAT-654. The API accepts
// max_duration = -1 to mean "no maximum" but strips the sentinel on write and
// returns no value on read, so config -1 never matched refreshed state and the
// group showed a diff on every plan. The SDK response hook restores -1, so
// state matches config again.
//
// Each Config step implicitly asserts that the follow-up refresh-and-plan is
// empty, which is the drift check; the explicit PlanOnly steps re-plan the same
// config through a second refresh cycle.
func TestAccGroup_MaxDurationIndefinite(t *testing.T) {
	t.Parallel()
	baseName, resourceName := generateBaseNameAndResourceName()
	config := generateSimpleOpalGroupConfig(baseName, baseName)
	const maxDurationAttr = "request_configurations.0.max_duration"

	config.RequestConfigurations[0].MaxDuration = Int64Ptr(-1)
	indefiniteConfig := GenerateGroupResource(&config)

	config.RequestConfigurations[0].MaxDuration = Int64Ptr(120)
	finiteConfig := GenerateGroupResource(&config)

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_0_0),
		},
		ProtoV6ProviderFactories: testAccProviderFactories,
		PreCheck:                 func() { testAccPreCheck(t) },
		CheckDestroy:             testAccCheckGroupDestroy,
		Steps: []resource.TestStep{
			{
				// Create straight into the indefinite duration. Before the fix
				// this produced a plan that never converged.
				Config: indefiniteConfig,
				Check:  resource.TestCheckResourceAttr(resourceName, maxDurationAttr, "-1"),
			},
			{
				Config:   indefiniteConfig,
				PlanOnly: true,
			},
			{
				// Indefinite -> finite.
				Config: finiteConfig,
				Check:  resource.TestCheckResourceAttr(resourceName, maxDurationAttr, "120"),
			},
			{
				Config:   finiteConfig,
				PlanOnly: true,
			},
			{
				// Finite -> indefinite, the transition most likely to regress:
				// state holds a known 120 and the API reports nothing back.
				Config: indefiniteConfig,
				Check:  resource.TestCheckResourceAttr(resourceName, maxDurationAttr, "-1"),
			},
			{
				Config:   indefiniteConfig,
				PlanOnly: true,
			},
			{
				// An indefinite duration must survive a round trip through
				// import, which reads state purely from the API.
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"visibility",
					"on_call_schedule_ids",
					"message_channel_ids",
				},
			},
		},
	})
}
