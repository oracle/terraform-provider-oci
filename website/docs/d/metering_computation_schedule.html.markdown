---
subcategory: "Metering Computation"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_metering_computation_schedule"
sidebar_current: "docs-oci-datasource-metering_computation-schedule"
description: |-
  Provides details about a specific Schedule in Oracle Cloud Infrastructure Metering Computation service
---

# Data Source: oci_metering_computation_schedule
This data source provides details about a specific Schedule resource in Oracle Cloud Infrastructure Metering Computation service.

Returns the saved schedule.


## Example Usage

```hcl
data "oci_metering_computation_schedule" "test_schedule" {
	#Required
	schedule_id = oci_metering_computation_schedule.test_schedule.id
}
```

## Argument Reference

The following arguments are supported:

* `schedule_id` - (Required) The schedule unique OCID.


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
