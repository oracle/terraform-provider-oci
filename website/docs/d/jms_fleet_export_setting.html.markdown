---
subcategory: "Jms"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_jms_fleet_export_setting"
sidebar_current: "docs-oci-datasource-jms-fleet_export_setting"
description: |-
  Provides details about a specific Fleet Export Setting in Oracle Cloud Infrastructure Jms service
---

# Data Source: oci_jms_fleet_export_setting
This data source provides details about a specific Fleet Export Setting resource in Oracle Cloud Infrastructure Jms service.

Returns export setting for the specified fleet. Deprecated Thu, 30 Sep 2027 08:00:00 GMT

## Example Usage

```hcl
data "oci_jms_fleet_export_setting" "test_fleet_export_setting" {
	#Required
	fleet_id = oci_jms_fleet.test_fleet.id
}
```

## Argument Reference

The following arguments are supported:

* `fleet_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Fleet.


## Attributes Reference

The following attributes are exported:

* `export_data_filters` - Filters applied when exporting data 
	* `application_labels` - List of application labels to filter by exact match 
	* `application_name_contains` - List of application names to filter by partial match 
	* `application_name_equal_to` - List of application names to filter by exact match 
	* `cvss_score_greater_than` - Common Vulnerability Scoring System (CVSS) Score reported by the analysis for each vulnerability per library. 
	* `cvss_score_less_than` - Common Vulnerability Scoring System (CVSS) Score reported by the analysis for each vulnerability per library. 
	* `java_major_versions` - List of Java major versions to filter by 
	* `java_vendors` - List of Java vendors to filter by 
	* `java_versions` - List of Java versions to filter by 
	* `library_name_contains` - List of library names to filter by partial match 
	* `library_name_equal_to` - List of library names to filter by exact match 
	* `security_statuses` - The security statuses of the Java Runtime
	* `vulnerability_key_contains` - List of vulnerability keys to filter by partial match 
	* `vulnerability_key_equal_to` - List of vulnerability keys to filter by exact match 
* `export_duration` - The duration of data to be exported for fleets. 
* `export_frequency` - Schedule at which data will be exported. 
* `export_resources` - Resource to export data associated from the fleets. 
* `export_setting_key` - The internal identifier of the export setting. 
* `fleet_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the fleet. 
* `is_cross_region_acknowledged` - Acknowledgement for cross region target bucket configuration. 
* `is_enabled` - ExportSetting flag to store enabled or disabled status.
* `target_bucket_name` - The name of the bucket where data will be exported. 
* `target_bucket_namespace` - The namespace of the bucket where data will be exported. 
* `target_bucket_region` - The id of the region of the target bucket. 
* `time_created` - The creation date and time of the export setting (formatted according to [RFC3339](https://datatracker.ietf.org/doc/html/rfc3339)). 
* `time_last_modified` - The update date and time of the export setting (formatted according to [RFC3339](https://datatracker.ietf.org/doc/html/rfc3339)). 

