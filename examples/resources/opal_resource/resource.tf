resource "opal_resource" "my_resource" {
  admin_owner_id                 = "7c86c85d-0651-43e2-a748-d69d658418e8"
  app_id                         = "f454d283-ca87-4a8a-bdbb-df212eca5353"
  configuration_template_id      = "06851574-e50d-40ca-8c78-f72ae6ab4304"
  custom_request_notification    = "Check your email to register your account."
  description                    = "Engineering team Okta role."
  extensions_duration_in_minutes = 120
  match_remote_description       = false
  match_remote_name              = false
  max_direct_users_allowed       = 10
  max_users_exceeded_message     = "Contact your admin to request access."
  message_channel_ids = [
    "4bc8b85c-5929-43f1-8bab-53bbc105487b"
  ]
  name               = "mongo-db-prod"
  parent_resource_id = "f454d283-ca67-4a8a-bdbb-df212eca5345"
  remote_info = {
    alicloud_ecs_instance = {
      instance_id = "i-bp1a1234567890abcd"
    }
    alicloud_ram_role = {
      role_arn = "acs:ram::1234567890:role/MyRole"
    }
    anthropic_rbac_role = {
      role_id = "rbac_role_016J8xVtKpDq3Wy9ZmN2hR4s"
    }
    anthropic_workspace = {
      workspace_id = "ws-123456"
    }
    asana_workspace = {
      workspace_gid = "...my_workspace_gid..."
    }
    aws_account = {
      account_id             = 234234234234
      organizational_unit_id = "ou-1234"
    }
    aws_ec2_instance = {
      account_id  = 234234234234
      instance_id = "i-13f1a1e2899f9e93a"
      region      = "us-east-2"
    }
    aws_eks_cluster = {
      account_id = 234234234234
      arn        = "arn:aws:eks:us-east-2:234234234234:cluster/testcluster"
    }
    aws_iam_role = {
      account_id = 234234234234
      arn        = "arn:aws:iam::179308207300:role/MyRole"
    }
    aws_organizational_unit = {
      organizational_unit_id = "ou-1234"
      parent_id              = "ou-1234"
    }
    aws_permission_set = {
      account_id = 234234234234
      arn        = "arn:aws:sso:::permissionSet/asdf-32139302d201d32/ps-f03323201211e1b9"
    }
    aws_rds_cluster = {
      account_id    = 234234234234
      cluster_id    = "demo-mysql-cluster"
      database_name = "mydatabase"
      engine        = "MYSQL"
      region        = "us-east-2"
      resource_id   = "cluster-AOO8V0XUCNU13XLZXQDQRSN0NQ"
    }
    aws_rds_instance = {
      account_id  = 234234234234
      instance_id = "demo-mysql-db"
      region      = "us-east-2"
      resource_id = "db-AOO8V0XUCNU13XLZXQDQRSN0NQ"
    }
    axiom_custom_role = {
      role_id = "role_0123456789abcdef"
    }
    axiom_role = {
      role_id = "role_member"
    }
    azure_app_service = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Web/sites/app01"
    }
    azure_devops_organization = {
      organization_id = "...my_organization_id..."
    }
    azure_devops_pipeline = {
      pipeline_id = "...my_pipeline_id..."
    }
    azure_devops_project = {
      project_id = "...my_project_id..."
    }
    azure_devops_repo = {
      repository_id = "...my_repository_id..."
    }
    azure_devops_service_connection = {
      service_connection_id = "...my_service_connection_id..."
    }
    azure_devops_service_principal = {
      service_principal_id = "...my_service_principal_id..."
    }
    azure_enterprise_app = {
      resource_id = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
    }
    azure_entra_id_role = {
      resource_id = "11111111-2222-3333-4444-555555555555"
    }
    azure_management_group = {
      resource_id = "/providers/Microsoft.Management/managementGroups/my-mg"
    }
    azure_resource_group = {
      resource_id = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg"
    }
    azure_sql_database = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Sql/servers/sqldev01/databases/db01"
    }
    azure_sql_managed_database = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Sql/managedInstances/mi01/databases/midb01"
    }
    azure_sql_managed_instance = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Sql/managedInstances/mi01"
    }
    azure_sql_server = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Sql/servers/sqldev01"
    }
    azure_storage_account = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/sa01"
    }
    azure_storage_container = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/sa01/blobServices/default/containers/c01"
    }
    azure_subscription = {
      resource_id = "/subscriptions/00000000-0000-0000-0000-000000000000"
    }
    azure_user_assigned_managed_identity = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/id01"
    }
    azure_virtual_machine = {
      resource_id = "/subscriptions/0000/resourceGroups/rg/providers/Microsoft.Compute/virtualMachines/vm01"
    }
    bitwarden_organization = {
      organization_id = "...my_organization_id..."
    }
    box_enterprise = {
      resource_id = "...my_resource_id..."
    }
    box_folder = {
      resource_id = "...my_resource_id..."
    }
    calendly_event_type = {
      resource_id = "...my_resource_id..."
    }
    calendly_role = {
      resource_id = "...my_resource_id..."
    }
    clickhouse_console_role = {
      role_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    clickhouse_database = {
      database_name = "my_database"
    }
    clickhouse_table = {
      database_name = "my_database"
      table_name    = "my_table"
    }
    coupa_role = {
      role_id = 999
    }
    cursor_organization = {
      org_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    cursor_origin_repository = {
      repository_name = "acme/rocket"
    }
    custom_connector = {
      can_have_usage_events = false
      remote_resource_id    = "01fa7402-01d8-103b-8deb-5f3a0ab7884"
    }
    databricks_account_service_principal = {
      application_id = "00000000-0000-0000-0000-000000000000"
      resource_id    = "00000000-0000-0000-0000-000000000000"
    }
    databricks_catalog = {
      full_name    = "my_catalog"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    databricks_function = {
      full_name    = "my_catalog.my_schema.my_function"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    databricks_model = {
      full_name    = "my_catalog.my_schema.my_model"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    databricks_schema = {
      full_name    = "my_catalog.my_schema"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    databricks_service = {
      full_name    = "my_catalog.my_schema.my_service"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    databricks_volume = {
      full_name    = "my_catalog.my_schema.my_volume"
      metastore_id = "12345678-1234-1234-1234-123456789012"
    }
    datadog_role = {
      role_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    datastax_astra_role = {
      role_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    devin_organization = {
      org_id = "devin-org-01"
    }
    devin_role = {
      role_id = "devin-role-01"
    }
    docusign_permission_profile = {
      permission_profile_id = "12345"
    }
    gcp_big_query_dataset = {
      dataset_id = "example-dataset-898931321"
      project_id = "example-project-898931321"
    }
    gcp_big_query_table = {
      dataset_id = "example-dataset-898931321"
      project_id = "example-project-898931321"
      table_id   = "example-table-898931321"
    }
    gcp_billing_account = {
      billing_account_id = "billingAccounts/012345-567890-ABCDEF"
    }
    gcp_bucket = {
      bucket_id = "example-bucket-898931321"
    }
    gcp_compute_instance = {
      instance_id = "example-instance-898931321"
      project_id  = "example-project-898931321"
      zone        = "us-central1-a"
    }
    gcp_folder = {
      folder_id = "folder/898931321"
    }
    gcp_gke_cluster = {
      cluster_name = "example-cluster-898931321"
      location     = "us-central1"
      project_id   = "example-project-898931321"
    }
    gcp_organization = {
      organization_id = "organizations/898931321"
    }
    gcp_project = {
      project_id = "example-project-898931321"
    }
    gcp_service_account = {
      email              = "production@project.iam.gserviceaccount.com"
      project_id         = "example-project-898931321"
      service_account_id = 103561576023829460000
    }
    gcp_sql_instance = {
      instance_id = "example-sql-898931321"
      project_id  = "example-project-898931321"
    }
    github_enterprise_role = {
      role_id = 112233
    }
    github_org = {
      org_name = "Opal Security"
    }
    github_org_role = {
      org_name = "...my_org_name..."
      role_id  = 112233
    }
    github_repo = {
      org_name  = "...my_org_name..."
      repo_name = "Opal Security"
    }
    gitlab_project = {
      project_id = 898931321
    }
    google_workspace_role = {
      role_id = "google-workspace-role:01234567890123456"
    }
    grafana_dashboard = {
      dashboard_uid = "dddRTXX"
    }
    grafana_folder = {
      folder_uid = "fffRTXX"
    }
    grafana_role = {
      role_uid = "rrfRTXX"
    }
    hubspot_role = {
      role_id = "12345"
    }
    ilevel_advanced_role = {
      role_name = "IT User"
    }
    jenkins_agent_role = {
      role_name = "...my_role_name..."
    }
    jenkins_global_role = {
      role_name = "...my_role_name..."
    }
    jenkins_item_role = {
      role_name = "...my_role_name..."
    }
    linear_organization = {
      org_id = "df85baa9-0af5-4f28-a5b5-64e4b2ddeedc"
    }
    linear_project = {
      project_id = "58ed91a7-1234-5678-9abc-def012345678"
    }
    miro_board = {
      board_id = "...my_board_id..."
    }
    miro_organization = {
      organization_id = "...my_organization_id..."
    }
    netsuite_role = {
      role_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    okta_app = {
      app_id = "a9dfas0f678asdf67867"
    }
    okta_custom_role = {
      role_id = "a9dfas0f678asdf67867"
    }
    okta_standard_role = {
      role_type = "ORG_ADMIN"
    }
    onelogin_app = {
      resource_id = "...my_resource_id..."
    }
    openai_platform_project = {
      project_id = "proj_abc"
    }
    openai_platform_service_account = {
      project_id         = "proj_abc"
      service_account_id = "svc_acct_abc"
    }
    oracle_fusion_role = {
      role_id = "123e4567-e89b-12d3-a456-426614174000"
    }
    pagerduty_role = {
      role_name = "owner"
    }
    ramp_fund = {
      fund_id = "9abffcf0-dd7d-42f0-b806-ce0502ab6496"
    }
    ramp_role = {
      role = "BUSINESS_USER"
    }
    rippling_department = {
      department_id = "8caed98e-1234-5678-9abc-def012345678"
    }
    salesforce_permission_set = {
      permission_set_id = "0PS5Y090202wOV7WAM"
    }
    salesforce_profile = {
      profile_id      = "0PS5Y090202wOV7WAM"
      user_license_id = "1005Y030081Qb5XJHS"
    }
    salesforce_role = {
      role_id = "0PS5Y090202wOV7WAM"
    }
    slack_organization = {
      organization_id = "E01234567"
    }
    slack_workspace = {
      workspace_id = "T01234567"
    }
    snowflake_database = {
      database_name = "mydatabase"
    }
    snowflake_schema = {
      database_name = "mydatabase"
      schema_name   = "mycatalogschema"
    }
    snowflake_table = {
      database_name = "mydatabase"
      schema_name   = "mycatalogschema"
      table_name    = "myitemstable"
    }
    supabase_organization = {
      organization_slug = "...my_organization_slug..."
    }
    supabase_project = {
      project_ref = "...my_project_ref..."
    }
    tailscale_role = {
      role_name = "admin"
    }
    tailscale_ssh = {
      tag_name = "admin"
    }
    teleport_role = {
      role_name = "admin_role"
    }
    tray_organization = {
      organization_id = "...my_organization_id..."
    }
    tray_workspace = {
      workspace_id = "...my_workspace_id..."
    }
    twingate_resource = {
      resource_id = "UmVzb3VyY2U6MTIzNA=="
    }
    vercel_project = {
      project_id = "prj_xxxxxxxx"
    }
    vercel_role = {
      role_id = "CONTRIBUTOR"
    }
    workday_role = {
      role_id = "123abc456def"
    }
    wrike_user_type = {
      user_type_id = "KX7ZHLVGABCDEFGH"
    }
    zendesk_role = {
      role_id = "12345"
    }
    zoom_license = {
      license_type = "2"
    }
    zoom_role = {
      role_id = "0"
    }
  }
  request_configurations = [
    {
      allow_requests = true
      auto_approval  = false
      condition = {
        group_ids = [
          "1b978423-db0a-4037-a4cf-f79c60cb67b3",
        ]
        opal_script_id = "32acc112-21ff-4669-91c2-21e27683eaa1"
        role_remote_ids = [
          "arn:aws:iam::590304332660:role/AdministratorAccess",
        ]
      }
      disable_scheduled_grants       = false
      disable_skip_level_escalation  = false
      extensions_duration_in_minutes = 120
      max_duration                   = 120
      priority                       = 1
      reason_optional                = false
      recommended_duration           = 120
      request_template_id            = "06851574-e50d-40ca-8c78-f72ae6ab4304"
      require_mfa_to_request         = false
      require_support_ticket         = false
      reviewer_stages = [
        {
          escalation = {
            delay_minutes = 60
            owner_ids = [
              "83ecd8c7-c886-4021-b56d-7e7a3db24f25"
            ]
            user_ids = [
              "e358667e-12e4-4f71-924f-4ddf9ff454f9"
            ]
          }
          opal_script_ids = [
            "1e04a3c9-6a74-4638-8f5c-3cb00524ac6b"
          ]
          operator = "AND"
          owner_ids = [
            "c1fddd27-1944-4f29-a2c5-cd206276bb44"
          ]
          require_admin_approval   = false
          require_manager_approval = false
          service_user_ids = [
            "33dc8511-738b-4cfa-8746-4ed50249ba57"
          ]
        }
      ]
    }
  ]
  require_mfa_to_approve    = false
  require_mfa_to_connect    = false
  requires_forfeit_reason   = false
  resource_type             = "AWS_IAM_ROLE"
  risk_sensitivity_override = "HIGH"
  ticket_propagation = {
    enabled_on_grant      = false
    enabled_on_revocation = false
    ticket_project_id     = "...my_ticket_project_id..."
    ticket_provider       = "LINEAR"
  }
  visibility = "GLOBAL"
  visibility_group_ids = [
    "c20519cc-5d81-4468-891e-3dd6093e4e5e"
  ]
}