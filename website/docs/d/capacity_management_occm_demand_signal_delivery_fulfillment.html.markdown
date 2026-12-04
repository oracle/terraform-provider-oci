---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_delivery_fulfillment"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_delivery_fulfillment"
description: |-
  Provides details about a specific Occm Demand Signal Delivery Fulfillment in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_delivery_fulfillment
This data source provides details about a specific Occm Demand Signal Delivery Fulfillment resource in Oracle Cloud Infrastructure Capacity Management service.

Get the fulfillment summary attributed to this delivery schedule. Schedule quantities are informational; customers initiate movement only against an item.
Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_READ. Resolve compartment and customer ownership
from the saved resource identified by the path parameter, never from caller-supplied ownership claims.
Allow every existing authorized resource. Missing
and unauthorized resources receive NotAuthorizedOrNotFound. Existing item and delivery
API contracts are unchanged. Return every summary property with explicit null for an unknown value,
never N/A or an invented zero. This GET returns one summary; use the corresponding fulfillment LIST for a paginated collection. No resource history or date breakdown is returned.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_delivery_fulfillment" "test_occm_demand_signal_delivery_fulfillment" {
	#Required
	occm_demand_signal_delivery_id = oci_capacity_management_occm_demand_signal_delivery.test_occm_demand_signal_delivery.id
}
```

## Argument Reference

The following arguments are supported:

* `occm_demand_signal_delivery_id` - (Required) The OCID of the demand signal delivery. 


## Attributes Reference

The following attributes are exported:

* `compartment_id` - The compartment OCID resolved from the selected resource's saved ownership.
* `delayed_quantity` - Quantity actually made available in holding after the corresponding delivery's current Oracle Cloud Infrastructure committed date (timeDelivered). Use the latest persisted date, including revisions; rescheduling can change whether an existing arrival is delayed. Compare each distinct arrival quantity with its own delivery commitment before aggregating; availability exactly at the committed time is on time. An item sums this quantity across its deliveries. Capacity that has not arrived is not included. Later production supply does not remove an arrival from this calculation, so this value may overlap suppliedQuantity or exceed remainingQuantity. Return null when the arrival or current commitment facts needed for an exact total are unavailable. 
* `demand_signal_delivery_id` - The OCID of the exact demand signal delivery version selected by this summary.
* `demand_signal_id` - The OCID of the demand signal owning the selected resource.
* `demand_signal_item_id` - The OCID of the exact parent demand signal item version.
* `oci_committed_quantity` - Oracle Cloud Infrastructure committed quantity for the selected scope. For an item, sum acceptedQuantity across its exact version's schedules whose stored business state is ACCEPTED or DELIVERED. Do not include internal SUBMITTED or IN_REVIEW schedules merely because their public state projects as ACCEPTED. For a delivery, its acceptedQuantity contributes only while its stored business state is ACCEPTED or DELIVERED; otherwise its committed contribution is zero. This is not the original demand quantity. 
* `overdue_quantity` - Oracle Cloud Infrastructure committed quantity whose current delivery commitment date (timeDelivered) has passed and which has not yet been made available in holding. Use the latest persisted date, including revisions; rescheduling into the future can reduce or clear this quantity. Calculate per delivery and sum for an item. Use cumulative distinct holding arrivals, not current holding balance: capacity already supplied to production must not become overdue again merely because it left holding. Unlike delayedQuantity, this measures capacity still awaiting holding availability. Return null when the required attribution, arrival history or current commitment date is unknown. 
* `pending_supply_quantity` - Outstanding unsupplied quantity covered by customer or automatic movement, including expired holding awaiting automatic movement even before an instruction is recorded. Count expired holding already covered by an outstanding instruction only once. Item totals include instructions awaiting CCMS acceptance; partially supplied instructions contribute only their outstanding quantity. Delivery totals require CCMS attribution. Return null when missing facts or unresolved attribution prevent an exact total; do not present a partial attributed total as complete. Attribution transfers existing protection and must not add or release the same quantity a second time. 
* `remaining_quantity` - ociCommittedQuantity minus suppliedQuantity for the selected scope. Return null when suppliedQuantity is unknown. Includes pending supply and capacity not currently requestable, so it need not equal pendingSupplyQuantity plus requestableQuantity. Never clamp an inconsistent negative result to zero. 
* `requestable_quantity` - Eligible holding quantity available for a new item-level movement request after accounting for saved protected claims and eligibility cutoffs without double counting. An item's value includes claims awaiting CCMS attribution and is not a sum of only the known delivery values. A delivery's value is informational and does not permit a schedule-level customer action. Return null when unresolved item claims or unavailable facts prevent the exact delivery quantity from being known. Eligibility is revalidated atomically when an item movement instruction is submitted. 
* `status` - Overall production fulfillment status at the selected scope. NOT_COMMITTED means committed quantity is zero. NOT_SUPPLIED means committed quantity is positive and supplied quantity is zero. PARTIALLY_SUPPLIED means supplied quantity is positive but below committed quantity. SUPPLIED means a positive committed quantity has been fully supplied. Return null when required input quantities are unknown; never interpret unknown supply as zero. Pending instructions and historical lateness do not independently change this status. 
* `supplied_quantity` - Quantity confirmed supplied to production for the selected scope. Count each confirmed supply once and only after the complete associated resource set has been stored and validated. Item totals cover the exact item version; delivery totals include only supply attributed to that schedule. Return null when confirmed supply is unavailable; a legacy DELIVERED label alone does not establish this quantity. 
* `system_tags` - System tags for this resource. Each key is predefined and scoped to a namespace. Example: `{"orcl-cloud.free-tier-retained": "true"}` 

