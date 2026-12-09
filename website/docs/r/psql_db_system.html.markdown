---
subcategory: "Psql"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_psql_db_system"
sidebar_current: "docs-oci-resource-psql-db_system"
description: |-
  Provides the Db System resource in Oracle Cloud Infrastructure Psql service
---

# oci_psql_db_system
This resource provides the Db System resource in Oracle Cloud Infrastructure Psql service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/postgresql/latest/DbSystem

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/psql

Creates a new database system.


## Example Usage

```hcl
resource "oci_psql_db_system" "test_db_system" {
	#Required
	compartment_id = var.compartment_id
	db_version = var.db_system_db_version
	display_name = var.db_system_display_name
	network_details {
		#Required
		subnet_id = oci_core_subnet.test_subnet.id

		#Optional
		is_reader_endpoint_enabled = var.db_system_network_details_is_reader_endpoint_enabled
		nsg_ids = var.db_system_network_details_nsg_ids
		primary_db_endpoint_private_ip = var.db_system_network_details_primary_db_endpoint_private_ip
	}
	shape = var.db_system_shape
	storage_details {
		#Required
		is_regionally_durable = var.db_system_storage_details_is_regionally_durable
		system_type = var.db_system_storage_details_system_type

		#Optional
		availability_domain = var.db_system_storage_details_availability_domain
		iops = var.db_system_storage_details_iops
		kms_key_id = oci_kms_key.test_key.id
	}

	#Optional
	allow_major_version_upgrade = false
	config_id = oci_apm_config_config.test_config.id
	credentials {
		#Required for stand alone dbsystem
		#Optional for standby dbsystem
		password_details {
			#Required
			password_type = var.db_system_credentials_password_details_password_type

			#Optional
			password = var.db_system_credentials_password_details_password
			secret_id = oci_vault_secret.test_secret.id
			secret_version = var.db_system_credentials_password_details_secret_version
		}
		username = var.db_system_credentials_username
	}
	defined_tags = {"foo-namespace.bar-key"= "value"}
	description = var.db_system_description
	freeform_tags = {"bar-key"= "value"}
	instance_count = var.db_system_instance_count
	instance_memory_size_in_gbs = var.db_system_instance_memory_size_in_gbs
	instance_ocpu_count = var.db_system_instance_ocpu_count
	instances_details {

		#Optional
		description = var.db_system_instances_details_description
		display_name = var.db_system_instances_details_display_name
		private_ip = var.db_system_instances_details_private_ip
	}
	management_policy {

		#Optional
		autoscaling_policy {
			#Required
			is_enabled = var.db_system_management_policy_autoscaling_policy_is_enabled
			targets {
				#Required
				scaling_target = "READ_REPLICAS"
				capacity {
					#Required
					maximum_count = 5
					minimum_count = 0
				}

				#Optional
				policies {
					policy_type     = "SCHEDULED"
					display_name    = "weekday-readers"
					is_enabled      = true
					target_capacity = 2
					execution_schedule {
						expression = "0 0 14 ? * MON-FRI *"
						timezone   = "UTC"
					}
				}
				policies {
					policy_type  = "THRESHOLD"
					display_name = "cpu-readers"
					is_enabled   = true
					metric {
						name   = "CPU_UTILIZATION"
						source = "PREDEFINED"
					}
					rules {
						direction                    = "SCALE_OUT"
						operator                     = "GTE"
						threshold                    = 80
						adjustment_count             = 1
						evaluation_window_in_seconds = 300
						cool_down_in_seconds         = 300
					}
				}
			}
		}
		backup_policy {

			#Optional
			backup_start = var.db_system_management_policy_backup_policy_backup_start
			copy_policy {
				#Required
				compartment_id = var.compartment_id

				#Optional
				kms_key_ids = var.db_system_management_policy_backup_policy_copy_policy_kms_key_ids
				regions = var.db_system_management_policy_backup_policy_copy_policy_regions
				retention_period = var.db_system_management_policy_backup_policy_copy_policy_retention_period
			}
			days_of_the_month = var.db_system_management_policy_backup_policy_days_of_the_month
			days_of_the_week = var.db_system_management_policy_backup_policy_days_of_the_week
			kind = var.db_system_management_policy_backup_policy_kind
			retention_days = var.db_system_management_policy_backup_policy_retention_days
		}
		maintenance_window_start = var.db_system_management_policy_maintenance_window_start
		pitr_policy {

			#Optional
			kind = var.db_system_management_policy_pitr_policy_kind
			restore_days = var.db_system_management_policy_pitr_policy_restore_days
		}
	}
	odsp_insight_details {
		#Required
		kind = var.db_system_odsp_insight_details_kind

		#Optional
		odsp_insight_list {

			#Optional
			insight_type = var.db_system_odsp_insight_details_odsp_insight_list_insight_type
			retention_period_in_days = var.db_system_odsp_insight_details_odsp_insight_list_retention_period_in_days
		}
	}
	replication_config {

		#Optional
		is_rpo_enforced = var.db_system_replication_config_is_rpo_enforced
		rpo_in_seconds = var.db_system_replication_config_rpo_in_seconds
	}
	source {
		#Required
		source_type = var.db_system_source_source_type

		#Optional
		backup_id = oci_psql_backup.test_backup.id
		db_system_id = oci_psql_db_system.test_db_system.id
		is_having_restore_config_overrides = var.db_system_source_is_having_restore_config_overrides
		primary_db_system_id = oci_psql_db_system.test_db_system.id
		time_to_restore = var.db_system_source_time_to_restore
	}
	system_type = var.db_system_system_type

	# Optional
	patch_operations {
		#Required
		operation = var.db_system_patch_operations_operation
		selection = var.db_system_patch_operations_selection

		#Optional
		value = var.db_system_patch_operations_value
	}
}
```

