---
subcategory: "Jms"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_jms_fleet_labels"
sidebar_current: "docs-oci-datasource-jms-fleet_labels"
description: |-
  Provides the list of Fleet Labels in Oracle Cloud Infrastructure Jms service
---

# Data Source: oci_jms_fleet_labels
This data source provides the list of Fleet Labels in Oracle Cloud Infrastructure Jms service.

Returns a list of labels contained by a fleet.


## Example Usage

```hcl
data "oci_jms_fleet_labels" "test_fleet_labels" {
	#Required
	fleet_id = oci_jms_fleet.test_fleet.id

	#Optional
	compartment_id = var.compartment_id
	display_name = var.fleet_label_display_name
	display_name_contains = var.fleet_label_display_name_contains
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Optional) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the compartment in which to list resources. 
* `display_name` - (Optional) The display name of the label.
* `display_name_contains` - (Optional) Filter labels whose display name contains the given value.
* `fleet_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Fleet.


## Attributes Reference

The following attributes are exported:

* `label_collection` - The list of label_collection.

### FleetLabel Reference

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

