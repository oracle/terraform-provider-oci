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

// OccmCapacityMoveRequest An item-level movement instruction and current progress. Resource history is read through ListOccmDemandSignalDeliveryResources rather than an unbounded embedded resource array. The instruction is fully created and immediately readable before submission returns; partner acceptance and physical movement are subsequent business lifecycle transitions.
type OccmCapacityMoveRequest struct {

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

func (m OccmCapacityMoveRequest) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmCapacityMoveRequest) ValidateEnumValue() (bool, error) {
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

// OccmCapacityMoveRequestRequestReasonEnum Enum with underlying type: string
type OccmCapacityMoveRequestRequestReasonEnum string

// Set of constants representing the allowable values for OccmCapacityMoveRequestRequestReasonEnum
const (
	OccmCapacityMoveRequestRequestReasonCustomerAcceptance OccmCapacityMoveRequestRequestReasonEnum = "CUSTOMER_ACCEPTANCE"
	OccmCapacityMoveRequestRequestReasonNoActionTimeout    OccmCapacityMoveRequestRequestReasonEnum = "NO_ACTION_TIMEOUT"
	OccmCapacityMoveRequestRequestReasonSceOboHandover     OccmCapacityMoveRequestRequestReasonEnum = "SCE_OBO_HANDOVER"
	OccmCapacityMoveRequestRequestReasonSceDirectHandover  OccmCapacityMoveRequestRequestReasonEnum = "SCE_DIRECT_HANDOVER"
)

var mappingOccmCapacityMoveRequestRequestReasonEnum = map[string]OccmCapacityMoveRequestRequestReasonEnum{
	"CUSTOMER_ACCEPTANCE": OccmCapacityMoveRequestRequestReasonCustomerAcceptance,
	"NO_ACTION_TIMEOUT":   OccmCapacityMoveRequestRequestReasonNoActionTimeout,
	"SCE_OBO_HANDOVER":    OccmCapacityMoveRequestRequestReasonSceOboHandover,
	"SCE_DIRECT_HANDOVER": OccmCapacityMoveRequestRequestReasonSceDirectHandover,
}

var mappingOccmCapacityMoveRequestRequestReasonEnumLowerCase = map[string]OccmCapacityMoveRequestRequestReasonEnum{
	"customer_acceptance": OccmCapacityMoveRequestRequestReasonCustomerAcceptance,
	"no_action_timeout":   OccmCapacityMoveRequestRequestReasonNoActionTimeout,
	"sce_obo_handover":    OccmCapacityMoveRequestRequestReasonSceOboHandover,
	"sce_direct_handover": OccmCapacityMoveRequestRequestReasonSceDirectHandover,
}

// GetOccmCapacityMoveRequestRequestReasonEnumValues Enumerates the set of values for OccmCapacityMoveRequestRequestReasonEnum
func GetOccmCapacityMoveRequestRequestReasonEnumValues() []OccmCapacityMoveRequestRequestReasonEnum {
	values := make([]OccmCapacityMoveRequestRequestReasonEnum, 0)
	for _, v := range mappingOccmCapacityMoveRequestRequestReasonEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmCapacityMoveRequestRequestReasonEnumStringValues Enumerates the set of values in String for OccmCapacityMoveRequestRequestReasonEnum
func GetOccmCapacityMoveRequestRequestReasonEnumStringValues() []string {
	return []string{
		"CUSTOMER_ACCEPTANCE",
		"NO_ACTION_TIMEOUT",
		"SCE_OBO_HANDOVER",
		"SCE_DIRECT_HANDOVER",
	}
}

// GetMappingOccmCapacityMoveRequestRequestReasonEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmCapacityMoveRequestRequestReasonEnum(val string) (OccmCapacityMoveRequestRequestReasonEnum, bool) {
	enum, ok := mappingOccmCapacityMoveRequestRequestReasonEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// OccmCapacityMoveRequestLifecycleStateEnum Enum with underlying type: string
type OccmCapacityMoveRequestLifecycleStateEnum string

// Set of constants representing the allowable values for OccmCapacityMoveRequestLifecycleStateEnum
const (
	OccmCapacityMoveRequestLifecycleStateAccepted           OccmCapacityMoveRequestLifecycleStateEnum = "ACCEPTED"
	OccmCapacityMoveRequestLifecycleStateInProgress         OccmCapacityMoveRequestLifecycleStateEnum = "IN_PROGRESS"
	OccmCapacityMoveRequestLifecycleStateSucceeded          OccmCapacityMoveRequestLifecycleStateEnum = "SUCCEEDED"
	OccmCapacityMoveRequestLifecycleStatePartiallySucceeded OccmCapacityMoveRequestLifecycleStateEnum = "PARTIALLY_SUCCEEDED"
	OccmCapacityMoveRequestLifecycleStateFailed             OccmCapacityMoveRequestLifecycleStateEnum = "FAILED"
)

var mappingOccmCapacityMoveRequestLifecycleStateEnum = map[string]OccmCapacityMoveRequestLifecycleStateEnum{
	"ACCEPTED":            OccmCapacityMoveRequestLifecycleStateAccepted,
	"IN_PROGRESS":         OccmCapacityMoveRequestLifecycleStateInProgress,
	"SUCCEEDED":           OccmCapacityMoveRequestLifecycleStateSucceeded,
	"PARTIALLY_SUCCEEDED": OccmCapacityMoveRequestLifecycleStatePartiallySucceeded,
	"FAILED":              OccmCapacityMoveRequestLifecycleStateFailed,
}

var mappingOccmCapacityMoveRequestLifecycleStateEnumLowerCase = map[string]OccmCapacityMoveRequestLifecycleStateEnum{
	"accepted":            OccmCapacityMoveRequestLifecycleStateAccepted,
	"in_progress":         OccmCapacityMoveRequestLifecycleStateInProgress,
	"succeeded":           OccmCapacityMoveRequestLifecycleStateSucceeded,
	"partially_succeeded": OccmCapacityMoveRequestLifecycleStatePartiallySucceeded,
	"failed":              OccmCapacityMoveRequestLifecycleStateFailed,
}

// GetOccmCapacityMoveRequestLifecycleStateEnumValues Enumerates the set of values for OccmCapacityMoveRequestLifecycleStateEnum
func GetOccmCapacityMoveRequestLifecycleStateEnumValues() []OccmCapacityMoveRequestLifecycleStateEnum {
	values := make([]OccmCapacityMoveRequestLifecycleStateEnum, 0)
	for _, v := range mappingOccmCapacityMoveRequestLifecycleStateEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmCapacityMoveRequestLifecycleStateEnumStringValues Enumerates the set of values in String for OccmCapacityMoveRequestLifecycleStateEnum
func GetOccmCapacityMoveRequestLifecycleStateEnumStringValues() []string {
	return []string{
		"ACCEPTED",
		"IN_PROGRESS",
		"SUCCEEDED",
		"PARTIALLY_SUCCEEDED",
		"FAILED",
	}
}

// GetMappingOccmCapacityMoveRequestLifecycleStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmCapacityMoveRequestLifecycleStateEnum(val string) (OccmCapacityMoveRequestLifecycleStateEnum, bool) {
	enum, ok := mappingOccmCapacityMoveRequestLifecycleStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