### Read replica autoscaling

Each `policies` block must contain only fields for its `policy_type`: `execution_schedule` and `target_capacity` for `SCHEDULED`, or `metric` and `rules` for `THRESHOLD`. Both types use `display_name` and `is_enabled`. Fields from the other type are ignored and can cause recurring plan differences.

When enabling `management_policy.autoscaling_policy`, add this block at the resource level so Terraform accepts service-driven instance-count changes:

```hcl
lifecycle {
  ignore_changes = [instance_count]
}
```

`instance_count` still sets the initial total count (primary plus replicas). Terraform continues managing autoscaling policies and replica-capacity bounds. While this rule is present, manual `instance_count` edits are also ignored and `patch_operations` cannot resize replicas.

To return to manual scaling, first apply `is_enabled = false` in `management_policy.autoscaling_policy` while retaining the ignore rule. Once scaling has settled, refresh state, align the configured `instance_count` with the live count, and remove the ignore rule. Then use `instance_count` with matching `patch_operations` for manual changes.

### Major version upgrades

To upgrade an existing database system in place, set `allow_major_version_upgrade = true` and change `db_version` to a higher target major version. The flag must be known to be `true` when Terraform plans the change. If it is omitted, `false`, or unknown at plan time, changing `db_version` retains the existing behavior: Terraform plans to replace the database system.

For a database system using a custom configuration, also set `config_id` to a configuration for the target version. The configuration is applied as part of the upgrade. A database system using a default configuration can omit `config_id`. When supplied, the ID must contain 1–255 characters. OCI validates whether a target configuration is required and whether it is compatible with the target version when the upgrade request is submitted.

```hcl
# Update these arguments in the existing oci_psql_db_system resource.
db_version = "17"

# Allow an in-place upgrade when db_version changes.
allow_major_version_upgrade = true

# Required when the database system currently uses a custom configuration.
config_id = var.target_version_config_id

# Optional operations to run after the upgrade.
upgrade_options = [
  "RUN_POST_UPGRADE_VERIFICATION",
  "RUN_POST_UPGRADE_VACUUM",
]
```

You can leave `allow_major_version_upgrade = true` for subsequent major version upgrades. Changing the flag alone does not upgrade the database system. Downgrades are rejected when the flag is `true`; with the flag omitted or `false`, a lower `db_version` plans replacement. On creation, the database system is provisioned directly at the requested `db_version`, even when the flag is `true`.

Omit `upgrade_options` or set it to `[]` to skip both post-upgrade operations. Each operation runs only when its option is included. These options are used only when `db_version` changes with `allow_major_version_upgrade = true`. Changing `upgrade_options` alone does not trigger an upgrade, and these options are not used when creating or replacing a database system.

## Argument Reference

The following arguments are supported:

