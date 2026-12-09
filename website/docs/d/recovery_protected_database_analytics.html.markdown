---
subcategory: "Recovery"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_recovery_protected_database_analytics"
sidebar_current: "docs-oci-datasource-recovery-protected_database_analytics"
description: |-
  Provides the list of Protected Database Analytics in Oracle Cloud Infrastructure Recovery service
---

# Data Source: oci_recovery_protected_database_analytics
This data source provides the list of Protected Database Analytics in Oracle Cloud Infrastructure Recovery service.

Returns aggregated metrics, grouped by requested dimensions, for protected databases in a specified compartment.

For example:
`{
  "items": [
    {
      "dimensions": { "protectionPolicyId": "ocid1.policy.silver.." },
      "metricName": "count",
      "value": 21,
      "metadata": { "displayName": "Silver", "retentionDays": 35, "isPredefinedPolicy": true }
    },
    ...
  ]
}`


## Example Usage

```hcl
data "oci_recovery_protected_database_analytics" "test_protected_database_analytics" {

	#Optional
	compartment_id = var.compartment_id
	group_by = var.protected_database_analytic_group_by
	metric_name = var.protected_database_analytic_metric_name
	should_include_deleted = var.protected_database_analytic_should_include_deleted
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Optional) The compartment OCID.
* `group_by` - (Optional) The dimension used to return the aggregated metrics for the protected database. 

	You can group the metrics by the protected database health status (`health`), the real-time data protection status (`isRedoLogsEnabled`), the associated protection policy (`protectionPolicyId`), and the life cycle state (`lifecycleState`).

	If you skip the `groupBy` parameter value, then the API returns a single aggregated value per metric, without grouping. For example, for the `COUNT` metric, it returns the count of protected databases in the specified compartment. 
* `metric_name` - (Optional) The protected database metric. You can specify either one or both of these metric names.

	Allowed values are:
	* `COUNT`
	* `BACKUP_SPACE_USED_IN_GBS` 
* `should_include_deleted` - (Optional) Indicates whether to include protected databases in the `Deleted` lifecycle state in the analytics aggregation.

	If set to `true`, deleted protected databases are included. If set to `false`, deleted protected databases are excluded. 


## Attributes Reference

The following attributes are exported:

* `protected_database_analytics_collection` - The list of protected_database_analytics_collection.

### ProtectedDatabaseAnalytic Reference

The following attributes are exported:

* `items` - An array of aggregated metric entries, with each entry corresponding to a specified `groupBy` dimension, as shown in this example:  ` { "items": [ { "dimensions": { "health": "PROTECTED", "isRedoLogsEnabled": "true" }, "metricName": "count", "value": 14 }, { "dimensions": { "health": "WARNING", "isRedoLogsEnabled": "true" }, "metricName": "count", "value": 2 }, .... ] } ` 
	* `dimensions` - A key value pair that maps the requested `groupBy` dimensions and values. For example:  ` { "health" : "PROTECTED", "isRedoLogsEnabled": "true" } `

		A dimension defines the protected database group properties for which the API returns aggregated metrics. Note: Protected database metrics can be grouped by the protected database health status (`health`),  the real-time data protection status (`isRedoLogsEnabled`), the associated protection policy (`protectionPolicyId`), and the life cycle state (`lifecycleState`). 
	* `metadata` - Additional protection policy information returned when `groupBy` includes `protectionPolicyId`. For example: `{"displayName": "Silver", "retentionDays": 35, "isPredefinedPolicy": true}`. 
		* `display_name` - The display name of the protection policy.
		* `is_predefined_policy` - Whether the protection policy is Oracle-defined.
		* `retention_days` - The number of days the protection policy retains backups.
	* `metric_name` - The name of the protected database metric. The `metricName` parameter defaults to `COUNT` which indicates the total number of protected databases that qualify for the respective dimension.   `BACKUP_SPACE_USED_IN_GBS` indicates the total storage space (in GB) used by protected databases that qualify for the respective dimension. 
	* `value` - The aggregated value of the requested metricName. 

