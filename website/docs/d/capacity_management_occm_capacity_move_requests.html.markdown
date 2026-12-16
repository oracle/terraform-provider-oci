---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_capacity_move_requests"
sidebar_current: "docs-oci-datasource-capacity_management-occm_capacity_move_requests"
description: |-
  Provides the list of Occm Capacity Move Requests in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_capacity_move_requests
This data source provides the list of Occm Capacity Move Requests in Oracle Cloud Infrastructure Capacity Management service.

List saved capacity movement instructions and their current progress. Supply compartmentId for collection
listing, or capacityMoveRequestId for an exact single-request lookup without requiring compartmentId.
Omitting both parameters returns MissingParameter. Other filters do not replace this scope requirement.
For collection listing, authorize CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT against the requested
compartment. For an ID-only lookup, resolve the persisted owning compartment internally and authorize the
same INSPECT permission there; this ownership lookup does not require the caller's DELIVERY_READ permission.
Return only the inspect-safe summary collection, not the full GET representation.
All supplied filters apply together against persisted customer ownership and saved demand/item relationships.
When compartmentId is supplied, a request from another compartment does not match. Query filters never grant
access. Unauthorized scopes receive NotAuthorizedOrNotFound. For ID-only
lookup, a missing request or unresolvable saved owner also returns NotAuthorizedOrNotFound. Within an authorized
scope, no matching request returns 200 with an empty items array.
Apply exact capacityMoveRequestId filtering before pagination, so the first page contains at most one summary
and has no opc-next-page token. Page tokens bind the complete filter set, including capacityMoveRequestId,
compartment scope and sort order; reject reuse with changed filters. Page tokens do not reserve capacity.
Each entry represents one movement request with request-wide quantities, even when the request is fulfilled
across multiple delivery schedules.
Timestamp ranges are optional and inclusive. Supply complete RFC 3339 timestamps with a timezone;
date-only values are invalid. Either bound may be omitted; equal bounds are valid. Invalid timestamps
or a From bound after To return 400. Compare full instants, including offsets and fractional seconds.
Apply all filters before pagination and bind each supplied bound to continuation tokens. Unknown values
do not match an explicit bound; omitting a range preserves the existing view and does not set a default window.


## Example Usage

```hcl
data "oci_capacity_management_occm_capacity_move_requests" "test_occm_capacity_move_requests" {

	#Optional
	capacity_move_request_id = oci_capacity_management_capacity_move_request.test_capacity_move_request.id
	compartment_id = var.compartment_id
	occm_demand_signal_id = oci_capacity_management_occm_demand_signal.test_occm_demand_signal.id
	occm_demand_signal_item_id = oci_capacity_management_occm_demand_signal_item.test_occm_demand_signal_item.id
	state = var.occm_capacity_move_request_state
	time_created_from = var.occm_capacity_move_request_time_created_from
	time_created_to = var.occm_capacity_move_request_time_created_to
}
```

## Argument Reference

The following arguments are supported:

* `capacity_move_request_id` - (Optional) Filter by the saved capacity movement request identifier.
* `compartment_id` - (Optional) The OCID of the compartment or tenancy in which movement requests are to be listed. Required unless capacityMoveRequestId is supplied. For an ID-only lookup, authorization uses the request's saved owning compartment. When both filters are supplied, the request must belong to the specified compartment. 
* `occm_demand_signal_id` - (Optional) Filter by the exact demand signal OCID.
* `occm_demand_signal_item_id` - (Optional) A query parameter to filter the list of demand signal items based on it's OCID. 
* `state` - (Optional) Filter by the current capacity movement instruction lifecycle state. Values match OccmCapacityMoveRequestSummary.lifecycleState.
* `time_created_from` - (Optional) Inclusive lower bound on the original durable movement-request creation time; match timeCreated at or after this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. An unknown timeCreated does not match an explicit bound. Continuation tokens bind both bounds. 
* `time_created_to` - (Optional) Inclusive upper bound on the original durable movement-request creation time; match timeCreated at or before this instant. Supply an RFC 3339 timestamp with a timezone. Date-only values are invalid. Either bound may be omitted; equal bounds are valid. An invalid timestamp or a From bound after To returns 400. Compare timestamp instants before pagination. An unknown timeCreated does not match an explicit bound. Continuation tokens bind both bounds. 


## Attributes Reference

The following attributes are exported:

* `occm_capacity_move_request_collection` - The list of occm_capacity_move_request_collection.

### OccmCapacityMoveRequest Reference

The following attributes are exported:

* `capacity_move_request_id` - The stable identifier used to track this logical movement instruction.
* `compartment_id` - The compartment OCID owning the instruction.
* `demand_signal_id` - The exact demand signal OCID pinned to the instruction.
* `demand_signal_item_id` - The existing demand signal item OCID targeted by this instruction.
* `lifecycle_details` - Customer-safe details of the current lifecycle state. PARTIALLY_SUCCEEDED and FAILED include the authoritative shortfall or rejection reason. Partial success retains suppliedQuantity and outstandingQuantity, and confirmed resources remain available through the paginated delivery resource LIST. Uncertain outcomes do not establish a final shortfall or authorize release of protected quantity.
* `outstanding_quantity` - The immutable requestedQuantity minus confirmed suppliedQuantity. Retained after a terminal shortfall.
* `request_reason` - The reason for registration, distinguishing customer acceptance, acceptance expiry, SCE handover on behalf of the customer, and direct SCE handover.
* `requested_quantity` - The immutable positive quantity originally admitted for this instruction.
* `state` - ACCEPTED means durably recorded; IN_PROGRESS means execution has started. SUCCEEDED requires full resource-backed supply. PARTIALLY_SUCCEEDED is final with some supplied capacity and an authoritative shortfall. FAILED is a definitive rejection or final zero-supply outcome. Timeouts and uncertain outcomes are not terminal failures.
* `supplied_quantity` - The cumulative quantity of distinct, fully validated resources supplied for this request.
* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}` 
* `time_completed` - The authoritative actual time all requested resources were confirmed supplied. Returned as null until full completion, including on final partial success or failure.
* `time_created` - The time the request record was durably created in SDS.
* `time_updated` - The time the customer-visible request projection last changed.