* `allow_major_version_upgrade` - (Optional) (Updatable) Whether to allow in-place major version upgrades. Defaults to `false`. When this flag is known to be `true` at plan time, changing `db_version` to a higher major version upgrades the existing database system; a downgrade is rejected. If the flag is omitted, `false`, or unknown, a `db_version` change forces replacement. The flag can remain `true` for subsequent upgrades. Changing the flag alone does not upgrade the database system, and setting it on creation does not run a separate upgrade operation.
* `compartment_id` - (Required) (Updatable) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment that contains the database system.
* `config_id` - (Optional) (Updatable) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the configuration associated with the database system. For an in-place major version upgrade (`allow_major_version_upgrade = true`), **you must specify this field if the database system currently uses a custom configuration**. It may be omitted if the database system currently uses a default configuration. Any configuration specified for an upgrade must be compatible with the target major version and is applied as part of the upgrade.
* `apply_config` - (Optional) Whether a configuration update requires a restart of the database instance or a reload of the configuration. Some configuration changes require a restart of database instances to be applied. Apply config can be passed as `RESTART` or `RELOAD`
* `credentials` - (Optional) Initial database system credentials that the database system will be provisioned with. The password details are not visible on any subsequent operation, such as GET /dbSystems/{dbSystemId}.
	* `password_details` - (Required) Details for the database system password. Password can be passed as `VaultSecretPasswordDetails` or `PlainTextPasswordDetails`.
		* `password` - (Required when password_type=PLAIN_TEXT) The database system password.
		* `password_type` - (Required) The password type.
		* `secret_id` - (Required when password_type=VAULT_SECRET) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the secret where the password is stored.
		* `secret_version` - (Required when password_type=VAULT_SECRET) The secret version of the stored password.
	* `username` - (Required) The database system administrator username.
