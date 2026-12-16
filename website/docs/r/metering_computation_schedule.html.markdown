---
subcategory: "Metering Computation"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_metering_computation_schedule"
sidebar_current: "docs-oci-resource-metering_computation-schedule"
description: |-
  Provides the Schedule resource in Oracle Cloud Infrastructure Metering Computation service
---

# oci_metering_computation_schedule
This resource provides the Schedule resource in Oracle Cloud Infrastructure Metering Computation service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/usage/latest/Schedule

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/metering_computation

Returns the created schedule.


## Example Usage

### Cost Analysis with an inline query

This example uses `query_properties`. To use a saved Cost Analysis report instead,
replace the entire `query_properties` block with `saved_report_id = var.saved_report_id`;
do not specify both. Cost Analysis schedules must not specify `invoice_id`.

```hcl
resource "oci_metering_computation_schedule" "test_schedule" {
  compartment_id       = var.compartment_id
  name                 = var.schedule_name
  report_type          = "COST_ANALYSIS"
  schedule_recurrences = "DAILY"
  time_scheduled       = var.schedule_time_scheduled
  output_file_format   = "CSV"

  query_properties {
    granularity = "DAILY"
    date_range {
      date_range_type         = "DYNAMIC"
      dynamic_date_range_type = "LAST_7_DAYS"
    }
  }

  result_location {
    bucket        = var.schedule_result_location_bucket
    location_type = "OBJECT_STORAGE"
    namespace     = var.schedule_result_location_namespace
    region        = var.schedule_result_location_region
  }

  # Optional: these settings apply only to CSV output.
  output_options {
    csv {
      should_split_files = true
      row_count          = 1000
    }
  }
}
```

### One-time invoice reconciliation

Set `var.invoice_id` to the billing invoice OCID. Invoice reconciliation schedules
must not specify `query_properties` or `saved_report_id`. For a recurring invoice
schedule, change `schedule_recurrences` to `"EVERY_INVOICE"` and omit `invoice_id`.
Supply `time_scheduled` as an RFC 3339 timestamp in both examples.

