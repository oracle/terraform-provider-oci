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

// OccmDemandSignalNotificationConf An occm demand signal notification configuration saves what kind of notification shall be sent to target topic.
type OccmDemandSignalNotificationConf struct {

	// The OCID of the compartment or tenancy owning this notification configuration.
	// Set at creation and immutable. Authorization uses this ownership scope,
	// independently of the destination ONS topic's topicCompartmentId.
	CompartmentId *string `mandatory:"true" json:"compartmentId"`

	// OCID of demand signal notification configuration
	Id *string `mandatory:"true" json:"id"`

	// The time when the demand signal notification configuration was created.
	TimeCreated *common.SDKTime `mandatory:"true" json:"timeCreated"`

	// The time when the demand signal notification configuration was last updated.
	TimeUpdated *common.SDKTime `mandatory:"true" json:"timeUpdated"`

	// Customer topic region
	Region *string `mandatory:"true" json:"region"`

	// The OCID of the compartment containing the destination ONS topic.
	// This is separate from the notification configuration's owning tenancy.
	TopicCompartmentId *string `mandatory:"true" json:"topicCompartmentId"`

	// Customer topic OCID
	TopicId *string `mandatory:"true" json:"topicId"`

	// Notification type
	// CAPACITY_AVAILABLE -> Notification about capacity availability changes
	// DELIVERY_SCHEDULE_UPDATES -> Notification about delivery schedule updates
	// DEMAND_SIGNAL_ITEM_UPDATES -> Notifications about demand signal item updates
	// DEMAND_SIGNAL_UPDATES -> Notifications about demand signal updates
	NotificationType OccmDemandSignalNotificationConfNotificationTypeEnum `mandatory:"true" json:"notificationType"`

	// The current lifecycle state of the demand signal notification configuration
	LifecycleState OccmDemandSignalNotificationConfLifecycleStateEnum `mandatory:"true" json:"lifecycleState"`

	// Validation status of the demand signal notification configuration
	ValidationStatus OccmDemandSignalNotificationConfValidationStatusEnum `mandatory:"true" json:"validationStatus"`

	// Latest error message getting from OCI notification service
	Warning *string `mandatory:"true" json:"warning"`

	// Simple key-value pair that is applied without any predefined name, type or scope. Exists for cross-compatibility only.
	// Example: `{"bar-key": "value"}`
	FreeformTags map[string]string `mandatory:"true" json:"freeformTags"`

	// Defined tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"foo-namespace": {"bar-key": "value"}}`
	DefinedTags map[string]map[string]interface{} `mandatory:"true" json:"definedTags"`

	// System tags for this resource. Each key is predefined and scoped to a namespace.
	// Example: `{"orcl-cloud": {"free-tier-retained": "true"}}`
	SystemTags map[string]map[string]interface{} `mandatory:"false" json:"systemTags"`
}

func (m OccmDemandSignalNotificationConf) String() string {
	return common.PointerString(m)
}

// ValidateEnumValue returns an error when providing an unsupported enum value
// This function is being called during constructing API request process
// Not recommended for calling this function directly
func (m OccmDemandSignalNotificationConf) ValidateEnumValue() (bool, error) {
	errMessage := []string{}
	if _, ok := GetMappingOccmDemandSignalNotificationConfNotificationTypeEnum(string(m.NotificationType)); !ok && m.NotificationType != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for NotificationType: %s. Supported values are: %s.", m.NotificationType, strings.Join(GetOccmDemandSignalNotificationConfNotificationTypeEnumStringValues(), ",")))
	}
	if _, ok := GetMappingOccmDemandSignalNotificationConfLifecycleStateEnum(string(m.LifecycleState)); !ok && m.LifecycleState != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for LifecycleState: %s. Supported values are: %s.", m.LifecycleState, strings.Join(GetOccmDemandSignalNotificationConfLifecycleStateEnumStringValues(), ",")))
	}
	if _, ok := GetMappingOccmDemandSignalNotificationConfValidationStatusEnum(string(m.ValidationStatus)); !ok && m.ValidationStatus != "" {
		errMessage = append(errMessage, fmt.Sprintf("unsupported enum value for ValidationStatus: %s. Supported values are: %s.", m.ValidationStatus, strings.Join(GetOccmDemandSignalNotificationConfValidationStatusEnumStringValues(), ",")))
	}

	if len(errMessage) > 0 {
		return true, fmt.Errorf("%s", strings.Join(errMessage, "\n"))
	}
	return false, nil
}

// OccmDemandSignalNotificationConfNotificationTypeEnum Enum with underlying type: string
type OccmDemandSignalNotificationConfNotificationTypeEnum string