* `db_version` - (Required) (Conditionally updatable) The major version of the database system software, for example `"17"`. To upgrade an existing database system in place, set a higher major version with `allow_major_version_upgrade = true`. A downgrade with the flag set to `true` is rejected. If the flag is omitted, `false`, or unknown at plan time, changing `db_version` forces replacement. On creation, the database system is provisioned directly at this version.
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `description` - (Optional) (Updatable) A user-provided description of a database system.
* `display_name` - (Required) (Updatable) A user-friendly display name for the database system. Avoid entering confidential information.
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}`
* `instance_count` - (Optional) Total number of database instances to create, including the primary and read replicas. For autoscaling, see [Read replica autoscaling](#read-replica-autoscaling).
* `instance_memory_size_in_gbs` - (Optional) (Updatable) The total amount of memory available to each database instance node, in gigabytes.
* `instance_ocpu_count` - (Optional) (Updatable) The total number of OCPUs available to each database instance node.
* `instances_details` - (Optional) Details of database instances nodes to be created. This parameter is optional. If specified, its size must match `instanceCount`.
	* `description` - (Optional) A user-provided description of the database instance node.
	* `display_name` - (Optional) Display name of the database instance node. Avoid entering confidential information.
	* `private_ip` - (Optional) Private IP in customer subnet that will be assigned to the database instance node. This value is optional. If the IP is not provided, the IP will be chosen from the available IP addresses in the specified subnet.
* `management_policy` - (Optional) (Updatable) PostgreSQL database system management policy update details.
	* `autoscaling_policy` - (Optional) (Updatable) Autoscaling configuration for the database system. Autoscaling evaluates only when this policy and the applicable target policy are enabled. Disabling this policy preserves the configured targets and target policies. The database system reader endpoint must already be enabled or be enabled in the same create or update request before autoscaling can be enabled. When supplied in an update, this object replaces the existing autoscaling configuration. See [Read replica autoscaling](#read-replica-autoscaling) for Terraform lifecycle guidance.
		* `is_enabled` - (Required) (Updatable) Specifies whether autoscaling policy evaluation is enabled for the database system.
		* `targets` - (Required) (Updatable) Autoscaling targets configured for the database system. The service supports the READ_REPLICAS scaling target. 
			* `capacity` - (Required) (Updatable) Minimum and maximum read replica capacity for an autoscaling target. All read replicas, including customer-created replicas, count toward these bounds. The minimum count must not exceed the maximum count. 
				* `maximum_count` - (Required) (Updatable) The maximum read replica capacity used for future autoscaling actions. A database system may already have more read replicas than this value; in that case, autoscaling does not add replicas while the current count is at or above the maximum. Scale-in removes only autoscaling-created replicas and never removes customer-created replicas. 
				* `minimum_count` - (Required) (Updatable) The minimum read replica count for this target. Autoscaling does not scale in below this count.
			* `policies` - (Optional) (Updatable) Threshold and scheduled policies for this target. Each supported metric (`CPU_UTILIZATION` or `DATABASE_CONNECTIONS`) can have one threshold policy. On update, this list replaces the existing policies. Remove all `policies` blocks from the configured target to clear its policies and stop scaling actions.
				* `display_name` - (Required when scaling_target=READ_REPLICAS) (Updatable) A user-friendly name for the autoscaling policy.
				* `execution_schedule` - (Required when policy_type=SCHEDULED) (Updatable) The cron schedule for a point-in-time autoscaling action.
					* `expression` - (Required when policy_type=SCHEDULED) (Updatable) A Quartz cron expression that defines when the scheduled policy fires. 
					* `timezone` - (Applicable when policy_type=SCHEDULED) (Updatable) The IANA time zone identifier used to evaluate the expression. Defaults to UTC on creation. When omitted on update, retains the existing timezone for a policy uniquely matched by type and display name. Specify it explicitly when adding, renaming, or reordering policies that cannot be uniquely matched.
				* `is_enabled` - (Required when scaling_target=READ_REPLICAS) (Updatable) Specifies whether this target policy is evaluated. The policy is effective only when both this value and the parent autoscaling policy's isEnabled value are true. 
				* `metric` - (Required when policy_type=THRESHOLD) (Updatable) A service-defined read replica metric evaluated by a threshold autoscaling policy.
					* `name` - (Required when policy_type=THRESHOLD) (Updatable) The predefined read replica metric evaluated by the threshold policy.
					* `source` - (Required when policy_type=THRESHOLD) (Updatable) The metric source. Currently supports only `PREDEFINED`, meaning a service-defined PostgreSQL metric.
				* `policy_type` - (Required) (Updatable) The type of autoscaling policy: `SCHEDULED` or `THRESHOLD`.
				* `rules` - (Required when policy_type=THRESHOLD) (Updatable) Direction-specific threshold rules for this policy. Exactly one SCALE_OUT rule is required and one SCALE_IN rule is optional. Duplicate directions are not allowed. When both rules are present, the SCALE_IN threshold must be strictly less than the SCALE_OUT threshold. Scheduled policies do not use rules. 
					* `adjustment_count` - (Required when policy_type=THRESHOLD) (Updatable) The number of read replicas to add or remove when this rule fires.
					* `cool_down_in_seconds` - (Applicable when policy_type=THRESHOLD) (Updatable) The direction-specific interval after a successful scaling workflow during which this rule cannot trigger another action. Cooldown in one direction does not block the other direction, and scheduled policies do not use cooldown. 
					* `direction` - (Required when policy_type=THRESHOLD) (Updatable) The direction in which read replica capacity changes when this rule fires.
					* `evaluation_window_in_seconds` - (Applicable when policy_type=THRESHOLD) (Updatable) The duration for which the threshold condition must remain true before the rule is eligible to fire. This duration maps to the Oracle Cloud Infrastructure Monitoring alarm pending duration. 
					* `operator` - (Required when policy_type=THRESHOLD) (Updatable) The comparison applied between the metric value and threshold.
					* `threshold` - (Required when policy_type=THRESHOLD) (Updatable) The metric value at which this rule becomes eligible to fire.
				* `target_capacity` - (Required when policy_type=SCHEDULED) (Updatable) The read replica count applied when this policy fires. The value must be within the target's configured minimumCount and maximumCount, inclusive. 
			* `scaling_target` - (Required) (Updatable) The database system resource dimension that is autoscaled.
	* `backup_policy` - (Optional) (Updatable) PostgreSQL database system backup policy.
		* `backup_start` - (Required when kind=DAILY | MONTHLY | WEEKLY) (Updatable) Hour of the day when the backup starts.
		* `copy_policy` - (Optional) (Updatable) Backup copy details
			* `compartment_id` - (Required) (Updatable) target compartment to place a new backup
			* `kms_key_ids` - (Optional) (Updatable) List of key ids of the remote regions
			* `regions` - (Optional) (Updatable) List of region names of the remote region
			* `retention_period` - (Optional) (Updatable) Retention period in days of the backup copy.
		* `days_of_the_month` - (Required when kind=MONTHLY) (Updatable) Day of the month when the backup should start. To ensure that the backup runs monthly, the latest day of the month that you can use to schedule a backup is the the 28th day.
		* `days_of_the_week` - (Required when kind=WEEKLY) (Updatable) The day of the week that the backup starts.
		* `kind` - (Optional) (Updatable) The kind of backup policy.
		* `retention_days` - (Optional) (Updatable) How many days the data should be stored after the database system deletion.
	* `maintenance_window_start` - (Optional) (Updatable) The start of the maintenance window in UTC.

		This string is of the format: "{day-of-week} {time-of-day}". "{day-of-week}" is a case-insensitive string like "mon", "tue", &c. "{time-of-day}" is the "Time" portion of an RFC3339-formatted timestamp. Any second or sub-second time data will be truncated to zero.
	* `pitr_policy` - (Optional) (Updatable) Point-in-time recovery policy.
		* `kind` - (Optional) (Updatable) The kind of recovery policy.
		* `restore_days` - (Required when kind=STANDARD) (Updatable) The number of days the database system retains backups required for point-in-time recovery.
* `network_details` - (Required) (Updatable) Network details for the database system.
	* `is_reader_endpoint_enabled` - (Optional) (Updatable) Specifies if the reader endpoint is enabled on the dbSystem.
	* `nsg_ids` - (Optional) (Updatable) List of customer Network Security Group [OCIDs](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) associated with the database system.
	* `primary_db_endpoint_private_ip` - (Optional) Private IP in customer subnet. The value is optional. If the IP is not provided, the IP will be chosen from the available IP addresses from the specified subnet.
	* `subnet_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the customer subnet associated with the database system.
