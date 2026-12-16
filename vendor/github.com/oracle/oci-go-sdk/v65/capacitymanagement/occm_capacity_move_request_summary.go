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

// OccmCapacityMoveRequestSummary A summary of an immutable item-level movement instruction and its current progress. Return every property, using JSON null for unknown optional facts. Confirmed resources are available through the separately paginated delivery resource collection.
type OccmCapacityMoveRequestSummary struct {

	// The stable identifier used to track this logical movement instruction.
	CapacityMoveRequestId *string `mandatory:"true" json:"capacityMoveRequestId"`

	// The compartment OCID owning the instruction.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// The exact demand signal OCID pinned to the instruction.
	DemandSignalId *string `mandatory:"true" json:"demandSignalId"`

	// The existing demand signal item OCID targeted by this instruction.
	DemandSignalItemId *string `mandatory:"true" json:"demandSignalItemId"`

	// The reason for registration, distinguishing customer acceptance, acceptance expiry, SCE handover on behalf of the customer, and direct SCE handover.
	RequestReason OccmCapacityMoveRequestRequestReasonEnum `mandatory:"true" json:"requestReason"`

	// The immutable positive quantity originally admitted for this instruction.
	RequestedQuantity *int64 `mandatory:"true" json:"requestedQuantity"`

	// ACCEPTED means durably recorded; IN_PROGRESS means execution has started. SUCCEEDED requires full resource-backed supply. PARTIALLY_SUCCEEDED is final with some supplied capacity and an authoritative shortfall. FAILED is a definitive rejection or final zero-supply outcome. Timeouts and uncertain outcomes are not terminal failures.
	LifecycleState OccmCapacityMoveRequestLifecycleStateEnum `mandatory:"true" json:"lifecycleState"`

	// The cumulative quantity of distinct, fully validated resources supplied for this request.
	SuppliedQuantity *int64 `mandatory:"true" json:"suppliedQuantity"`

	// The immutable requestedQuantity minus confirmed suppliedQuantity. Retained after a terminal shortfall.
	OutstandingQuantity *int64 `mandatory:"true" json:"outstandingQuantity"`

	// The time the request record was durably created in SDS.
	TimeCreated *common.SDKTime `mandatory:"true" json:"timeCreated"`

	// The time the customer-visible request projection last changed.
	TimeUpdated *common.SDKTime `mandatory:"true" json:"timeUpdated"`

	// Customer-safe details of the current lifecycle state. PARTIALLY_SUCCEEDED and FAILED include the authoritative shortfall or rejection reason. Partial success retains suppliedQuantity and outstandingQuantity, and confirmed resources remain available through the paginated delivery resource LIST. Uncertain outcomes do not establish a final shortfall or authorize release of protected quantity.
	LifecycleDetails *string `mandatory:"false" json:"lifecycleDetails"`

	// The authoritative actual time all requested resources were confirmed supplied. Returned as null until full completion, including on final partial success or failure.
	TimeCompleted *common.SDKTime `mandatory:"false" json:"timeCompleted"`

	// System tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m OccmCapacityMoveRequestSummary) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmCapacityMoveRequestSummary) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingOccmCapacityMoveRequestRequestReasonEnum(string(m.RequestReason)); !ok && m.RequestReason != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for RequestReason: %s. Supported values are: %s.", m.RequestReason, strings.Join(GetOccmCapacityMoveRequestRequestReasonEnumStringValues(), ",")))
	}
	if _, ok := GetMappingOccmCapacityMoveRequestLifecycleStateEnum(string(m.LifecycleState)); !ok && m.LifecycleState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LifecycleState: %s. Supported values are: %s.", m.LifecycleState, strings.Join(GetOccmCapacityMoveRequestLifecycleStateEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}