// Set of constants representing the allowable values for OccmDemandSignalNotificationConfNotificationTypeEnum
const (
	OccmDemandSignalNotificationConfNotificationTypeCapacityAvailable       OccmDemandSignalNotificationConfNotificationTypeEnum = "CAPACITY_AVAILABLE"
	OccmDemandSignalNotificationConfNotificationTypeDeliveryScheduleUpdates OccmDemandSignalNotificationConfNotificationTypeEnum = "DELIVERY_SCHEDULE_UPDATES"
	OccmDemandSignalNotificationConfNotificationTypeDemandSignalItemUpdates OccmDemandSignalNotificationConfNotificationTypeEnum = "DEMAND_SIGNAL_ITEM_UPDATES"
	OccmDemandSignalNotificationConfNotificationTypeDemandSignalUpdates     OccmDemandSignalNotificationConfNotificationTypeEnum = "DEMAND_SIGNAL_UPDATES"
)

var mappingOccmDemandSignalNotificationConfNotificationTypeEnum = map[string]OccmDemandSignalNotificationConfNotificationTypeEnum{
	"CAPACITY_AVAILABLE":         OccmDemandSignalNotificationConfNotificationTypeCapacityAvailable,
	"DELIVERY_SCHEDULE_UPDATES":  OccmDemandSignalNotificationConfNotificationTypeDeliveryScheduleUpdates,
	"DEMAND_SIGNAL_ITEM_UPDATES": OccmDemandSignalNotificationConfNotificationTypeDemandSignalItemUpdates,
	"DEMAND_SIGNAL_UPDATES":      OccmDemandSignalNotificationConfNotificationTypeDemandSignalUpdates,
}

var mappingOccmDemandSignalNotificationConfNotificationTypeEnumLowerCase = map[string]OccmDemandSignalNotificationConfNotificationTypeEnum{
	"capacity_available":         OccmDemandSignalNotificationConfNotificationTypeCapacityAvailable,
	"delivery_schedule_updates":  OccmDemandSignalNotificationConfNotificationTypeDeliveryScheduleUpdates,
	"demand_signal_item_updates": OccmDemandSignalNotificationConfNotificationTypeDemandSignalItemUpdates,
	"demand_signal_updates":      OccmDemandSignalNotificationConfNotificationTypeDemandSignalUpdates,
}