* `odsp_insight_details` - (Optional) (Updatable) ODSP Insight details for the database system.
	* `kind` - (Required) (Updatable) Specifies the management of Insight for the dbSystem.
	* `odsp_insight_list` - (Required when kind=ENABLED) (Updatable) List of ODSP Insight and their configurations.
		* `insight_type` - (Required when kind=ENABLED) (Updatable) Type of Insight collected for the database system.
		* `retention_period_in_days` - (Applicable when kind=ENABLED) (Updatable) Retention period for Insight data, in days. Current supported value is 7 days. the system default is 7 days.
* `upgrade_options` - (Optional) (Updatable) List of post-upgrade operations to run when `db_version` changes with `allow_major_version_upgrade = true`. Accepted values are `RUN_POST_UPGRADE_VERIFICATION` and `RUN_POST_UPGRADE_VACUUM`. Verification and vacuum are each skipped unless their option is included. If omitted or empty, both are skipped. Changing this list alone does not trigger an upgrade. These options are not used when creating or replacing a database system.
* `replication_config` - (Optional) (Updatable) Details of the replication configuration that is applicable when database system gets the  PRIMARY_DB_SYSTEM role.

	This configuration does not have any effect on database systems with other roles.
	* `is_rpo_enforced` - (Optional) (Updatable) Specify if Recovery point objective (RPO) enforcement needs to be enabled on the database  system.
	* `rpo_in_seconds` - (Optional) (Updatable) Specifies the Recovery point objective (RPO) in seconds that will be enforced, if the  `isRpoEnforced` flag is true.
* `shape` - (Required) (Updatable) The name of the shape for the database instance node. Use the /shapes API for accepted shapes. Example: `VM.Standard.E4.Flex`

	**Note:** The provider returns the `shape` attribute with the `PostgreSQL.` prefix after reading the DB system, even when an unprefixed shape such as `VM.Standard.E5.Flex` is used in the configuration and plan. Use `trimprefix` if you need the unprefixed shape. For example, to normalize the output in the same module that declares the `oci_psql_db_system` resource:

	```hcl
	output "shape" {
	  description = "Normalized PostgreSQL DB system shape."
	  value       = trimprefix(oci_psql_db_system.this.shape, "PostgreSQL.")
	}
	```

	`trimprefix` removes the prefix when it is present and leaves an already unprefixed value unchanged, so this module output remains in the unprefixed form.
* `patch_operations` - (Optional) (Updatable) Adds or removes read replica instances. Update `instance_count` accordingly and remove `patch_operations` after applying. `instance_count` must not be in `lifecycle.ignore_changes`. Cannot be specified when creating the resource.
	* `operation` - (Required) The operation can be one of these values: `INSERT`, `REMOVE`.
	* `selection` - (Required) In case of `INSERT`, selection is `instances`. In case of `REMOVE`, selection is `instances[?id == '${var.instance_id}']`.
	* `value` - (Required when operation=INSERT) Specify instance details such as displayName, description or privateIp. Example: `{"displayName": "value"}`.
