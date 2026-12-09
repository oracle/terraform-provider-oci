---
subcategory: "Data Safe"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_data_safe_audit_trail_trail_deviations"
sidebar_current: "docs-oci-datasource-data_safe-audit_trail_trail_deviations"
description: |-
  Provides the list of Audit Trail Trail Deviations in Oracle Cloud Infrastructure Data Safe service
---

# Data Source: oci_data_safe_audit_trail_trail_deviations
This data source provides the list of Audit Trail Trail Deviations in Oracle Cloud Infrastructure Data Safe service.

Gets differences between the target database group audit trail intent and target-level audit trail state or configuration.

## Example Usage

```hcl
data "oci_data_safe_audit_trail_trail_deviations" "test_audit_trail_trail_deviations" {
	#Required
	audit_trail_id = oci_data_safe_audit_trail.test_audit_trail.id

	#Optional
	deviation_type = var.audit_trail_trail_deviation_deviation_type
	target_database_id = oci_data_safe_target_database.test_target_database.id
}
```

## Argument Reference

The following arguments are supported:

* `audit_trail_id` - (Required) The OCID of the audit trail.
* `deviation_type` - (Optional) An optional filter to return trail deviations matching the specified deviation type.
* `target_database_id` - (Optional) An optional filter to return trail deviations for the specified target database.


## Attributes Reference

The following attributes are exported:

* `trail_deviation_collection` - The list of trail_deviation_collection.

### AuditTrailTrailDeviation Reference

The following attributes are exported:

* `items` - Array of trail deviation summaries.
	* `deviation_items` - The list of deviations detected for the target database audit trail.
		* `audit_collection_start_time` - The effective audit collection start time on the target database audit trail, in the format defined by RFC3339.
		* `audit_collection_start_time_sources` - The OCIDs of the target database group audit trails whose intent matches the effective audit collection start time.
		* `auto_purge_sources` - The OCIDs of the target database group audit trails whose intent matches the effective auto purge setting.
		* `can_update_last_archive_time_on_target` - Indicates whether Data Safe updates the last archive time on the target database.
		* `deviation_details` - Details about the deviation.
		* `deviation_type` - The type of deviation detected for the target database audit trail.
		* `is_auto_purge_enabled` - Indicates whether auto purge is enabled on the target database audit trail.
		* `status` - The effective status of the target database audit trail.
		* `status_sources` - The OCIDs of the target database group audit trails whose intent matches the effective audit trail status.
		* `update_last_archive_time_sources` - The OCIDs of the target database group audit trails whose intent matches the effective last archive time update setting.
	* `target_audit_trail_id` - The OCID of the target database audit trail.
	* `target_database_id` - The OCID of the target database.

