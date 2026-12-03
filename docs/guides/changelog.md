---
page_title: "Changelog"
---

# Changelog

## v1.13.0
* **Breaking Change:** `manifest` in `polaris_azure_exocompute_cluster_attachment` is now sensitive. Mark outputs that
  expose it with `sensitive = true`. See the [v1.13.0 upgrade guide](upgrade_guide_v1.13.0.md).
* **Deprecated:** Customer-managed Azure Exocompute and `polaris_azure_exocompute_cluster_attachment`. RSC no longer
  supports that configuration. See the [v1.13.0 upgrade guide](upgrade_guide_v1.13.0.md).
* Add support for AWS accounts using multiple roles in the `polaris_aws_cnp_artifacts` and `polaris_aws_cnp_permissions`
  data sources, using the new `native_id` field. Given the AWS account ID, the data sources return the roles and
  policies matching the account's trust policies, or the role mode RSC uses for new accounts if it has not been
  onboarded yet. Omitting `native_id` preserves the legacy single-role response.
  See the [v1.13.0 upgrade guide](upgrade_guide_v1.13.0.md). [[docs](../data-sources/aws_cnp_artifacts.md)]
* Add support for the `ARCHIVE` and `COLD` storage tiers in the `storage_tier` field of the
  `polaris_azure_archival_location` resource. [[docs](../resources/azure_archival_location.md)]