* `apply_change_mode_to_stand_alone` - (Optional) Specify change mode to apply when converting from warm standby to standalone. It can be set to 'IMMEDIATELY' or 'REPLAY_PENDING_UPDATES'. If source.primary_db_system_id is disabled, `REPLAY_PENDING_UPDATES` is used by default.
* `source` - (Optional) The source of the database system.
	* `backup_id` - (Required when source_type=BACKUP) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the database system backup.
	* `db_system_id` - (Required when source_type=POINT_IN_TIME_DB_SYSTEM) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the source database system which will be used to perform point-in-time recovery.
	* `is_having_restore_config_overrides` - (Applicable when source_type=BACKUP) Deprecated. Don't use.
	* `primary_db_system_id` - (Required when source_type=DB_SYSTEM) The [OCID] of the primary database system.
	* `source_type` - (Required) The source descriminator.
	* `time_to_restore` - (Required when source_type=POINT_IN_TIME_DB_SYSTEM) The target point-in-time of the source database system that will be restored, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.

		Point-in-time recovery can only performed in granularity of seconds. Example: `2016-08-25T21:10:29Z`
* `storage_details` - (Required) (Updatable) Storage details of the database system.
	* `availability_domain` - (Optional) Specifies the availability domain of AD-local storage. If `isRegionallyDurable` is set to true, `availabilityDomain` should not be specified. If `isRegionallyDurable` is set to false, `availabilityDomain` must be specified.
	* `iops` - (Applicable when system_type=OCI_OPTIMIZED_STORAGE) (Updatable) Guaranteed input/output storage requests per second (IOPS) available to the database system. Find more about the supported Peformance Tiers [here](https://docs.oracle.com/en-us/iaas/Content/postgresql/performance-tiers.htm).
	* `is_regionally_durable` - (Required) Specifies if the block volume used for the database system is regional or AD-local. If not specified, it will be set to false. If `isRegionallyDurable` is set to true, `availabilityDomain` should not be specified. If `isRegionallyDurable` is set to false, `availabilityDomain` must be specified. 
	* `kms_key_id` - (Optional) (Updatable) The OCID of the Vault service key to assign as the master encryption key for the database system.
	* `system_type` - (Required) Type of the database system.
* `system_type` - (Optional) Type of the database system.
* `state` - (Optional) (Updatable) The target state for the Db System. Could be set to `ACTIVE` or `INACTIVE`.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `admin_username` - The database system administrator username.
* `compartment_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment that contains the database system.
* `config_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the configuration associated with the database system.
* `db_version` - The major version of the database system software.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}`
* `description` - A description of the database system.
* `display_name` - A user-friendly display name for the database system. Avoid entering confidential information.
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}`
* `id` - A unique identifier for the database system. Immutable on creation.
* `instance_count` - Count of instances, or nodes, in the database system.
* `instance_memory_size_in_gbs` - The total amount of memory available to each database instance node, in gigabytes.
* `instance_ocpu_count` - The total number of OCPUs available to each database instance node.
* `instances` - The list of instances, or nodes, in the database system.
	* `availability_domain` - The availability domain in which the database instance node is located.
	* `description` - Description of the database instance node.
	* `display_name` - A user-friendly display name for the database instance node. Avoid entering confidential information.
	* `id` - A unique identifier for the database instance node. Immutable on creation.
	* `lifecycle_details` - A message describing the current state in more detail. For example, can be used to provide actionable information for a resource in Failed state.
	* `state` - The current state of the database instance node.
	* `time_created` - The date and time that the database instance node was created, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2016-08-25T21:10:29.600Z`
	* `time_updated` - The date and time that the database instance node was updated, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2016-08-25T21:10:29.600Z`
* `kerberos_auth_details` - Kerberos Authentication details for the database system.
	* `backup_credentials` - Optional. List of Kerberos Credentials previously configured for the dbsystem. Currently supports only one entry.
		* `keytab_secret_id` - The OCID of the secret where the Kerberos keytab file is stored as base64 text.
		* `keytab_secret_version` - The secret version of the stored Kerberos keytab file.
		* `realm_name` - Kerberos realm name.  https://docs.oracle.com/cd/E36784_01/html/E37126/kplanning-27.html Realm names can consist of any ASCII string. Usually, the realm name is the same as your DNS domain name  except that the realm name is in uppercase. This convention helps differentiate problems with the Kerberos  service from problems with the DNS namespace, while keeping a name that is familiar. You can use any string,  but configuration and maintenance might then require more work. Use realm names that follow the standard  Internet naming structure.
	* `credentials` - List of Kerberos Credentials to be configured for the dbsystem. Currently supports only one entry.
		* `keytab_secret_id` - The OCID of the secret where the Kerberos keytab file is stored as base64 text.
		* `keytab_secret_version` - The secret version of the stored Kerberos keytab file.
		* `realm_name` - Kerberos realm name.  https://docs.oracle.com/cd/E36784_01/html/E37126/kplanning-27.html Realm names can consist of any ASCII string. Usually, the realm name is the same as your DNS domain name  except that the realm name is in uppercase. This convention helps differentiate problems with the Kerberos  service from problems with the DNS namespace, while keeping a name that is familiar. You can use any string,  but configuration and maintenance might then require more work. Use realm names that follow the standard  Internet naming structure.
	* `kind` - Specifies the management of Kerberos Authentication for the dbSystem.
