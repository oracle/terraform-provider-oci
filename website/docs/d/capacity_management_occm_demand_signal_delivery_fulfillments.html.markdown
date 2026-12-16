---
subcategory: "Capacity Management"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_capacity_management_occm_demand_signal_delivery_fulfillments"
sidebar_current: "docs-oci-datasource-capacity_management-occm_demand_signal_delivery_fulfillments"
description: |-
  Provides the list of Occm Demand Signal Delivery Fulfillments in Oracle Cloud Infrastructure Capacity Management service
---

# Data Source: oci_capacity_management_occm_demand_signal_delivery_fulfillments
This data source provides the list of Occm Demand Signal Delivery Fulfillments in Oracle Cloud Infrastructure Capacity Management service.

List one coherent current fulfillment summary per matching delivery. Supply compartmentId for
collection listing, or occmDemandSignalDeliveryId for an exact lookup without requiring compartmentId.
Omitting both returns MissingParameter; other filters do not replace this scope requirement.
For an ID-only lookup, resolve the persisted owning compartment internally and authorize
CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT there. This ownership lookup does not require
the caller's DELIVERY_READ permission and returns only an inspect-safe summary collection.
With no demand, item or delivery ID filter, include only resources from the latest demand signal versions.
Each supplied ID selects that exact saved version, including historical versions; never substitute an ID
from a newer version. All filters intersect the saved compartment, customer ownership and relationships.
Mismatched relationships do not match. An item filter selects all that item's deliveries; an exact delivery filter returns at most one row.
Require CONTROL_CENTER_DEMAND_SIGNAL_DELIVERY_INSPECT.
Unauthorized scopes receive NotAuthorizedOrNotFound. An ID-only
lookup for a missing resource or unresolvable saved owner also returns NotAuthorizedOrNotFound.
When compartmentId is supplied, a resource from another compartment does not match.
Filters never grant access; an authorized scope with no matches returns 200 with an empty items array.
An exact delivery filter is applied before pagination and returns at most one summary without
an opc-next-page token. Continuation tokens bind the complete filter set, scope and sorting; reject
reuse with changed filters. Default to descending selected resource OCID order (demandSignalItemId for items,
demandSignalDeliveryId for deliveries). Each row
is coherent, but pages are not a frozen historical snapshot. Unknown status matches no explicit status
filter; omitting the filter includes it. Return unknown optional facts as JSON null and known empty
systemTags as {}. Quantities, attribution and status follow the corresponding exact-version GET.
Delivery quantities are informational; customers request movement only against an item.
For resource-ID sorting, each request examines at most 1000 candidates after the cursor
and stops when the requested limit is reached. A filtered ID-sorted page may contain fewer
results, including zero, and still include opc-next-page. Continue until that header is absent.
Quantity sorting calculates and sorts the complete matching result on every request, then
applies offset pagination. Unknown quantities sort last in both directions; equal quantities
use resource OCID ascending. This can increase latency for large collections. Pages reflect
current data rather than a frozen snapshot, so changing quantities may shift rows between pages.
Tokens bind the filters, sort field and direction; ID and quantity cursors are not interchangeable.
Optional ociCommittedDateFrom and ociCommittedDateTo select an inclusive YYYY-MM-DD range
against the latest saved commitment date; timestamps use their UTC calendar date. Either
bound may be supplied alone. Reject invalid dates or a from bound after the to bound.
Item lists match if any nondeleted delivery falls within the complete range, without
narrowing the item's returned quantities. Delivery lists match the selected delivery only.
Missing or invalid saved dates do not match an active date filter. Date bounds also bind
continuation tokens and intersect all existing filters.


## Example Usage

```hcl
data "oci_capacity_management_occm_demand_signal_delivery_fulfillments" "test_occm_demand_signal_delivery_fulfillments" {

	#Optional
	compartment_id = var.compartment_id
	occm_demand_signal_delivery_id = oci_capacity_management_occm_demand_signal_delivery.test_occm_demand_signal_delivery.id
	occm_demand_signal_id = oci_capacity_management_occm_demand_signal.test_occm_demand_signal.id
	occm_demand_signal_item_id = oci_capacity_management_occm_demand_signal_item.test_occm_demand_signal_item.id
	oci_committed_date_from = var.occm_demand_signal_delivery_fulfillment_oci_committed_date_from
	oci_committed_date_to = var.occm_demand_signal_delivery_fulfillment_oci_committed_date_to
	status = var.occm_demand_signal_delivery_fulfillment_status
}
```

## Argument Reference

The following arguments are supported:

* `compartment_id` - (Optional) The owning compartment or tenancy OCID. Required unless occmDemandSignalDeliveryId is supplied. For an ID-only lookup, resolve and authorize the saved owning compartment internally using DELIVERY_INSPECT; the caller does not need DELIVERY_READ. Other filters do not replace this scope requirement. When both parameters are supplied, the resource must belong to this compartment. 
* `occm_demand_signal_delivery_id` - (Optional) Filter by the exact saved demand signal delivery OCID.
* `occm_demand_signal_id` - (Optional) Filter by the exact saved demand signal version OCID.
* `occm_demand_signal_item_id` - (Optional) A query parameter to filter the list of demand signal items based on it's OCID. 
* `oci_committed_date_from` - (Optional) Include commitments on or after this inclusive UTC calendar date (YYYY-MM-DD). Compare against the latest saved delivery timeDelivered. Either bound may be omitted; when both are supplied, ociCommittedDateFrom must not be after ociCommittedDateTo. Item lists match when at least one nondeleted delivery is within the complete range; returned item quantities still cover all deliveries. Unknown or invalid saved dates do not match an active date filter. Delivery lists compare the selected delivery's date. 
* `oci_committed_date_to` - (Optional) Include commitments on or before this inclusive UTC calendar date (YYYY-MM-DD). Compare against the latest saved delivery timeDelivered. Either bound may be omitted; when both are supplied, ociCommittedDateFrom must not be after ociCommittedDateTo. Item lists match when at least one nondeleted delivery is within the complete range; returned item quantities still cover all deliveries. Unknown or invalid saved dates do not match an active date filter. Delivery lists compare the selected delivery's date. 
* `status` - (Optional) Filter by the current fulfillment status. Unknown status matches only when this filter is omitted.


## Attributes Reference

The following attributes are exported:

* `occm_demand_signal_delivery_fulfillment_collection` - The list of occm_demand_signal_delivery_fulfillment_collection.

### OccmDemandSignalDeliveryFulfillment Reference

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

