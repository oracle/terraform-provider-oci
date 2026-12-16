// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Control Center Capacity Management API
//
// OCI Control Center (OCC) Capacity Management enables you to manage capacity requests in realms where OCI Control Center Capacity Management is available. For more information, see OCI Control Center (https://docs.oracle.com/iaas/Content/control-center/home.htm).
//

package capacitymanagement

import (
	"fmt"
	"github.com/oracle/oci-go-sdk/v65/common"
	"strings"
)

// OccmDemandSignalDeliveryFulfillmentSummary The fulfillment summary for one exact demand signal delivery version.
type OccmDemandSignalDeliveryFulfillmentSummary struct {

	// The compartment OCID resolved from the selected resource's saved ownership.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// The OCID of the demand signal owning the selected resource.
	DemandSignalId *string `mandatory:"true" json:"demandSignalId"`

	// The OCID of the exact parent demand signal item version.
	DemandSignalItemId *string `mandatory:"true" json:"demandSignalItemId"`

	// The OCID of the exact demand signal delivery version selected by this summary.
	DemandSignalDeliveryId *string `mandatory:"true" json:"demandSignalDeliveryId"`

	// OCI committed quantity for the selected scope. For an item, sum acceptedQuantity across its exact
	// version's schedules whose stored business state is ACCEPTED or DELIVERED. Do not include internal
	// SUBMITTED or IN_REVIEW schedules merely because their public state projects as ACCEPTED.
	// For a delivery, its acceptedQuantity contributes only while its stored business state is ACCEPTED
	// or DELIVERED; otherwise its committed contribution is zero. This is not the original demand quantity.
	OciCommittedQuantity *int64 `mandatory:"true" json:"ociCommittedQuantity"`

	// Eligible holding quantity available for a new item-level movement request after accounting for
	// saved protected claims and eligibility cutoffs without double counting. An item's value includes
	// claims awaiting CCMS attribution and is not a sum of only the known delivery values. A delivery's
	// value is informational and does not permit a schedule-level customer action. Return null when
	// unresolved item claims or unavailable facts prevent the exact delivery quantity from being known.
	// Eligibility is revalidated atomically when an item movement instruction is submitted.
	RequestableQuantity *int64 `mandatory:"false" json:"requestableQuantity"`

	// Overall production fulfillment status at the selected scope. NOT_COMMITTED means committed quantity
	// is zero. NOT_SUPPLIED means committed quantity is positive and supplied quantity is zero.
	// PARTIALLY_SUPPLIED means supplied quantity is positive but below committed quantity.
	// SUPPLIED means a positive committed quantity has been fully supplied. Return null when required
	// input quantities are unknown; never interpret unknown supply as zero. Pending instructions and
	// historical lateness do not independently change this status.
	Status OccmDemandSignalFulfillmentStatusEnum `mandatory:"false" json:"status,omitempty"`

	// Outstanding unsupplied quantity covered by customer or automatic movement, including expired
	// holding awaiting automatic movement even before an instruction is recorded. Count expired holding
	// already covered by an outstanding instruction only once. Item totals include instructions awaiting
	// CCMS acceptance; partially supplied instructions contribute only their outstanding quantity. Delivery
	// totals require CCMS attribution. Return null when missing facts or unresolved attribution prevent
	// an exact total; do not present a partial attributed total as complete. Attribution transfers existing
	// protection and must not add or release the same quantity a second time.
	PendingSupplyQuantity *int64 `mandatory:"false" json:"pendingSupplyQuantity"`

	// Quantity confirmed supplied to production for the selected scope. Count each confirmed supply once
	// and only after the complete associated resource set has been stored and validated. Item totals cover
	// the exact item version; delivery totals include only supply attributed to that schedule. Return null
	// when confirmed supply is unavailable; a legacy DELIVERED label alone does not establish this quantity.
	SuppliedQuantity *int64 `mandatory:"false" json:"suppliedQuantity"`

	// ociCommittedQuantity minus suppliedQuantity for the selected scope. Return null when suppliedQuantity
	// is unknown. Includes pending supply and capacity not currently requestable, so it need not equal
	// pendingSupplyQuantity plus requestableQuantity. Never clamp an inconsistent negative result to zero.
	RemainingQuantity *int64 `mandatory:"false" json:"remainingQuantity"`

	// Quantity actually made available in holding after the corresponding delivery's current OCI committed
	// date (timeDelivered). Use the latest persisted date, including revisions; rescheduling can change
	// whether an existing arrival is delayed. Compare each distinct arrival quantity with its own delivery
	// commitment before aggregating; availability exactly at the committed time is on time. An item sums
	// this quantity across its deliveries. Capacity that has not arrived is not included. Later production
	// supply does not remove an arrival from this calculation, so this value may overlap suppliedQuantity
	// or exceed remainingQuantity. Return null when the arrival or current commitment facts needed for
	// an exact total are unavailable.
	DelayedQuantity *int64 `mandatory:"false" json:"delayedQuantity"`

	// OCI committed quantity whose current delivery commitment date (timeDelivered) has passed and which
	// has not yet been made available in holding. Use the latest persisted date, including revisions;
	// rescheduling into the future can reduce or clear this quantity. Calculate per delivery and sum for
	// an item. Use cumulative distinct holding arrivals, not current holding balance: capacity already
	// supplied to production must not become overdue again merely because it left holding. Unlike
	// delayedQuantity, this measures capacity still awaiting holding availability. Return null when the
	// required attribution, arrival history or current commitment date is unknown.
	OverdueQuantity *int64 `mandatory:"false" json:"overdueQuantity"`

	// System tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m OccmDemandSignalDeliveryFulfillmentSummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmDemandSignalDeliveryFulfillmentSummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if _, ok := GetMappingOccmDemandSignalFulfillmentStatusEnum(string(m.Status)); !ok && m.Status != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for Status: %s. Supported values are: %s.", m.Status, strings.Join(GetOccmDemandSignalFulfillmentStatusEnumStringValues(), ",")))
	}
	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