* `lifecycle_details` - A message describing the current state in more detail. For example, can be used to provide actionable information for a resource in Failed state.
* `management_policy` - PostgreSQL database system management policy.
	* `autoscaling_policy` - Autoscaling configuration for the database system. Autoscaling evaluates only when this policy and the applicable target policy are enabled. Disabling this policy preserves the configured targets and target policies. The database system reader endpoint must already be enabled or be enabled in the same create or update request before autoscaling can be enabled. When supplied in an update, this object replaces the existing autoscaling configuration. 
		* `is_enabled` - Specifies whether autoscaling policy evaluation is enabled for the database system.
		* `targets` - Autoscaling targets configured for the database system. The service supports the READ_REPLICAS scaling target. 
			* `capacity` - Minimum and maximum read replica capacity for an autoscaling target. All read replicas, including customer-created replicas, count toward these bounds. The minimum count must not exceed the maximum count. 
				* `maximum_count` - The maximum read replica capacity used for future autoscaling actions. A database system may already have more read replicas than this value; in that case, autoscaling does not add replicas while the current count is at or above the maximum. Scale-in removes only autoscaling-created replicas and never removes customer-created replicas. 
				* `minimum_count` - The minimum read replica count for this target. Autoscaling does not scale in below this count.
			* `policies` - Threshold and scheduled policies for this target. Each supported metric (`CPU_UTILIZATION` or `DATABASE_CONNECTIONS`) can have one threshold policy. On update, this list replaces the existing policies. An empty list removes all policies for the target and causes no scaling actions.
				* `display_name` - A user-friendly name for the autoscaling policy.
				* `execution_schedule` - (`SCHEDULED` only) The cron schedule for a point-in-time autoscaling action.
					* `expression` - A Quartz cron expression that defines when the scheduled policy fires. 
					* `timezone` - The IANA time zone identifier used to evaluate the expression. The default is UTC. 
				* `is_enabled` - Specifies whether this target policy is evaluated. The policy is effective only when both this value and the parent autoscaling policy's isEnabled value are true. 
				* `metric` - (`THRESHOLD` only) A service-defined read replica metric evaluated by a threshold autoscaling policy.
					* `name` - The predefined read replica metric evaluated by the threshold policy.
					* `source` - The metric source. Currently supports only `PREDEFINED`, meaning a service-defined PostgreSQL metric.
				* `policy_type` - The type of autoscaling policy: `SCHEDULED` or `THRESHOLD`.
				* `rules` - (`THRESHOLD` only) Direction-specific threshold rules for this policy. Exactly one SCALE_OUT rule is required and one SCALE_IN rule is optional. Duplicate directions are not allowed. When both rules are present, the SCALE_IN threshold must be strictly less than the SCALE_OUT threshold. Scheduled policies do not use rules.
					* `adjustment_count` - The number of read replicas to add or remove when this rule fires.
					* `cool_down_in_seconds` - The direction-specific interval after a successful scaling workflow during which this rule cannot trigger another action. Cooldown in one direction does not block the other direction, and scheduled policies do not use cooldown. 
					* `direction` - The direction in which read replica capacity changes when this rule fires.
					* `evaluation_window_in_seconds` - The duration for which the threshold condition must remain true before the rule is eligible to fire. This duration maps to the Oracle Cloud Infrastructure Monitoring alarm pending duration. 
					* `operator` - The comparison applied between the metric value and threshold.
					* `threshold` - The metric value at which this rule becomes eligible to fire.
				* `target_capacity` - (`SCHEDULED` only) The read replica count applied when this policy fires. The value must be within the target's configured minimumCount and maximumCount, inclusive.
			* `scaling_target` - The database system resource dimension that is autoscaled.
	* `backup_policy` - PostgreSQL database system backup policy.
		* `backup_start` - Hour of the day when the backup starts.
		* `copy_policy` - Backup copy details
			* `compartment_id` - target compartment to place a new backup
			* `kms_key_ids` - List of key ids of the remote regions
			* `regions` - List of region names of the remote region
			* `retention_period` - Retention period in days of the backup copy.
		* `days_of_the_month` - Day of the month when the backup should start. To ensure that the backup runs monthly, the latest day of the month that you can use to schedule a backup is the the 28th day.
		* `days_of_the_week` - The day of the week that the backup starts.
		* `kind` - The kind of backup policy.
		* `retention_days` - How many days the data should be stored after the database system deletion.
	* `maintenance_window_start` - The start of the maintenance window.
	* `pitr_policy` - Point-in-time recovery policy.
		* `kind` - The kind of recovery policy.
		* `restore_days` - The number of days the database system retains backups required for point-in-time recovery.
