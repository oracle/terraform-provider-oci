---
subcategory: "Jms"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_jms_fleet_label"
sidebar_current: "docs-oci-resource-jms-fleet_label"
description: |-
  Provides the Fleet Label resource in Oracle Cloud Infrastructure Jms service
---

# oci_jms_fleet_label
This resource provides the Fleet Label resource in Oracle Cloud Infrastructure Jms service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/jms/latest/Label

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/jms

Creates a label in the specified fleet.


## Example Usage

```hcl
resource "oci_jms_fleet_label" "test_fleet_label" {
	#Required
	display_name = var.fleet_label_display_name
	fleet_id = oci_jms_fleet.test_fleet.id

	#Optional
	description = var.fleet_label_description
	rule_sets {
		#Required
		rules {
			#Required
			attribute = var.fleet_label_rule_sets_rules_attribute
			operator = var.fleet_label_rule_sets_rules_operator
			value = var.fleet_label_rule_sets_rules_value
		}
	}
}
```

## Argument Reference

The following arguments are supported:

* `description` - (Optional) (Updatable) The description of the label. Must not be blank when provided.
* `display_name` - (Required) (Updatable) The name of the label. The name must be unique within the fleet and must not contain a comma. 
* `fleet_id` - (Required) The [OCID](https://docs.cloud.oracle.com/iaas/Content/General/Concepts/identifiers.htm) of the Fleet.
* `rule_sets` - (Optional) (Updatable) The label matching rule sets. If null, this label is manually assigned. 
	* `rules` - (Required) (Updatable) The rules that must be satisfied within the rule set.
		* `attribute` - (Required) (Updatable) The application attribute used by the rule.
		* `operator` - (Required) (Updatable) The operator used by the rule. `GLOB` supports the following wildcards:
			* `*` matches one or more characters.
			* `?` matches exactly one character. 
		* `value` - (Required) (Updatable) The value compared by the rule.


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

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

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Fleet Label
	* `update` - (Defaults to 20 minutes), when updating the Fleet Label
	* `delete` - (Defaults to 20 minutes), when destroying the Fleet Label


## Import

FleetLabels can be imported using the `id`, e.g.

```
$ terraform import oci_jms_fleet_label.test_fleet_label "fleets/{fleetId}/labels/{labelKey}" 
```

