---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_capacity_move_request"
sidebar_current: "docs-oci-datasource-capacity_management-occm_capacity_move_request"
description: |-
  Provides details about a specific Occm Capacity Move Request in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_capacity_move_request
This data source provides details about a specific Occm Capacity Move Request resource in Oracle Cloud Infrastructure Capacity Management service.

Get a saved capacity movement instruction. Confirmed supplied resources are available through the delivery resource LIST filtered by capacityMoveRequestId. Resolve authorization from saved ownership. A missing or unauthorized resource returns NotAuthorizedOrNotFound.

## Example Usage

```hcl
data "oci_capacity_management_occm_capacity_move_request" "test_occm_capacity_move_request" {
	#Required
	occm_capacity_move_request_id = oci_capacity_management_occm_capacity_move_request.test_occm_capacity_move_request.id
}
```

## Argument Reference

The following arguments are supported:

* `occm_capacity_move_request_id` - (Required) The identifier of the saved capacity movement request.


## Attributes Reference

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

