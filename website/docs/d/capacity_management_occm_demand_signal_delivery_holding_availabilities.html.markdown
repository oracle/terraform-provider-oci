---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_delivery_holding_availabilities"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_delivery_holding_availabilities"
description: |-
  Provides the list of Occm Demand Signal Delivery Holding Availabilities in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_delivery_holding_availabilities
This data source provides the list of Occm Demand Signal Delivery Holding Availabilities in Oracle Cloud Infrastructure Capacity Management service.

List physical holding entries with positive holdingQuantity, including expired entries that still
contain capacity. Pending and requestable balances are provided by fulfillment; customers request
movement against an item, not a holding entry.
Read current allocation quantity, physical arrival, source location, reported update time and stored
expiry from OCCM_PARTNER_ALLOCATION. Read commitment from the associated saved Kiev delivery
timeDelivered. Derive expiryIntervalInDays as complete elapsed days between the later of arrival
and commitment and the stored expiry, discarding partial days; missing inputs produce null.
Return stored expiry directly without applying a 30/45-day formula.
compartmentId is required. With no item or delivery filter, return all matching entries in that
compartment. An item filter includes entries across that item's deliveries; a delivery filter
selects entries for that delivery. Supplied demand, item and delivery filters all apply together
to the saved relationships and never grant access. Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT
and enforce saved customer ownership and server-controlled feature entitlement. Never-enabled
customer groups receive NotAuthorizedOrNotFound.
All scopes use the same paginated response. Bind continuation tokens to the authorized scope,
filters and sort order; tokens do not reserve capacity. Default to timeExpires ASC (earliest expiration first), with
unknown sort values last and an internal stable tie-breaker. Return unknown optional facts as JSON null.
Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
Apply all filters before pagination and bind each supplied bound to continuation tokens. Missing physical availability returns 500; unknown optional expiry does not match an explicit bound; omitting a range preserves the existing view and does not set a default window.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_delivery_holding_availabilities" "test_occm_demand_signal_delivery_holding_availabilities" {
	#Required
	compartment_id = var.compartment_id

	#Optional
	occm_demand_signal_delivery_id = oci_capacity_management_occm_demand_signal_delivery.test_occm_demand_signal_delivery.id
	occm_demand_signal_id = oci_capacity_management_occm_demand_signal.test_occm_demand_signal.id
	occm_demand_signal_item_id = oci_capacity_management_occm_demand_signal_item.test_occm_demand_signal_item.id
	time_available_from = var.occm_demand_signal_delivery_holding_availability_time_available_from
	time_available_to = var.occm_demand_signal_delivery_holding_availability_time_available_to
	time_expires_from = var.occm_demand_signal_delivery_holding_availability_time_expires_from
	time_expires_to = var.occm_demand_signal_delivery_holding_availability_time_expires_to
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Required) The ocid of the compartment or tenancy in which resources are to be listed. This will also be used for authorization purposes.
* `occm_demand_signal_delivery_id` - (Optional) Filter by the exact saved delivery OCID. Intersects every other filter.
* `occm_demand_signal_id` - (Optional) Filter by the exact saved demand signal OCID. Intersects every other filter.
* `occm_demand_signal_item_id` - (Optional) A query parameter to filter the list of demand signal items based on it's OCID. 
* `time_available_from` - (Optional) Inclusive lower bound on the actual physical holding arrival time; match timeAvailable at or after this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. A missing saved timeAvailable is an internal data error and returns 500. Continuation tokens bind both bounds. 
* `time_available_to` - (Optional) Inclusive upper bound on the actual physical holding arrival time; match timeAvailable at or before this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. A missing saved timeAvailable is an internal data error and returns 500. Continuation tokens bind both bounds. 
* `time_expires_from` - (Optional) Inclusive lower bound on the customer acceptance cutoff; match timeExpires at or after this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. An unknown timeExpires does not match an explicit bound. Continuation tokens bind both bounds. 
* `time_expires_to` - (Optional) Inclusive upper bound on the customer acceptance cutoff; match timeExpires at or before this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. An unknown timeExpires does not match an explicit bound. Continuation tokens bind both bounds. 


## Attributes Reference

The following attributes are exported:

* `occm_demand_signal_delivery_holding_availability_collection` - The list of occm_demand_signal_delivery_holding_availability_collection.

### OccmDemandSignalDeliveryHoldingAvailability Reference

The following attributes are exported:

* `items` - The matching records in this page.
	* `compartment_id` - The owning customer compartment OCID.
	* `context` - Read-only labels projected from the authorized, pinned demand and item. Named optional fields may be added.
		* `demand_display_name` - The display name of the demand signal.
		* `demand_signal_namespace` - The service namespace of the demand signal item.
		* `resource_name` - The name of the requested resource.
	* `demand_signal_delivery_id` - The demand signal delivery OCID associated with the reported holding entry.
	* `demand_signal_id` - The exact demand signal OCID.
	* `demand_signal_item_id` - The exact demand signal item OCID.
	* `expiry_interval_in_days` - Complete elapsed UTC days between max(timeOciCommitted, timeAvailable) and the stored timeExpires. Discard partial days. Return null when an input is unknown or expiry precedes the later input. This field does not recalculate or change the stored expiry. 
	* `holding_quantity` - Effective physical quantity in this entry, including capacity covered by pending movement requests. When a split creates an accepted child, deduct that child's whole portion from the original's latest reported balance while movement is pending. The accepted child has a separate holding entry. After its final update reports the original's reduced balance, stop deducting the completed child and exclude its entry. Never subtract the same portion twice or write inferred balances on read. Saving a movement request alone does not reduce holding. The fulfillment requestableQuantity determines how much more the customer can request; this entry's quantity is not an action limit. 
	* `source_location` - Authoritative reported capacity location. Return unknown location attributes as JSON null.
		* `availability_domain` - The logical availability domain visible to the caller.
		* `region` - The Oracle Cloud Infrastructure region.
	* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}` 
	* `time_available` - PARTNER_ALLOCATION_CREATION_TIME, the authoritative date and time capacity first became physically available in this holding entry, in RFC 3339 format. Quantity reductions, newer snapshots and retries do not reset this time. Preserve actual arrival history for any later additions. This field is always present and non-null. Missing saved physical availability is an internal data error; the API returns 500 rather than substituting another timestamp. Do not infer it from SDS record creation, receipt time or partner snapshot version. 
	* `time_expires` - The stored OCCM_PARTNER_ALLOCATION.TIME_EXPIRES, returned directly in UTC without recomputing a deadline. Expired entries remain visible while holdingQuantity is positive. Return null when the stored expiry is unknown. 
	* `time_oci_committed` - The latest saved timeDelivered of the associated Kiev delivery, rendered in UTC. Return null when missing or invalid. A saved date-only value is interpreted at UTC midnight. 
	* `time_updated` - The reported PARTNER_ALLOCATION_UPDATE_TIME, separate from database audit UPDATED_AT. Return null when unknown. Equivalent reads do not modify this value. 

