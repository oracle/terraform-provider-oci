---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_notification_confs"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_notification_confs"
description: |-
  Provides the list of Occm Demand Signal Notification Confs in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_notification_confs
This data source provides the list of Occm Demand Signal Notification Confs in Oracle Cloud Infrastructure Capacity Management service.

Lists notification configurations in the required owning compartment or tenancy, compartmentId.
Authorize INSPECT against compartmentId and return only configurations with that saved ownership.
Other filters, including topicId, intersect with this scope and do not grant access.
topicCompartmentId is the destination topic's compartment, not the configuration's ownership scope.
Configurations have no user-assigned name or displayName, so name-based filtering is not exposed.
Use the topicId filter to select configurations within the required owning compartment.
notificationType describes the events the configuration publishes.
Apply filters before pagination and bind continuation tokens to compartmentId and all supplied filters.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_notification_confs" "test_occm_demand_signal_notification_confs" {
	#Required
	compartment_id = var.compartment_id

	#Optional
	notification_type = var.occm_demand_signal_notification_conf_notification_type
	state = var.occm_demand_signal_notification_conf_state
	topic_id = oci_ons_notification_topic.test_notification_topic.id
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Required) The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
* `notification_type` - (Optional) Filter notification configurations by the notification type.
* `state` - (Optional) Filter notification configurations by lifecycle state. When omitted, return configurations in all lifecycle states. 
* `topic_id` - (Optional) Filter notification configurations by the notification topic OCID.


## Attributes Reference

The following attributes are exported:

* `occm_demand_signal_notification_conf_collection` - The list of occm_demand_signal_notification_conf_collection.

### OccmDemandSignalNotificationConf Reference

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

