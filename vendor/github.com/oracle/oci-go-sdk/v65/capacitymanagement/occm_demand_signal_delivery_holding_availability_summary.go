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

// OccmDemandSignalDeliveryHoldingAvailabilitySummary Physical capacity currently in one HOLDING allocation entry. Include the entry while holdingQuantity is positive,
// even after timeExpires; remove it when its effective holding quantity becomes zero or movement is final.
// Each distinct partner allocation, including a split allocation, has a separate entry even when dates
// match. Partner allocation identifiers and snapshot versions remain internal. Newer authoritative
// snapshots update the same entry and retries do not add entries. Pending and requestable balances are
// provided by fulfillment; customers submit movement against an item. Return unknown optional facts
// as JSON null. Never substitute record creation, receipt or snapshot version time for physical availability.
type OccmDemandSignalDeliveryHoldingAvailabilitySummary struct {

	// The owning customer compartment OCID.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// The demand signal delivery OCID associated with the reported holding entry.
	DemandSignalDeliveryId *string `mandatory:"true" json:"demandSignalDeliveryId"`

	// The exact demand signal OCID.
	DemandSignalId *string `mandatory:"true" json:"demandSignalId"`

	// The exact demand signal item OCID.
	DemandSignalItemId *string `mandatory:"true" json:"demandSignalItemId"`

	// Effective physical quantity in this entry, including capacity covered by pending movement requests.
	// When a split creates an accepted child, deduct that child's whole portion from the original's latest
	// reported balance while movement is pending. The accepted child has a separate holding entry.
	// After its final update reports the original's reduced balance, stop deducting the completed child
	// and exclude its entry. Never subtract the same portion twice or write inferred balances on read.
	// Saving a movement request alone does not reduce holding. The fulfillment requestableQuantity
	// determines how much more the customer can request; this entry's quantity is not an action limit.
	HoldingQuantity *int64 `mandatory:"true" json:"holdingQuantity"`

	// PARTNER_ALLOCATION_CREATION_TIME, the authoritative date and time capacity first became physically available in this holding entry,
	// in RFC 3339 format. Quantity reductions, newer snapshots and retries do not reset this time.
	// Preserve actual arrival history for any later additions. This field is always present and non-null. Missing saved physical availability is an internal data error; the API returns 500 rather than substituting another timestamp.
	// Do not infer it from SDS record creation, receipt time or partner snapshot version.
	TimeAvailable *common.SDKTime `mandatory:"true" json:"timeAvailable"`

	SourceLocation *OccmCommittedCapacityLocation `mandatory:"false" json:"sourceLocation"`

	// The latest saved timeDelivered of the associated Kiev delivery, rendered in UTC.
	// Return null when missing or invalid. A saved date-only value is interpreted at UTC midnight.
	TimeOciCommitted *common.SDKTime `mandatory:"false" json:"timeOciCommitted"`

	// Complete elapsed UTC days between max(timeOciCommitted, timeAvailable) and the stored
	// timeExpires. Discard partial days. Return null when an input is unknown or expiry precedes
	// the later input. This field does not recalculate or change the stored expiry.
	ExpiryIntervalInDays *int64 `mandatory:"false" json:"expiryIntervalInDays"`

	// The stored OCCM_PARTNER_ALLOCATION.TIME_EXPIRES, returned directly in UTC without
	// recomputing a deadline. Expired entries remain visible while holdingQuantity is positive.
	// Return null when the stored expiry is unknown.
	TimeExpires *common.SDKTime `mandatory:"false" json:"timeExpires"`

	// The reported PARTNER_ALLOCATION_UPDATE_TIME, separate from database audit UPDATED_AT.
	// Return null when unknown. Equivalent reads do not modify this value.
	TimeUpdated *common.SDKTime `mandatory:"false" json:"timeUpdated"`

	Context *OccmCommittedCapacityContext `mandatory:"false" json:"context"`

	// System tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m OccmDemandSignalDeliveryHoldingAvailabilitySummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmDemandSignalDeliveryHoldingAvailabilitySummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
