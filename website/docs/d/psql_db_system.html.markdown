---
subcategory: "Psql"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_psql_db_system"
sidebar_current: "docs-oci-datasource-psql-db_system"
description: |-
  Provides details about a specific Db System in Oracle Cloud Infrastructure Psql service
---

# Data Source: oci_psql_db_system
This data source provides details about a specific Db System resource in Oracle Cloud Infrastructure Psql service.

Gets a database system by identifier.

## Example Usage

```hcl
data "oci_psql_db_system" "test_db_system" {
	#Required
	db_system_id = oci_psql_db_system.test_db_system.id

	#Optional
	excluded_fields = var.db_system_excluded_fields
}
```

## Argument Reference

The following arguments are supported:

* `db_system_id` - (Required) A unique identifier for the database system.
* `excluded_fields` - (Optional) A filter to exclude database configuration when this query parameter is set to OverrideDbConfig.


## Attributes Reference

The following attributes are exported:

* `admin_username` - The database system administrator username.
* `compartment_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment that contains the database system.
* `config_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the configuration associated with the database system.
* `db_version` - The major and minor versions of the database system software.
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