* `network_details` - Network details for the database system.
	* `is_reader_endpoint_enabled` - Specifies if the reader endpoint is enabled on the dbSystem.
	* `nsg_ids` - List of customer Network Security Group [OCIDs](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) associated with the database system.
	* `primary_db_endpoint_private_ip` - Private IP in customer subnet. The value is optional. If the IP is not provided, the IP will be chosen from the available IP addresses from the specified subnet.
	* `subnet_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the customer subnet associated with the database system.
* `odsp_insight_details` - ODSP Insight details for the database system.
	* `kind` - Specifies the management of Insight for the dbSystem.
	* `odsp_insight_list` - List of ODSP Insight and their configurations.
		* `insight_type` - Type of Insight collected for the database system.
		* `retention_period_in_days` - Retention period for Insight data, in days. Current supported value is 7 days. the system default is 7 days.
* `replication_config` - Replication configuration that is applicable on database systems with the PRIMARY_DB_SYSTEM  role.

	This configuration does not have any effect on database systems with other roles.
	* `is_rpo_enforced` - Specifies if Recovery point objective (RPO) enforcement is enabled on the database system.
	* `rpo_in_seconds` - Specifies the Recovery point objective (RPO) in seconds that will be enforced, if the  `isRpoEnforced` flag is true.
* `shape` - The name of the shape for the database instance. Example: `VM.Standard.E4.Flex`
* `source` - The source of the database system.
	* `backup_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the database system backup.
	* `db_system_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the source database system which will be used to perform point-in-time recovery.
	* `is_having_restore_config_overrides` - Deprecated. Don't use.
	* `primary_db_system_id` - The [OCID] of the primary database system.
	* `source_type` - The source descriminator.
	* `time_to_restore` - The target point-in-time of the source database system that will be restored, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.

		Point-in-time recovery can only performed in granularity of seconds. Example: `2016-08-25T21:10:29Z`
* `state` - The current state of the database system.
* `storage_details` - Storage details of the database system.
	* `availability_domain` - Specifies the availability domain of AD-local storage. If `isRegionallyDurable` is set to true, `availabilityDomain` should not be specified. If `isRegionallyDurable` is set to false, `availabilityDomain` must be specified.
	* `iops` - Guaranteed input/output storage requests per second (IOPS) available to the database system.
	* `is_regionally_durable` - Specifies if the block volume used for the database system is regional or AD-local. If not specified, it will be set to false. If `isRegionallyDurable` is set to true, `availabilityDomain` should not be specified. If `isRegionallyDurable` is set to false, `availabilityDomain` must be specified. 
	* `kms_key_id` - The OCID of the Vault service key to assign as the master encryption key for the database system.
	* `system_type` - Type of the database system.
* `system_role` - Type of the database system.
* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}`
* `system_type` - Type of the database system.
* `time_created` - The date and time that the database system was created, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2016-08-25T21:10:29.600Z`
* `time_updated` - The date and time that the database system was updated, expressed in [RFC 3339](https://tools.ietf.org/rfc/rfc3339) timestamp format.  Example: `2016-08-25T21:10:29.600Z`

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 1 hour), when creating the Db System
	* `update` - (Defaults to 1 hour), when updating the Db System
	* `delete` - (Defaults to 1 hour), when destroying the Db System


## Import

DbSystems can be imported using the `id`, e.g.

```
$ terraform import oci_psql_db_system.test_db_system "id"
```