* Update the bundled Rubrik Polaris Go SDK to [v1.13.0](https://github.com/rubrikinc/rubrik-polaris-sdk-for-go/releases/tag/v1.13.0).
* Fix a bug in `polaris_azure_exocompute_cluster_attachment` where changing `token_refresh` called the AWS API instead
  of the Azure API.
* Fix a bug in `polaris_gcp_project` where removing `credentials` caused the provider to send an empty service account
  key. Removing the field now leaves the existing key in RSC unchanged.
* Fix a bug in the `polaris_gcp_project` schema version 1 state upgrader where it read Exocompute status instead of
  Cloud Native Protection status and failed for a project without Exocompute.
* Correct the `polaris_gcp_service_account` docs: since v1.10.0, RSC has used the client email in the key as the default
  service account name, not the configured `name`. [[docs](../resources/gcp_service_account.md)]

## v1.12.2
* Fix a bug in `polaris_aws_cloud_cluster` where setting the `cloud_account_id` field in the state failed after the cloud
  cluster was created. The planned value was kept and the error was only logged, except when the provider was run by an
  acceptance test, where the error crashed the provider.

## v1.12.1
* Fix a bug in `polaris_azure_private_container_registry` where updating the resource sent the RSC cloud account ID as
  the Azure app ID, and where the resource was read back as an AWS registry after creation.
* Fix a bug in `polaris_aws_private_container_registry` and `polaris_azure_private_container_registry` where a registry
  removed outside of Terraform was not detected, leaving the resource in state with empty values.

## v1.12.0
* Add support for the Azure Postgres Flexible Server networking, the Azure SQL private DNS zone, the disk encryption
  set and the health check virtual machine name prefix to the `optional_config` block in the `polaris_azure_exocompute`
  resource, using the new `postgres_subnet_id`, `postgres_private_dns_zone_id`, `sql_private_dns_zone_id`,
  `disk_encryption_set_id` and `health_check_vm_name_prefix` fields. The `postgres_subnet_id` and
  `postgres_private_dns_zone_id` fields must be specified together. When one of the new fields is not set, the value in
  RSC is kept, so a value configured using the RSC UI does not replace the Exocompute configuration. Changing one of
  the new fields replaces the Exocompute configuration, like the other fields in the `optional_config` block.
  [[docs](../resources/azure_exocompute.md)]
* Add support for the `ENCRYPTION` permission group for the Exocompute feature in the `polaris_azure_subscription`
  resource and the `polaris_azure_permission_groups` data source. The group lets RSC list the disk encryption sets in the
  subscription, and is used together with the `disk_encryption_set_id` field in the `polaris_azure_exocompute` resource.
  [[docs](../resources/azure_subscription.md)]
* Add support for health checks in the `polaris_aws_exocompute` and `polaris_azure_exocompute` resources, using the new
  `trigger_health_check` field. When the field is `true`, the provider starts an RSC health check after the Exocompute
  configuration is created, or when the field is changed to `true`, and waits for the result. A health check which fails
  or doesn't finish is reported as a warning and the configuration is kept. Changing the field doesn't replace the
  configuration. The resources also get a `timeouts` block, the create and update timeouts default to 60 minutes.
  [[docs](../resources/aws_exocompute.md)] [[docs](../resources/azure_exocompute.md)]
* Add support for the `CLOUD_DISCOVERY` feature in the `polaris_gcp_project` resource and the `polaris_gcp_project` and
  `polaris_gcp_permissions` data sources. Cloud Discovery is the read-only parent of the GCP protection features and has
  the single permission group `BASIC`. It is optional, but when enabled it must outlive the protection features, so the
  provider rejects a plan that removes it from a project that still has one, and removes it last when the project is
  destroyed. Previously, a project with Cloud Discovery enabled, e.g. using the RSC UI, read the feature into the state
  but couldn't declare it, so every plan proposed removing it. Such a project now fails to plan until the feature is
  added to the configuration, see the [v1.12.0 upgrade guide](upgrade_guide_v1.12.0.md).
  [[docs](../resources/gcp_project.md)]
* Improve the `polaris_aws_cnp_permissions` data source to request permissions the same way as the RSC UI. On RSC
  accounts with AWS cloud cost reporting enabled, the data source can return an additional customer managed policy for
  the `CLOUD_COST_REPORT` feature, which RSC adds to AWS accounts with features that accrue AWS spend. See the
  [v1.12.0 upgrade guide](upgrade_guide_v1.12.0.md). [[docs](../data-sources/aws_cnp_permissions.md)]
* Fix a bug in `polaris_azure_exocompute` where creating the resource failed when a private DNS zone was in a different
  subscription than the Exocompute VNet, or when the subnet had blocking network security group rules. RSC only
  reports these as warnings, and the RSC UI lets the user continue past them, so they no longer block creation. All
  other validation failures, such as a delegated subnet or an invalid private DNS zone, still block creation.
  [[docs](../resources/azure_exocompute.md)]
* Fix a bug in `polaris_azure_cloud_cluster` where reading the resource failed with an internal error from
  `azureCcCdmVersions` when RSC reported the cluster region in a different format than the native Azure region name,
  e.g. `GermanyWestCentral` instead of `germanywestcentral`. This caused `terraform plan` to fail during refresh. The
  region is now matched case-insensitively, and the `region` field of the `vm_config` block is used if the region
  reported by RSC still can't be parsed. [[docs](../resources/azure_cloud_cluster.md)]
* Fix a bug in the `polaris_gcp_archival_location` data source where reading an archival location crashed the provider
  when setting the `connection_status` and `region` fields. [[docs](../data-sources/gcp_archival_location.md)]

## v1.11.2
* Update Go version to 1.26.10.
* No longer build the provider for 32-bit ARM on Windows (`windows_arm`). Windows on ARM64 (`windows_arm64`) is still
  built.

## v1.11.1
* Remove the deprecation of `cluster_security_group_id` and `node_security_group_id` in the `polaris_aws_exocompute`
  resource. RSC will continue to support security groups passed in by users, so the fields no longer produce a
  deprecation warning and do not need to be removed from the configuration. [[docs](../resources/aws_exocompute.md)]

## v1.11.0
* Add support for specifying the Shared VPC host project and the GKE pods secondary IP range in the
  `regional_config` block of the `polaris_gcp_exocompute` resource, using the new `host_project_id` and
  `secondary_range_name` fields. [[docs](../resources/gcp_exocompute.md)]
* Add support for the `GCP_BIGQUERY_PROTECTION` and `GCP_BIGQUERY_RESERVATION` features in the `polaris_gcp_project`
  resource. `GCP_BIGQUERY_PROTECTION` enables backup and restore of BigQuery datasets in the project.
  `GCP_BIGQUERY_RESERVATION` designates the project where RSC creates the BigQuery slot reservation it runs BigQuery
  backup and recovery jobs on. Only one project per RSC account can have the reservation feature. BigQuery protection
  must be enabled for the RSC account. [[docs](../resources/gcp_project.md)]
* Add support for the `GCP_BIGQUERY_PROTECTION` and `GCP_BIGQUERY_RESERVATION` features in the
  `polaris_gcp_permissions` data source. `GCP_BIGQUERY_PROTECTION` has the `BASIC` and `EXPORT_AND_RESTORE` permission
  groups, and `GCP_BIGQUERY_RESERVATION` has the `BASIC` permission group.
  [[docs](../data-sources/gcp_permissions.md)]
* Add support for the `GCP_BIGQUERY_OBJECT_TYPE` object type in the `polaris_sla_domain` resource, which is used to
  protect BigQuery datasets. The object type cannot be combined with other object types, requires a
  `backup_location`, and does not support the `archival` block, replication or a minute schedule. The most frequent
  schedule must take a snapshot at least every 7 days. These rules are checked during plan.
  [[docs](../resources/sla_domain.md)]
* Fix a bug in the `polaris_aws_permission_groups` and `polaris_azure_permission_groups` data sources where permission
  groups not supported by the provider were returned, which failed validation when the result was passed to the account
  resources. Only permission groups supported by the provider are now returned. See the
  [v1.11.0 upgrade guide](upgrade_guide_v1.11.0.md). [[docs](../data-sources/aws_permission_groups.md)]

## v1.10.0
* **Breaking Change:** The `timeouts` block in the `polaris_object` data source is now a nested attribute, so a custom
  read timeout is written as `timeouts = { read = "10m" }` instead of `timeouts { read = "10m" }`. This is a result of
  migrating the data source to the Terraform Plugin Framework. See the [v1.10.0 upgrade guide](upgrade_guide_v1.10.0.md).
  [[docs](../data-sources/object.md)]
* **Breaking Change:** The `polaris_object` data source now rejects the `subscription_id`, `org_id` and `project_id`
  fields at plan time when they are set for an `object_type` they do not apply to. Previously these fields were
  silently ignored for other object types. See the [v1.10.0 upgrade guide](upgrade_guide_v1.10.0.md).
  [[docs](../data-sources/object.md)]
* **Breaking Change:** The `polaris_sla_domain` resource now rejects `backup_location` when it is set for object types
  which do not support one. Previously the block was sent as an AWS S3 configuration for any object type, where RSC
  ignored it. See the [v1.10.0 upgrade guide](upgrade_guide_v1.10.0.md). [[docs](../resources/sla_domain.md)]
* **Deprecated:** `cluster_security_group_id` and `node_security_group_id` in the `polaris_aws_exocompute`
  resource. RSC now always creates and manages the Exocompute security groups for RSC managed configurations.
  Existing configurations continue to work, but the fields will be removed in a future release. See the
  [v1.10.0 upgrade guide](upgrade_guide_v1.10.0.md). [[docs](../resources/aws_exocompute.md)]
* Add support for the `CloudNativeTagRule` object type in the `polaris_object` data source, resolving a cloud native
  tag rule to its RSC ID by name for use with the `polaris_sla_domain_assignment` resource.
  [[docs](../data-sources/object.md)]
* Add support for the `AzureSqlManagedInstanceServer` object type in the `polaris_object` data source, resolving an
  Azure SQL Managed Instance server to its RSC ID by name for use with the `polaris_sla_domain_assignment` resource.
  Set `subscription_id` to disambiguate a server name shared across subscriptions.
  [[docs](../data-sources/object.md)]
* No longer require `subscription_id` when `object_type` is `AzureNativeResourceGroup` in the `polaris_object` data
  source. Set it only to disambiguate a resource group name shared across subscriptions.
  [[docs](../data-sources/object.md)]
* Add support for the `AZURE_POSTGRES_FLEXIBLE_SERVER_PROTECTION` feature in the `polaris_azure_permissions` data
  source, which backs up Azure Database for PostgreSQL flexible servers. The feature has the `BASIC` and `RECOVERY`
  permission groups. [[docs](../data-sources/azure_permissions.md)]
* Add support for the `postgres_flexible_server_protection` feature in the `polaris_azure_subscription` resource,
  which enables backup and recovery of Azure Database for PostgreSQL flexible servers. Unlike the other features,
  RSC requires both an Azure resource group and a user-assigned managed identity, and the identity must be in the
  feature's resource group, so those fields are mandatory.
  [[docs](../resources/azure_subscription.md#nested-schema-for-postgres_flexible_server_protection)]
* Add support for the `AzurePostgresFlexibleServer` object type in the `polaris_object` data source, resolving an
  Azure Postgres flexible server to its RSC ID by name for use with the `polaris_sla_domain_assignment` resource.
  Set `subscription_id` to disambiguate a server name shared across subscriptions.
  [[docs](../data-sources/object.md)]
* Add support for the `AZURE_POSTGRES_FLEXIBLE_SERVER_OBJECT_TYPE` object type and the
  `azure_postgres_flexible_server_config` block in the `polaris_sla_domain` resource and data source, allowing an SLA
  Domain to protect Azure Postgres flexible servers and to set the point-in-time restore retention RSC enforces on the
  source server. The object type cannot be combined with other object types and requires a `backup_location`.
  [[docs](../resources/sla_domain.md#nested-schema-for-azure_postgres_flexible_server_config)]
* Add support for the `CLOUD_SQL_PROTECTION` feature in the `polaris_gcp_permissions` data source, which backs up
  Google Cloud SQL instances. The feature has the `BASIC` and `EXPORT_AND_RESTORE` permission groups.
  [[docs](../data-sources/gcp_permissions.md)]
* Add support for the `CLOUD_SQL_PROTECTION` feature in the `polaris_gcp_project` resource, which enables backup and
  in-place restore of Google Cloud SQL instances. Note, RSC runs Cloud SQL archival and archived recovery on
  Exocompute, which additionally requires the `CLOUDSQL` permission group on the `EXOCOMPUTE` feature.
  [[docs](../resources/gcp_project.md)]
* Add support for the `CLOUDSQL` permission group of the `EXOCOMPUTE` and `GCP_SHARED_VPC_HOST` features in the
  `polaris_gcp_permissions` data source. The permission group grants the Private Service Access networking
  permissions and the temporary Cloud SQL instance permissions RSC uses for Cloud SQL archival and archived
  recovery. [[docs](../data-sources/gcp_permissions.md)]
* Add support for the `CLOUDSQL` permission group of the `EXOCOMPUTE` and `GCP_SHARED_VPC_HOST` features in the
  `polaris_gcp_project` resource. Adding the permission group to the `EXOCOMPUTE` feature allows RSC to run Cloud
  SQL archival and archived recovery on Exocompute. Add it to the `GCP_SHARED_VPC_HOST` feature of the host
  project as well when Exocompute uses a VPC network in a shared VPC host project. Cloud SQL protection must be
  enabled for the RSC account, otherwise RSC rejects the permission group.
  [[docs](../resources/gcp_project.md)]
* Add support for the `EXPORT` and `RECOVERY` permission groups in the `CLOUD_NATIVE_S3_PROTECTION` feature in the
  `polaris_aws_account` and `polaris_aws_cnp_account` resources, and in the `polaris_aws_cnp_artifacts` and
  `polaris_aws_cnp_permissions` data sources. `RECOVERY` grants the AWS permissions required to write objects back
  into an existing bucket, and `EXPORT` the permissions required to export an S3 recovery to a newly created target
  bucket. Both require S3 recovery to be enabled for the RSC account.
  [[docs](../resources/aws_cnp_account.md)]
* Fix a bug in the `polaris_sla_domain` resource where an SLA Domain using the
  `AZURE_POSTGRES_FLEXIBLE_SERVER_OBJECT_TYPE` object type could not be created or updated unless the AWS S3 multiple
  backup locations feature was enabled for the RSC account. The `backup_location` was not passed on, failing with an
  error stating that a `backup_location` is required. [[docs](../resources/sla_domain.md)]
* Fix a bug in the `polaris_sla_domain` resource where a V2 (Rubrik-managed) Azure SQL Database or Azure SQL Managed
  Instance SLA Domain would additionally send its `backup_location` as an AWS S3 configuration when the AWS S3
  multiple backup locations feature was not enabled for the RSC account. [[docs](../resources/sla_domain.md)]
* Improve how features are tracked in the `polaris_aws_cnp_account` resource. RSC enables the `CLOUD_COST_REPORT`
  feature on its own for accounts carrying a workload feature which accrues AWS spend, regardless of the feature set
  passed when onboarding. As the feature cannot be declared in the `feature` block, it showed up as a diff removing
  it, which silently disabled cost reporting for the account and came back the next time the features were onboarded.
  Only the features which can be declared are tracked now, on import as well. The same applies to the `features`
  field of the `polaris_aws_cnp_account_attachments` resource. [[docs](../resources/aws_cnp_account.md)]
* Improve how an account is removed by the `polaris_aws_cnp_account` resource. RSC removes an account once its last
  feature is removed, and it does not remove the `CLOUD_COST_REPORT` feature it enables on its own along with the
  features it was enabled for, so cost reporting is now removed explicitly. Previously the account could remain in
  RSC after the resource was destroyed. [[docs](../resources/aws_cnp_account.md)]
* The `polaris_azure_subscription` resource now reads back the name and the principal ID of the user-assigned managed
  identity of the `postgres_flexible_server_protection` feature. Previously the identity was not read back at all,
  leaving both fields empty in state after an import. Note, RSC does not return the region or the resource group name
  of an identity, so those two fields are still not read back. [[docs](../resources/azure_subscription.md)]

## v1.9.1
* New resource added for `polaris_azure_devops_organization` which onboards an Azure DevOps organization to RSC
  using a customer-supplied application (non-OAuth). [[docs](../resources/azure_devops_organization.md)]
* New resource added for `polaris_gcp_cloud_cluster` which creates a Rubrik Cloud Data Management (CDM) cluster
  with elastic storage (CCES) in GCP using RSC. The target GCP project must be onboarded to RSC with the
  `SERVERS_AND_APPS` feature enabled before creating a cloud cluster. The `admin_email` and `admin_password`
  fields are write-only, which requires Terraform v1.11.0 or later.
  [[docs](../resources/gcp_cloud_cluster.md)]
* New data source added for `polaris_azure_devops_script` which generates the Azure DevOps onboarding scripts to run
  against an organization out of band. [[docs](../data-sources/azure_devops_script.md)]
* New data source added for `polaris_azure_devops_organization` which reads an onboarded Azure DevOps organization.
  [[docs](../data-sources/azure_devops_organization.md)]
* New data source added for `polaris_azure_devops_project` which reads an Azure DevOps project.
  [[docs](../data-sources/azure_devops_project.md)]
* New data source added for `polaris_azure_devops_repository` which reads an Azure DevOps repository.
  [[docs](../data-sources/azure_devops_repository.md)]
* New data source added for `polaris_azure_devops_permissions` which returns the permissions RSC requires for an
  Azure DevOps feature and its permission groups, along with the version of each permission group.
  [[docs](../data-sources/azure_devops_permissions.md)]
* New data source added for `polaris_gcp_regions` which returns the GCP regions and their availability zones
  RSC supports for a cloud account, for use with the `polaris_gcp_cloud_cluster` resource.
  [[docs](../data-sources/gcp_regions.md)]
* New list resource added for `polaris_azure_devops_organization` which lists onboarded Azure DevOps organizations
  for discovery and bulk import. [[docs](../list-resources/azure_devops_organization.md)]
* Add support for Multi-AZ resiliency in the `polaris_gcp_cloud_cluster` resource. Set `az_resilient` to true and
  provide a `subnet_az_config` block per availability zone. Requires at least three nodes and a region with at
  least three zones. [[docs](../resources/gcp_cloud_cluster.md)]
* Add support for `use_case` in the `polaris_azure_service_principal` resource, selecting whether the service
  principal is registered for cloud native protection (default) or Azure DevOps. The credentials are stored
  separately per use case. [[docs](../resources/azure_service_principal.md)]
* Add support for the `AzureDevOpsOrganization`, `AzureDevOpsProject` and `AzureDevOpsRepository` object types in
  the `polaris_object` data source, resolving an Azure DevOps object to its RSC ID by name for use with the
  `polaris_sla_domain_assignment` resource. [[docs](../data-sources/object.md)]
* New data source added for `polaris_github_organization` which reads an onboarded GitHub organization.
  [[docs](../data-sources/github_organization.md)]
* New data source added for `polaris_github_repository` which reads a GitHub repository.
  [[docs](../data-sources/github_repository.md)]
* Add support for the `GitHubOrganization` and `GitHubRepository` object types in the `polaris_object` data source,
  resolving a GitHub object to its RSC ID by name for use with the `polaris_sla_domain_assignment` resource.
  [[docs](../data-sources/object.md)]
* Add support for the `GITHUB_OBJECT_TYPE` object type in the `polaris_sla_domain` resource, allowing GitHub objects
  to be protected by an SLA Domain. [[docs](../resources/sla_domain.md)]
* Add support for looking up the `polaris_azure_devops_organization` data source by `name`, in addition to `id` and
  `native_id`. [[docs](../data-sources/azure_devops_organization.md)]
* Refresh the documentation templates for the `polaris_aws_cloud_cluster`, `polaris_azure_cloud_cluster`,
  `polaris_gcp_cloud_cluster`, `polaris_aws_exocompute`, `polaris_cdm_bootstrap`,
  `polaris_cdm_bootstrap_cces_aws`, `polaris_aws_cnp_account`, `polaris_aws_cnp_account_trust_policy` and
  `polaris_sla_domain` resources, and the `polaris_aws_cnp_permissions`,
  `polaris_azure_archival_location` and `polaris_sla_domain` data sources, so that the published
  documentation matches the current schema. These templates hold their schema documentation inline, so it
  does not update automatically. Notably, `admin_email` and `admin_password` on the cloud cluster resources
  are now shown as write-only.

## v1.9.0
* **Breaking Change:** When the `CNP_AZURE_SQL_SLA_REVAMP` feature is enabled, a V2 (Rubrik-managed) Azure SQL
  Database SLA in the `polaris_sla_domain` resource must specify its backup location with a `backup_location` block
  instead of the top-level `archival` block. Accounts without the feature enabled are unaffected. See the
  [v1.9.0 upgrade guide](upgrade_guide_v1.9.0.md).
* New resource added for `polaris_aws_account_managed` which onboards an RSC-managed AWS account (Rubrik-hosted
  BaaS) up to the point of deploying the CloudFormation stack. It validates and registers the account with RSC and
  exports the CloudFormation `template_url` and `stack_name` needed to deploy the RSC cross-account stack with the
  AWS provider. Features and regions are chosen here and default to the full BaaS-supported set when omitted.
  [[docs](../resources/aws_account_managed.md)]
* New resource added for `polaris_aws_account_managed_stack` which completes onboarding of an RSC-managed AWS
  account after its CloudFormation stack has been deployed. It waits for the account's features to connect and
  finishes BaaS onboarding, re-completes onboarding when RSC raises a permission version, and disables the
  account's features on destroy.
  [[docs](../resources/aws_account_managed_stack.md)]
* New data source added for `polaris_objects` which returns every RSC hierarchy object matching a given
  `object_type`, without filtering by name. Only the `AzureNativeResourceGroup` object type is supported so far,
  optionally scoped to a single subscription via `subscription_id`. [[docs](../data-sources/objects.md)]
* Add support for the Azure SQL V1/V2 SLA model in the `polaris_sla_domain` resource and data source, gated on the
  `CNP_AZURE_SQL_SLA_REVAMP` feature: a new `ltr_config` block on `azure_sql_database_config` and
  `azure_sql_managed_instance_config`, and a computed `backup_type` attribute. The Azure SQL Database and Managed
  Instance object types may now be combined in a single SLA. [[docs](../resources/sla_domain.md)]
* Add support for `retain_archive_logs_indefinitely` in the `oracle_config` block of the `polaris_sla_domain`
  resource. [[docs](../resources/sla_domain.md)]
* Fix the description of `host_log_retention_unit` in the `oracle_config` block to document `MINUTES` and `HOURS`
  as valid values. [[docs](../resources/sla_domain.md)]

## v1.8.2
* **Breaking Change:** The `polaris_custom_role` resource now requires the `VIEW_CLUSTER_REFERENCE` permission
  operation to be granted alongside `VIEW_CLUSTER`. RSC automatically adds `VIEW_CLUSTER_REFERENCE` whenever
  `VIEW_CLUSTER` is granted, so granting `VIEW_CLUSTER` alone resulted in perpetual drift. `VIEW_CLUSTER_REFERENCE`
  may still be granted on its own. See the [v1.8.2 upgrade guide](upgrade_guide_v1.8.2.md).
* Fix a bug in the `polaris_data_center_archival_location_amazon_s3` resource where the `cloud_compute_settings`
  block was read from the `archival_proxy_settings` configuration. Specifying an `archival_proxy_settings` block
  caused the provider to crash, and any `cloud_compute_settings` values were silently ignored.

## v1.8.1
* Add support for the `SERVERS_AND_APPS` feature in the `polaris_gcp_project` resource and the `polaris_gcp_project`
  and `polaris_gcp_permissions` data sources. The feature uses the `CLOUD_CLUSTER_ES` permission group and, unlike
  other GCP features, does not use the `BASIC` permission group.
  [[docs](../resources/gcp_project.md)]
* Fix ROLE_CHAINING handling in the `polaris_aws_cnp_account` and `polaris_aws_cnp_account_attachments` resources and
  the `polaris_aws_cnp_permissions` data source. Role-chaining accounts surface the role under the `ROLE_CHAINING`
  artifact key instead of `CROSSACCOUNT`; see the [v1.8.1 upgrade guide](upgrade_guide_v1.8.1.md) for the expected
  one-time diff.

## v1.8.0
* Add support for the `AzureNativeResourceGroup` object type in the `polaris_object` data source. Pair with the
  new `subscription_id` field to resolve an Azure resource group to its RSC ID by `(subscription_id, name)`.
  [[docs](../data-sources/object.md)]
* New data source added for `polaris_aws_permission_groups` which returns the permission groups available for a
  single RSC AWS feature, along with the IAM action statements that each permission group requires. Useful for
  programmatically discovering the available permission groups (for example, the `BASIC` and `RECOVERY` split on
  `RDS_PROTECTION`) at plan time.
  [[docs](../data-sources/aws_permission_groups.md)]
* New data source added for `polaris_azure_permission_groups` which returns the permission groups available for a
  single RSC Azure feature, along with the Azure RBAC actions and data actions each permission group requires.
  Statements are tagged with their scope (`subscription` or `resource_group`) and kind (`action` or
  `data_action`). Useful for programmatically discovering the available permission groups at plan time.
  [[docs](../data-sources/azure_permission_groups.md)]
* Add support for Multi-AZ resiliency in the `polaris_aws_cloud_cluster` and `polaris_azure_cloud_cluster` resources.
  The new `az_resilient` field enables deploying clusters across multiple availability zones, and the new
  `subnet_az_config` block in `vm_config` specifies per-zone subnet mappings.
  [[docs](../resources/aws_cloud_cluster.md)] [[docs](../resources/azure_cloud_cluster.md)]
* Add write-only attributes for `admin_email` and `admin_password` in the `cluster_config` block of the
  `polaris_aws_cloud_cluster` and `polaris_azure_cloud_cluster` resources. The credentials are only consumed during
  initial cluster creation and are no longer persisted to state. Requires Terraform v1.11.0 or later.
  [[docs](../resources/aws_cloud_cluster.md)] [[docs](../resources/azure_cloud_cluster.md)]

## v1.7.1
* **Deprecated:** `features` field in the `polaris_aws_cnp_account_attachments` resource. Permission groups for each
  feature are now read from the cloud account managed by `polaris_aws_cnp_account` when artifacts are registered, so
  this field no longer needs to track them. The field is retained for backwards compatibility and will be removed in
  a future major release. See the [v1.7.1 upgrade guide](upgrade_guide_v1.7.1.md).
* Add support for the `RECOVERY` permission group in the `RDS_PROTECTION` and `CLOUD_NATIVE_DYNAMODB_PROTECTION`
  features in the `polaris_aws_account`, `polaris_aws_cnp_account` and `polaris_aws_cnp_account_attachments`
  resources. `RECOVERY` grants the elevated AWS permissions required to perform recovery operations.

## v1.7.0
* Add Terraform search support for the `polaris_custom_role` resource. Enables `terraform query` to discover custom
  roles in RSC, including roles not managed by Terraform.
* Improve handling of optional retention fields in the object-specific configuration blocks of the
  `polaris_sla_domain` resource (`sap_hana_config`, `db2_config`, `mssql_config`, `oracle_config`, `mongo_config`,
  `managed_volume_config`, `postgres_db_cluster_config`, `mysql_config`, `informix_config`, `gcp_cloud_sql_config`).
  Omitted retention fields are now left out of the API request instead of being sent with empty values.
* Improve state refresh for the `sap_hana_config`, `db2_config`, `oracle_config` and `informix_config` blocks of the
  `polaris_sla_domain` resource. Optional retention unit fields now mirror the schema default when the matching
  duration is unset, and the `storage_snapshot_config` block in `sap_hana_config` is only emitted when it has data.
  This removes spurious diffs after apply.
* Set the default for `log_archival_method` in the `db2_config` block of the `polaris_sla_domain` resource to
  `LOGARCHMETH1`, matching the RSC backend default. Previously, omitting the field produced a drift on subsequent
  plans because the API returned `LOGARCHMETH1` while the schema treated the field as unset.
* Add Terraform search support for the `polaris_user` resource. Enables `terraform query` to discover users in RSC,
  including users not managed by Terraform.
* Add Terraform search support for the `polaris_sso_group` resource. Enables `terraform query` to discover SSO groups
  in RSC, including groups not managed by Terraform. Supports filtering by name and auth domain ID.

## v1.6.3
* New data source added for `polaris_feature_flag` which checks if a feature flag is enabled for the RSC account.
  [[docs](../data-sources/feature_flag.md)]
* Add support for the `ROLE_CHAINING` feature and `role_chaining_account_id` field in the `polaris_aws_cnp_account` and
  `polaris_aws_cnp_account_attachments` resources, and in the `polaris_aws_cnp_permissions` data source.
  [[docs](../resources/aws_cnp_account.md)] [[docs](../resources/aws_cnp_account_attachments.md)]
* Add `frequency` field to the `archival` block in the `polaris_sla_domain` resource. The field allows overriding which
  snapshot frequencies are archived instead of deriving them from the snapshot schedule.
  [[docs](../resources/sla_domain.md)]
* Fix `storage_account_name_prefix` max length validation in the `polaris_azure_archival_location` resource. The limit
  is now 16 characters for `SOURCE_REGION` and 24 characters for `SPECIFIC_REGION`, matching the backend constraints.

## v1.6.2
* Fix managed identity upgrade for the `sql_db_protection` block in the `polaris_azure_subscription` resource. The
  `upgradeFeatureToUseManagedIdentity` function was not including permission groups in the SDK call, causing the Go SDK
  to select the legacy GraphQL query variant. This silently dropped the managed identity details (UMI), bypassing
  backend validation and resulting in subscriptions upgraded to `BACKUP_V2` without the required UMI mapping.
* Read back `user_assigned_managed_identity_name` and `user_assigned_managed_identity_principal_id` from the API during
  `terraform plan` and `terraform apply` for the `sql_db_protection` block. Previously these fields were write-only and
  not refreshed from remote state.
* Require `cloud_discovery` for `polaris_refresh` when discovery onboarding is enabled.
* Poll SLA domain object count before delete for eventual consistency.

## v1.6.1
* Re-release of v1.6.0 due to a GoReleaser bug that caused the v1.6.0 release to fail.

## v1.6.0
* **Breaking Change:** The `permission_groups` field is now required in the `cloud_native_protection` and `exocompute`
  blocks of the `polaris_aws_account` resource. Previously it was optional for these two blocks only. See the
  [Upgrade Guide](upgrade_guide_v1.6.0.md) for migration instructions.
* New resource added for `polaris_sso_group` which creates and manages SSO groups in RSC. Supports assigning roles to
  SSO groups and importing existing groups. [[docs](../resources/sso_group.md)]
* New resource added for `polaris_refresh` which polls until an account or subscription's inventory refresh in RSC is
  newer than a given timestamp. This ensures leaf objects like VMs and EC2 instances are discoverable via
  `polaris_object` after onboarding. [[docs](../resources/refresh.md)]
* New data source added for `polaris_identity_provider` which looks up identity providers configured in RSC by ID or
  name. [[docs](../data-sources/identity_provider.md)]
* New data source added for `polaris_snapshot` which looks up snapshots for RSC workloads using a timestamp filter.
  [[docs](../data-sources/snapshot.md)]
* Add support for the `cloud_discovery` feature in the `polaris_azure_subscription` resource. The feature enables
  Azure Cloud Discovery for the subscription.
* Add support for the `role_chaining` feature in the `polaris_aws_account` resource. The Role Chaining feature enables
  cross-account role chaining and is mutually exclusive with all other features. [[docs](../resources/aws_account.md)]
* Add `role_chaining_account_id` field to the `polaris_aws_account` resource. The field allows referencing the RSC
  cloud account ID of an account with the Role Chaining feature enabled. [[docs](../resources/aws_account.md)]
* Add support for the `EXPORT_POWER_ON`, `EXPORT_POWER_OFF`, `RESTORE` and `DOWNLOAD_FILE` permission groups in the
  `polaris_aws_account` resource for escalation policy support.
* Extend the `polaris_object` data source with support for `AwsNativeEbsVolume`, `AwsNativeEc2Instance`,
  `AwsNativeRdsInstance` and `AzureNativeVirtualMachine` workload types. Workload-level types use server-side filters
  to exclude inactive objects. [[docs](../data-sources/object.md)]
* Add retry logic to the `polaris_object` data source for `AwsNativeAccount` lookups, since newly onboarded accounts
  may not appear in the hierarchy immediately.
* Migrate the `polaris_custom_role`, `polaris_role_assignment` and `polaris_user` resources and the `polaris_role`,
  `polaris_role_template`, `polaris_sso_group` and `polaris_user` data sources to the Terraform Plugin Framework.
* Add SBOM generation in SPDX format to release artifacts.

## v1.5.2
* Add `network_access_type` field to the `polaris_azure_archival_location` resource and data source. The field
  controls the Azure storage account network access type. Possible values are `PRIVATE`, `PUBLIC` and
  `SELECTED_NETWORKS`. When omitted, RSC decides the default. [[docs](../resources/azure_archival_location.md)]
  [[docs](../data-sources/azure_archival_location.md)]

## v1.5.1
* Add `entra_group_id` field to the `polaris_azure_subscription` resource. The `entra_group_id` field can be used to
  configure the Entra ID group used for AKS cluster authentication. The field is tenant-scoped and shared across all
  subscriptions in the same tenant. [[docs](../resources/azure_subscription.md)]

## v1.5.0
* Add `subnet` block to the `polaris_aws_exocompute` resource. The `subnet` block allows specifying a `pod_subnet_id`
  for each cluster subnet. The existing `subnets` field continues to work for configurations that do not require pod
  subnets. [[docs](../resources/aws_exocompute.md)]
* Add support for managing the AWS Outpost account as a separate `polaris_aws_account` resource. The
  `outpost_account_id` and `outpost_account_profile` fields have been made optional.
* Add support for the following feature blocks in the `polaris_aws_account` resource: `cloud_discovery`,
  `cloud_native_archival`, `cloud_native_dynamodb_protection`, `cloud_native_s3_protection`, `kubernetes_protection`,
  `rds_protection`, and `servers_and_apps`. [[docs](../resources/aws_account.md)]
* Add support for the `CLOUD_DISCOVERY` feature in the `polaris_aws_cnp_account` and
  `polaris_aws_cnp_account_attachments` resources, and in the `polaris_aws_cnp_artifacts` and
  `polaris_aws_cnp_permissions` data sources.
* The `cloud_native_protection` feature block has changed from required to optional in the `polaris_aws_account`
  resource.
* Remove the default value from the `cluster_access` field of the `polaris_aws_exocompute` resource. The default value
  would be set, but have no effect, when creating a shared Exocompute configuration.
* Remove the in-place update functionality from the `polaris_aws_exocompute` resource due to API issues. The in-place
  update functionality was only used for the `cluster_access` field. Updating the field now requires the resource to be
  re-created.
* Add support for user-assigned managed identity in the `polaris_azure_subscription` resource for the SQL DB Protection
  feature. The managed identity fields (`user_assigned_managed_identity_name`, `user_assigned_managed_identity_principal_id`,
  `user_assigned_managed_identity_region`, and `user_assigned_managed_identity_resource_group_name`) can be specified
  directly in the `sql_db_protection` block. This is required when using Transparent Data Encryption (TDE) with customer
  managed keys. [[docs](../resources/azure_subscription.md#nested-schema-for-sql_db_protection)]
  directly in the `sql_db_protection` block. These fields are required once the RSC account has the
  `CNP_AZURE_SQL_DB_TDE_CMK_SUPPORT` feature flag enabled for Transparent Data Encryption (TDE) with customer managed keys.
  Specifying these fields before the feature flag is enabled will result in an error. Supports upgrade scenarios where the
  feature flag is enabled on existing SQL DB Protection configurations.
  [[docs](../resources/azure_subscription.md#nested-schema-for-sql_db_protection)]
* Add `workload` and `operation` fields to the `polaris_account` data source. These fields can be used to look up
  operations and workloads for RSC RBAC permissions in custom roles. [[docs](../data-sources/account.md)]
* Update Documentation for `polaris_custom_role` resource to reflect that multiple `hierarchy` blocks are supported
  within a single `permission` block. [[docs](../resources/custom_role.md)]
* Add support for updating the following fields of the `polaris_azure_cloud_cluster` and `polaris_aws_cloud_cluster` resource: 
  `dns_name_servers`,`dns_search_domains`, `ntp_servers`, `cluster_name`, `timezone`, and `location`.

## v1.4.0

**SLA Domain Management:**
* Add `polaris_sla_domain` resource for managing RSC global SLA Domains. The resource supports creating and updating
  SLA domains with frequency, retention, archival, and replication configurations.
  [[docs](../resources/sla_domain.md)]
* Add support for the following object types with specific configurations in SLA domains: vSphere Object, KUPR,
  SAP HANA, Microsoft SQL Server, Db2, Oracle, Mongo, Managed Volume, PostgreSQL, MySQL, NCD, Informix, GCP Cloud SQL,
  Azure SQL Databases, Azure SQL Managed Instance, Azure Blob Storage, AWS RDS, AWS S3, AWS DynamoDB, GCE Instance/Disk,
  Okta, and Microsoft 365.
* Add support for the following object types without specific configurations in SLA domains: Linux and
  Windows Fileset, NAS, Active Directory, AWS EC2/EBS, Nutanix, HyperV, Exchange, VCD, Volume Group,
  OLVM, Cassandra, MongoDB, Azure AD, Azure DevOps, K8S, SnapMirror Cloud, Atlassian Jira, Salesforce,
  Google Workspace, D365, M365 Backup Storage, OpenStack, and Proxmox.
* Add support for `DoNotProtect` SLA assignment to the `polaris_sla_domain_assignment` resource. This explicitly tells
  RSC that a workload should not be protected, even if an inherited SLA would otherwise apply.
  [[docs](../resources/sla_domain_assignment.md)]
* Add support for backup windows in SLA domains to control when snapshots are taken.
* Add support for retention lock in SLA domains. Retention lock ensures that backups cannot be deleted or modified
  before the retention period expires.
* Update `polaris_sla_domain` data source with additional computed fields for archival specifications, and various
  schedule types (daily, hourly, minute, monthly, quarterly, weekly, yearly).
* Fix SLA schedule issues for certain object types.

**Archival and Replication:**
* Add support for replication pairs in the SLA replication specification. This allows configuring replication between
  specific source and target clusters.
* Add support for cascading archival in SLA domains. Cascading archival archives snapshots from a replicated cluster
  instead of directly from the source.
* Add support for cluster archival in SLA domains. This allows archiving snapshots to a CDM cluster archival location.
* Add support for data center archival tiering in SLA domains. This allows configuring tiering settings for data center
  archival locations including instant tiering and intelligent tiering.
* Add `polaris_ncd_archival_location` data source. The data source is used to look up NCD (Native Cloud Data) archival
  locations in RSC. [[docs](../data-sources/ncd_archival_location.md)]
* Add `polaris_data_center_archival_location` data source. The data source is used to look up data center archival
  locations in RSC. [[docs](../data-sources/data_center_archival_location.md)]
* Add `polaris_sla_source_cluster` data source. The data source is used to look up SLA source clusters in RSC.
  [[docs](../data-sources/sla_source_cluster.md)]
* Fix AWS archival location data source query. It is now possible to query existing AWS archival locations by name.

**Cloud Cluster Management:**
* Add `dynamic_scaling` field to the `polaris_aws_cloud_cluster` resource. The `dynamic_scaling` field can be used to
  enable dynamic scaling for the AWS cloud cluster. [[docs](../resources/aws_cloud_cluster.md)]
* Add `delete_cluster` field to the `polaris_aws_cloud_cluster` and `polaris_azure_cloud_cluster` resources. The
  `delete_cluster` field can be used to control whether the cloud cluster is deleted when the resource is destroyed.
  [[docs](../resources/aws_cloud_cluster.md)] [[docs](../resources/azure_cloud_cluster.md)]

**Permissions and Account Management:**
* Add `permission_groups` field to the `polaris_account` data source. The `permission_groups` field is used to look up
  permission groups for RSC features. [[docs](../data-sources/account.md)]
* Improve Azure permission groups for the `polaris_azure_subscription` resource and `polaris_azure_permissions` data
  source to include additional permissions.

**Cloud Exocompute**
* Add support for creating regional Exocompute configurations for GCP when using customer managed networking.
  [[docs](../resources/gcp_exocompute.md)]
* Add support for Azure Exocompute optional configuration. The optional configuration can be used to configure cluster
  tier, cluster access, etc. [[docs](../resources/azure_exocompute.md#nested-schema-for-optional_config)]
* Add support for AWS Exocompute optional configuration. The optional configuration can be used to configure cluster
  access including Private Exocompute. [[docs](../resources/aws_exocompute.md#optional)]

**Maintenance:**
* Update Go version to 1.25.6.
* Update Rubrik Polaris SDK for Go to v1.2.0.

## v1.4.0-beta.5
* Fix AWS archival location data source query. It is now possible to query existing AWS archival locations.

## v1.4.0-beta.4
* Add support for `DoNotProtect` SLA assignment to the `polaris_sla_domain_assignment` resource. This explicitly tells
  RSC that a workload should not be protected, even if an inherited SLA would otherwise apply.
* Add support for the following object types with specific configurations in SLA domains: vSphere Object, KUPR,
  SAP HANA, Microsoft SQL Server, Db2, Oracle, Mongo, Managed Volume, PostgreSQL, MySQL, NCD, Informix and GCP Cloud SQL.
* Add support for the following object types without specific configurations in SLA domains: Linux and
  Windows Fileset, NAS, Active Directory, AWS EC2/EBS, Nutanix, HyperV, Exchange, VCD, Volume Group,
  OLVM, Cassandra, MongoDB, Azure AD, Azure DevOps, K8S, SnapMirror Cloud, Atlassian Jira, Salesforce,
  Google Workspace, D365, M365 Backup Storage, OpenStack, and Proxmox.
* Add `polaris_ncd_archival_location` data source. The data source is used to look up NCD (Native Cloud Data) archival
  locations in RSC. [[docs](../data-sources/ncd_archival_location.md)]
* Add `polaris_dc_archival_location` data source. The data source is used to look up data center archival locations in
  RSC. [[docs](../data-sources/dc_archival_location.md)]
* Add `polaris_sla_source_cluster` data source. The data source is used to look up SLA source clusters in RSC.
  [[docs](../data-sources/sla_source_cluster.md)]
* Add support for retention lock in SLA domains. Retention lock ensures that backups cannot be deleted or modified
  before the retention period expires.
* Add support for replication pairs in the SLA replication specification. This allows configuring replication between
  specific source and target clusters.
* Add support for cascading archival in SLA domains. Cascading archival archives snapshots from a replicated cluster
  instead of directly from the source.
* Add support for cluster archival in SLA domains. This allows archiving snapshots to a CDM cluster archival location.
* Add support for data center archival tiering in SLA domains. This allows configuring tiering settings for data center
  archival locations including instant tiering and intelligent tiering.
* Fix SLA schedule issues for certain object types.

## v1.3.2
* Add `availability_zone` field to the `polaris_azure_cloud_cluster` resource. The `availability_zone` field can be used
  to specify the availability zone for the Azure cloud cluster. [[docs](../resources/azure_cloud_cluster.md)]
* Add support for bootstrapping Azure CCES clusters using user assigned managed identity. The
  `polaris_cdm_bootstrap_cces_azure` resource now supports `storage_account_name`, `storage_account_endpoint_suffix`,
  and `user_assigned_managed_identity_client_id` fields as an alternative to `connection_string`.
  [[docs](../resources/cdm_bootstrap_cces_azure.md)]
* Update Go version to 1.24.11.
* Update Rubrik Polaris SDK for Go to v1.1.13.

## v1.3.1
* Fix a bug in the `polaris_tag_rule` resource where the wrong ID was used when scoping a tag rule to a particular Azure
  subscription.
* Add support for onboarding the Kubernetes Protection RSC feature using the `polaris_aws_cnp_account` resource.

## v1.4.0-beta.1
* Add `polaris_sla_domain` resource for managing RSC global SLA Domains. The resource supports creating and updating
  SLA domains with frequency, retention, archival, and replication configurations.
  [[docs](../resources/sla_domain.md)]
* Add support for the following object types in SLA domains:
  - Azure SQL Databases with instant archival and continuous backup for point-in-time recovery
  - Azure SQL Managed Instance with log backup configuration
  - Azure Blob Storage with backup location configuration
  - AWS RDS with continuous backup for point-in-time recovery (archival supported for PostgreSQL and Aurora PostgreSQL)
  - AWS S3 with backup location configuration
  - AWS DynamoDB with primary backup encryption KMS key and continuous backup configuration
  - GCE Instance/Disk
  - Okta
  - Microsoft 365 (minimum 8 hours SLA, 12 hours or more recommended)
* Add support for backup windows in SLA domains to control when snapshots are taken.
* Update `polaris_sla_domain` data source with additional computed fields for archival specifications, and various
  schedule types (daily, hourly, minute, monthly, quarterly, weekly, yearly).

## v1.3.0
* Add support for GCP custom labels. [[docs](../resources/gcp_custom_labels.md)]
* Add support for GCP archival locations. [[docs](../data-sources/gcp_archival_location.md)]
  [[docs](../resources/gcp_archival_location.md)]
* Add `polaris_gcp_project` data source. [[docs](../data-sources/gcp_project.md)]
* The `id` field of the `polaris_gcp_service_account` resource is now the SHA-256 hash sum of the service account name.
  Note, this is a breaking change if a Terraform configuration expects the `id` field to be the service account name.
* The `credentials` field of the `polaris_gcp_service_account` resource can now be updated without recreating the
  resource.
* The `credentials` field of the `polaris_gcp_service_account` now accepts the credentials both as a file and as a
  base64 encoded string.
* The `credentials` field of the `polaris_gcp_service_account` resource is now marked as sensitive.
* Deprecate the `permissions_hash` field of the `polaris_gcp_service_account` resource. Use the `permissions` field
  of the `feature` block in the `polaris_gcp_project` resource instead.
* The `id` field of the `polaris_gcp_permissions` data source is now the SHA-256 hash sum of all the GCP permissions
  returned.
* Deprecate the `features` field of the `polaris_gcp_permissions` data source. Use the `feature` field instead.
* Deprecate the `hash` field of the `polaris_gcp_permissions` data source. Use the `id` field instead.
* Deprecate the `permissions` field of the `polaris_gcp_permissions` data source. Use the `with_conditions` and
  `without_conditions` fields instead.
* Add `feature` field to the `polaris_gcp_permissions` data source. The `feature` field is used to specify the RSC
  feature and permissions groups to look up the GCP permissions for.
* Add `conditions` field to the `polaris_gcp_permissions` data source. The `conditions` field holds the GCP conditions
  for the `with_conditions` GCP permissions.
* Add `services` field to the `polaris_gcp_permissions` data source. The `services` field holds the GCP services
  required for the RSC feature and permission groups.
* Add `with_conditions` field to the `polaris_gcp_permissions` data source. The `with_conditions` field holds the GCP
  permissions with conditions required for the RSC feature and permission groups.
* Add `without_conditions` field to the `polaris_gcp_permissions` data source. The `without_conditions` field holds the
  GCP permissions without conditions required for the RSC feature and permission groups.
* Deprecate the `cloud_native_protection` field of the `polaris_gcp_project` resource. Use the `feature` field instead.
  Using the `feature` field, setting `name` to `CLOUD_NATIVE_PROTECTION` and `permission_groups` to `BASIC`,
  `EXPORT_AND_RESTORE` and `FILE_LEVEL_RECOVERY` should be equivalent.
* Deprecate the `permissions_hash` field of the `polaris_gcp_project` resource. Use the `permissions` field of the
  `feature` block instead.
* Add `feature` field to the `polaris_gcp_project` resource. The `feature` field is used to specify one or more RSC
  features with permissions groups to onboard the GCP project with.
* The `credentials` field of the `polaris_gcp_project` resource is now marked as optional and sensitive.
* The `credentials` field of the `polaris_gcp_project` now accepts the credentials both as a file and as a base64
  encoded string.
* The `project`, `project_name`, and `project_number` fields of the `polaris_gcp_project` resource are now marked as
  required. Note, this is a breaking change if they are not specified in a Terraform configuration. Use the
  `terraform state show <resource-address>` command to look up the values to add to the configuration.
* Adds `servers_and_apps` field to the `polaris_azure_subscription` resource. The `servers_and_apps` field is used to
  specify the permission groups for the `SERVERS_AND_APPS` feature which is required for provisioning an Azure cloud
  cluster.
* Adds a new resource `polaris_azure_cloud_cluster`. The `polaris_azure_cloud_cluster` resource creates an Azure cloud
  cluster using RSC. [[docs](../resources/azure_cloud_cluster.md)]

## v1.2.1
* Update Go version to 1.24.8.

## v1.2.0
* Add support for the `EXOCOMPUTE_EKS_LAMBDA` role artifact to the `polaris_aws_cnp_account_trust_policy` resource.
* Add support for importing existing resources into Terraform. All resources that support the import workflow has a
  section in the documentation on how to import the resource.
* Change the `id` field of the `polaris_aws_cnp_account_trust_policy` resource to be a combination of the role key and
  the RSC cloud account ID. Note, this is a breaking change if a Terraform configuration expects the `id` field to be
  just the RSC cloud account ID.
* Deprecate the `features` field in the `polaris_aws_cnp_account_trust_policy` resource. The field has no replacement
  and is no longer used by the provider.
* Add `trust_policies` computed field to the `polaris_aws_cnp_account` resource. Whenever the `features` field of the
  `polaris_aws_cnp_account` resource changes, the `trust_policies` field will be updated with the new trust policies.
  The `trust_policies` field can be used instead of the `polaris_aws_cnp_account_trust_policy` resource.
  [[docs](../resources/aws_cnp_account.md#trust_policies)]
* Add support for Data Scanning Cyber Assisted Recovery feature to the `polaris_aws_account` resource.
* Add support for onboarding AWS DynamoDB using the `polaris_aws_cnp_account` resource.
* Add support for managing tag rules for AWS DynamoDB using the `polaris_tag_rule` resource.
* Improve logging by reducing the number of feature flags fetched.

## v1.1.7
* Add support for adding AWS Cloud Cluster with Elastic Storage. [[docs](../resources/aws_cloud_cluster.md)]
* Add support for onboarding the RSC feature `SERVERS_AND_APPS` using the `polaris_cnp_aws_account` resource.
  [[docs](../resources/aws_cnp_account.md)]

## v1.1.6
* Fix a bug in the `polaris_azure_subscription` resource where the wrong mutation was used to update the subscription
  when the subscription was updated to use permission groups and a resource group at the same time.

## v1.1.5
* Add support for creating DSPM, Data Scanning and Outpost features under `polaris_aws_account`.
  [[docs](../resources/aws_account.md)]

## v1.1.4
* Fix a bug where AWS Gov accounts would be erroneously onboarded as standard AWS accounts.

## v1.1.3
* CCES NTP servers can now be specified using a FQDN. Previously they were required to be IP addresses, now both IP
  addresses and FQDN are allowed.

## v1.1.2
* Update documentation for the `polaris_aws_cnp_account` and `polaris_azure_subscription` resources.
* Update documentation for the `polaris_aws_cnp_artifacts`, `polaris_aws_cnp_permissions`, and
  `polaris_azure_permissions` data sources.
* Add missing documentation to the `polaris_sso_group` and `polaris_user` data sources.

## v1.1.1
* Add optional `cluster_node_ip_address` field to CDM resources. The field can be used to specify the IP address of the
  cluster node to connect to. [[docs](../resources/cdm_bootstrap.md)] [[docs](../resources/cdm_bootstrap_cces_aws.md)]
  [[docs](../resources/cdm_bootstrap_cces_azure.md)]

## v1.1.0
* Add `resource_group_name`, `resource_group_region` and `resource_group_tags` fields to the
  `polaris_azure_subscription` resource. These fields can only be used if the `CNP_AZURE_SQL_DB_COPY_BACKUP` feature
  flag has been enabled for the RSC account.
* Fix a bug in the `polaris_aws_account` data source where the cloud account ID was not properly converted to a string
  causing the data source to error out.
* Require user email addresses of the `polaris_user` resources to be all lower case. RSC automatically converts all
  letters to lower case before storing the email addresses.
* Add support for AWS custom tags. [[docs](../resources/aws_custom_tags.md)]
* Add support for Azure custom tags. [[docs](../resources/azure_custom_tags.md)]
* The behavior of the `sdk_auth` field of the `polaris_azure_service_principal` resource has changed. The Azure app name
  is no longer looked up using the Azure AD Graph API. Instead, the app name is generated in a consistent way using the
  Azure app and tenant IDs. This change is made because of the deprecation of the Azure AD Graph API by Microsoft.
* Deprecate the `role_id` field in the `polaris_role_assignment` resource. Use the `role_ids` field instead.
* Deprecate the `user_email` field in the `polaris_role_assignment` resource. Use the `user_id` field with the
  `polaris_user` data source instead.
* Add `sso_group_id` field to the `polaris_role_assignment` resource. The `sso_group_id` field can be used to assign RSC
  roles to an SSO group.
* The `id` field of the `polaris_role_assignment` resource has changed from being the hash of the user email address and
  the role ID to being the user ID or SSO group ID.
* The `id` field of the `polaris_user` resource has changed from being the email address to being the user ID. Note,
  this is a breaking change if a Terraform configuration expects the `id` field be an email address.
* Add `polaris_sso_group` data source. The `polaris_sso_group` data source is used to look up SSO groups in RSC.
  [[docs](../data-sources/sso_group.md)]
* Add `polaris_user` data source. The `polaris_user` data source is used to look up users in RSC.
  [[docs](../data-sources/user.md)]
* Add `polaris_tag_rule` data source and resource. The `polaris_tag_rule` resource is used to create and manage RSC tag
  rules. [[docs](../data-sources/tag_rule.md)]  [[docs](../resources/tag_rule.md)]
* Add `polaris_sla_domain_assignment` resource. The `polaris_sla_domain_assignment` resource is used to assign an SLA
  domain to a workload. [[docs](../resources/sla_domain_assignment.md)]
* Add support for updating the `app_name` and `app_secret` fields of the `polaris_azure_service_principal` resource
  without recreating the resource.
* Add `feature` field to the `polaris_aws_account` data source.
* Add support for looking up an AWS account in RSC using the `polaris_aws_account` data source by the RSC cloud account
  ID.
* Improve CDM resource backwards compatibility. Align the CDM resource state of the RSC provider with the state of the
  older Rubrik (CDM) provider. This simplifies the state migration of Terraform modules switching to the RSC provider.
* Only add AWS subnets with names to the set of subnets. When using AWS Bring Your Own Kubernetes (BYOK) no subnets are
  specified. In this case RSC will return an empty string in the API response.
* Replace `APPROVED` with `ACCEPTED` in the Private Container Registry (PCR) documentation.
* The `polaris_cdm_bootstrap`, `polaris_cdm_bootstrap_cces_aws` and `polaris_cdm_bootstrap_cces_azure` resources now
  captures any status information returned in response to a bootstrap request failing.
* Fix a bug in the `polaris_azure_exocompute` resource where an AWS GraphQL endpoint was incorrectly called when mapping
  an Azure cloud account.
* Add support for registering clusters with RSC using the `polaris_cdm_registration` resource.
  [[docs](../resources/cdm_registration.md)]

## v1.0.0
* Fix a bug in the `polaris_aws_exocompute` resource. The `subnets` field was erroneously populated with subnets even
  when the Exocompute configuration did not contain any subnets.
* Fix a regression in the `polaris_azure_archival_location` data source. An extra level of structure in the RSC response
  caused reading the data source to fail.
* Fix a type conversion error in the `polaris_aws_exocompute` resource. During a prior refactoring, a new type was
  introduced for AWS regions to handle cases where the same region has multiple representations in the GraphQL API.
  This type was not properly converted on all code paths.
* Fix a bug in the `polaris_aws_cnp_permissions` data source where the data source's ID was accidentally calculated for
  the complete set of role keys and not just the specified role key.
* Add the `permissions` field to the `polaris_aws_cnp_account_attachments` resource. The `permissions` field should be
  used with the `id` field of the `polaris_aws_cnp_permissions` data source to trigger an update of the resource
  whenever the permissions changes. This update will move the RSC cloud account from the missing permissions state.
* Add support for Azure Bring Your Own Kubernetes Exocompute, also known as BYOK and customer managed Exocompute.
  [[docs](../resources/azure_exocompute_cluster_attachment.md)]
  [[docs](../resources/azure_private_container_registry.md)]
* Add support for the Cloud Native Blob Protection feature to the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#nested-schema-for-cloud_native_blob_protection)]
* Fix a regression in the cloud native archival location resources. An extra level of structure in the RSC response
  caused resource refreshes to fail.
* Add support for creating data center AWS accounts. [[docs](../resources/data_center_aws_account.md)]
* Add support for creating data center Azure subscriptions. [[docs](../resources/data_center_azure_subscription.md)]
* Add support for creating Amazon S3 data center archival locations.
  [[docs](../resources/data_center_archival_location_amazon_s3.md)]
* Add `polaris_data_center_aws_account` data source. [[docs](../data-sources/data_center_aws_account.md)]
* Add `polaris_data_center_azure_subscription` data source. [[docs](../data-sources/data_center_azure_subscription.md)]
* Add the field `manifest` to the `polaris_aws_exocompute_cluster_attachment` resource. The `manifest` field contains
  a Kubernetes manifest that can be passed to the Kubernetes Terraform provider or `kubectl` to establish a connection
  between the AWS EKS cluster and RSC. [[docs](../resources/aws_exocompute_cluster_attachment.md)]
* Deprecate the `setup_yaml` field in the `polaris_aws_exocompute_cluster_attachment` resource. Use the `manifest` field
  instead.
* The authentication token cache can now be controlled by the `polaris` provider configuration.
* The `credentials` field of the `polaris` provider configuration now accepts, in addition to what it already accepts,
  the content of an RSC service account credentials file.

## v0.9.0
* Update the `polaris_aws_archival_location` resource to support updates of the `bucket_tags` field without recreating
  the resources.
* Add `polaris_aws_account` data source. [[docs](../data-sources/aws_account.md)]
* Add `polaris_azure_subscription` data source. [[docs](../data-sources/azure_subscription.md)]
* Deprecate the `archival_location_id` field in the `polaris_aws_archival_location` data source. Use the `id` field
  instead.
* Deprecate the `archival_location_id` field in the `polaris_azure_archival_location` data source. Use the `id` field
  instead.
* Add the field `setup_yaml` to the `polaris_aws_exocompute_cluster_attachment` resource. The `setup_yaml` field
  contains K8s specs that can be passed to `kubectl` to establish a connection between the AWS EKS cluster and RSC.
  [[docs](../resources/aws_exocompute_cluster_attachment.md)]
* Fix a bug in the AWS feature removal code that causes removal of the `CLOUD_NATIVE_S3_PROTECTION` feature to fail.
* Improve the code that waits for RSC features to be disabled. The code now checks both the status of the job and the
  status of the cloud account.
* Improve the documentation for AWS data sources and resources.
* Update guides.
* Add `polaris_azure_archival_location` data source. [[docs](../data-sources/azure_archival_location.md)]
* Fix a bug in the `polaris_azure_archival_location` resource where the cloud account UUID would be passed to the RSC
  API instead of the Azure subscription UUID when creating an Azure archival location.
* Fix a bug in the `polaris_aws_cnp_account` resource where destroying it would constantly result in an *objects not
  authorized* error.
* Increase the wait time for asynchronous RSC operations to 8.5 minutes.
* Fix an issue with the permissions of subscriptions onboarded using the `polaris_azure_subscription` resource where
  the RSC UI would show the status as "Update permissions" even though the app registration would have all the required
  permissions.
* Move changelog and upgrade guides to guides folder.
* Add support for creating Azure cloud native archival locations. [[docs](../resources/azure_archival_location.md)]
* Fix a bug in the `polaris_aws_exocompute` resource where customer supplied security groups were not validated
  correctly.
* Add support for shared Exocompute to the `polaris_azure_exocompute` resource.
  [[docs](../resources/azure_exocompute.md#host_cloud_account_id)]
* Add the `polaris_account` data source. [[docs](../data-sources/account.md)]
* Add support for the Cloud Native Archival feature to the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#nested-schema-for-cloud_native_archival)]
* Add support for the Cloud Native Archival Encryption feature to the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#nested-schema-for-cloud_native_archival_encryption)]
* Add support for the Azure SQL Database Protection feature to the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#nested-schema-for-sql_db_protection)]
* Add support for the Azure SQL Managed Instance Protection feature to the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#nested-schema-for-sql_mi_protection)]
* Add support for specifying an Azure resource group when onboarding the Cloud Native Archival, Cloud Native Archival
  Encryption, Cloud Native Protection or Exocompute features using the `polaris_azure_subscription` resource.
  [[docs](../resources/azure_subscription.md#optional)]
