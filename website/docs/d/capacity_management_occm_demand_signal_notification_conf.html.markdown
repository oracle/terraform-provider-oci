---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_notification_conf"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_notification_conf"
description: |-
  Provides details about a specific Occm Demand Signal Notification Conf in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_notification_conf
This data source provides details about a specific Occm Demand Signal Notification Conf resource in Oracle Cloud Infrastructure Capacity Management service.

This is a GET API which gets the detailed information about a specific demand signal notification configuration.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_notification_conf" "test_occm_demand_signal_notification_conf" {
	#Required
	occm_demand_signal_notification_conf_id = oci_capacity_management_occm_demand_signal_notification_conf.test_occm_demand_signal_notification_conf.id
}
```

## Argument Reference

The following arguments are supported:

* `occm_demand_signal_notification_conf_id` - (Required) The OCID of the demand signal notification configuration.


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

