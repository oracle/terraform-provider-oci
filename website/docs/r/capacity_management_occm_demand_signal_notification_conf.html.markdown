---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_notification_conf"
sidebar_current: "docs-oci-resource-capacity_management-occm_demand_signal_notification_conf"
description: |-
  Provides the Occm Demand Signal Notification Conf resource in Oracle Cloud Infrastructure Capacity Management service
---

# oci_capacity_management_occm_demand_signal_notification_conf
This resource provides the Occm Demand Signal Notification Conf resource in Oracle Cloud Infrastructure Capacity Management service.
Api doc link for the resource: https://docs.oracle.com/iaas/api/#/en/occcm/latest/OccmDemandSignalNotificationConf

Example terraform configs related to the resource : https://github.com/oracle/terraform-provider-oci/tree/master/examples/capacity_management

This is a post API to create occm demand signal notification configuration.
compartmentId is the immutable owning compartment or tenancy and is used for authorization.
topicCompartmentId identifies the destination ONS topic's compartment and does not set ownership.


## Example Usage

```hcl
resource "oci_capacity_management_occm_demand_signal_notification_conf" "test_occm_demand_signal_notification_conf" {
	#Required
	compartment_id = var.compartment_id
	notification_type = var.occm_demand_signal_notification_conf_notification_type
	region = var.occm_demand_signal_notification_conf_region
	topic_compartment_id = oci_identity_compartment.test_compartment.id
	topic_id = oci_ons_notification_topic.test_notification_topic.id

	#Optional
	defined_tags = {"foo-namespace.bar-key"= "value"}
	freeform_tags = {"bar-key"= "value"}
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Required) The OCID of the compartment or tenancy that will own this notification configuration. Required for authorization and immutable after creation. This is separate from topicCompartmentId, which identifies the destination ONS topic's compartment. 
* `defined_tags` - (Optional) (Updatable) Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}` 
* `freeform_tags` - (Optional) (Updatable) Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}` 
* `notification_type` - (Required) (Updatable) Notification type

	CAPACITY_AVAILABLE -> Notification about capacity availability changes DELIVERY_SCHEDULE_UPDATES -> Notification about delivery schedule updates DEMAND_SIGNAL_ITEM_UPDATES -> Notifications about demand signal item updates DEMAND_SIGNAL_UPDATES -> Notifications about demand signal updates 
* `region` - (Required) (Updatable) Customer topic region 
* `topic_compartment_id` - (Required) (Updatable) The OCID of the compartment containing the destination ONS topic. This is separate from the notification configuration's owning tenancy. 
* `topic_id` - (Required) (Updatable) Customer topic OCID 


** IMPORTANT **
Any change to a property that does not support update will force the destruction and recreation of the resource with the new property values

## Attributes Reference

The following attributes are exported:

* `compartment_id` - The OCID of the compartment or tenancy owning this notification configuration. Set at creation and immutable. Authorization uses this ownership scope, independently of the destination ONS topic's topicCompartmentId. 
* `defined_tags` - Defined tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"foo-namespace.bar-key": "value"}` 
* `freeform_tags` - Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only. Example: `{"bar-key": "value"}` 
* `id` - OCID of demand signal notification configuration 
* `notification_type` - Notification type

	CAPACITY_AVAILABLE -> Notification about capacity availability changes DELIVERY_SCHEDULE_UPDATES -> Notification about delivery schedule updates DEMAND_SIGNAL_ITEM_UPDATES -> Notifications about demand signal item updates DEMAND_SIGNAL_UPDATES -> Notifications about demand signal updates 
* `region` - Customer topic region 
* `state` - The current lifecycle state of the demand signal notification configuration 
* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}` 
* `time_created` - The time when the demand signal notification configuration was created. 
* `time_updated` - The time when the demand signal notification configuration was last updated. 
* `topic_compartment_id` - The OCID of the compartment containing the destination ONS topic. This is separate from the notification configuration's owning tenancy. 
* `topic_id` - Customer topic OCID 
* `validation_status` - Validation status of the demand signal notification configuration 
* `warning` - Latest error message getting from Oracle Cloud Infrastructure notification service 

## Timeouts

The `timeouts` block allows you to specify [timeouts](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/changing_timeouts) for certain operations:
	* `create` - (Defaults to 20 minutes), when creating the Occm Demand Signal Notification Conf
	* `update` - (Defaults to 20 minutes), when updating the Occm Demand Signal Notification Conf
	* `delete` - (Defaults to 20 minutes), when destroying the Occm Demand Signal Notification Conf


## Import

OccmDemandSignalNotificationConfs can be imported using the `id`, e.g.

```
$ terraform import oci_capacity_management_occm_demand_signal_notification_conf.test_occm_demand_signal_notification_conf "id"
```


The service does not return `topic_compartment_id` when reading a notification configuration. After importing, specify the topic compartment in your Terraform configuration; import cannot recover this input-only field.