// GetOccmDemandSignalNotificationConfNotificationTypeEnumValues Enumerates the set of values for OccmDemandSignalNotificationConfNotificationTypeEnum
func GetOccmDemandSignalNotificationConfNotificationTypeEnumValues() []OccmDemandSignalNotificationConfNotificationTypeEnum {
	values := make([]OccmDemandSignalNotificationConfNotificationTypeEnum, 0)
	for _, v := range mappingOccmDemandSignalNotificationConfNotificationTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmDemandSignalNotificationConfNotificationTypeEnumStringValues Enumerates the set of values in String for OccmDemandSignalNotificationConfNotificationTypeEnum
func GetOccmDemandSignalNotificationConfNotificationTypeEnumStringValues() []string {
	return []string{
		"CAPACITY_AVAILABLE",
		"DELIVERY_SCHEDULE_UPDATES",
		"DEMAND_SIGNAL_ITEM_UPDATES",
		"DEMAND_SIGNAL_UPDATES",
	}
}

// GetMappingOccmDemandSignalNotificationConfNotificationTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmDemandSignalNotificationConfNotificationTypeEnum(val string) (OccmDemandSignalNotificationConfNotificationTypeEnum, bool) {
	enum, ok := mappingOccmDemandSignalNotificationConfNotificationTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// OccmDemandSignalNotificationConfLifecycleStateEnum Enum with underlying type: string
type OccmDemandSignalNotificationConfLifecycleStateEnum string

// Set of constants representing the allowable values for OccmDemandSignalNotificationConfLifecycleStateEnum
const (
	OccmDemandSignalNotificationConfLifecycleStateActive   OccmDemandSignalNotificationConfLifecycleStateEnum = "ACTIVE"
	OccmDemandSignalNotificationConfLifecycleStateCreating OccmDemandSignalNotificationConfLifecycleStateEnum = "CREATING"
	OccmDemandSignalNotificationConfLifecycleStateDeleted  OccmDemandSignalNotificationConfLifecycleStateEnum = "DELETED"
)

var mappingOccmDemandSignalNotificationConfLifecycleStateEnum = map[string]OccmDemandSignalNotificationConfLifecycleStateEnum{
	"ACTIVE":   OccmDemandSignalNotificationConfLifecycleStateActive,
	"CREATING": OccmDemandSignalNotificationConfLifecycleStateCreating,
	"DELETED":  OccmDemandSignalNotificationConfLifecycleStateDeleted,
}

var mappingOccmDemandSignalNotificationConfLifecycleStateEnumLowerCase = map[string]OccmDemandSignalNotificationConfLifecycleStateEnum{
	"active":   OccmDemandSignalNotificationConfLifecycleStateActive,
	"creating": OccmDemandSignalNotificationConfLifecycleStateCreating,
	"deleted":  OccmDemandSignalNotificationConfLifecycleStateDeleted,
}

// GetOccmDemandSignalNotificationConfLifecycleStateEnumValues Enumerates the set of values for OccmDemandSignalNotificationConfLifecycleStateEnum
func GetOccmDemandSignalNotificationConfLifecycleStateEnumValues() []OccmDemandSignalNotificationConfLifecycleStateEnum {
	values := make([]OccmDemandSignalNotificationConfLifecycleStateEnum, 0)
	for _, v := range mappingOccmDemandSignalNotificationConfLifecycleStateEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmDemandSignalNotificationConfLifecycleStateEnumStringValues Enumerates the set of values in String for OccmDemandSignalNotificationConfLifecycleStateEnum
func GetOccmDemandSignalNotificationConfLifecycleStateEnumStringValues() []string {
	return []string{
		"ACTIVE",
		"CREATING",
		"DELETED",
	}
}

// GetMappingOccmDemandSignalNotificationConfLifecycleStateEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmDemandSignalNotificationConfLifecycleStateEnum(val string) (OccmDemandSignalNotificationConfLifecycleStateEnum, bool) {
	enum, ok := mappingOccmDemandSignalNotificationConfLifecycleStateEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}

// OccmDemandSignalNotificationConfValidationStatusEnum Enum with underlying type: string
type OccmDemandSignalNotificationConfValidationStatusEnum string

// Set of constants representing the allowable values for OccmDemandSignalNotificationConfValidationStatusEnum
const (
	OccmDemandSignalNotificationConfValidationStatusSucceeded  OccmDemandSignalNotificationConfValidationStatusEnum = "SUCCEEDED"
	OccmDemandSignalNotificationConfValidationStatusValidating OccmDemandSignalNotificationConfValidationStatusEnum = "VALIDATING"
	OccmDemandSignalNotificationConfValidationStatusFailed     OccmDemandSignalNotificationConfValidationStatusEnum = "FAILED"
)

var mappingOccmDemandSignalNotificationConfValidationStatusEnum = map[string]OccmDemandSignalNotificationConfValidationStatusEnum{
	"SUCCEEDED":  OccmDemandSignalNotificationConfValidationStatusSucceeded,
	"VALIDATING": OccmDemandSignalNotificationConfValidationStatusValidating,
	"FAILED":     OccmDemandSignalNotificationConfValidationStatusFailed,
}

var mappingOccmDemandSignalNotificationConfValidationStatusEnumLowerCase = map[string]OccmDemandSignalNotificationConfValidationStatusEnum{
	"succeeded":  OccmDemandSignalNotificationConfValidationStatusSucceeded,
	"validating": OccmDemandSignalNotificationConfValidationStatusValidating,
	"failed":     OccmDemandSignalNotificationConfValidationStatusFailed,
}

// GetOccmDemandSignalNotificationConfValidationStatusEnumValues Enumerates the set of values for OccmDemandSignalNotificationConfValidationStatusEnum
func GetOccmDemandSignalNotificationConfValidationStatusEnumValues() []OccmDemandSignalNotificationConfValidationStatusEnum {
	values := make([]OccmDemandSignalNotificationConfValidationStatusEnum, 0)
	for _, v := range mappingOccmDemandSignalNotificationConfValidationStatusEnum {
		values = append(values, v)
	}
	return values
}

// GetOccmDemandSignalNotificationConfValidationStatusEnumStringValues Enumerates the set of values in String for OccmDemandSignalNotificationConfValidationStatusEnum
func GetOccmDemandSignalNotificationConfValidationStatusEnumStringValues() []string {
	return []string{
		"SUCCEEDED",
		"VALIDATING",
		"FAILED",
	}
}

// GetMappingOccmDemandSignalNotificationConfValidationStatusEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOccmDemandSignalNotificationConfValidationStatusEnum(val string) (OccmDemandSignalNotificationConfValidationStatusEnum, bool) {
	enum, ok := mappingOccmDemandSignalNotificationConfValidationStatusEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
