---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_customer_group_config"
sidebar_current: "docs-oci-datasource-capacity_management-occm_customer_group_config"
description: |-
  Provides details about a specific Occm Customer Group Config in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_customer_group_config
This data source provides details about a specific Occm Customer Group Config resource in Oracle Cloud Infrastructure Capacity Management service.

Gets all configuration entries for the customer group associated with the specified compartment.
Each top-level key in the stored configuration is returned as a separate item.
This is a read-only configuration endpoint; the configuration has no separate resource OCID.


## Example Usage

```hcl
data "oci_capacity_management_occm_customer_group_config" "test_occm_customer_group_config" {
	#Required
	compartment_id = var.compartment_id
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Required) The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.


## Attributes Reference

The following attributes are exported:

* `items` - The customer group configuration entries. An empty array indicates that no configuration is stored. 
	* `item` - The top-level key in the stored customer group configuration, such as key1 or key2. 
	* `item_properties` - The complete property object associated with this item in the stored configuration. Property names and nested JSON structures depend on the item. Each value is a string and may contain serialized JSON that clients parse separately. An empty map indicates that no item properties are configured. 

