---
subcategory: "Jms"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_jms_fleet_label"
sidebar_current: "docs-oci-datasource-jms-fleet_label"
description: |-
  Provides details about a specific Fleet Label in Oracle Cloud Infrastructure Jms service
---

# Data Source: oci_jms_fleet_label
This data source provides details about a specific Fleet Label resource in Oracle Cloud Infrastructure Jms service.

Retrieves a label with the specified identifier.

## Example Usage

```hcl
data "oci_jms_fleet_label" "test_fleet_label" {
	#Required
	fleet_id = oci_jms_fleet.test_fleet.id
	label_key = var.fleet_label_label_key
}
```

## Argument Reference

The following arguments are supported:

* `fleet_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Fleet.
* `label_key` - (Required) The unique identifier of the label.


## Attributes Reference

The following attributes are exported:

* `assigned_application_count` - The count of applications assigned to the label.
* `assigned_deployed_application_count` - The count of deployed applications assigned to the label.
* `description` - The description of the label. Must not be blank when provided.
* `display_name` - The name of the label. The name must be unique within the fleet and must not contain a comma. 
* `fleet_id` - The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the fleet that contains the label.
* `label_key` - The UUID unique identifier of the label.
* `rule_sets` - The label matching rule sets. If null, this label is manually assigned. 
	* `rules` - The rules that must be satisfied within the rule set.
		* `attribute` - The application attribute used by the rule.
		* `operator` - The operator used by the rule. `GLOB` supports the following wildcards:
			* `*` matches one or more characters.
			* `?` matches exactly one character. 
		* `value` - The value compared by the rule.
* `time_created` - The creation date and time of the label (formatted according to RFC3339).
* `time_last_modified` - The date and time the label was last modified (formatted according to RFC3339).