```hcl
resource "oci_metering_computation_schedule" "invoice_reconciliation" {
  compartment_id       = var.compartment_id
  name                 = var.invoice_schedule_name
  report_type          = "INVOICE_RECONCILIATION"
  schedule_recurrences = "ONETIME"
  invoice_id           = var.invoice_id
  time_scheduled       = var.schedule_time_scheduled
  output_file_format   = "PARQUET"

  result_location {
    bucket        = var.schedule_result_location_bucket
    location_type = "OBJECT_STORAGE"
    namespace     = var.schedule_result_location_namespace
    region        = var.schedule_result_location_region
  }
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Required) The customer tenancy.
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. See [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"foo-namespace.bar-key": "value"}` 
* `description` - (Optional) (Updatable) The description of the schedule.
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. See [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"bar-key": "value"}` 
* `invoice_id` - (Optional) The OCID of the billing invoice for which to generate the reconciliation report. Required when reportType is INVOICE_RECONCILIATION and scheduleRecurrences is ONETIME. Must not be specified for EVERY_INVOICE or COST_ANALYSIS schedules. 
* `name` - (Required) The unique name of the user-created schedule.
* `output_file_format` - (Optional) (Updatable) Specifies the supported output file format.
* `output_options` - (Optional) (Updatable) Optional output settings, scoped to the selected output file format.
	* `csv` - (Optional) (Updatable) Optional settings that apply when outputFileFormat is CSV.
		* `row_count` - (Optional) (Updatable) Maximum data rows per CSV file. Required when shouldSplitFiles is true.
		* `should_split_files` - (Optional) (Updatable) Whether the CSV output is split into multiple files.
* `query_properties` - (Optional) The query properties.
	* `compartment_depth` - (Optional) The depth level of the compartment.
	* `date_range` - (Required) Static or dynamic date range `dateRangeType`, which corresponds with type-specific characteristics. 
		* `date_range_type` - (Required) Defines whether the schedule date range is STATIC or DYNAMIC.
		* `dynamic_date_range_type` - (Required when date_range_type=DYNAMIC) 
		* `time_usage_ended` - (Required when date_range_type=STATIC) The usage end time.
		* `time_usage_started` - (Required when date_range_type=STATIC) The usage start time.
	* `filter` - (Optional) The filter object for query usage.
	* `granularity` - (Required) The usage granularity. DAILY - Daily data aggregation. MONTHLY - Monthly data aggregation. Allowed values are: DAILY MONTHLY 
	* `group_by` - (Optional) Aggregate the result by. For example: [ "tagNamespace", "tagKey", "tagValue", "service", "skuName", "skuPartNumber", "unit", "compartmentName", "compartmentPath", "compartmentId", "platform", "region", "logicalAd", "resourceId", "tenantId", "tenantName", "invoiceId" ] 
	* `group_by_tag` - (Optional) GroupBy a specific tagKey. Provide the tagNamespace and tagKey in the tag object. Only supports one tag in the list. For example: [ { "namespace": "oracle", "key": "createdBy" ] 
		* `key` - (Optional) The tag key.
		* `namespace` - (Optional) The tag namespace.
		* `value` - (Optional) The tag value.
	* `is_aggregate_by_time` - (Optional) Specifies whether aggregated by time. If isAggregateByTime is true, all usage or cost over the query time period will be added up.
	* `query_type` - (Optional) The query usage type. COST by default if it is missing. Usage - Query the usage data. Cost - Query the cost/billing data. Allowed values are: USAGE COST USAGE_AND_COST 
* `report_type` - (Optional) (Updatable) The scheduled report type. Defaults to COST_ANALYSIS when omitted. COST_ANALYSIS supports ONETIME, DAILY, WEEKLY, and MONTHLY recurrences and must not specify invoiceId. INVOICE_RECONCILIATION supports ONETIME and EVERY_INVOICE recurrences. For INVOICE_RECONCILIATION, invoiceId is required for ONETIME and must not be specified for EVERY_INVOICE. For COST_ANALYSIS, specify exactly one of savedReportId or queryProperties. For INVOICE_RECONCILIATION, queryProperties and savedReportId must not be specified. Requests containing either property are rejected. 
* `result_location` - (Required) (Updatable) The destination where generated report files are uploaded. The destination type is specified by locationType. The report file format is specified by outputFileFormat. 
	* `bucket` - (Required) (Updatable) The name of the bucket where generated report files are uploaded.
	* `location_type` - (Required) (Updatable) The type of destination where generated report files are stored. 
	* `namespace` - (Required) (Updatable) The namespace needed to determine the object storage bucket.
	* `region` - (Required) (Updatable) The destination Object Store Region specified by the customer.
* `saved_report_id` - (Optional) The identifier of the saved Cost Analysis report used by this schedule. For COST_ANALYSIS, specify exactly one of savedReportId or queryProperties. Must not be specified for INVOICE_RECONCILIATION. 
* `schedule_recurrences` - (Required) Specifies the frequency according to when the schedule will be run, in the x-obmcs-recurring-time format described in [RFC 5545 section 3.3.10](https://datatracker.ietf.org/doc/html/rfc5545#section-3.3.10). Supported values are: ONETIME, DAILY, WEEKLY, MONTHLY for COST_ANALYSIS report type. ONETIME and EVERY_INVOICE for INVOICE_RECONCILIATION report type. 
* `time_schedule_ended` - (Optional) (Updatable) The date and time after which no new scheduled runs are created.
* `time_scheduled` - (Required) The date and time of the first time job execution.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `compartment_id` - The customer tenancy.
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. See [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"foo-namespace.bar-key": "value"}` 
* `description` - The description of the schedule.
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. See [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"bar-key": "value"}` 
* `id` - The OCID representing a unique schedule.
* `invoice_id` - The OCID of the billing invoice associated with this schedule. Populated only for INVOICE_RECONCILIATION schedules with ONETIME recurrence. 
* `name` - The unique name of the schedule created by the user.
* `output_file_format` - Specifies the supported output file format.
* `output_options` - Optional output settings, scoped to the selected output file format.
	* `csv` - Optional settings that apply when outputFileFormat is CSV.
		* `row_count` - Maximum data rows per CSV file. Required when shouldSplitFiles is true.
		* `should_split_files` - Whether the CSV output is split into multiple files.
* `query_properties` - The query properties.
	* `compartment_depth` - The depth level of the compartment.
	* `date_range` - Static or dynamic date range `dateRangeType`, which corresponds with type-specific characteristics. 
		* `date_range_type` - Defines whether the schedule date range is STATIC or DYNAMIC.
		* `dynamic_date_range_type` - 
		* `time_usage_ended` - The usage end time.
		* `time_usage_started` - The usage start time.
	* `filter` - The filter object for query usage.
	* `granularity` - The usage granularity. DAILY - Daily data aggregation. MONTHLY - Monthly data aggregation. Allowed values are: DAILY MONTHLY 
	* `group_by` - Aggregate the result by. For example: [ "tagNamespace", "tagKey", "tagValue", "service", "skuName", "skuPartNumber", "unit", "compartmentName", "compartmentPath", "compartmentId", "platform", "region", "logicalAd", "resourceId", "tenantId", "tenantName", "invoiceId" ] 
	* `group_by_tag` - GroupBy a specific tagKey. Provide the tagNamespace and tagKey in the tag object. Only supports one tag in the list. For example: [ { "namespace": "oracle", "key": "createdBy" ] 
		* `key` - The tag key.
		* `namespace` - The tag namespace.
		* `value` - The tag value.
	* `is_aggregate_by_time` - Specifies whether aggregated by time. If isAggregateByTime is true, all usage or cost over the query time period will be added up.
	* `query_type` - The query usage type. COST by default if it is missing. Usage - Query the usage data. Cost - Query the cost/billing data. Allowed values are: USAGE COST USAGE_AND_COST 
* `report_type` - The scheduled report type. COST_ANALYSIS generates reports from a saved Cost Analysis report or inline query properties. INVOICE_RECONCILIATION generates reports using invoice-aware usage data. 
* `result_location` - The destination where generated report files are uploaded. The destination type is specified by locationType. The report file format is specified by outputFileFormat. 
	* `bucket` - The name of the bucket where generated report files are uploaded.
	* `location_type` - The type of destination where generated report files are stored. 
	* `namespace` - The namespace needed to determine the object storage bucket.
	* `region` - The destination Object Store Region specified by the customer.
* `saved_report_id` - The identifier of the saved Cost Analysis report used by this schedule. Populated only for schedules created using a saved report. 
* `schedule_recurrences` - Specifies the frequency according to when the schedule will be run, in the x-obmcs-recurring-time format described in [RFC 5545 section 3.3.10](https://datatracker.ietf.org/doc/html/rfc5545#section-3.3.10). Supported values are: ONETIME, DAILY, WEEKLY, MONTHLY for COST_ANALYSIS report type. ONETIME and EVERY_INVOICE for INVOICE_RECONCILIATION report type. 
* `state` - The schedule lifecycle state.
* `system_tags` - Usage of system tag keys. These predefined keys are scoped to namespaces. See [Resource Tags](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/resourcetags.htm). Example: `{"orcl-cloud.free-tier-retained": "true"}` 
* `time_created` - The date and time the schedule was created.
* `time_next_run` - The date and time of the next job execution.
* `time_schedule_ended` - The date and time after which no new scheduled runs are created. Defaults to one year after timeScheduled when omitted.
* `time_scheduled` - The date and time of the first time job execution.

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Schedule
	* `update` - (Defaults to 20 minutes), when updating the Schedule
	* `delete` - (Defaults to 20 minutes), when destroying the Schedule


## Import

Schedules can be imported using the `id`, e.g.

```
$ terraform import oci_metering_computation_schedule.test_schedule "id"
```
