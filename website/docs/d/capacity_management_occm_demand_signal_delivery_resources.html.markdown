---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_delivery_resources"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_delivery_resources"
description: |-
  Provides the list of Occm Demand Signal Delivery Resources in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_delivery_resources
This data source provides the list of Occm Demand Signal Delivery Resources in Oracle Cloud Infrastructure Capacity Management service.

List one historical entry per resource in each confirmed supply event. Resource IDs may repeat across events. Resource-specific details are returned in
resourceProperties; its keys vary by resource type and are not filterable. Returned resource and location
details are inspect-safe customer summaries. Filter by demand signal, item, delivery, movement request, region or availability
domain; all supplied filters apply together against saved ownership and attribution. Results are restricted to
persisted customer ownership. Query filters never grant access. Never-enabled customer groups receive
NotAuthorizedOrNotFound. Page tokens bind the query scope and sort order and do not reserve capacity.
Sort by actual timeSupplied, defaulting to DESC; equal values use a stable internal record tie-breaker.
Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
Apply all filters before pagination and bind each supplied bound to continuation tokens. Missing saved supply times return 500; omitting a range preserves the existing view and does not set a default window.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_delivery_resources" "test_occm_demand_signal_delivery_resources" {
	#Required
	compartment_id = var.compartment_id

	#Optional
	availability_domain = var.occm_demand_signal_delivery_resource_availability_domain
	capacity_move_request_id = oci_capacity_management_capacity_move_request.test_capacity_move_request.id
	occm_demand_signal_delivery_id = oci_capacity_management_occm_demand_signal_delivery.test_occm_demand_signal_delivery.id
	occm_demand_signal_id = oci_capacity_management_occm_demand_signal.test_occm_demand_signal.id
	occm_demand_signal_item_id = oci_capacity_management_occm_demand_signal_item.test_occm_demand_signal_item.id
	region = var.occm_demand_signal_delivery_resource_region
	time_supplied_from = var.occm_demand_signal_delivery_resource_time_supplied_from
	time_supplied_to = var.occm_demand_signal_delivery_resource_time_supplied_to
}
```

## Argument Reference

The following arguments are supported:

* `availability_domain` - (Optional) Filter by the exact customer-visible availability domain of the supplied resource.
* `capacity_move_request_id` - (Optional) Filter by the saved capacity movement request identifier.
* `compartment_id` - (Required) The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
* `occm_demand_signal_delivery_id` - (Optional) Filter by the exact demand signal delivery OCID attributed to the supplied resource.
* `occm_demand_signal_id` - (Optional) Filter by the exact saved demand signal OCID, intersecting compartment and all other filters.
* `occm_demand_signal_item_id` - (Optional) A query parameter to filter the list of demand signal items based on it's OCID. 
* `region` - (Optional) Filter by the exact region where the resource became available to the customer.
* `time_supplied_from` - (Optional) Inclusive lower bound on the actual time a resource became available to the customer; match timeSupplied at or after this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. A missing saved timeSupplied is an internal data error and returns 500. Continuation tokens bind both bounds. 
* `time_supplied_to` - (Optional) Inclusive upper bound on the actual time a resource became available to the customer; match timeSupplied at or before this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. A missing saved timeSupplied is an internal data error and returns 500. Continuation tokens bind both bounds. 


## Attributes Reference

The following attributes are exported:

* `occm_demand_signal_delivery_resource_collection` - The list of occm_demand_signal_delivery_resource_collection.

### OccmDemandSignalDeliveryResource Reference

The following attributes are exported:

* `items` - The matching records in this page.
	* `availability_domain` - The customer-visible availability domain where the supplied resource is available, when applicable.
	* `capacity_move_request_id` - The associated saved movement instruction, when one exists.
	* `compartment_id` - The owning customer compartment OCID.
	* `demand_signal_delivery_id` - The demand signal delivery OCID attributed by the confirmed supply.
	* `demand_signal_id` - The exact demand signal OCID fulfilled by this resource.
	* `demand_signal_item_id` - The exact demand signal item OCID fulfilled by this resource.
	* `region` - The authoritative region where the resource became available to the customer.
	* `resource_properties` - The capacity allocation identifier and quantity associated with the confirmed delivery.
		* `capacity_allocation_id` - The capacity allocation identifier reported in the partner execution details.
		* `quantity` - The delivered quantity reported as the partner execution report's top-level quantity.
	* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}` 
	* `time_supplied` - The authoritative date and time the resource became available for use by the customer, in RFC 3339 UTC format. Read DELIVERY_HANDOVER_TIME, which is actual resource availability. Never substitute notification or record receipt time. Missing saved supply time is an internal data error; the API returns 500 rather than substituting another timestamp. 

